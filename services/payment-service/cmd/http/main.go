package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/middleware"
	paymentRepo "github.com/edt-platform/service-edt-plat/services/payment-service/internal/repository"
	paymentService "github.com/edt-platform/service-edt-plat/services/payment-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/payment-service/pkg/database"
	"github.com/edt-platform/service-edt-plat/services/payment-service/pkg/logger"
	"github.com/edt-platform/service-edt-plat/services/payment-service/remote/orderservice"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// 加载配置
	conf, err := config.LoadConfig("./configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化日志
	loggerInstance := logger.NewLogger(conf.Log.Level, conf.Log.Output)

	// 日志同步由logger包内部处理
	// 使用空的defer函数避免未使用的变量警告
	_ = loggerInstance

	// 初始化数据库
	db, err := database.NewMySQLDB(conf.Database)
	if err != nil {
		loggerInstance.Fatal("Failed to initialize database", zap.Error(err))
	}

	// 初始化Redis
	redisClient, err := database.NewRedisClient(conf.Redis)
	if err != nil {
		loggerInstance.Fatal("Failed to initialize Redis", zap.Error(err))
	}
	// 使用redisClient以避免未使用变量错误
	_ = redisClient

	// 初始化存储层
	paymentRepository := paymentRepo.NewSQLPaymentRepository(db)
	// 初始化三方服务
	orderservice.InitOrderServiceClient(conf.OrderServiceURL)
	// 初始化服务层
	paymentServiceInstance := paymentService.NewSQLPaymentService(paymentRepository, conf)

	// 初始化处理器
	paymentHandler := handler.NewPaymentHandler(paymentServiceInstance, loggerInstance)

	// JWT认证中间件
	authMiddleware := middleware.NewAuthMiddleware(&conf.JWT)

	// 设置路由
	router := gin.Default()
	
	// 初始化追踪中间件
	tracingMiddleware := middleware.NewTracingMiddleware(conf.Tracing)

	router.Use(gin.Recovery())
	router.Use(middleware.CorsMiddleware())
	router.Use(middleware.LoggingMiddleware(loggerInstance))
	
	// 添加追踪中间件
	if conf.Tracing.Enabled {
		router.Use(tracingMiddleware.Trace())
	}

	// 健康检查端点
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"timestamp": time.Now().Format(time.RFC3339),
			"version":   "1.0.0",
			"service":   "payment-service",
		})
	})

	// 注册路由
	paymentHandler.RegisterRoutes(router, authMiddleware)

	// 启动服务器
	srv := &http.Server{
		Addr:    ":" + strconv.Itoa(conf.Server.HTTPPort),
		Handler: router,
	}

	// 优雅关闭
	go func() {
		loggerInstance.Info("Starting HTTP server", zap.Int("port", conf.Server.HTTPPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			loggerInstance.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	loggerInstance.Info("Shutting down server...")

	// 创建一个5秒的超时上下文
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		loggerInstance.Fatal("Server forced to shutdown", zap.Error(err))
	}

	loggerInstance.Info("Server exiting")
}
