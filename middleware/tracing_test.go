package middleware

import (
	"context"
	"net/http"
	"testing"

	"github.com/opentracing/opentracing-go"
	"github.com/stretchr/testify/assert"
)

func TestGinTrace(t *testing.T) {
	assert.NotPanics(t, func() {
		GinTrace()
	})

	assert.NotPanics(t, func() {
		ctx, _ := mockGin()
		f := GinTrace()
		f(ctx)
	})
}

func TestGetTraceID(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "/", nil)
	assert.Nil(t, err)

	var span opentracing.Span
	req, span = startSpan(req)
	defer span.Finish()

	traceID := GetTraceID(req.Context())
	assert.NotEmpty(t, traceID)

	Close()
}

func TestInjectTraceID(t *testing.T) {
	ctx := context.TODO()
	req, err := http.NewRequest(http.MethodGet, "/", nil)
	assert.Nil(t, err)
	assert.NotPanics(t, func() {
		InjectTraceID(ctx, "test-inject", req.Header)
	})
}
