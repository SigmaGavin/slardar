package gmetrics

import (
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/codecx"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
)

// https://www.socketloop.com/tutorials/golang-how-to-declare-kilobyte-megabyte-gigabyte-terabyte-and-so-on
const (
	_         = iota // ignore first value by assigning to blank identifier
	KB uint64 = 1 << (10 * iota)
	MB
	GB
	TB
	PB
	EB
	// ZB
	// YB
)

// Use set gin metrics middleware
func (m *Monitor) Use(r *gin.Engine) error {
	if !m.opt.closeDefault {
		err := m.initGinMetrics()
		if err != nil {
			return err
		}
	}

	r.Use(m.monitorInterceptor())
	r.GET(m.opt.metricPath, gin.WrapH(promhttp.Handler()))
	return nil
}

// UseGroup set gin group metrics middleware, isolated from engine
func (m *Monitor) UseGroup(r *gin.RouterGroup) error {
	if !m.opt.closeDefault {
		err := m.initGinMetrics()
		if err != nil {
			return err
		}
	}
	r.Use(m.monitorInterceptor())

	registry := prometheus.NewRegistry()
	for _, metric := range m.metrics {
		registry.MustRegister(metric.vec)
	}

	r.GET(m.opt.metricPath, gin.WrapH(
		promhttp.HandlerFor(registry, promhttp.HandlerOpts{Registry: registry}),
	))

	return nil
}

// initGinMetrics used to init gin metrics
func (m *Monitor) initGinMetrics() (err error) {
	err = m.AddMetric(&Metric{
		Type:        Counter,
		NameSpace:   m.nameSpace,
		Name:        metricRequestUV,
		Description: "all the server received ip num.",
		Labels:      []string{"host"},
		ConstLabels: map[string]string{"env": env.GetDeployEnv(env.ServiceMode)},
	})
	if err != nil {
		return err
	}

	err = m.AddMetric(&Metric{
		Type:        Counter,
		NameSpace:   m.nameSpace,
		Name:        metricRequestTotal,
		Description: "all the server received request num with every uri.",
		Labels:      []string{"uri", "method", "code"},
		ConstLabels: map[string]string{"env": env.GetDeployEnv(env.ServiceMode)},
	})
	if err != nil {
		return err
	}

	err = m.AddMetric(&Metric{
		Type:        Counter,
		NameSpace:   m.nameSpace,
		Name:        metricRequestBody,
		Description: "the server received request body size, unit byte",
		Labels:      nil,
		ConstLabels: map[string]string{"env": env.GetDeployEnv(env.ServiceMode)},
	})
	if err != nil {
		return err
	}

	err = m.AddMetric(&Metric{
		Type:        Counter,
		NameSpace:   m.nameSpace,
		Name:        metricResponseBody,
		Description: "the server send response body size, unit byte",
		Labels:      nil,
		ConstLabels: map[string]string{"env": env.GetDeployEnv(env.ServiceMode)},
	})
	if err != nil {
		return err
	}

	err = m.AddMetric(&Metric{
		Type:        Histogram,
		NameSpace:   m.nameSpace,
		Name:        metricRequestDuration,
		Description: "the time server took to handle the request.",
		Labels:      []string{"uri", "method"},
		Buckets:     m.opt.reqDuration,
		ConstLabels: map[string]string{"env": env.GetDeployEnv(env.ServiceMode)},
	})
	if err != nil {
		return err
	}

	err = m.AddMetric(&Metric{
		Type:        Gauge,
		NameSpace:   m.nameSpace,
		Name:        metricServerHost,
		Description: "Server or member ID in hexadecimal format. 1 for 'server_id' label with current ID.",
		Labels:      []string{"server_id", "hash"},
		ConstLabels: map[string]string{"env": env.GetDeployEnv(env.ServiceMode)},
	})
	if err != nil {
		return err
	}

	// 注意cpu/mem是根据环境变量拿的，需要在deployment.yaml中先配置
	// - name: CPU_LIMIT
	//     valueFrom:
	//       resourceFieldRef:
	//         resource: limits.cpu
	err = m.AddMetric(&Metric{
		Type:        Gauge,
		NameSpace:   m.nameSpace,
		Name:        metricServerCPU,
		Description: "Get server core",
		Labels:      []string{"server_id"},
		ConstLabels: map[string]string{"env": env.GetDeployEnv(env.ServiceMode)},
	})
	if err != nil {
		return err
	}

	// 注意cpu/mem是根据环境变量拿的，需要在deployment.yaml中先配置
	// - name: MEM_LIMIT
	//     valueFrom:
	//       resourceFieldRef:
	//         resource: limits.memory
	err = m.AddMetric(&Metric{
		Type:        Gauge,
		NameSpace:   m.nameSpace,
		Name:        metricServerMem,
		Description: "Get server mem",
		Labels:      []string{"server_id"},
		ConstLabels: map[string]string{"env": env.GetDeployEnv(env.ServiceMode)},
	})
	if err != nil {
		return err
	}

	err = m.AddMetric(&Metric{
		Type:        Gauge,
		NameSpace:   m.nameSpace,
		Name:        metricServerStorage,
		Description: "Get server storage",
		Labels:      []string{"server_id"},
		ConstLabels: map[string]string{"env": env.GetDeployEnv(env.ServiceMode)},
	})
	if err != nil {
		return err
	}

	cpu, mem := getDockerResource()
	m.GetMetric(metricServerHost).Set([]string{env.Hostname, codecx.MD5(env.Hostname)}, 1)
	m.GetMetric(metricServerCPU).Set([]string{env.Hostname}, float64(cpu))
	m.GetMetric(metricServerMem).Set([]string{env.Hostname}, float64(mem))
	// m.GetMetric(metricServerStorage).Set([]string{env.Hostname}, 10) // TODO add storage

	return nil
}

