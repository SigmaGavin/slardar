package gmetrics

import (
	"context"
	"log"
	"net/http"
	"testing"
	"time"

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
		Type:        Histogram,
		NameSpace:   nameSpace,
		Name:        SmtRequest,
		Description: "some special request.",
		Labels:      []string{"type"},
		Buckets:     defaultDuration,
	}
	ms = append(ms, smt)

	return
}

func TestMonitor_GetMetric(t *testing.T) {
	nameSpace := "test"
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
	nameSpace := "test"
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
	nameSpace := "test"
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
	nameSpace := "test"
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
	nameSpace := "test"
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
