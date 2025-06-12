/*
Package log 提供AIDI PDT后端服务统一的日志接入

根据服务的运行环境自动设置日志级别
自动添加必要的日志字段
*/
package log

import (
	"context"
	"log"
	"sync"

	"gitlab.carizon.work/software/see/infra/hermes/slardar/ctxkit"

	"github.com/petermattis/goid"
	"github.com/sirupsen/logrus"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
)

// Entry 单个日志实例
type Entry = *logrus.Entry

// Fields 单个日志信息中的单个字段
type Fields = logrus.Fields

// logger 全局Logger对象，用于记录日志
var logger *logrus.Logger

var once = &sync.Once{}

// Init 初始化日志系统
// 本地或开发环境设置日志级别为debug，其他环境设置日志级别为info
func Init() {
	once.Do(func() {
		logger = logrus.New()
		switch env.LogLevel {
		case "trace":
			logger.SetLevel(logrus.TraceLevel)
		case "debug":
			logger.SetLevel(logrus.DebugLevel)
		case "info":
			logger.SetLevel(logrus.InfoLevel)
		case "error":
			logger.SetLevel(logrus.ErrorLevel)
		case "fatal":
			logger.SetLevel(logrus.FatalLevel)
		case "panic":
			logger.SetLevel(logrus.PanicLevel)
		default:
			log.Fatal("unknown log level")
		}
		logger.SetFormatter(&logrus.JSONFormatter{TimestampFormat: "2006-01-02T15:04:05.999999999Z07:00"})
	})
}

// Get 获取日志实例并打印
func Get(ctx context.Context) Entry {
	fields := logrus.Fields{}
	if env.ServiceName != "" {
		fields["service_id"] = env.ServiceName
	}
	if traceID := ctxkit.GetTraceID(ctx); traceID != "" {
		fields["trace_id"] = traceID
	}
	if requestID := ctxkit.GetRequestID(ctx); requestID != "" {
		fields["request_id"] = requestID
	}
	entry := logger.WithFields(fields)
	return entry
}

// GetAudit 获取审计日志实例并打印
func GetAudit(ctx context.Context) Entry {
	entry := logger.WithFields(logrus.Fields{
		"is_audit":   true,
		"env":        env.ServiceMode,
		"service_id": env.ServiceName,
		"trace_id":   ctxkit.GetTraceID(ctx),
		"request_id": ctxkit.GetRequestID(ctx),
		"client_ip":  ctxkit.GetAccessIP(ctx),
		"thread_id":  goid.Get(),
		"uid":        ctxkit.GetAccessUID(ctx),
		"uname":      ctxkit.GetAccessUName(ctx),
		"ouid":       ctxkit.GetAccessOUID(ctx),
		"ouname":     ctxkit.GetAccessOUName(ctx),
	})
	return entry
}

// GetAll 获取所有的日志字段
func GetAll(ctx context.Context) Entry {
	entry := logger.WithFields(logrus.Fields{
		"env":        env.ServiceMode,
		"service_id": env.ServiceName,
		"trace_id":   ctxkit.GetTraceID(ctx),
		"request_id": ctxkit.GetRequestID(ctx),
		"client_ip":  ctxkit.GetAccessIP(ctx),
		"thread_id":  goid.Get(),
		"uid":        ctxkit.GetAccessUID(ctx),
		"uname":      ctxkit.GetAccessUName(ctx),
		"ouid":       ctxkit.GetAccessOUID(ctx),
		"ouname":     ctxkit.GetAccessOUName(ctx),
	})
	return entry
}
