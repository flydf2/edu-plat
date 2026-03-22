package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/flydf2/edu-plat/services/gateway-service/internal/config"
	"github.com/flydf2/edu-plat/services/gateway-service/internal/middleware"
	"github.com/flydf2/edu-plat/services/gateway-service/internal/proxy"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// 全局异常捕获
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("发生严重错误: %v\n", r)
			log.Fatalf("网关服务崩溃: %v", r)
		}
	}()

	fmt.Println("网关服务启动")
	// 加载配置
	cfg, err := config.LoadConfig("./configs/config.yaml")
	if err != nil {
		fmt.Println("网关服务启动失败")
		log.Fatalf("加载配置失败: %v", err)
	}
	fmt.Println(cfg)
	// 初始化日志
	logger := initLogger(cfg.Log.Level)
	defer func() {
		if err := logger.Sync(); err != nil {
			fmt.Printf("日志同步失败: %v\n", err)
		}
	}()
	fmt.Println("日志初始化完成")
	// 初始化追踪中间件
	tracingMiddleware, err := initTracingMiddleware(cfg, logger)
	if err != nil {
		logger.Fatal("初始化追踪中间件失败", zap.Error(err))
	}
	defer tracingMiddleware.Close()

	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)
	fmt.Println("Gin设置模式初始化完成")

	// 创建网关实例
	gateway := proxy.NewGateway(cfg, logger)
	fmt.Println("网关实例初始化完成")

	// 设置追踪中间件到网关
	gateway.SetTracingMiddleware(tracingMiddleware)

	// 启动健康检查
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("健康检查协程崩溃", zap.Any("error", r))
			}
		}()
		gateway.HealthCheck()
	}()
	fmt.Println("健康检查初始化完成")

	// 创建路由
	router := setupRouter(cfg, gateway, logger, tracingMiddleware)
	fmt.Println("路由初始化完成")

	// 创建HTTP服务器
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	fmt.Println("HTTP服务器初始化完成")

	// 启动服务器
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("服务器协程崩溃", zap.Any("error", r))
			}
		}()
		logger.Info("网关服务启动", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("服务器启动失败", zap.Error(err))
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("正在关闭服务器...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("服务器强制关闭", zap.Error(err))
	}

	logger.Info("服务器已关闭")
}

func setupRouter(cfg *config.Config, gateway *proxy.Gateway, logger *zap.Logger, tracingMiddleware *middleware.TracingMiddleware) *gin.Engine {
	router := gin.New()

	// 添加中间件
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CORSMiddleware(&cfg.CORS))

	// 添加追踪中间件（必须在其他中间件之前）
	if cfg.Tracing.Enabled {
		router.Use(tracingMiddleware.Trace())
		logger.Info("链路追踪中间件已启用",
			zap.String("service_name", cfg.Tracing.ServiceName),
			zap.String("trace_service", cfg.Tracing.TraceService),
		)
	}

	// JWT认证中间件
	// authMiddleware := middleware.NewAuthMiddleware(&cfg.JWT)
	// router.Use(authMiddleware.JWTAuth())

	// 健康检查端点
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"timestamp": time.Now().Format(time.RFC3339),
			"version":   "1.0.0",
		})
	})

	// 服务状态端点
	router.GET("/status", func(c *gin.Context) {
		services := make(map[string]interface{})
		for name, service := range gateway.GetServices() {
			services[name] = gin.H{
				"url":    service.Config.URL,
				"status": service.HealthStatus,
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"services":  services,
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	// 代理所有API请求
	router.Any("/api/*path", gateway.ProxyHandler())

	return router
}

func initLogger(level string) *zap.Logger {
	var config zap.Config

	if level == "debug" {
		config = zap.NewDevelopmentConfig()
	} else {
		config = zap.NewProductionConfig()
	}

	logger, err := config.Build()
	if err != nil {
		log.Fatalf("初始化日志失败: %v", err)
	}

	return logger
}

func initTracingMiddleware(cfg *config.Config, logger *zap.Logger) (*middleware.TracingMiddleware, error) {
	if !cfg.Tracing.Enabled {
		logger.Info("链路追踪已禁用")
		return middleware.NewTracingMiddleware(&middleware.TracingConfig{
			Enabled: false,
		}, logger)
	}

	// 解析批量超时时间
	batchTimeout, err := time.ParseDuration(cfg.Tracing.BatchTimeout)
	if err != nil {
		logger.Warn("解析批量超时时间失败，使用默认值",
			zap.String("batch_timeout", cfg.Tracing.BatchTimeout),
			zap.Error(err),
		)
		batchTimeout = 5 * time.Second
	}

	// 创建追踪配置
	tracingConfig := &middleware.TracingConfig{
		Enabled:      cfg.Tracing.Enabled,
		ServiceName:  cfg.Tracing.ServiceName,
		TraceService: cfg.Tracing.TraceService,
		SamplingRate: cfg.Tracing.SamplingRate,
		BatchSize:    cfg.Tracing.BatchSize,
		BatchTimeout: batchTimeout,
		EnableRetry:  cfg.Tracing.EnableRetry,
		JWTToken:     cfg.Tracing.JWTToken,
		Debug:        cfg.Tracing.Debug,
	}

	logger.Info("初始化链路追踪中间件",
		zap.String("service_name", tracingConfig.ServiceName),
		zap.String("trace_service", tracingConfig.TraceService),
		zap.Float64("sampling_rate", tracingConfig.SamplingRate),
		zap.Int("batch_size", tracingConfig.BatchSize),
		zap.Duration("batch_timeout", tracingConfig.BatchTimeout),
		zap.Bool("enable_retry", tracingConfig.EnableRetry),
		zap.Bool("debug", tracingConfig.Debug),
	)

	// 验证追踪服务连接
	if err := validateTraceServiceConnection(cfg.Tracing.TraceService, logger); err != nil {
		logger.Warn("追踪服务连接验证失败，但继续初始化",
			zap.String("trace_service", cfg.Tracing.TraceService),
			zap.Error(err),
		)
	}

	return middleware.NewTracingMiddleware(tracingConfig, logger)
}

// validateTraceServiceConnection 验证追踪服务连接
func validateTraceServiceConnection(traceServiceURL string, logger *zap.Logger) error {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Get(traceServiceURL + "/health")
	if err != nil {
		return fmt.Errorf("连接追踪服务失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("追踪服务健康检查失败，状态码: %d", resp.StatusCode)
	}

	logger.Info("追踪服务连接验证成功", zap.String("url", traceServiceURL))
	return nil
}
