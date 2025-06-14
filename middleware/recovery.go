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
	var lines [][]byte
	var lastFile string
	for i := skip; ; i++ { // Skip the expected number of frames
		pc, file, line, ok := runtime.Caller(i)
		if !ok {
			break
		}
		// Print this much at least.  If we can't find the source, it won't show.
		fmt.Fprintf(buf, "%s:%d (0x%x)\n", file, line, pc)
		if file != lastFile {
			data, err := ioutil.ReadFile(file)
			if err != nil {
				continue
			}
			lines = bytes.Split(data, []byte{'\n'})
			lastFile = file
		}
		fmt.Fprintf(buf, "\t%s: %s\n", function(pc), source(lines, line))
	}
	return buf.Bytes()
}

// source returns a space-trimmed slice of the n'th line.
func source(lines [][]byte, n int) []byte {
	n-- // in stack trace, lines are 1-indexed but our array is 0-indexed
	if n < 0 || n >= len(lines) {
		return dunno
	}
	return bytes.TrimSpace(lines[n])
}

// function returns, if possible, the name of the function containing the PC.
func function(pc uintptr) []byte {
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		return dunno
	}
	name := []byte(fn.Name())
	// The name includes the path name to the package, which is unnecessary
	// since the file name is already included.  Plus, it has center dots.
	// That is, we see
	//	runtime/debug.*T·ptrmethod
	// and want
	//	*T.ptrmethod
	// Also the package path might contains dot (e.g. code.google.com/...),
	// so first eliminate the path prefix
	if lastslash := bytes.LastIndex(name, slash); lastslash >= 0 {
		name = name[lastslash+1:]
	}
	if period := bytes.Index(name, dot); period >= 0 {
		name = name[period+1:]
	}
	name = bytes.Replace(name, centerDot, dot, -1)
	return name
}

func timeFormat(t time.Time) string {
	var timeString = t.Format("2006/01/02 - 15:04:05")
	return timeString
}
