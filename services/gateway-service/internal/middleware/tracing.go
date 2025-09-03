package middleware

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/edt-platform/service-edt-plat/services/trace-service/pkg/sdk"
	"github.com/edt-platform/service-edt-plat/services/trace-service/pkg/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// TracingMiddleware 链路追踪中间件
type TracingMiddleware struct {
	traceClient *sdk.TraceClient
	logger      *zap.Logger
	config      *TracingConfig
}

// TracingConfig 追踪配置
type TracingConfig struct {
	Enabled      bool
	ServiceName  string
	TraceService string
	SamplingRate float64
	BatchSize    int
	BatchTimeout time.Duration
	EnableRetry  bool
	JWTToken     string
	Debug        bool
}

// NewTracingMiddleware 创建新的追踪中间件
func NewTracingMiddleware(config *TracingConfig, logger *zap.Logger) (*TracingMiddleware, error) {
	if !config.Enabled {
		return &TracingMiddleware{
			traceClient: nil,
			logger:      logger,
			config:      config,
		}, nil
	}

	// 创建追踪客户端配置
	sdkConfig := &sdk.Config{
		SamplingRate: config.SamplingRate,
		BatchSize:    config.BatchSize,
		BatchTimeout: config.BatchTimeout,
		EnableRetry:  config.EnableRetry,
		JWTToken:     config.JWTToken,
		Debug:        config.Debug,
	}

	// 创建追踪客户端
	traceClient := sdk.NewTraceClient(
		config.ServiceName,
		config.TraceService,
		sdkConfig,
	)

	return &TracingMiddleware{
		traceClient: traceClient,
		logger:      logger,
		config:      config,
	}, nil
}

// Trace 追踪中间件主函数
func (tm *TracingMiddleware) Trace() gin.HandlerFunc {
	return func(c *gin.Context) {
		if tm.traceClient == nil {
			c.Next()
			return
		}

		// 开始追踪
		start := time.Now()

		// 创建主跨度
		span, spanCtx := sdk.StartSpanFromContext(c.Request.Context(), tm.traceClient, "gateway_request")
		if span != nil {
			defer span.Finish()

			// 设置请求基本信息
			span.SetTag("http.method", c.Request.Method)
			span.SetTag("http.url", c.Request.URL.String())
			span.SetTag("http.route", c.FullPath())
			span.SetTag("http.user_agent", c.Request.UserAgent())
			span.SetTag("http.remote_addr", c.ClientIP())
			span.SetTag("http.host", c.Request.Host)
			span.SetTag("http.scheme", c.Request.URL.Scheme)
			span.SetTag("http.path", c.Request.URL.Path)
			span.SetTag("http.query", c.Request.URL.RawQuery)
			span.SetTag("http.referer", c.Request.Referer())
			span.SetTag("http.content_length", c.Request.ContentLength)
			span.SetTag("http.content_type", c.Request.Header.Get("Content-Type"))

			// 设置请求头信息（过滤敏感信息）
			if userID := c.GetHeader("X-User-ID"); userID != "" {
				span.SetTag("user.id", userID)
			}
			if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
				span.SetTag("request.id", requestID)
			}
			if authorization := c.GetHeader("Authorization"); authorization != "" {
				// 只记录Authorization头的前缀，避免记录完整的token
				if len(authorization) > 10 {
					span.SetTag("http.authorization", authorization[:10]+"...")
				} else {
					span.SetTag("http.authorization", authorization)
				}
			}

			// 设置网关服务信息
			span.SetTag("service.name", tm.config.ServiceName)
			span.SetTag("service.type", "gateway")
			span.SetTag("gateway.request_id", generateRequestID())
			span.SetTag("gateway.timestamp", start.UnixNano())

			// 将跨度上下文注入到请求中
			c.Request = c.Request.WithContext(spanCtx)

			// 添加事件：请求开始
			span.AddEvent("request_started", map[string]interface{}{
				"timestamp":  start.UnixNano(),
				"path":       c.Request.URL.Path,
				"method":     c.Request.Method,
				"client_ip":  c.ClientIP(),
				"user_agent": c.Request.UserAgent(),
			})

			// 记录请求体大小（如果存在）
			if c.Request.Body != nil {
				span.SetTag("http.request_body_size", "present")
			}

			// 记录追踪信息到日志
			tm.logger.Info("开始追踪请求",
				zap.String("trace_id", span.GetTraceID()),
				zap.String("span_id", span.GetSpanID()),
				zap.String("method", c.Request.Method),
				zap.String("path", c.Request.URL.Path),
				zap.String("client_ip", c.ClientIP()),
			)
		}

		// 处理请求
		c.Next()

		// 计算响应时间
		duration := time.Since(start)

		// 设置响应信息（如果span存在）
		if span != nil {
			span.SetTag("http.status_code", strconv.Itoa(c.Writer.Status()))
			span.SetTag("http.response_size", strconv.FormatInt(int64(c.Writer.Size()), 10))
			span.SetTag("http.duration_ms", duration.Milliseconds())
			span.SetTag("http.duration_ns", duration.Nanoseconds())
			span.SetTag("http.response_time", time.Now().UnixNano())

			// 记录错误信息
			if len(c.Errors) > 0 {
				span.SetTag("error", true)
				span.SetTag("error.count", len(c.Errors))
				for i, err := range c.Errors {
					span.SetTag("error."+strconv.Itoa(i), err.Error())
				}
			}

			// 记录响应头信息
			span.SetTag("http.response_headers", c.Writer.Header())

			// 添加事件：请求完成
			span.AddEvent("request_completed", map[string]interface{}{
				"timestamp":     time.Now().UnixNano(),
				"duration":      duration.Milliseconds(),
				"status":        c.Writer.Status(),
				"response_size": c.Writer.Size(),
			})

			// 记录完整的追踪信息到日志
			tm.logger.Info("请求追踪完成",
				zap.String("trace_id", span.GetTraceID()),
				zap.String("span_id", span.GetSpanID()),
				zap.String("method", c.Request.Method),
				zap.String("path", c.Request.URL.Path),
				zap.Int("status", c.Writer.Status()),
				zap.Duration("duration", duration),
				zap.Int("response_size", c.Writer.Size()),
				zap.String("client_ip", c.ClientIP()),
			)
		}
	}
}

