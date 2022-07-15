package nacos

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.hobot.cc/aidi/slardar/env"
	"gitlab.hobot.cc/aidi/slardar/log"
)

type Conf struct{}

func TestInit(t *testing.T) {
	// 模拟设置环境变量
	os.Setenv("APP_NAME", "test_app")
	if os.Getenv("AITC_MODE") == ""{
		os.Setenv("AITC_MODE", "dev")
	}
	// TODO 设置环境变量
	env.Init()
	log.Init()

	// 非yaml格式可以conf对象为空，通过Get()方式获取配置
	Init("test", "DEFAULT_GROUP", "a.toml", "config", nil)
	s := GetString("b")
	assert.Equal(t, s, "abc")

	i32 := GetInt32("a")
	assert.Equal(t, i32, int32(1))

	f64 := GetFloat64("c")
	assert.True(t, f64-12.3 < 0.000000001)

	ss := GetStrings("d")
	assert.Equal(t, ss[0], "test")
	assert.Equal(t, ss[1], "conf")

	i64 := GetInt64("e")
	assert.Equal(t, i64, int64(9999999))

	b := GetBool("f")
	assert.True(t, b)
}
