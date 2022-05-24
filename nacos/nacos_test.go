package nacos

import (
	"fmt"
	"testing"

	"gitlab.hobot.cc/aidi/slardar/env"
	"gitlab.hobot.cc/aidi/slardar/log"
)

type Conf struct{}

func TestInit(t *testing.T) {
	// TODO 设置环境变量
	env.Init()
	log.Init()

	// 非yaml格式可以conf对象为空，通过Get()方式获取配置
	Init("test", "DEFAULT_GROUP", "a.toml", "config", nil)
	fmt.Println(Get("a"))
}
