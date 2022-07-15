package gmetrics

import (
	"errors"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

// RequestExcludeFn Exclude requests that are not counted
type RequestExcludeFn func(c *gin.Context) bool

// ExtraMetricHandleFn Handle extra metrics
type ExtraMetricHandleFn func(c *gin.Context, m *Monitor, start time.Time)

// Monitor is an object that uses to set gin server monitor.
type Monitor struct {
	nameSpace string
	metrics   map[string]*Metric
	opt       *options
}

// NewMonitor create a new monitor.
func NewMonitor(nameSpace string, metrics []*Metric, opts ...Option) (*Monitor, error) {
	opt := &options{
		closeDefault:      false,
		extraMetricHandle: nil,
		metricPath:        defaultMetricPath,
		reqDuration:       defaultDuration,
		excludeFunc:       defaultExcludeFn,
		bloomFilter:       NewBloomFilter(),
	}
	for _, option := range opts {
		option(opt)
	}

	m := &Monitor{
		nameSpace: nameSpace,
		metrics:   make(map[string]*Metric),
		opt:       opt,
	}
	for _, mc := range metrics {
		err := m.AddMetric(mc)
		if err != nil {
			return nil, err
		}
	}

	return m, nil
}

// GetMetric used to get metric object by metric_name.
func (m *Monitor) GetMetric(name string) *Metric {
	if metric, ok := m.metrics[name]; ok {
		return metric
	}
	return &Metric{}
}

// GetRawMetric used to get raw metric object by metric_name.
func (m *Monitor) GetRawMetric(name string) prometheus.Collector {
	if metric, ok := m.metrics[name]; ok {
		return metric.vec
	}
	return prometheus.Collector(nil)
}

// AddMetrics add custom monitor metrics.
func (m *Monitor) AddMetrics(metrics []*Metric) error {
	for _, mc := range metrics {
		err := m.AddMetric(mc)
		if err != nil {
			return err
		}
	}

	return nil
}

// AddMetric add custom monitor metric.
func (m *Monitor) AddMetric(metric *Metric) error {
	if metric.Name == "" {
		return errors.New("metric name cannot be empty")
	}
	if _, ok := m.metrics[metric.Name]; ok {
		return errors.New("metric '" + metric.Name + "' is existed")
	}

	if f, ok := promTypeHandler[metric.Type]; ok {
		if err := f(metric); err == nil {
			prometheus.MustRegister(metric.vec)
			m.metrics[metric.Name] = metric
			return nil
		}
	}
	return errors.New("metric type '" + strconv.Itoa(int(metric.Type)) + "' not existed")
}

// AddRawMetric add raw monitor metric.
func (m *Monitor) AddRawMetric(name string, ty MetricType, metric prometheus.Collector) error {
	if name == "" {
		return errors.New("metric name cannot be empty")
	}
	if _, ok := m.metrics[name]; ok {
		return errors.New("metric '" + name + "' is existed")
	}

	prometheus.MustRegister(metric)
	m.metrics[name] = &Metric{
		Type: ty,
		Name: name,
		vec:  metric,
	}
	return nil
}

func counterHandler(metric *Metric) error {
	metric.vec = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   metric.NameSpace,
			Name:        metric.Name,
			Help:        metric.Description,
			ConstLabels: metric.ConstLabels,
		},
		metric.Labels,
	)
	return nil
}

func gaugeHandler(metric *Metric) error {
	metric.vec = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace:   metric.NameSpace,
			Name:        metric.Name,
			Help:        metric.Description,
			ConstLabels: metric.ConstLabels,
		},
		metric.Labels,
	)
	return nil
}

func histogramHandler(metric *Metric) error {
	if len(metric.Buckets) == 0 {
		return errors.New("metric '" + metric.Name + "' is histogram type, cannot lose bucket param")
	}
	metric.vec = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace:   metric.NameSpace,
			Name:        metric.Name,
			Help:        metric.Description,
			Buckets:     metric.Buckets,
			ConstLabels: metric.ConstLabels,
		},
		metric.Labels,
	)
	return nil
}

func summaryHandler(metric *Metric) error {
	if len(metric.Objectives) == 0 {
		return errors.New("metric '" + metric.Name + "' is summary type, cannot lose objectives param")
	}
	metric.vec = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Namespace:   metric.NameSpace,
			Name:        metric.Name,
			Help:        metric.Description,
			Objectives:  metric.Objectives,
			ConstLabels: metric.ConstLabels,
		},
		metric.Labels,
	)
	return nil
}
