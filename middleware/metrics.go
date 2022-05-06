package middleware

import (
	"context"
	"net/http"

	"gitlab.hobot.cc/aidi/slardar/env"

	"gitlab.hobot.cc/aidi/slardar/log"

	promMetrics "github.com/slok/go-http-metrics/metrics/prometheus"
	metricMiddleware "github.com/slok/go-http-metrics/middleware"
	ginMiddleware "github.com/slok/go-http-metrics/middleware/gin"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var metricsAddr = ":8081"

func EnableMetrics(ctx context.Context, r *gin.Engine) {
	// create metric middleware
	metricMw := metricMiddleware.New(metricMiddleware.Config{
		Service:  env.ServiceName + ":" + env.InstanceID,
		Recorder: promMetrics.NewRecorder(promMetrics.Config{}),
	})

	r.Use(ginMiddleware.Handler("", metricMw))

	// serve our metrics.
	go func() {
		log.Get(ctx).Printf("metrics server listening at %s", metricsAddr)
		if err := http.ListenAndServe(metricsAddr, promhttp.Handler()); err != nil {
			log.Get(ctx).Panicf("error while serving metrics: %s", err)
		}
	}()
}
