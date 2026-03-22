package proxy

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/flydf2/edu-plat/services/gateway-service/internal/config"
	"github.com/flydf2/edu-plat/services/gateway-service/internal/middleware"

	"github.com/flydf2/edu-plat/services/trace-service/pkg/sdk"
	"github.com/flydf2/edu-plat/services/trace-service/pkg/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Gateway struct {
	config   *config.Config
	logger   *zap.Logger
	services map[string]*ServiceProxy
	tracing  *middleware.TracingMiddleware
}

type ServiceProxy struct {
	Name         string
	Config       config.ServiceConfig
	ReverseProxy *httputil.ReverseProxy
	HealthStatus bool
}

func NewGateway(cfg *config.Config, logger *zap.Logger) *Gateway {
	gateway := &Gateway{
		config:   cfg,
		logger:   logger,
		services: make(map[string]*ServiceProxy),
	}

	// 初始化每个服务的代理
	for name, serviceCfg := range cfg.Upstream.Services {
		serviceURL, err := url.Parse(serviceCfg.URL)
		if err != nil {
			logger.Error("解析服务URL失败", zap.String("service", name), zap.Error(err))
			continue
		}

		proxy := httputil.NewSingleHostReverseProxy(serviceURL)

		// 自定义Director函数
		// originalDirector := proxy.Director
		// proxy.Director = func(req *http.Request) {
		// 	originalDirector(req)
		// 	// 移除前缀路径
		// 	req.URL.Path = strings.TrimPrefix(req.URL.Path, serviceCfg.Prefix)
		// 	if req.URL.Path == "" {
		// 		req.URL.Path = "/"
		// 	}
		// 	req.Host = serviceURL.Host
		// }

		// 自定义错误处理
		proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			logger.Error("代理请求失败",
				zap.String("service", name),
				zap.String("url", r.URL.String()),
				zap.Error(err))

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			w.Write([]byte(fmt.Sprintf(`{
				"code": 502,
				"message": "服务暂时不可用: %s",
				"timestamp": "%s"
			}`, name, time.Now().Format(time.RFC3339))))
		}

		gateway.services[name] = &ServiceProxy{
			Name:         name,
			Config:       serviceCfg,
			ReverseProxy: proxy,
			HealthStatus: true,
		}
	}

	return gateway
}

// SetTracingMiddleware 设置追踪中间件
func (g *Gateway) SetTracingMiddleware(tracing *middleware.TracingMiddleware) {
	g.tracing = tracing
}

