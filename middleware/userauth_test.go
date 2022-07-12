package middleware

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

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
