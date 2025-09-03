package middleware

import (
	"time"

	"github.com/edt-platform/service-edt-plat/services/trace-service/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// LoggingMiddleware 日志中间件
func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// 处理请求
		c.Next()

		// 计算延迟
		latency := time.Since(start)

		// 获取请求信息
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()
		bodySize := c.Writer.Size()
		userAgent := c.Request.UserAgent()

		if raw != "" {
			path = path + "?" + raw
		}

		fields := []zap.Field{
			zap.String("method", method),
			zap.String("path", path),
			zap.String("ip", clientIP),
			zap.Int("status", statusCode),
			zap.Duration("latency", latency),
			zap.Int("bodySize", bodySize),
			zap.String("userAgent", userAgent),
		}

		// 添加追踪信息
		if traceID := c.GetHeader("X-Trace-ID"); traceID != "" {
			fields = append(fields, zap.String("traceId", traceID))
		}
		if spanID := c.GetHeader("X-Span-ID"); spanID != "" {
			fields = append(fields, zap.String("spanId", spanID))
		}

		// 添加用户信息
		if userID, exists := c.Get("user_id"); exists {
			fields = append(fields, zap.Any("userId", userID))
		}
		if serviceName, exists := c.Get("service_name"); exists {
			fields = append(fields, zap.Any("serviceName", serviceName))
		}

		// 根据状态码决定日志级别
		switch {
		case statusCode >= 500:
			logger.Error("HTTP Request", fields...)
		case statusCode >= 400:
			logger.Warn("HTTP Request", fields...)
		default:
			logger.Info("HTTP Request", fields...)
		}
	}
}

// RequestIDMiddleware 请求ID中间件
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 尝试从请求头获取trace ID
		traceID := c.GetHeader("X-Trace-ID")
		if traceID == "" {
			// 如果没有，从查询参数获取
			traceID = c.Query("trace_id")
		}

		// 获取span ID
		spanID := c.GetHeader("X-Span-ID")
		if spanID == "" {
			spanID = c.Query("span_id")
		}

		// 设置到上下文中
		if traceID != "" {
			c.Set("trace_id", traceID)
			c.Header("X-Trace-ID", traceID)
		}
		if spanID != "" {
			c.Set("span_id", spanID)
			c.Header("X-Span-ID", spanID)
		}

		c.Next()
	}
}

// ErrorHandlingMiddleware 错误处理中间件
func ErrorHandlingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 记录panic错误
				logger.Error("Panic recovered",
					zap.Any("error", err),
					zap.String("path", c.Request.URL.Path),
					zap.String("method", c.Request.Method),
				)

				// 返回500错误
				c.JSON(500, gin.H{
					"code":    500,
					"message": "Internal server error",
				})
				c.Abort()
			}
		}()

		c.Next()
	}
}
