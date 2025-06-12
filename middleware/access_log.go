package middleware

import (
	"bytes"
	"io/ioutil"
	"net/http"
	"strings"
	"time"

	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"

	"github.com/gin-gonic/gin"
)

// GinAccessLog gin访问日志中间件，用于打印单次请求的详细日志信息
func GinAccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		accessLog := map[string]interface{}{}
		startTime := time.Now()
		accessLog["start_time"] = startTime.Format("2006/01/02-15:04:05")
		accessLog["path"] = c.Request.URL.Path
		accessLog["query"] = c.Request.URL.RawQuery

		// skip print body in file upload
		if !isMultipartContent(c.Request) {
			data, _ := c.GetRawData()
			accessLog["body"] = string(data)
			c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(data))
		}

		c.Next()

		endTime := time.Now()
		accessLog["latency"] = endTime.Sub(startTime).Microseconds()
		accessLog["method"] = c.Request.Method
		statusCode := c.Writer.Status()
		accessLog["status_code"] = statusCode
		dataLength := c.Writer.Size()
		if dataLength < 0 {
			dataLength = 0
		}
		accessLog["data_length"] = dataLength
		if statusCode > 499 {
			log.GetAll(c.Request.Context()).WithFields(accessLog).Error("")
		} else if statusCode > 399 {
			log.GetAll(c.Request.Context()).WithFields(accessLog).Warn("")
		} else {
			log.GetAll(c.Request.Context()).WithFields(accessLog).Info("")
		}
	}
}

// 判断是否为文件上传请求
func isMultipartContent(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	contentType := r.Header.Get("Content-Type")
	contentType = strings.ToLower(contentType)
	if strings.HasPrefix(contentType, "multipart/") {
		return true
	}
	return false
}
