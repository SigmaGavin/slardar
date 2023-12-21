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
	// TokenKey http request cookie中的token信息
	TokenKey
	// AccessHashUIDKey ctx中请求用户hash ID标识
	AccessHashUIDKey
	// AccessTenantIDKey 租户id
	AccessTenantIDKey
	// AccessTenantNameKey 租户name
	AccessTenantNameKey
	// RequestIDKey 网关apisix开启request-id之后会传递X-Request-Id给下游的服务
	// X-Request-Id :  [5d491005-0f3b-42df-97ec-2f74643ee6b9]
	RequestIDKey
)

// GetRequestID 查询request id
func GetRequestID(ctx context.Context) string {
	requestID, _ := ctx.Value(RequestIDKey).(string)
	return requestID
}

// SetRequestID 往ctx中注入request id
func SetRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, RequestIDKey, requestID)
}

func GetTraceID(ctx context.Context) string {
	traceID, _ := ctx.Value(TraceIDKey).(string)
	return traceID
}

// SetTraceID 向ctx中注入trace id
func SetTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, TraceIDKey, traceID)
}

// GetAccessIP 获取请求的ip
func GetAccessIP(ctx context.Context) string {
	ip, _ := ctx.Value(AccessIPKey).(string)
	return ip
}

// SetAccessIP 设置请求的ip
func SetAccessIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, AccessIPKey, ip)
}

// GetAccessUID 获取UID
func GetAccessUID(ctx context.Context) int64 {
	uid, _ := ctx.Value(AccessUIDKey).(int64)
	return uid
}

// SetAccessUID 设置UID
func SetAccessUID(ctx context.Context, uid int64) context.Context {
	return context.WithValue(ctx, AccessUIDKey, uid)
}

// GetAccessHashUID 获取hash UID
func GetAccessHashUID(ctx context.Context) int64 {
	uid, _ := ctx.Value(AccessHashUIDKey).(int64)
	return uid
}

// SetAccessHashUID 设置Hash UID
func SetAccessHashUID(ctx context.Context, uid int64) context.Context {
	return context.WithValue(ctx, AccessHashUIDKey, uid)
}

// GetAccessUName 获取用户名
func GetAccessUName(ctx context.Context) string {
	uname, _ := ctx.Value(AccessUNameKey).(string)
	return uname
}

// SetAccessUName 记录用户名
func SetAccessUName(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, AccessUNameKey, name)
}

// GetAccessOUID 获取 ou id
// Deprecated: Use GetAccessTenantID instead.
func GetAccessOUID(ctx context.Context) int {
	oID, _ := ctx.Value(AccessOUIDKey).(int)
	return oID
}

// SetAccessOUID 设置 ou id
// Deprecated: Use SetAccessTenantID instead.
func SetAccessOUID(ctx context.Context, id int) context.Context {
	return context.WithValue(ctx, AccessOUIDKey, id)
}

// GetAccessOUName 获取ou name
// Deprecated: Use GetAccessTenantName instead.
func GetAccessOUName(ctx context.Context) string {
	oName, _ := ctx.Value(AccessOUNameKey).(string)
	return oName
}

// SetAccessOUName 设置ou name
// Deprecated: Use SetAccessTenantName instead.
func SetAccessOUName(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, AccessOUNameKey, name)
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

// SetToken 记录token信息
func SetToken(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, TokenKey, name)
}

// GetToken 获取token信息
func GetToken(ctx context.Context) (name string) {
	name, _ = ctx.Value(TokenKey).(string)
	return
}

// GetAccessTenantID 获取租户id
func GetAccessTenantID(ctx context.Context) int {
	oID, _ := ctx.Value(AccessTenantIDKey).(int)
	return oID
}

// SetAccessTenantID 设置租户 id
func SetAccessTenantID(ctx context.Context, id int) context.Context {
	return context.WithValue(ctx, AccessTenantIDKey, id)
}

// GetAccessTenantName 获取租户 name
func GetAccessTenantName(ctx context.Context) string {
	oName, _ := ctx.Value(AccessTenantNameKey).(string)
	return oName
}

// SetAccessTenantName 设置租户 name
func SetAccessTenantName(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, AccessTenantNameKey, name)
}
