package middleware

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/ioutil"
	"net"
	"net/http"
	"net/http/httputil"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
)

var (
	reset = string([]byte{27, 91, 48, 109})
)

var (
	dunno     = []byte("???")
	centerDot = []byte("·")
	dot       = []byte(".")
	slash     = []byte("/")
)

// PanicHandleFunc panic 回调函数
// msg: 表示panic时的栈帧，可以发送邮件或者飞书
type PanicHandleFunc func(ctx context.Context, msg string)

// Recovery returns a middleware that recovers from any panics and writes a 500 if there was one.
func Recovery(callback PanicHandleFunc) gin.HandlerFunc {
	return RecoveryWithWriter(callback)
}

// RecoveryWithWriter returns a middleware for a given writer that recovers from any panics and writes a 500 if there was one.
// "broken pipe": 一般是客户端主动断开而服务端还在发数据导致，引发的panic可以忽略
// 处理方式参考框架中的例子： https://github.com/gin-gonic/gin/blob/master/recovery.go#L52
func RecoveryWithWriter(callback PanicHandleFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				ctx := c.Request.Context()
				// 搬自框架 https://github.com/gin-gonic/gin/blob/master/recovery.go#L60
				var brokenPipe bool
				if ne, ok := err.(*net.OpError); ok {
					var se *os.SyscallError
					if errors.As(ne, &se) {
						if strings.Contains(strings.ToLower(se.Error()), "broken pipe") || strings.Contains(strings.ToLower(se.Error()), "connection reset by peer") {
							brokenPipe = true
						}
					}
				}

				s := stack(3)
				req, _ := httputil.DumpRequest(c.Request, false)

				msg := fmt.Sprintf("[Recovery] %s \nenv: %s\napp_id: %s\npanic recovered: HTTP:%s\nError:%s\nCall Stack:%s%s",
					timeFormat(time.Now()), env.GetDeployEnv(env.ServiceMode), env.ServiceName, string(req), err, s, reset)
				log.Get(ctx).Errorf(msg)

				// 如果不是broken pipe错误，发飞书通知
				if !brokenPipe && callback != nil {
					callback(ctx, msg) // nolint: errcheck
				}

				c.AbortWithStatusJSON(http.StatusInternalServerError, map[string]interface{}{"code": 1, "err_msg": "internal error"}) // nolint: errcheck
			}
		}()

		c.Next()
	}
}

// stack returns a nicely formatted stack frame, skipping skip frames.
// https://github.com/gin-gonic/gin/blob/master/recovery.go#L110
func stack(skip int) []byte {
	buf := new(bytes.Buffer) // the returned data
	// As we loop, we open files and read them. These variables record the currently
	// loaded file.
	var ls [][]byte        // lines
	var lf string          // lastFile
	for i := skip; ; i++ { // Skip the expected number of frames
		pc, f, l, ok := runtime.Caller(i)
		if !ok {
			break
		}
		// 至少打印这些.  如果我们找不到source, 就不展示
		fmt.Fprintf(buf, "%s:%d (0x%x)\n", f, l, pc)
		if f != lf {
			d, e := ioutil.ReadFile(f)
			if e != nil {
				continue
			}
			ls = bytes.Split(d, []byte{'\n'})
			lf = f
		}
		fmt.Fprintf(buf, "\t%s: %s\n", function(pc), source(ls, l))
	}
	return buf.Bytes()
}

// source 返回省略空格的第n行数据
func source(lines [][]byte, n int) []byte {
	n-- // 省略
	if n >= len(lines) || n < 0 {
		return dunno
	}
	return bytes.TrimSpace(lines[n])
}

// function 尽可能返回包含PC方法的名称.
func function(pc uintptr) []byte {
	function := runtime.FuncForPC(pc)
	if function == nil {
		return dunno
	}
	functionN := []byte(function.Name())
	// lastslash -> lastslash
	if ls := bytes.LastIndex(functionN, slash); ls >= 0 {
		functionN = functionN[ls+1:]
	}
	// period -> p
	if p := bytes.Index(functionN, dot); p >= 0 {
		functionN = functionN[p+1:]
	}
	functionN = bytes.Replace(functionN, centerDot, dot, -1)
	return functionN
}

func timeFormat(t time.Time) string {
	var timeString = t.Format("2006/01/02 - 15:04:05")
	return timeString
}
