package gmetrics

import (
	"bufio"
	"context"
	"log"
	"net"
	"net/http"
	"testing"
	"time"

	"gitlab.hobot.cc/aidi/slardar/env"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
)

const (
	ServerUpTime = "server_up_time" // 服务器启动时间
	SmtRequest   = "smt_request"    // 一些特定的业务请求
)

func TestNewMonitor(t *testing.T) {
	nameSpace := "test"

	got, err := NewMonitor(
		nameSpace,              // 命名空间
		metrics(nameSpace),     // 自定义gin请求、db、cache等metrics
		WithCloseDefault(true), // 关闭默认的metrics
	)
	assert.NotNil(t, got)
	assert.Nil(t, err)
	log.Println("new monitor")

	go func() {
		for range time.Tick(time.Minute) {
			// 记录服务启动时间,其他db/cache等操作记录方式同理
			_ = got.GetMetric(ServerUpTime).Inc(nil)
		}
	}()

	r := gin.Default()
	// 注册自定义metrics路由
	err = got.Use(r)
	assert.Nil(t, err)

	r.Any("/", func(c *gin.Context) {
		c.String(200, "hello world")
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

	time.Sleep(5 * time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = hs.Shutdown(ctx)
	log.Println("http server shutdown")
}

func metrics(nameSpace string) (ms []*Metric) {
	// 一些特定的业务请求
	smt := &Metric{
		Type:        Counter,
		NameSpace:   nameSpace,
		Name:        ServerUpTime,
		Description: "server up time(min).",
		Labels:      nil,
	}
	ms = append(ms, smt)

	return
}

func TestMonitor_GetMetric(t *testing.T) {
	nameSpace := "test1"
	got, err := NewMonitor(
		nameSpace,          // 命名空间
		metrics(nameSpace), // 自定义gin请求、db、cache等metrics
	)
	assert.NotNil(t, got)
	assert.Nil(t, err)
	log.Println("new monitor")

	err = got.GetMetric(ServerUpTime).Inc(nil)
	assert.Nil(t, err)
}

func TestMonitor_GetRawMetric(t *testing.T) {
	nameSpace := "test2"
	got, err := NewMonitor(
		nameSpace,          // 命名空间
		metrics(nameSpace), // 自定义gin请求、db、cache等metrics
	)
	assert.NotNil(t, got)
	assert.Nil(t, err)
	log.Println("new monitor")

	pc, ok := got.GetRawMetric(ServerUpTime).(*prometheus.CounterVec)
	assert.NotNil(t, pc)
	assert.True(t, ok)
	c, err := pc.GetMetricWithLabelValues([]string{}...)
	assert.NotNil(t, c)
	assert.Nil(t, err)
	c.Inc()
}

func TestMonitor_AddMetrics(t *testing.T) {
	nameSpace := "test3"
	got, err := NewMonitor(
		nameSpace, // 命名空间
		nil,
	)
	assert.NotNil(t, got)
	assert.Nil(t, err)
	log.Println("new monitor")
	err = got.AddMetrics(metrics(nameSpace))
	assert.Nil(t, err)
}

func TestMonitor_AddMetric(t *testing.T) {
	nameSpace := "test4"
	m := &Metric{
		Type:        Counter,
		NameSpace:   nameSpace,
		Name:        ServerUpTime,
		Description: "server up time(min).",
		Labels:      nil,
	}

	got, err := NewMonitor(
		nameSpace, // 命名空间
		nil,
	)
	assert.NotNil(t, got)
	assert.Nil(t, err)
	log.Println("new monitor")
	err = got.AddMetric(m)
	assert.Nil(t, err)
	err = got.GetMetric(ServerUpTime).Inc(nil)
	assert.Nil(t, err)
}

func TestMonitor_AddRawMetric(t *testing.T) {
	nameSpace := "test5"
	up := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: nameSpace,
		Name:      ServerUpTime,
		Help:      "server up time(min).",
	}, nil)

	got, err := NewMonitor(
		nameSpace, // 命名空间
		nil,
	)
	assert.NotNil(t, got)
	assert.Nil(t, err)
	log.Println("new monitor")
	err = got.AddRawMetric(ServerUpTime, Counter, up)
	assert.Nil(t, err)
	err = got.GetMetric(ServerUpTime).Inc(nil)
	assert.Nil(t, err)
}

func metrics2(nameSpace string) (ms []*Metric) {
	// 一些特定的业务请求
	ms = append(ms, &Metric{
		Type:        Histogram,
		NameSpace:   nameSpace,
		Name:        metricRequestDuration,
		Description: "the time server took to handle the request.",
		Labels:      []string{"uri", "method"},
		Buckets:     defaultDuration,
		ConstLabels: map[string]string{"env": "dev"},
	})

	ms = append(ms, &Metric{
		Type:        Gauge,
		NameSpace:   nameSpace,
		Name:        metricServerCPU,
		Description: "Get server core",
		Labels:      []string{"server_id"},
		ConstLabels: map[string]string{"env": env.GetDeployEnv(env.ServiceMode)},
	})
	return
}

func Test_MetricHandle(t *testing.T) {
	nameSpace := "test3"
	got, err := NewMonitor(
		nameSpace, // 命名空间
		metrics2(nameSpace),
		WithBloomFilter(nil),
		WithMetricPath("/metrics"),
		WithReqDuration(defaultDuration),
	)
	assert.NotNil(t, got)
	assert.Nil(t, err)

	got.ginMetricHandle(createContext(), time.Now())
}

type writer struct {
	http.ResponseWriter
}

func (w *writer) WriteHeader(code int)                         {}
func (w *writer) WriteHeaderNow()                              {}
func (w *writer) Write(data []byte) (n int, err error)         { return }
func (w *writer) WriteString(s string) (n int, err error)      { return }
func (w *writer) Status() int                                  { return 200 }
func (w *writer) Size() int                                    { return 100 }
func (w *writer) Written() bool                                { return false }
func (w *writer) Hijack() (net.Conn, *bufio.ReadWriter, error) { return nil, nil, nil }
func (w *writer) CloseNotify() <-chan bool {
	return w.ResponseWriter.(http.CloseNotifier).CloseNotify()
}
func (w *writer) Flush() {}
func (w *writer) Pusher() (pusher http.Pusher) {
	if pusher, ok := w.ResponseWriter.(http.Pusher); ok {
		return pusher
	}
	return nil
}

func createContext() (ctx *gin.Context) {
	ctx = &gin.Context{
		Request: nil,
		Writer:  nil,
	}

	ctx.Request, _ = http.NewRequest("POST", "/", nil)
	ctx.Writer = &writer{}
	return
}