func (g *Gateway) ProxyHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		// 查找匹配的服务
		var targetService *ServiceProxy
		for _, service := range g.services {
			if strings.HasPrefix(path, service.Config.Prefix) {
				targetService = service
				break
			}
			// 使用,配置多个
			prefixes := strings.Split(service.Config.Prefix, ",")
			for _, prefix := range prefixes {
				if strings.HasPrefix(path, prefix) {
					targetService = service
					break
				}
			}
		}

		if targetService == nil {
			c.JSON(http.StatusNotFound, gin.H{
				"code":      404,
				"message":   "未找到对应的服务",
				"timestamp": time.Now().Format(time.RFC3339),
			})
			return
		}

		// 检查服务健康状态
		if !targetService.HealthStatus {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"code":      503,
				"message":   fmt.Sprintf("服务 %s 暂时不可用", targetService.Name),
				"timestamp": time.Now().Format(time.RFC3339),
			})
			return
		}

		// 创建代理请求的追踪跨度
		var span *sdk.Span
		var spanCtx context.Context
		if g.tracing != nil {
			span, spanCtx = g.tracing.StartSpanFromContext(c.Request.Context(), "proxy_request")
			if span != nil {
				defer span.Finish()

				// 设置代理相关的标签
				span.SetTag("proxy.service", targetService.Name)
				span.SetTag("proxy.target_url", targetService.Config.URL)
				span.SetTag("proxy.prefix", targetService.Config.Prefix)
				span.SetTag("proxy.timeout", targetService.Config.Timeout.String())
				span.SetTag("proxy.retry_count", targetService.Config.RetryCount)
				span.SetTag("proxy.health_status", targetService.HealthStatus)
				span.SetTag("proxy.request_path", path)
				span.SetTag("proxy.request_method", c.Request.Method)
				span.SetTag("proxy.client_ip", c.ClientIP())
				span.SetTag("proxy.user_agent", c.Request.UserAgent())
				span.SetTag("proxy.content_type", c.Request.Header.Get("Content-Type"))
				span.SetTag("proxy.content_length", c.Request.ContentLength)

				// 设置请求头信息（过滤敏感信息）
				if userID := c.GetHeader("X-User-ID"); userID != "" {
					span.SetTag("proxy.user.id", userID)
				}
				if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
					span.SetTag("proxy.request.id", requestID)
				}
				if authorization := c.GetHeader("Authorization"); authorization != "" {
					// 只记录Authorization头的前缀，避免记录完整的token
					if len(authorization) > 10 {
						span.SetTag("proxy.authorization", authorization[:10]+"...")
					} else {
						span.SetTag("proxy.authorization", authorization)
					}
				}

				// 设置网关服务信息
				span.SetTag("service.name", "github.com/flydf2/edu-plat/services/gateway-service")
				span.SetTag("service.type", "proxy")
				span.SetTag("gateway.proxy_id", generateProxyID())

				// 添加事件：代理开始
				span.AddEvent("proxy_started", map[string]interface{}{
					"timestamp":  time.Now().UnixNano(),
					"service":    targetService.Name,
					"path":       path,
					"method":     c.Request.Method,
					"client_ip":  c.ClientIP(),
					"target_url": targetService.Config.URL,
					"timeout":    targetService.Config.Timeout.String(),
				})

				// 记录代理开始日志
				g.logger.Info("开始代理请求追踪",
					zap.String("trace_id", span.GetTraceID()),
					zap.String("span_id", span.GetSpanID()),
					zap.String("service", targetService.Name),
					zap.String("path", path),
					zap.String("method", c.Request.Method),
					zap.String("target_url", targetService.Config.URL),
				)
			}
		}

		// 记录请求日志
		g.logger.Info("代理请求",
			zap.String("service", targetService.Name),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("remote_addr", c.ClientIP()),
		)

		// 复制请求体以便重试
		var bodyBytes []byte
		if c.Request.Body != nil {
			bodyBytes, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		// 设置超时
		ctx := c.Request.Context()
		if spanCtx != nil {
			ctx = spanCtx
		}

		if targetService.Config.Timeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, targetService.Config.Timeout)
			defer cancel()
			c.Request = c.Request.WithContext(ctx)
		}

		// 在代理请求之前添加traceId到请求头和响应头
		if span != nil {
			// 1. 添加到请求头，转发给下游服务
			c.Request.Header.Set("X-Trace-Id", span.GetTraceID())
			// 2. 添加到响应头，返回给客户端
			c.Header("X-Trace-Id", span.GetTraceID())
		}

		// 执行代理请求
		start := time.Now()
		targetService.ReverseProxy.ServeHTTP(c.Writer, c.Request)
		duration := time.Since(start)

		// 记录代理完成事件
		if span != nil {
			span.SetTag("proxy.duration_ms", duration.Milliseconds())
			span.SetTag("proxy.status_code", c.Writer.Status())
			span.SetTag("proxy.response_size", c.Writer.Size())
			span.SetTag("proxy.response_headers", c.Writer.Header())

			span.AddEvent("proxy_completed", map[string]interface{}{
				"timestamp":     time.Now().UnixNano(),
				"duration":      duration.Milliseconds(),
				"status":        c.Writer.Status(),
				"response_size": c.Writer.Size(),
			})

			// 记录代理完成日志
			g.logger.Info("代理请求追踪完成",
				zap.String("trace_id", span.GetTraceID()),
				zap.String("span_id", span.GetSpanID()),
				zap.String("service", targetService.Name),
				zap.String("method", c.Request.Method),
				zap.String("path", path),
				zap.Int("status", c.Writer.Status()),
				zap.Duration("duration", duration),
				zap.Int("response_size", c.Writer.Size()),
			)
		} else {
			// 记录代理完成日志（无追踪）
			g.logger.Info("代理请求完成",
				zap.String("service", targetService.Name),
				zap.String("method", c.Request.Method),
				zap.String("path", path),
				zap.Int("status", c.Writer.Status()),
				zap.Duration("duration", duration),
			)
		}
	}
}

// generateProxyID 生成代理请求ID
func generateProxyID() string {
	return fmt.Sprintf("proxy_%d_%s", time.Now().UnixNano(), utils.GenerateSpanID()[:8])
}

func (g *Gateway) HealthCheck() {
	// 检查配置是否有效，如果无效则使用默认值
	interval := g.config.HealthCheck.Interval
	if interval <= 0 {
		interval = 30 * time.Second
		g.logger.Warn("健康检查间隔配置无效，使用默认值30秒")
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		for name, service := range g.services {
			go g.checkServiceHealth(name, service)
		}
	}
}

func (g *Gateway) checkServiceHealth(name string, service *ServiceProxy) {
	if service.Config.HealthCheck == "" {
		return
	}

	// 检查超时配置是否有效
	timeout := g.config.HealthCheck.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	client := &http.Client{
		Timeout: timeout,
	}

	healthURL := service.Config.URL + service.Config.HealthCheck
	resp, err := client.Get(healthURL)

	if err != nil || resp.StatusCode != http.StatusOK {
		service.HealthStatus = false
		g.logger.Warn("服务健康检查失败",
			zap.String("service", name),
			zap.String("url", healthURL),
			zap.Error(err),
		)
	} else {
		service.HealthStatus = true
		g.logger.Debug("服务健康检查成功",
			zap.String("service", name),
		)
	}

	if resp != nil {
		resp.Body.Close()
	}
}

// GetServices 返回所有服务的状态
func (g *Gateway) GetServices() map[string]*ServiceProxy {
	return g.services
}