// generateRequestID 生成请求ID
func generateRequestID() string {
	return fmt.Sprintf("req_%d_%s", time.Now().UnixNano(), utils.GenerateSpanID()[:8])
}

// Close 关闭追踪客户端
func (tm *TracingMiddleware) Close() {
	if tm.traceClient != nil {
		tm.traceClient.Close()
	}
}

// GetTraceClient 获取追踪客户端（供其他组件使用）
func (tm *TracingMiddleware) GetTraceClient() *sdk.TraceClient {
	return tm.traceClient
}

// StartSpanFromContext 从上下文创建子跨度
func (tm *TracingMiddleware) StartSpanFromContext(ctx context.Context, operationName string) (*sdk.Span, context.Context) {
	if tm.traceClient == nil {
		return nil, ctx
	}
	return sdk.StartSpanFromContext(ctx, tm.traceClient, operationName)
}

// SetTagToCurrentSpan 为当前跨度设置标签
func (tm *TracingMiddleware) SetTagToCurrentSpan(ctx context.Context, key, value string) {
	if tm.traceClient == nil {
		return
	}
	sdk.SetTagToCurrentSpan(ctx, key, value)
}

// AddEventToCurrentSpan 为当前跨度添加事件
func (tm *TracingMiddleware) AddEventToCurrentSpan(ctx context.Context, eventName string, attributes map[string]interface{}) {
	if tm.traceClient == nil {
		return
	}
	sdk.AddEventToCurrentSpan(ctx, eventName, attributes)
}

// LogToCurrentSpan 为当前跨度添加日志
func (tm *TracingMiddleware) LogToCurrentSpan(ctx context.Context, level, message string, attributes map[string]interface{}) {
	if tm.traceClient == nil {
		return
	}
	sdk.LogToCurrentSpan(ctx, level, message, attributes)
}
