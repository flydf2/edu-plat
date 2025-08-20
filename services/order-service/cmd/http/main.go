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

	"github.com/edt-platform/service-edt-plat/services/order-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/middleware"
	orderRepo "github.com/edt-platform/service-edt-plat/services/order-service/internal/repository"
	orderService "github.com/edt-platform/service-edt-plat/services/order-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/order-service/pkg/database"
	"github.com/edt-platform/service-edt-plat/services/order-service/pkg/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// 加载配置
	conf, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化日志
	logger, err := logger.NewLogger(conf.Log.Level, conf.Log.Output)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}

	// 初始化数据库
	db, err := database.NewMySQLDB(conf.Database)
	if err != nil {
		logger.Fatal("Failed to initialize database", zap.Error(err))
	}

	// 初始化Redis
	redisClient, err := database.NewRedisClient(conf.Redis)
	if err != nil {
		logger.Fatal("Failed to initialize Redis", zap.Error(err))
	}

	// 初始化存储层
	orderRepository := orderRepo.NewOrderRepository(db)
	orderItemRepository := orderRepo.NewOrderItemRepository(db)
	refundRepository := orderRepo.NewSQLRefundRepository(db)

	// 初始化服务层
	orderServiceInstance := orderService.NewOrderService(orderRepository, orderItemRepository, refundRepository, redisClient, conf, logger)

	// 初始化处理器
	orderHandler := handler.NewOrderHandler(orderServiceInstance, logger)

	// JWT认证中间件
	authMiddleware := middleware.NewAuthMiddleware(&conf.JWT)

	// 设置路由
	router := gin.Default()
	
	// 初始化追踪中间件
	tracingMiddleware := middleware.NewTracingMiddleware(conf.Tracing)

	router.Use(gin.Recovery())
	router.Use(middleware.CorsMiddleware())
	router.Use(middleware.LoggingMiddleware(logger))
	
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
			"service":   "order-service",
		})
	})

	// 公开路由
	public := router.Group("/api/v1/orders")
	{
		public.GET("/:id", orderHandler.GetOrder)
	}

	// 支付回调路由
	callback := router.Group("/api/v1/orders/payment/callback")
	{
		callback.POST("", orderHandler.HandlePaymentCallback)
	}

	// 受保护路由
	protected := router.Group("/api/v1/orders")
	protected.Use(authMiddleware.JWTAuth())
	{
		protected.POST("", orderHandler.CreateOrder)
		protected.GET("", orderHandler.GetUserOrders)
		protected.PUT("/:id/cancel", orderHandler.CancelOrder)
		protected.PUT("/:id/confirm", orderHandler.ConfirmOrder)
		protected.PUT("/:id/complete", orderHandler.CompleteOrder)
		protected.POST("/:id/refund", orderHandler.ApplyRefund)
	}

	// 启动服务器
	srv := &http.Server{
		Addr:    ":" + strconv.Itoa(conf.Server.HTTPPort),
		Handler: router,
	}

	// 优雅关闭
	go func() {
		logger.Info("Starting HTTP server", zap.Int("port", conf.Server.HTTPPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// 等待中断信号以优雅地关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exiting")
}
