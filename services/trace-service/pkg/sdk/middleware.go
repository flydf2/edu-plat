package sdk

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// GinMiddleware Gin框架中间件
func GinMiddleware(client *TraceClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 提取或生成追踪信息
		traceID := extractTraceID(c.Request)
		spanID := extractSpanID(c.Request)

		var span *Span
		var trace *Trace

		if traceID != "" {
			// 如果有追踪ID，创建子跨度
			operationName := fmt.Sprintf("%s %s", c.Request.Method, c.FullPath())
			span = client.StartSpan(traceID, spanID, operationName)
		} else {
			// 创建新的追踪
			operationName := fmt.Sprintf("%s %s", c.Request.Method, c.FullPath())
			trace = client.StartTrace(operationName)
			span = trace.GetSpan(trace.RootSpanID)
		}

		// 设置基础标签
		span.SetTag("http.method", c.Request.Method)
		span.SetTag("http.url", c.Request.URL.String())
		span.SetTag("http.route", c.FullPath())
		span.SetTag("http.user_agent", c.Request.UserAgent())
		span.SetTag("http.remote_addr", c.ClientIP())

		// 设置服务信息
		span.SetTag("service.name", client.serviceName)
		span.SetTag("span.kind", "server")

		// 将追踪信息注入到上下文和响应头
		ctx := span.Context(c.Request.Context())
		if trace != nil {
			ctx = trace.Context(ctx)
		}
		c.Request = c.Request.WithContext(ctx)

		// 设置响应头
		c.Header("X-Trace-ID", span.GetTraceID())
		c.Header("X-Span-ID", span.GetSpanID())

		// 处理请求
		c.Next()

		// 设置响应信息
		span.SetHTTPStatusCode(c.Writer.Status())
		span.SetTag("http.response_size", c.Writer.Size())

		// 检查错误
		if len(c.Errors) > 0 {
			span.SetTag("error", true)
			span.SetTag("error.message", c.Errors.String())
			span.LogFields(map[string]interface{}{
				"level":  "error",
				"errors": c.Errors.String(),
			})
		}

		// 完成跨度
		span.Finish()

		// 如果是新创建的追踪，也要完成它
		if trace != nil {
			trace.Finish()
		}
	}
}

// HTTPClientMiddleware HTTP客户端中间件
func HTTPClientMiddleware(client *TraceClient) func(http.RoundTripper) http.RoundTripper {
	return func(base http.RoundTripper) http.RoundTripper {
		if base == nil {
			base = http.DefaultTransport
		}
		return &tracingRoundTripper{
			base:   base,
			client: client,
		}
	}
}

// tracingRoundTripper HTTP客户端追踪包装器
type tracingRoundTripper struct {
	base   http.RoundTripper
	client *TraceClient
}

func (t *tracingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	// 从上下文获取当前跨度
	ctx := req.Context()
	var span *Span

	if parentSpan, ok := SpanFromContext(ctx); ok {
		// 创建子跨度
		operationName := fmt.Sprintf("HTTP %s", req.Method)
		span = parentSpan.StartChildSpan(operationName)
	} else if trace, ok := FromContext(ctx); ok {
		// 从追踪创建跨度
		operationName := fmt.Sprintf("HTTP %s", req.Method)
		span = trace.StartSpan(operationName)
	} else {
		// 创建新的追踪
		operationName := fmt.Sprintf("HTTP %s %s", req.Method, req.URL.Host)
		trace := t.client.StartTrace(operationName)
		span = trace.GetSpan(trace.RootSpanID)
		defer trace.Finish()
	}

	defer span.Finish()

	// 设置标签
	span.SetTag("http.method", req.Method)
	span.SetTag("http.url", req.URL.String())
	span.SetTag("http.scheme", req.URL.Scheme)
	span.SetTag("http.host", req.URL.Host)
	span.SetTag("http.path", req.URL.Path)
	span.SetTag("span.kind", "client")
	span.SetComponent("http-client")

	// 注入追踪头
	injectTraceHeaders(req, span)

	// 发送请求
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		span.SetError(err)
		return resp, err
	}

	// 设置响应信息
	span.SetHTTPStatusCode(resp.StatusCode)
	span.SetTag("http.response_size", resp.ContentLength)

	return resp, nil
}

// 提取追踪ID
func extractTraceID(req *http.Request) string {
	// 优先从头部获取
	if traceID := req.Header.Get("X-Trace-ID"); traceID != "" {
		return traceID
	}

	// 从B3传播格式获取
	if traceID := req.Header.Get("X-B3-TraceId"); traceID != "" {
		return traceID
	}

	// 从Jaeger格式获取
	if traceHeader := req.Header.Get("uber-trace-id"); traceHeader != "" {
		parts := strings.Split(traceHeader, ":")
		if len(parts) > 0 {
			return parts[0]
		}
	}

	return ""
}

