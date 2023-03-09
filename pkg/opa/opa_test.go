package opa

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.hobot.cc/aidi/slardar/ctxkit"
	"gitlab.hobot.cc/aidi/slardar/env"
	"gitlab.hobot.cc/aidi/slardar/log"
	"gitlab.hobot.cc/aidi/slardar/nacos"
)

func init() {
	Connect()
}

func Connect() {
	// 模拟设置环境变量
	os.Setenv("APP_NAME", "test_app")
	os.Setenv("AITC_MODE", "dev")
	// TODO 设置环境变量
	env.Init()
	log.Init()

	// 非yaml格式可以conf对象为空，通过Get()方式获取配置
	nacos.Init("test", "DEFAULT_GROUP", "a.toml", "config", nil)
}

func TestDecision(t *testing.T) {
	// env.Init()
	// nacos.Init()

	client, err := NewClient(env.ServiceName,
		WithDebug(true),
		WithLongPollTimeoutSeconds(10),
		WithOpaURL(opaURLOfDev),
		WithMinDelaySeconds(10),
		WithMaxDelaySeconds(20),
	)
	assert.Nil(t, err)
	defer client.Stop()

	// 1. 细粒度(仅限队列和bucket)  队列读写
	input := InputResource{
		Action:  "READ",
		Project: "test2022233",
		ResID:   "test_queue",
		Type:    "queue",
	}
	ctx := context.TODO()
	ctx = ctxkit.SetToken(ctx, "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjIzMDkyNDQ4MzksIlRva2VuVHlwZSI6ImxkYXAiLCJVc2VyTmFtZSI6InlpbmdoYW8uemhhbmciLCJFbWFpbCI6IiIsIlRlbmFudCI6InJlZ3VsYXItZW5naW5lZXIiLCJUZW5hbnRJRCI6MSwiT3JnYW5pemF0aW9uIjoicmVndWxhci1lbmdpbmVlciIsIk9yZ2FuaXphdGlvbklEIjoxfQ.LU3JO_Eu1pp49hep6sQXfrHMzzwWOVrR8rMoSQ3LaiUBU_6GR9tyUrDZ9l4f_OrkUOGtObWOoLNAoHeifA1SGRYycwlLt8Tlxvrb8BGIQZWWLgkX3PY3ljq_hQr5ZbY42S-Fs-3u7EZdQacAD8EA8UIeglqN-SCti0QDlwRocpL-MiP9a8jE02EKnnWM2W3yEkSbW2GXnVkXjbU-_pR6VEbM6-poe3eecpKvyqNJiBAPaDzfEw95VTdUdtPh8dpJZ0ZzxD_otGNTtm2784h5-RFDREZXm0jk4UVfoL9Zf1r6zn3VjoQnNFpei9vkzbOz6xdAdzd_6R-AHCQy6LWB0Q")
	allowed, err := Decision(ctx, input)
	assert.Nil(t, err)
	assert.True(t, allowed)

	input = InputResource{
		Action:  "READ",
		Project: "test2022233",
		ResID:   "test_quque222",
		Type:    "queue",
	}
	allowed, err = Decision(ctx, input)
	assert.Nil(t, err)
	assert.False(t, allowed)

	// TODO 2. 粗粒度
}
