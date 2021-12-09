package main

import (
	"context"
	"os"
	"testing"

	"github.com/astaxie/beego"
	bctx "github.com/astaxie/beego/context"
	"gitlab.hobot.cc/aidi/slardar/env"
	"gitlab.hobot.cc/aidi/slardar/log"
	"gitlab.hobot.cc/aidi/slardar/middleware"
)

/*
Step1: 服务部署配置：增加APP_NAME环境变量，值为微服务的名称；
       增加AITC_MODE环境变量，值为服务部署的环境，可选值包括dev/test/pre/prod/saas-test/saas-prod；
       增加CONF_PATH环境变量，值为保存在本地的服务配置文件目录，默认值为os.Getwd()
Step2: env.Init()来初始化服务配置
Step3: 使用middleware.GinTrace()中间件，自动获取本次请求中的TraceID信息并存入ctx中
Step4: 使用log打印日志时，自动打印TraceID信息
*/

func Test_Middleware_Beego(t *testing.T) {
	os.Setenv("APP_NAME", "test_app")
	os.Setenv("AITC_MODE", "dev")
	ctx := context.Background()
	env.Init()
	log.Init()

	beego.InsertFilter("/", beego.BeforeRouter, middleware.BeegoTrace)

	beego.Any("/", func(ctx *bctx.Context) {
		log.Get(ctx.Request.Context()).Info("get request")
	})

	addr := "localhost:8082"
	log.Get(ctx).Info("Server Running on: " + addr)
	// beego.Run(addr)
	log.Get(ctx).Infof("Server Exit")
}
