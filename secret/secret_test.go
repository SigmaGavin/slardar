package secret

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.hobot.cc/aidi/slardar/env"
	"gitlab.hobot.cc/aidi/slardar/log"
)

func TestGet(t *testing.T) {
	// 模拟设置环境变量
	os.Setenv("APP_NAME", "uni_api")
	if os.Getenv("AITC_MODE") == "" {
		os.Setenv("AITC_MODE", "dev")
	}
	env.Init()
	log.Init()

	assert.Equal(t, Get("infra.config.mysql.AAI.uni_api"), []string{"user:password@tcp(xx.xxx.xxx.xx:3306)/AAI"})
}
