package middleware

import (
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
)

func init() {
	// 模拟设置环境变量
	os.Setenv("APP_NAME", "test_app")
	os.Setenv("AITC_MODE", "dev")
	// TODO 设置环境变量
	env.Init()
	log.Init()
}

func TestGinAccessLog(t *testing.T) {
	assert.NotPanics(t, func() {
		GinAccessLog()
	})

	assert.NotPanics(t, func() {
		req, err := http.NewRequest(http.MethodPost, "/", nil)
		assert.Nil(t, err)

		req.Header.Add("Content-Type", "multipart/file")
		assert.True(t, isMultipartContent(req))

		ctx, _ := mockGin()
		ctx.Request = req
		f := GinAccessLog()
		f(ctx)
	})

}

func TestIsMultipartContent(t *testing.T) {
	req, err := http.NewRequest(http.MethodPost, "/", nil)
	assert.Nil(t, err)

	req.Header.Add("Content-Type", "multipart/file")
	assert.True(t, isMultipartContent(req))

	req2, err := http.NewRequest(http.MethodPost, "/", nil)
	assert.Nil(t, err)
	assert.False(t, isMultipartContent(req2))
}
