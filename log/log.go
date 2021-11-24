/*
Package log 提供AIDI PDT后端服务统一的日志接入

根据服务的运行环境自动设置日志级别
自动添加必要的日志字段

*/
package log

import (
	"context"
	"sync"

	"gitlab.hobot.cc/ptd/ap/aidi/slardar/conf"

	"github.com/sirupsen/logrus"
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
		if conf.RunMode == conf.LocalMode || conf.RunMode == conf.DevModel {
			logger.SetLevel(logrus.DebugLevel)
		} else {
			logger.SetLevel(logrus.InfoLevel)
		}
		logger.SetFormatter(&logrus.JSONFormatter{})
	})
}

// Get 获取日志实例并打印
func Get(ctx context.Context) Entry {
	entry := logger.WithFields(logrus.Fields{
		"env":         conf.RunMode,
		"app_id":      conf.AppName,
		"instance_id": conf.HostName,
		//"trace_id":    ctxkit.GetTraceID(ctx),
		//"client_ip":   ctxkit.GetAccessIP(ctx),
		//"go_id":       ctxkit.GetGoroutineID(ctx),
		//"uid":         ctxkit.GetUID(ctx),
		//"ouid":        ctxkit.GetOUID(ctx),
	})
	return entry
}
