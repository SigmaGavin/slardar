package main

import (
	"os"
	"testing"

	"gitlab.hobot.cc/aidi/slardar/nacos"

	"gitlab.hobot.cc/aidi/slardar/env"
)

/*
Step1: 服务部署配置：增加APP_NAME环境变量，值为微服务的名称；
       增加AITC_MODE环境变量，值为服务部署的环境，可选值包括dev/test/pre/prod/saas-test/saas-prod；
       增加CONF_PATH环境变量，值为保存在本地的服务配置文件目录，默认值为os.Getwd()
Step2: env.Init()来初始化服务配置
Step3: 使用nacos.Init()来自动完成nacos配置与本地配置对象的反序列化，并在nacos中配置变更时自动同步
Step4: 使用conf对象进行读取配置，如果没有conf对象，则使用nacos.Get...一系列方法来读取配置
*/

type AppConf struct {
	Name      string  `yaml:"name"`
	Version   string  `yaml:"version"`
	Num       float64 `yaml:"num"`
	Age       int64   `yaml:"age"`
	Secondary bool    `yaml:"sec.dary"`
}

var conf AppConf

func Test_Nacos(t *testing.T) {
	// 模拟设置环境变量
	os.Setenv("APP_NAME", "test_app")
	os.Setenv("AITC_MODE", "dev")
	os.Setenv("CONF_PATH", "./")
	env.Init()
	nacos.Init("test", "DEFAULT_GROUP", "test", "config", &conf)
	//for {
	//	fmt.Println(conf)
	//
	//	fmt.Println(nacos.Get("name"))
	//	fmt.Println(nacos.Get("sec.dary"))
	//
	//	time.Sleep(time.Second * 5)
	//}
}

func Test_Nacos_UserConf(t *testing.T) {
	// 模拟设置环境变量
	os.Setenv("APP_NAME", "test_app")
	os.Setenv("AITC_MODE", "dev")
	os.Setenv("CONF_PATH", "./")

	os.Setenv("NACOS_SCHEME", "http")
	os.Setenv("NACOS_CONTEXT", "/nacos")
	os.Setenv("NACOS_IPADDR", "nacos.aidi-dev.hobot.cc")
	os.Setenv("NACOS_PORT", "80")
	env.Init()
	nacos.Init("test", "DEFAULT_GROUP", "test", "config", &conf)
	//for {
	//	fmt.Println(conf)
	//
	//	fmt.Println(nacos.Get("name"))
	//	fmt.Println(nacos.Get("sec.dary"))
	//
	//	time.Sleep(time.Second * 5)
	//}
}