// monitorInterceptor as gin monitor middleware.
func (m *Monitor) monitorInterceptor() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// execute normal process.
		c.Next()

		if c.Request.URL.Path == m.opt.metricPath {
			return
		}

		if m.opt.excludeFunc != nil && m.opt.excludeFunc(c) {
			return
		}

		if !m.opt.closeDefault {
			m.ginMetricHandle(c, startTime)
		}

		if m.opt.extraMetricHandle != nil {
			m.opt.extraMetricHandle(c, m, startTime)
		}
	}
}

// ginMetricHandle used to handle gin metrics
func (m *Monitor) ginMetricHandle(ctx *gin.Context, start time.Time) {
	r := ctx.Request
	w := ctx.Writer

	// set uv
	if m.opt.bloomFilter != nil {
		if clientIP := ctx.ClientIP(); !m.opt.bloomFilter.Contains(clientIP) {
			m.opt.bloomFilter.Add(clientIP)
			_ = m.GetMetric(metricRequestUV).Inc([]string{clientIP})
		}
	}

	// set uri request total
	_ = m.GetMetric(metricRequestTotal).Inc([]string{ctx.FullPath(), r.Method, strconv.Itoa(w.Status())})

	// set request body size
	_ = m.GetMetric(metricRequestBody).Add(nil, computeApproximateRequestSize(r))

	// set request duration
	latency := time.Since(start)
	_ = m.GetMetric(metricRequestDuration).Observe([]string{ctx.FullPath(), r.Method}, latency.Seconds())

	// set response size
	if w.Size() > 0 {
		_ = m.GetMetric(metricResponseBody).Add(nil, float64(w.Size()))
	}
}

// From https://github.com/DanielHeckrath/gin-prometheus/blob/master/gin_prometheus.go
func computeApproximateRequestSize(r *http.Request) float64 {
	s := 0
	if r.URL != nil {
		s = len(r.URL.String())
	}

	s += len(r.Method)
	s += len(r.Proto)
	for name, values := range r.Header {
		s += len(name)
		for _, value := range values {
			s += len(value)
		}
	}
	s += len(r.Host)

	// N.B. r.Form and r.MultipartForm are assumed to be included in r.URL.

	if r.ContentLength != -1 {
		s += int(r.ContentLength)
	}
	return float64(s)
}

// getDockerResource 获取虚拟机的cpu和内存信息
// cpu: 核数    mem: GB
func getDockerResource() (cpu int, mem int) {
	cpu, _ = strconv.Atoi(os.Getenv("CPU_LIMIT"))

	m, _ := strconv.ParseUint(os.Getenv("MEM_LIMIT"), 10, 64)
	mem = int(m / GB)
	return
}
