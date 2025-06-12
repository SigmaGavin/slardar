package nacos

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
)

type Conf struct {
	A int32  `mapstructure:"a"`
	B string `mapstructure:"b"`
}

type YAMLConf struct {
	Name    string                 `yaml:"name"`
	Version string                 `yaml:"version"`
	Age     int32                  `yaml:"age"`
	Addr    map[string]string      `yaml:"addr"`
	SecDary bool                   `yaml:"sec.dary"`
	AddrEx  map[string]interface{} `yaml:"addr_ex"`
}

type MapConf struct {
	CreateInstanceWhiteList map[string]int32 `yaml:"create_instance_white_list"`
}

func TestInitMapStructure(t *testing.T) {
	// 模拟设置环境变量
	os.Setenv("APP_NAME", "test_app")
	if os.Getenv("AITC_MODE") == "" {
		os.Setenv("AITC_MODE", "dev")
	}
	// TODO 设置环境变量
	env.Init()
	log.Init()

	// 非yaml格式可以conf对象为空，通过Get()方式获取配置
	conf := new(Conf)
	Init("test", "DEFAULT_GROUP", "a.toml", "config", conf)
	s := GetString("b")
	assert.Equal(t, s, "abc")
	assert.Equal(t, s, conf.B)

	i32 := GetInt32("a")
	assert.Equal(t, i32, int32(1))
	assert.Equal(t, i32, conf.A)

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

func TestInitYaml(t *testing.T) {
	// 模拟设置环境变量
	os.Setenv("APP_NAME", "test_app")
	if os.Getenv("AITC_MODE") == "" {
		os.Setenv("AITC_MODE", "dev")
	}
	// TODO 设置环境变量
	env.Init()
	log.Init()

	// 非yaml格式可以conf对象为空，通过Get()方式获取配置
	conf := new(YAMLConf)
	Init("test", "DEFAULT_GROUP", "test2", "config2", conf)
	s := GetString("name")
	assert.Equal(t, s, "xxxxx")
	assert.Equal(t, s, conf.Name)

	i32 := GetInt32("age")
	assert.Equal(t, i32, int32(32))
	assert.Equal(t, i32, conf.Age)

	f64 := GetFloat64("num")
	assert.True(t, f64-1.78 < 0.000000001)

	assert.Equal(t, conf.Addr["host"], "aaa")
	assert.Equal(t, conf.Addr["port"], "bbb")

	assert.Equal(t, conf.AddrEx["host"], "aaa")
	assert.Equal(t, conf.AddrEx["port"], 888)

	b := GetBool("sec.dary")
	assert.True(t, b)
	assert.Equal(t, b, conf.SecDary)
}

func TestDeleteConf(t *testing.T) {
	// 模拟设置环境变量
	os.Setenv("APP_NAME", "test_app")
	if os.Getenv("AITC_MODE") == "" {
		os.Setenv("AITC_MODE", "dev")
	}
	// TODO 设置环境变量
	env.Init()
	log.Init()

	// 非yaml格式可以conf对象为空，通过Get()方式获取配置
	conf := new(MapConf)
	Init("test", "DEFAULT_GROUP", "test3", "config3", conf)
	fmt.Println(conf.CreateInstanceWhiteList)

	go func() {
		for {
			fmt.Println(conf.CreateInstanceWhiteList)
			time.Sleep(time.Second)
		}
	}()

	time.Sleep(30 * time.Second)
}