// 提取跨度ID
func extractSpanID(req *http.Request) string {
	// 优先从头部获取
	if spanID := req.Header.Get("X-Span-ID"); spanID != "" {
		return spanID
	}

	// 从B3传播格式获取
	if spanID := req.Header.Get("X-B3-SpanId"); spanID != "" {
		return spanID
	}

	// 从Jaeger格式获取
	if traceHeader := req.Header.Get("uber-trace-id"); traceHeader != "" {
		parts := strings.Split(traceHeader, ":")
		if len(parts) > 1 {
			return parts[1]
		}
	}

	return ""
}

// 注入追踪头
func injectTraceHeaders(req *http.Request, span *Span) {
	// 标准格式
	req.Header.Set("X-Trace-ID", span.GetTraceID())
	req.Header.Set("X-Span-ID", span.GetSpanID())

	// B3传播格式
	req.Header.Set("X-B3-TraceId", span.GetTraceID())
	req.Header.Set("X-B3-SpanId", span.GetSpanID())
	if span.GetParentSpanID() != "" {
		req.Header.Set("X-B3-ParentSpanId", span.GetParentSpanID())
	}
	req.Header.Set("X-B3-Sampled", "1")

	// Jaeger格式
	jaegerHeader := fmt.Sprintf("%s:%s:%s:1",
		span.GetTraceID(),
		span.GetSpanID(),
		span.GetParentSpanID())
	req.Header.Set("uber-trace-id", jaegerHeader)
}

// DatabaseMiddleware 数据库中间件（GORM示例）
func DatabaseMiddleware(client *TraceClient) func(query string) func() {
	return func(query string) func() {
		start := func() {}
		return start
	}
}

// GRPCInterceptor gRPC拦截器
func GRPCUnaryClientInterceptor(client *TraceClient) func(context.Context, string, interface{}, interface{}, interface{}, ...interface{}) error {
	return func(ctx context.Context, method string, req, reply interface{}, cc interface{}, opts ...interface{}) error {
		// 创建跨度
		operationName := fmt.Sprintf("gRPC %s", method)
		span, spanCtx := StartSpanFromContext(ctx, client, operationName)
		defer span.Finish()

		// 设置标签
		span.SetTag("rpc.system", "grpc")
		span.SetTag("rpc.method", method)
		span.SetTag("rpc.service", extractServiceFromMethod(method))
		span.SetTag("span.kind", "client")
		span.SetComponent("grpc-client")

		// 这里需要实际的gRPC调用逻辑
		// 由于没有具体的gRPC依赖，这里只是示例
		_ = spanCtx
		return nil
	}
}

// RedisMiddleware Redis中间件示例
func RedisMiddleware(client *TraceClient) func(ctx context.Context, cmd string, args ...interface{}) func(error) {
	return func(ctx context.Context, cmd string, args ...interface{}) func(error) {
		// 创建跨度
		operationName := fmt.Sprintf("Redis %s", cmd)
		span, _ := StartSpanFromContext(ctx, client, operationName)

		// 设置标签
		span.SetTag("db.system", "redis")
		span.SetTag("db.operation", cmd)
		span.SetTag("span.kind", "client")
		span.SetComponent("redis-client")

		// 设置参数（注意不要记录敏感信息）
		if len(args) > 0 && len(args) < 10 {
			span.SetTag("db.redis.args_count", len(args))
		}

		return func(err error) {
			defer span.Finish()
			if err != nil {
				span.SetError(err)
			}
		}
	}
}

// 从gRPC方法名提取服务名
func extractServiceFromMethod(method string) string {
	parts := strings.Split(method, "/")
	if len(parts) >= 2 {
		return parts[1]
	}
	return "unknown"
}

// StartSpanFromGinContext 从Gin上下文开始跨度
func StartSpanFromGinContext(c *gin.Context, client *TraceClient, operationName string) *Span {
	ctx := c.Request.Context()
	span, spanCtx := StartSpanFromContext(ctx, client, operationName)
	c.Request = c.Request.WithContext(spanCtx)
	return span
}

// LogToCurrentSpan 记录日志到当前跨度
func LogToCurrentSpan(ctx context.Context, level string, message string, fields map[string]interface{}) {
	if span, ok := SpanFromContext(ctx); ok {
		logFields := map[string]interface{}{
			"level":   level,
			"message": message,
		}
		for k, v := range fields {
			logFields[k] = v
		}
		span.LogFields(logFields)
	}
}

// SetTagToCurrentSpan 设置标签到当前跨度
func SetTagToCurrentSpan(ctx context.Context, key string, value interface{}) {
	if span, ok := SpanFromContext(ctx); ok {
		span.SetTag(key, value)
	}
}

// AddEventToCurrentSpan 添加事件到当前跨度
func AddEventToCurrentSpan(ctx context.Context, eventName string, data map[string]interface{}) {
	if span, ok := SpanFromContext(ctx); ok {
		span.AddEvent(eventName, data)
	}
}
