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

	"github.com/edt-platform/service-edt-plat/services/auth-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/auth-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/auth-service/internal/middleware"
	authRepo "github.com/edt-platform/service-edt-plat/services/auth-service/internal/repository"
	authService "github.com/edt-platform/service-edt-plat/services/auth-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/auth-service/pkg/database"
	"github.com/edt-platform/service-edt-plat/services/auth-service/pkg/logger"
	"github.com/edt-platform/service-edt-plat/services/auth-service/remote/userservice"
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
	logger := logger.NewLogger(conf.Logging.Level, conf.Logging.Output)
	// 添加版权信息
	fmt.Println(" -----------------------------------------")
	fmt.Println(" -------------- server start -------------")
	fmt.Println(" Auth Service Copyright (c) 2024 EDT Platform https://edu.eluup.com/")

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
	authRepository := authRepo.NewAuthRepository(db, redisClient)

	// 初始化服务层
	// 解析JWT过期时间
	accessTokenExpiry, err := time.ParseDuration(conf.JWT.AccessTokenTTL)
	if err != nil {
		logger.Fatal("Failed to parse access token expiry", zap.Error(err))
	}
	refreshTokenExpiry, err := time.ParseDuration(conf.JWT.RefreshTokenTTL)
	if err != nil {
		logger.Fatal("Failed to parse refresh token expiry", zap.Error(err))
	}
	// 初始化远程服务
	userservice.InitServiceClient(conf.UserServiceURL)
	// 初始化服务层
	authServiceInstance := authService.NewAuthService(authRepository, conf.JWT.Secret, accessTokenExpiry, refreshTokenExpiry)

	// 初始化处理器
	authHandler := handler.NewAuthHandler(authServiceInstance)

	// 设置路由
	router := gin.Default()
	router.Use(gin.Recovery())
	router.Use(middleware.CorsMiddleware())
	router.Use(middleware.LoggingMiddleware(logger))

	// 初始化追踪中间件
	tracingMiddleware := middleware.NewTracingMiddleware(conf.Tracing)

	// 添加追踪中间件
	if conf.Tracing.Enabled {
		router.Use(tracingMiddleware.Trace())
	}

	// 健康检查端点
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"timestamp": time.Now().Unix(),
			"version":   "1.0.0",
		})
	})

	// 公开路由
	public := router.Group("/api/v1/auth")
	{
		public.POST("/login", authHandler.Login)
		public.POST("/refresh", authHandler.RefreshToken)
		public.POST("/logout", authHandler.Logout)
		public.GET("/captcha", authHandler.GenerateCaptcha)
		public.POST("/verify-captcha", authHandler.VerifyCaptcha)

	}

	// 受保护路由
	protected := router.Group("/api/v1/auth")
	protected.Use(middleware.AuthMiddleware(authServiceInstance, logger))
	{
		protected.GET("/validate", authHandler.ValidateToken)
	}

	// 启动服务器
	srv := &http.Server{
		Addr:    ":" + conf.Server.Port,
		Handler: router,
	}

	// 优雅关闭
	go func() {
		logger.Info("Starting HTTP server", zap.String("port", conf.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start HTTP server", zap.Error(err))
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
