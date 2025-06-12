/*
Package middleware 提供AIDI PDT后端服务请求中间件功能，包括链路追踪，支持gin和beego框架

链路追踪功能包括在收到HTTP请求时自动获取或者初始化TraceID并写入到context中，发起HTTP请求时自动将TraceID信息写入到HTTP中
*/
package middleware

import (
	"context"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	bctx "github.com/astaxie/beego/context"
	"github.com/gin-gonic/gin"
	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
	"github.com/uber/jaeger-client-go"
	"github.com/uber/jaeger-client-go/transport"
	"github.com/uber/jaeger-client-go/zipkin"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/ctxkit"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
)

const StartedSpanOPName = "StartHTTPRequest"

var traceCloser io.Closer

func init() {
	var reporter jaeger.Reporter
	agent := os.Getenv(env.APPTraceAgent)
	serviceName := os.Getenv(env.AppName)
	if agent == "" || serviceName == "" {
		reporter = jaeger.NewNullReporter()
	} else {
		// 可以使用HTTP/UDP协议上报
		if strings.HasPrefix(agent, "http") {
			ts := transport.NewHTTPTransport(agent)
			reporter = jaeger.NewRemoteReporter(ts)
		} else {
			// Jaeger tracer can be initialized with transport that will
			// report middleware Spans to a Zipkin backend
			ts, _ := jaeger.NewUDPTransport(agent, 0)
			reporter = jaeger.NewRemoteReporter(ts)
		}
	}

	samp := 0.0
	if samplerConfig := os.Getenv(env.APPTraceSampler); samplerConfig != "" {
		samp, _ = strconv.ParseFloat(samplerConfig, 64)
	}
	sampler, _ := jaeger.NewProbabilisticSampler(samp)

	// 支持 zipkin B3 http header
	propagator := zipkin.NewZipkinB3HTTPHeaderPropagator()
	tracer, c := jaeger.NewTracer(
		serviceName,
		sampler,
		reporter,
		jaeger.TracerOptions.Injector(opentracing.HTTPHeaders, propagator),
		jaeger.TracerOptions.Extractor(opentracing.HTTPHeaders, propagator),
		jaeger.TracerOptions.ZipkinSharedRPCSpan(true),
	)
	traceCloser = c

	// 设置全局Tracer
	opentracing.SetGlobalTracer(tracer)
}

// GinTrace gin中间件，用于后台服务的链路追踪
func GinTrace() gin.HandlerFunc {
	return func(c *gin.Context) {
		var span opentracing.Span
		c.Request, span = startSpan(c.Request)
		defer span.Finish()
		c.Request = SetTraceID(c.Request, c.Writer)
		c.Next()
	}
}

// BeegoTrace beego中间件过滤器，用于后台服务的链路追踪
var BeegoTrace = func(c *bctx.Context) {
	var span opentracing.Span
	c.Request, span = startSpan(c.Request)
	defer span.Finish()

	c.Request = SetTraceID(c.Request, c.ResponseWriter)
}

// InjectTraceID 在http请求头中注入HTTP请求 TODO: 提供http client，关闭span
func InjectTraceID(ctx context.Context, operationName string, header http.Header) {
	span, ctx := opentracing.StartSpanFromContext(ctx, operationName)
	opentracing.GlobalTracer().Inject(span.Context(), opentracing.HTTPHeaders, opentracing.HTTPHeadersCarrier(header))
}

func startSpan(req *http.Request) (spanReq *http.Request, span opentracing.Span) {
	ctx := req.Context()

	tracer := opentracing.GlobalTracer()
	carrier := opentracing.HTTPHeadersCarrier(req.Header)
	// 获取或者初始化trace id
	if spanCtx, err := tracer.Extract(opentracing.HTTPHeaders, carrier); err == nil {
		span = opentracing.StartSpan(StartedSpanOPName, opentracing.ChildOf(spanCtx))
		ctx = opentracing.ContextWithSpan(ctx, span)
	} else {
		span, ctx = opentracing.StartSpanFromContext(ctx, StartedSpanOPName)
	}
	span.SetTag(string(ext.HTTPUrl), req.URL.Path)

	spanReq = req.WithContext(ctx)
	return
}

// SetTraceID 将trace id信息注入到ctx中，同时加入到响应头中
func SetTraceID(req *http.Request, resp http.ResponseWriter) *http.Request {
	ctx := req.Context()
	traceID := GetTraceID(ctx)
	ctx = ctxkit.SetTraceID(ctx, traceID)
	if traceID != "" {
		resp.Header().Set("X-Trace-ID", traceID)
	}

	// 接受apisix传递的request id
	requestID := req.Header.Get("X-Request-Id")
	ctx = ctxkit.SetRequestID(ctx, requestID)

	return req.WithContext(ctx)
}

// GetTraceID 从span中获取trace id
func GetTraceID(ctx context.Context) string {
	span := opentracing.SpanFromContext(ctx)
	if span == nil {
		return ""
	}
	sc, ok := span.Context().(jaeger.SpanContext)
	if !ok {
		return ""
	}
	return sc.TraceID().String()
}

func Close() {
	if traceCloser == nil {
		return
	}

	traceCloser.Close()
}
