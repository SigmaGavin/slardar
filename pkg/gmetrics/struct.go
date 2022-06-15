package gmetrics

// MetricType is the type of metric
type MetricType int

const (
	// None .
	None MetricType = iota
	// Counter is a cumulative metric.
	Counter
	// Gauge is a metric that represents a single numerical value that can arbitrarily go up and down.
	Gauge
	// Histogram is samples observations and counts them in configurable buckets.
	Histogram
	// Summary samples observations.
	Summary
)

const (
	metricRequestTotal    = "gin_request_total"
	metricRequestUV       = "gin_request_uv"
	metricRequestBody     = "gin_request_body_total"
	metricResponseBody    = "gin_response_body_total"
	metricRequestDuration = "gin_request_duration"
	metricServerHost      = "server_host"
	metricServerCPU       = "server_cpu"
	metricServerMem       = "server_mem"
	metricServerStorage   = "server_storage"
)

var (
	promTypeHandler = map[MetricType]func(metric *Metric) error{
		Counter:   counterHandler,
		Gauge:     gaugeHandler,
		Histogram: histogramHandler,
		Summary:   summaryHandler,
	}
)
