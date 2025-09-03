package middleware

import (
	"context"
	"time"

	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/trace-service/pkg/sdk"
	"github.com/gin-gonic/gin"
)

// TracingMiddleware 链路追踪中间件
type TracingMiddleware struct {
	traceClient *sdk.TraceClient
	config      TracingConfig
}

// TracingConfig 追踪配置
type TracingConfig = config.TracingConfig

// NewTracingMiddleware 创建新的追踪中间件
func NewTracingMiddleware(config TracingConfig) *TracingMiddleware {
	if !config.Enabled {
		return &TracingMiddleware{
			traceClient: nil,
			config:      config,
		}
	}

	// 解析批量超时时间
	batchTimeout, err := time.ParseDuration(config.BatchTimeout)
	if err != nil {
		batchTimeout = 5 * time.Second
	}

	sdkConfig := &sdk.Config{
		BatchSize:    config.BatchSize,
		BatchTimeout: batchTimeout,
		SamplingRate: config.SamplingRate,
		EnableRetry:  config.EnableRetry,
		JWTToken:     config.JWTToken,
		Debug:        config.Debug,
	}

	traceClient := sdk.NewTraceClient(config.ServiceName, config.TraceService, sdkConfig)

	return &TracingMiddleware{
		traceClient: traceClient,
		config:      config,
	}
}

// Trace 追踪中间件
func (t *TracingMiddleware) Trace() gin.HandlerFunc {
	return func(c *gin.Context) {
		if t.traceClient == nil {
			c.Next()
			return
		}

		// 从请求头获取traceId（如果存在）
		traceID := c.GetHeader("X-Trace-Id")
		var span *sdk.Span
		var spanCtx context.Context

		if traceID != "" {
			// 如果存在traceId，创建子span
			span = t.traceClient.StartSpan(traceID, "", "etinstitu_service_request")
			spanCtx = c.Request.Context()
		} else {
			// 创建新的trace和span
			trace := t.traceClient.StartTrace("etinstitu_service_request")
			span = trace.StartSpan("etinstitu_service_request")
			spanCtx = c.Request.Context()
		}

		if span != nil {
			defer span.Finish()

			// 设置请求相关的标签
			span.SetTag("http.method", c.Request.Method)
			span.SetTag("http.url", c.Request.URL.String())
			span.SetTag("http.user_agent", c.Request.UserAgent())
			span.SetTag("http.client_ip", c.ClientIP())
			span.SetTag("http.host", c.Request.Host)
			span.SetTag("http.scheme", c.Request.URL.Scheme)
			span.SetTag("http.path", c.Request.URL.Path)
			span.SetTag("http.query", c.Request.URL.RawQuery)
			span.SetTag("http.referer", c.Request.Referer())
			span.SetTag("http.content_length", c.Request.ContentLength)
			span.SetTag("http.content_type", c.Request.Header.Get("Content-Type"))

			// 设置用户相关标签
			if userID := c.GetHeader("X-User-ID"); userID != "" {
				span.SetTag("user.id", userID)
			}
			if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
				span.SetTag("request.id", requestID)
			}
			if authorization := c.GetHeader("Authorization"); authorization != "" {
				if len(authorization) > 10 {
					span.SetTag("authorization", authorization[:10]+"...")
				} else {
					span.SetTag("authorization", authorization)
				}
			}

			// 设置服务信息
			span.SetTag("service.name", t.config.ServiceName)
			span.SetTag("service.type", "etinstitu-service")

			// 添加事件：请求开始
			span.AddEvent("request_started", map[string]interface{}{
				"timestamp": time.Now().UnixNano(),
				"method":    c.Request.Method,
				"path":      c.Request.URL.Path,
				"client_ip": c.ClientIP(),
			})

			// 将span context传递给后续处理器
			c.Request = c.Request.WithContext(spanCtx)
		}

		// 记录请求开始时间
		start := time.Now()

		// 处理请求
		c.Next()

		// 计算请求处理时间
		duration := time.Since(start)

		// 记录响应信息
		if span != nil {
			span.SetTag("http.status_code", c.Writer.Status())
			span.SetTag("http.response_size", c.Writer.Size())
			span.SetTag("http.duration_ms", duration.Milliseconds())

			// 添加事件：请求完成
			span.AddEvent("request_completed", map[string]interface{}{
				"timestamp":     time.Now().UnixNano(),
				"duration":      duration.Milliseconds(),
				"status":        c.Writer.Status(),
				"response_size": c.Writer.Size(),
			})
		}

		// 在响应头中添加traceId
		if span != nil {
			c.Header("X-Trace-Id", span.GetTraceID())
		}
	}
}

// StartSpanFromContext 从context开始新的span
func (t *TracingMiddleware) StartSpanFromContext(ctx context.Context, operationName string) (*sdk.Span, context.Context) {
	if t.traceClient == nil {
		return nil, ctx
	}
	// 从context中获取traceId，如果没有则创建新的
	traceID := ""
	if span := ctx.Value("trace_id"); span != nil {
		if s, ok := span.(*sdk.Span); ok {
			traceID = s.GetTraceID()
		}
	}

	if traceID != "" {
		span := t.traceClient.StartSpan(traceID, "", operationName)
		return span, ctx
	}

	trace := t.traceClient.StartTrace(operationName)
	span := trace.StartSpan(operationName)
	return span, ctx
}

// StartSpan 开始新的span
func (t *TracingMiddleware) StartSpan(operationName string) (*sdk.Span, context.Context) {
	if t.traceClient == nil {
		return nil, context.Background()
	}
	trace := t.traceClient.StartTrace(operationName)
	span := trace.StartSpan(operationName)
	return span, context.Background()
}

// Close 关闭追踪中间件
func (t *TracingMiddleware) Close() {
	if t.traceClient != nil {
		t.traceClient.Close()
	}
}
