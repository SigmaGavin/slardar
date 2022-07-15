package gmetrics

import (
	"errors"

	"github.com/prometheus/client_golang/prometheus"
)

// Metric defines a metric object. Users can use it to save
// metric data. Every metric should be globally unique by name.
type Metric struct {
	Type        MetricType
	NameSpace   string
	Name        string
	Description string
	Labels      []string
	ConstLabels map[string]string
	Buckets     []float64
	Objectives  map[float64]float64

	vec prometheus.Collector
}

// Inc increases value for Counter/Gauge type metric, increments
// the counter by 1
func (m *Metric) Inc(labelValues []string) error {
	if m.Type == None {
		return errors.New("metric '" + m.Name + "' not existed")
	}

	if m.Type != Gauge && m.Type != Counter {
		return errors.New("metric '" + m.Name + "' not Gauge or Counter type")
	}
	switch m.Type {
	case Counter:
		c, err := m.vec.(*prometheus.CounterVec).GetMetricWithLabelValues(labelValues...)
		if err != nil {
			return err
		}
		c.Inc()
		break
	case Gauge:
		g, err := m.vec.(*prometheus.GaugeVec).GetMetricWithLabelValues(labelValues...)
		if err != nil {
			return err
		}
		g.Inc()
		break
	}
	return nil
}

// Add adds the given value to the Metric object. Only
// for Counter/Gauge type metric.
func (m *Metric) Add(labelValues []string, value float64) error {
	if m.Type == None {
		return errors.New("metric '" + m.Name + "' not existed")
	}

	if m.Type != Gauge && m.Type != Counter {
		return errors.New("metric '" + m.Name + "' not Gauge or Counter type")
	}
	switch m.Type {
	case Counter:
		c, err := m.vec.(*prometheus.CounterVec).GetMetricWithLabelValues(labelValues...)
		if err != nil {
			return err
		}
		c.Add(value)
		break
	case Gauge:
		g, err := m.vec.(*prometheus.GaugeVec).GetMetricWithLabelValues(labelValues...)
		if err != nil {
			return err
		}
		g.Add(value)
		break
	}
	return nil
}

// Set set the given value to the Metric object. Only
// for Gauge type metric.
func (m *Metric) Set(labelValues []string, value float64) error {
	if m.Type == None {
		return errors.New("metric '" + m.Name + "' not existed")
	}

	if m.Type != Gauge {
		return errors.New("metric '" + m.Name + "' not Gauge type")
	}
	g, err := m.vec.(*prometheus.GaugeVec).GetMetricWithLabelValues(labelValues...)
	if err != nil {
		return err
	}
	g.Set(value)

	return nil
}

// Observe is used by Histogram and Summary type metric to
// add observations.
func (m *Metric) Observe(labelValues []string, value float64) error {
	if m.Type == None {
		return errors.New("metric '" + m.Name + "' not existed")
	}
	if m.Type != Histogram && m.Type != Summary {
		return errors.New("metric '" + m.Name + "' not Histogram or Summary type")
	}
	switch m.Type {
	case Histogram:
		h, err := m.vec.(*prometheus.HistogramVec).GetMetricWithLabelValues(labelValues...)
		if err != nil {
			return err
		}
		h.Observe(value)
		break
	case Summary:
		s, err := m.vec.(*prometheus.SummaryVec).GetMetricWithLabelValues(labelValues...)
		if err != nil {
			return err
		}
		s.Observe(value)
		break
	}
	return nil
}
