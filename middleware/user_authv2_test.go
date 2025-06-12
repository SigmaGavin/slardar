package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"

	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/nacos"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/secret"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func init() {
	// 模拟设置环境变量
	os.Setenv("APP_NAME", "test_app")
	os.Setenv("AITC_MODE", "dev")
	// TODO 设置环境变量
	env.Init()
	log.Init()
	secret.Init()
}

var (
	testToken = "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjIzMDg5MDY2MjYsIlRva2VuVHlwZSI6ImxkYXAiLCJVSUQiOjUxNiwiSG" +
		"FzaFVJRCI6NTYzNjIwODIwLCJVc2VyTmFtZSI6InlpbmdoYW8uemhhbmciLCJFbWFpbCI6IiIsIlRlbmFudCI6InJlZ3VsYXItZW5naW5lZXIiL" +
		"CJUZW5hbnRJRCI6MSwiT3JnYW5pemF0aW9uIjoicmVndWxhci1lbmdpbmVlciIsIk9yZ2FuaXphdGlvbklEIjoxfQ.AqUedCLy3cTHSeuDto_He" +
		"pVm0M3T7iS_dPtGaIXaz1hTJ4woYDdUO1jsEc5tSlMVm7ccQBDrNSBnr3YSe1LRRZQJ3LL264owRV78yX0sQoiNnAPQuIiWFPuenAxuy5TvUtcC" +
		"se6JYAL1PQ7w3wpEuFyQH7FIxYyQs8Mv1MUO4t7Iqp4o8Q2vBWp4j8DtYDwoTslGGj0pzN-LopBfOZWTN3kUikaj9YAgXbYm9Ay1Z15Mvnmg7QXD" +
		"3iWFO0_kpK36v7zmz54XB4KEL4nPWYAXa6ZYNwRaigiS6ZedmV2yYQSOXuHgC645zt79rwsCSzC9EEZuYeSMtEqtyxEG6dJ80Q"
)

func TestParseTokenV2(t *testing.T) {
	// 非yaml格式可以conf对象为空，通过Get()方式获取配置
	nacos.Init("test", "DEFAULT_GROUP", "a.toml", "config", nil)

	userInfo, err := parseTokenV2(context.TODO(), testToken)
	assert.Nil(t, err)
	assert.True(t, userInfo.UID > 0)
	assert.True(t, userInfo.UserName != "")
}

func TestGinUserAuth2(t *testing.T) {
	assert.NotPanics(t, func() {
		ctx, _ := mockGinWithoutAuthorization()
		f := UserAuthV2()
		f(ctx)
	})

	assert.NotPanics(t, func() {
		ctx, _ := mockGinWithAuthorization()
		f := UserAuthV2()
		f(ctx)
	})
}

// mockGinWithoutAuthorization 没有Authorization头
func mockGinWithoutAuthorization() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// test request, must instantiate a request first
	req := &http.Request{
		URL:    &url.URL{},
		Header: make(http.Header), // if you need to test headers
	}
	c.Request = req
	return c, w
}

// mockGinWithAuthorization 带Authorization头
func mockGinWithAuthorization() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// test request, must instantiate a request first
	req := &http.Request{
		URL:    &url.URL{},
		Header: make(http.Header), // if you need to test headers
	}
	req.Header.Add("Authorization", "BEARER "+testToken)

	c.Request = req
	return c, w
}
