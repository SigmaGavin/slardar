package middleware

import (
	"bytes"
	"io/ioutil"
	"sync/atomic"
	"time"

	"gitlab.hobot.cc/aidi/slardar/log"

	"github.com/gin-gonic/gin"
)

var reqCount int64

// GinAccessLog gin访问日志中间件，用于打印单次请求的详细日志信息
func GinAccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		atomic.AddInt64(&reqCount, 1)
		accessLog := map[string]interface{}{}
		startTime := time.Now()
		accessLog["start_time"] = startTime.Format("2006/01/02-15:04:05")
		accessLog["path"] = c.Request.RequestURI
		data, err := c.GetRawData()
		if err != nil {
			accessLog["raw_data"] = err.Error()
		} else {
			accessLog["raw_data"] = string(data)
		}
		c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(data))

		c.Next()

		endTime := time.Now()
		accessLog["latency"] = endTime.Sub(startTime).String()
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
		atomic.AddInt64(&reqCount, -1)
	}
}

func IsIdle() bool {
	return atomic.LoadInt64(&reqCount) == 0
}
