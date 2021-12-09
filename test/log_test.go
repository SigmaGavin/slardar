package main

import (
	"context"
	"os"
	"testing"

	"gitlab.hobot.cc/aidi/slardar/env"
	"gitlab.hobot.cc/aidi/slardar/log"
)

/*
Step1: 服务部署配置：增加APP_NAME环境变量，值为微服务的名称；
       增加AITC_MODE环境变量，值为服务部署的环境，可选值包括dev/test/pre/prod/saas-test/saas-prod；
Step2: env.Init()来初始化服务配置
Step3: 使用log.Init()来初始化日志接口
Step4: 使用log.Get(ctx).Debug/Info等来打印各个级别的日志
*/

func Test_Log(t *testing.T) {
	// 模拟设置环境变量
	os.Setenv("APP_NAME", "test_app")
	os.Setenv("AITC_MODE", "dev")
	env.Init()
	log.Init()
	// 打印普通日志
	log.Get(context.TODO()).Debug("this is a debug message")
	log.Get(context.TODO()).Debugf("this is a %s message", "debug")
	// 打印审计日志
	log.GetAudit(context.TODO()).Debug("this is a audit log")
}
