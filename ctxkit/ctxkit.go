package ctxkit

import (
	"context"
	"time"
)

const (
	// TraceIDKey ctx中的TraceID标识
	TraceIDKey int = iota
	// AccessIPKey ctx中请求IP的标识
	AccessIPKey
	// AccessUIDKey ctx中请求用户ID标识
	AccessUIDKey
	// AccessUNameKey ctx中请求用户名称标识
	AccessUNameKey
	// AccessOUIDKey ctx中请求用户所在OU的ID标识
	AccessOUIDKey
	// AccessOUNameKey ctx中请求用户所在OU的名称标识
	AccessOUNameKey
	// TaskNameKey 定时任务名称
	TaskNameKey
	// StartTimeKey 请求开始时间，类型：time.Time
	StartTimeKey
)

func GetTraceID(ctx context.Context) string {
	traceID, _ := ctx.Value(TraceIDKey).(string)
	return traceID
}

// SetTraceID 向ctx中注入trace id
func SetTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, TraceIDKey, traceID)
}

func GetAccessIP(ctx context.Context) string {
	ip, _ := ctx.Value(AccessIPKey).(string)
	return ip
}

func GetAccessUID(ctx context.Context) int {
	uid, _ := ctx.Value(AccessUIDKey).(int)
	return uid
}

func GetAccessUName(ctx context.Context) string {
	uname, _ := ctx.Value(AccessUNameKey).(string)
	return uname
}

func GetAccessOUID(ctx context.Context) int {
	oID, _ := ctx.Value(AccessOUIDKey).(int)
	return oID
}

func GetAccessOUName(ctx context.Context) string {
	oName, _ := ctx.Value(AccessOUNameKey).(string)
	return oName
}

// SetTaskName 记录定时任务名称
func SetTaskName(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, TaskNameKey, name)
}

// GetTaskName 获取定时任务名称
func GetTaskName(ctx context.Context) (name string) {
	name, _ = ctx.Value(TaskNameKey).(string)
	return
}

// SetAccessTime 记录请求的时间戳
func SetAccessTime(ctx context.Context, t time.Time) context.Context {
	return context.WithValue(ctx, StartTimeKey, t)
}

// GetAccessTime 获取请求的时间戳
func GetAccessTime(ctx context.Context) (t time.Time) {
	t, _ = ctx.Value(StartTimeKey).(time.Time)
	return
}
