package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

var token = "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjIyOTI5MDY3MjYsIlRva2VuVHlwZSI6ImxkYXAiLCJVc2VyTmFtZSI6InBlbmd4aWFuZy5kYWkiLCJFbWFpbCI6IiIsIlRva2VuSUQiOiJjYzY3M2RqbjEzMmxwOHNldXZ2MCIsIk9yZ2FuaXphdGlvbiI6InJlZ3VsYXItZW5naW5lZXIiLCJPcmdhbml6YXRpb25JRCI6MX0.X2IHXX5ZkmBDNvZyVW1sbUCzonB9UjbZz8Fgt-VoyLF3MZ1UFzgeCv-AQI7SteyGyyN4-XCDonSpTcjYvk6ICx43ts-WKW827Xf2joLpSPBTZxcZDLvd0COwTnCJ0TFk3U0kPACRnxPNNGseyrJ-ISl3omIGoOtT8ovq-vitSdN-M2rLtvs-cYg1Zrg5w28jV0noJ4pXCRzAeFUY4Dw8nc7-3Ty6ExEVHzGUe3SslXdRniVMDjc9rgeT5D-HqGCW77xijRuyzzTC2kxfs28LHT0c7ozZr9hT3tjmTMxUlgMBm8TVtzcEaRKQ0DCMJ9XBk04PN_hwjDh7DSA8V-iD_g"

func TestGinUserAuth(t *testing.T) {
	assert.NotPanics(t, func() {
		GinUserAuth([]string{})
	})

	assert.NotPanics(t, func() {
		ctx, _ := mockGin()
		f := GinUserAuth([]string{})
		f(ctx)
	})
}

// mockGin https://stackoverflow.com/questions/66952761/how-to-unit-test-a-go-gin-handler-function
func mockGin() (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// test request, must instantiate a request first
	req := &http.Request{
		URL:    &url.URL{},
		Header: make(http.Header), // if you need to test headers
	}

	// example: req.Header.Add("Accept", "application/json")
	//q := req.URL.Query()
	//for _, s := range querys {
	//	q.Add("basematgroup_id", s)
	//}
	//req.URL.RawQuery = q.Encode()

	// finally set the request to the gin context
	c.Request = req
	return c, w
}

func TestParseToken(t *testing.T) {
	ctx, _ := mockGin()
	// ctx.Request.Header.Set("x-forwarded-token", token)
	us := UserAuthSvc{Endpoint: "http://aidi-test.hobot.cc", Request: ctx.Request}
	// assert.NotPanics(t, func() {
	// 	userInfo, _ := us.ParseToken()
	// 	fmt.Println(userInfo)
	// })
	// ctx, _ = mockGin()
	urlInfo, _ := url.Parse(us.Endpoint)
	ctx.Request.AddCookie(
		&http.Cookie{
			Name:     CookieTokenName,
			Value:    token,
			MaxAge:   86400,
			Path:     "/",
			Domain:   urlInfo.Host,
			Secure:   false,
			HttpOnly: false,
		})
	assert.NotPanics(t, func() {
		userInfo, _ := us.ParseToken()
		fmt.Println(userInfo)
	})
}
