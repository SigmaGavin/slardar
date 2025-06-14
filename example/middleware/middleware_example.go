package main

import (
	"context"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/middleware"
)

/*
Step1: 服务部署配置：增加APP_NAME环境变量，值为微服务的名称；
       增加AITC_MODE环境变量，值为服务部署的环境，可选值包括dev/test/pre/prod/saas-test/saas-prod；
Step2: env.Init()来初始化服务配置
Step3: 使用middleware.GinUserAuth()中间件，自动进行鉴权并获取本次请求的用户相关信息
Step4: 使用middleware.GinTrace()中间件，自动获取本次请求中的TraceID信息并存入ctx中
Step5: 使用middleware.GinAccessLog()中间件，自动打印本次请求的延时、响应码的日志信息
Step6: 使用log打印日志时，自动打印TraceID信息
Step7: 需要跨服务进行调用时，使用InjectTraceID注入TraceID信息到请求头中
*/

func main() {
	os.Setenv("APP_NAME", "test_app")
	os.Setenv("AITC_MODE", "dev")
	ctx := context.Background()
	env.Init()
	log.Init()

	router := gin.New()

	router.Use(middleware.GinUserAuth(nil))
	router.Use(middleware.GinTrace())
	router.Use(middleware.GinAccessLog())

	router.Any("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, struct {
			Code    int32       `json:"code"`
			Message string      `json:"message"`
			Data    interface{} `json:"data"`
		}{
			Code:    0,
			Message: "",
			Data:    struct{}{},
		})
	})

	addr := "localhost:8081"
	log.Get(ctx).Info("Server Running on: " + addr)
	router.Run(addr)
	log.Get(ctx).Infof("Server Exit")
}
