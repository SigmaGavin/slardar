package gmetrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gitlab.hobot.cc/aidi/slardar/env"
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
