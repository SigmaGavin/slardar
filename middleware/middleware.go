package middleware

import "context"

const (
	// TraceIDKey ctx中的TraceID标识
	TraceIDKey int = iota
	// AccessTimeKey  ctx中请求到达时间的标识
	AccessTimeKey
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
)

func GetTraceID(ctx context.Context) string {
	traceID, _ := ctx.Value(TraceIDKey).(string)
	return traceID
}

func GetAccessTime(ctx context.Context) string {
	t, _ := ctx.Value(AccessTimeKey).(string)
	return t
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
