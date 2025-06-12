package redis

import (
	"os"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
)

var defBuckets = []float64{.005, .01, .025, .05, .1, .25, .5, 1}

// redisDurations 上报prometheus
var redisDurations = prometheus.NewHistogramVec(prometheus.HistogramOpts{
	Namespace:   "aidi",
	Name:        "redis_durations_seconds",
	Help:        "Redis latency distributions",
	Buckets:     defBuckets,
	ConstLabels: map[string]string{"env": os.Getenv(env.APPAITCMode)},
}, []string{"name", "cmd"})

func init() {
	prometheus.MustRegister(redisDurations)
}

const (
	namespace = "aidi"
	subsystem = "redis_connections"
)

// StatsCollector redis采集数据
type StatsCollector struct {
	client Client

	// descriptions of exported metrics
	// https://github.com/gomodule/redigo/blob/master/redis/pool.go#L267
	timeoutDesc *prometheus.Desc
	waitDesc    *prometheus.Desc
	idleDesc    *prometheus.Desc
	activeDesc  *prometheus.Desc
}

var once = &sync.Once{}

// registerStats 注册连接池metrics到prometheus
func registerStats(dbName string, client *Client) {
	labels := prometheus.Labels{"db_name": dbName}
	s := &StatsCollector{
		client: *client,
		timeoutDesc: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, subsystem, "timeout"),
			"The number of times a wait timeout occurred.",
			nil,
			labels,
		),
		waitDesc: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, subsystem, "wait"),
			"The number of total connections waited for in the pool.",
			nil,
			labels,
		),
		idleDesc: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, subsystem, "idle"),
			"The number of idle connections in the pool.",
			nil,
			labels,
		),
		activeDesc: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, subsystem, "active"),
			"The number of active connections in the pool.",
			nil,
			labels,
		),
	}

	// 重复注册会导致panic
	once.Do(func() { prometheus.MustRegister(s) })
	return
}

// Describe implements the prometheus.Collector interface.
func (c StatsCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.timeoutDesc
	ch <- c.waitDesc
	ch <- c.idleDesc
	ch <- c.activeDesc
}

// Collect implements the prometheus.Collector interface.
func (c StatsCollector) Collect(ch chan<- prometheus.Metric) {
	stats := c.client.pool.Stats()

	ch <- prometheus.MustNewConstMetric(
		c.timeoutDesc,
		prometheus.CounterValue,
		stats.WaitDuration.Seconds(),
	)
	ch <- prometheus.MustNewConstMetric(
		c.waitDesc,
		prometheus.GaugeValue,
		float64(stats.WaitCount),
	)
	ch <- prometheus.MustNewConstMetric(
		c.idleDesc,
		prometheus.GaugeValue,
		float64(stats.IdleCount),
	)
	ch <- prometheus.MustNewConstMetric(
		c.activeDesc,
		prometheus.GaugeValue,
		float64(stats.ActiveCount),
	)
}
