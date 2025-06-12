package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"

	"gitlab.carizon.work/software/see/infra/hermes/slardar/pkg/gmetrics"
)

const (
	NameSpace    = "test"           // 命名空间
	ServerUpTime = "server_up_time" // 服务器启动时间
	SmtRequest   = "smt_request"    // 一些特定的业务请求
)

// 原始的Prometheus指标
func another() {
	anotherUp := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: NameSpace,
		Name:      "another_server_up_time",
		Help:      "another server up time(s).",
	}, nil)
	prometheus.MustRegister(anotherUp)
	go func() {
		for range time.Tick(time.Second) {
			// 原始Prometheus操作
			anotherUp.WithLabelValues().Inc()
		}
	}()
}

func main() {
	go func() {
		time.Sleep(time.Second * 10)
		another()
	}()
	rbf := &redisBloomFilter{"test"}

	got, err := gmetrics.NewMonitor(
		NameSpace,          // 命名空间
		metrics(NameSpace), // 自定义gin请求、db、cache等metrics
		// options可选项
		gmetrics.WithExtraMetricHandle(extraHandle), // 扩展gin请求metrics处理
		gmetrics.WithExcludeFn(excludeFunc),         // 排除某些请求
		gmetrics.WithBloomFilter(rbf),               // 自定义统计uv的BloomFilter，默认内存版，多实例可使用Redis版，不统计传入nil
	)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("new monitor")

	go func() {
		for range time.Tick(time.Minute) {
			// 记录服务启动时间,其他db/cache等埋点操作记录方式同理
			_ = got.GetMetric(ServerUpTime).Inc(nil)
		}
	}()

	r := gin.Default()
	// 注册自定义metrics路由
	err = got.Use(r)
	if err != nil {
		log.Fatal(err)
	}

	r.Any("/", func(c *gin.Context) {
		c.String(200, "hello world")
	})

	groupgot, err := gmetrics.NewMonitor(NameSpace, metrics(NameSpace))
	if err != nil {
		log.Fatal(err)
	}
	g := r.Group("/g")
	// 注册自定义metrics路由
	err = groupgot.UseGroup(g)
	if err != nil {
		log.Fatal(err)
	}
	g.Any("/", func(ctx *gin.Context) {
		ctx.String(200, "hello world")
	})

	hs := &http.Server{
		Addr:        ":8080",
		Handler:     r,
		IdleTimeout: 5 * time.Second,
	}
	go func() {
		log.Println("http server listen and serve")
		_ = hs.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	<-quit

	time.Sleep(500 * time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = hs.Shutdown(ctx)
	log.Println("http server shutdown")
}

func excludeFunc(c *gin.Context) bool {
	return c.FullPath() == "favicon.ico"
}

// metrics 自定义metrics
func metrics(nameSpace string) (ms []*gmetrics.Metric) {
	// 服务启动的时间，重启清零。
	upTime := &gmetrics.Metric{
		Type:        gmetrics.Counter,
		NameSpace:   nameSpace,
		Name:        ServerUpTime,
		Description: "server up time(min).",
		Labels:      nil,
	}
	ms = append(ms, upTime)
	// 一些特定的业务请求
	smt := &gmetrics.Metric{
		Type:        gmetrics.Histogram,
		NameSpace:   nameSpace,
		Name:        SmtRequest,
		Description: "some special request.",
		Labels:      []string{"type"},
		Buckets:     []float64{0.1, 0.3, 0.5, 0.7, 0.9, 1.1},
	}
	ms = append(ms, smt)

	return
}

// extraHandle gin中间件中处理自定义的metrics
func extraHandle(c *gin.Context, m *gmetrics.Monitor, start time.Time) {
	latency := time.Since(start)

	if c.FullPath() == "/smt" {
		// set smt request duration
		_ = m.GetMetric(SmtRequest).Observe([]string{c.HandlerName()}, latency.Seconds())
	}
}

// redisBloomFilter is a distributed bloom filter
type redisBloomFilter struct {
	rdb string //  disguised as redis db
}

func (rb *redisBloomFilter) Add(value string) {
	// redis bloomFilter add value
	rb.rdb = value
	return
}

func (rb *redisBloomFilter) Contains(value string) bool {
	// redis bloomFilter exists value
	if value == "exists" {
		return true
	}
	return true
}
