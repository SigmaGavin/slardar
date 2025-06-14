package redis

import (
	"os"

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
