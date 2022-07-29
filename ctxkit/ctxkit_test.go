package ctxkit

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCtxkitSet(t *testing.T) {
	ctx := context.TODO()

	traceID := "test-trace-id"
	ctx = SetTraceID(ctx, traceID)
	eTraceID := GetTraceID(ctx)
	assert.Equal(t, traceID, eTraceID)

	token := "test-token"
	ctx = SetToken(ctx, token)
	eToken := GetToken(ctx)
	assert.Equal(t, token, eToken)

	accessTime := time.Now()
	ctx = SetAccessTime(ctx, accessTime)
	eAccessTime := GetAccessTime(ctx)
	assert.Equal(t, accessTime, eAccessTime)

	taskName := "test-task-name"
	ctx = SetTaskName(ctx, taskName)
	eTaskName := GetTaskName(ctx)
	assert.Equal(t, taskName, eTaskName)

	ouName := "test-ou-name"
	ctx = SetAccessOUName(ctx, ouName)
	eOuName := GetAccessOUName(ctx)
	assert.Equal(t, ouName, eOuName)

	ouID := 1000
	ctx = SetAccessOUID(ctx, ouID)
	eOuID := GetAccessOUID(ctx)
	assert.Equal(t, eOuID, ouID)

	uName := "test-name"
	ctx = SetAccessUName(ctx, uName)
	eUName := GetAccessUName(ctx)
	assert.Equal(t, eUName, uName)

	uid := int64(999)
	ctx = SetAccessUID(ctx, uid)
	eUID := GetAccessUID(ctx)
	assert.Equal(t, eUID, uid)

	ip := "127.0.0.1"
	ctx = SetAccessIP(ctx, ip)
	eIP := GetAccessIP(ctx)
	assert.Equal(t, eIP, ip)
}
