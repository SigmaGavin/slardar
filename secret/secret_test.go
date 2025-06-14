package secret

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
)

func TestGet(t *testing.T) {
	// 模拟设置环境变量
	os.Setenv("APP_NAME", "uni_api")
	if os.Getenv("AITC_MODE") == "" {
		os.Setenv("AITC_MODE", "dev")
	}
	env.Init()
	log.Init()
	Init()

	assert.Equal(t, GetString("infra.config.idc_dev.mysql.AIB_DEV.home_api"), "aib_ha:1Xksemd1rYSNjb1FjS@tcp(10.19.22.20:3306)/AIB_DEV")
	assert.Equal(t, GetStringArray("infra.config.idc_dev.mysql.AAI_DEV.home_api"), []string{"aai_ha:1n3sX$qof$JYak7$xs@tcp(10.19.22.20:3306)/AAI_DEV", "aai_ha:1n3sX$qof$JYak7$xs@tcp(10.19.22.20:3306)/AAI_DEV"})
	assert.Equal(t, GetStringMap("infra.config.idc_dev.redis_sentinel.0.home_api"), map[string]string{
		"addr":     "10.19.22.20:26379,10.19.22.21:26379,10.19.22.22:26379",
		"password": "oBzMhkl6w2Df1WFbssWq",
		"index":    "0",
		"role":     "mymaster",
	})

}
