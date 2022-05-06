package main

import (
	"context"
	"io/ioutil"
	"net/http"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"gitlab.hobot.cc/aidi/slardar/env"
	"gitlab.hobot.cc/aidi/slardar/log"
	"gitlab.hobot.cc/aidi/slardar/middleware"
)

func Test_Middleware_Metrics(t *testing.T) {
	os.Setenv("APP_NAME", "test_app")
	os.Setenv("AITC_MODE", "dev")
	ctx := context.Background()
	env.Init()
	log.Init()

	router := gin.New()
	middleware.EnableMetrics(ctx, router)

	router.Any("/", func(c *gin.Context) {
		log.Get(c.Request.Context()).Info("get request")
		body, _ := ioutil.ReadAll(c.Request.Body)
		log.Get(c.Request.Context()).Info(string(body))
		c.JSON(http.StatusOK, "success")
	})

	router.Any("/error", func(c *gin.Context) {
		log.Get(c.Request.Context()).Info("get request")
		body, _ := ioutil.ReadAll(c.Request.Body)
		log.Get(c.Request.Context()).Info(string(body))
		c.JSON(http.StatusBadRequest, "bad request")
	})

	addr := "localhost:8080"
	log.Get(ctx).Info("Server Running on: " + addr)
	router.Run(addr)
	log.Get(ctx).Infof("Server Exit")
}
