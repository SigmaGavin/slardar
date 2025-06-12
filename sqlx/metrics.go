package sqlx

import (
	"os"

	"github.com/prometheus/client_golang/prometheus"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
)

var defBuckets = []float64{.005, .01, .025, .05, .1, .25, .5, 1}

// sqlDurations 上报prometheus
var sqlDurations = prometheus.NewHistogramVec(prometheus.HistogramOpts{
	Namespace:   "aidi",
	Subsystem:   "sqlx",
	Name:        "sql_durations_seconds",
	Help:        "sql latency distributions",
	Buckets:     defBuckets,
	ConstLabels: map[string]string{"env": os.Getenv(env.APPAITCMode)},
}, []string{"db_name", "table", "cmd"})

func init() {
	prometheus.MustRegister(sqlDurations)
}
