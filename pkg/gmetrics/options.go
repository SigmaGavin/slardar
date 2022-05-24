package gmetrics

import "github.com/gin-gonic/gin"

const (
	defaultMetricPath = "/metrics"
)

var (
	defaultDuration = []float64{0.1, 0.3, 0.5, 1, 3, 5, 10}
)

var defaultExcludeFn = func(c *gin.Context) bool {
	if c.FullPath() == "favicon.ico" {
		return true
	}
	return false
}

// Option is the options for gmetrics
type Option func(*options)

type options struct {
	closeDefault      bool                // close the default metrics
	extraMetricHandle ExtraMetricHandleFn // extra metric handle
	metricPath        string              // metric path
	reqDuration       []float64           // request duration
	excludeFunc       RequestExcludeFn    // exclude request func
	bloomFilter       BloomFilter         // bloom filter for UV, if nil, will not use
}

// WithCloseDefault set the default metrics close
func WithCloseDefault(closeDefault bool) Option {
	return func(o *options) {
		o.closeDefault = closeDefault
	}
}

// WithExtraMetricHandle is adding extra metric handle
func WithExtraMetricHandle(extraMetricHandle ExtraMetricHandleFn) Option {
	return func(o *options) {
		o.extraMetricHandle = extraMetricHandle
	}
}

// WithMetricPath is the path of the metrics
func WithMetricPath(path string) Option {
	return func(o *options) {
		o.metricPath = path
	}
}

// WithReqDuration is the duration of the metrics
func WithReqDuration(duration []float64) Option {
	return func(o *options) {
		o.reqDuration = duration
	}
}

// WithExcludeFn is to exclude func of the metrics
func WithExcludeFn(excludeFn RequestExcludeFn) Option {
	return func(o *options) {
		o.excludeFunc = excludeFn
	}
}

// WithBloomFilter is the bloom filter of the uv metrics, set nil close uv metrics.
func WithBloomFilter(bloomFilter BloomFilter) Option {
	return func(o *options) {
		o.bloomFilter = bloomFilter
	}
}
