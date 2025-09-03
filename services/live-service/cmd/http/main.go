package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/di"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/live-service/pkg/database"
	"github.com/edt-platform/service-edt-plat/services/live-service/pkg/logger"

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
	logger := logger.NewLogger(conf.Log.Level, conf.Log.Output)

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
	// 使用redisClient以避免未使用变量错误
	_ = redisClient

	// 创建直播服务依赖注入
	liveDI := di.NewLiveDI(db, conf)

	// 设置Gin模式
	gin.SetMode(conf.Server.Mode)

	// 创建路由
	router := gin.Default()

	// 初始化追踪中间件
	tracingMiddleware := middleware.NewTracingMiddleware(conf.Tracing)

	// 注册全局中间件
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
			"service":   "live-service",
		})
	})

	// JWT认证中间件
	authMiddleware := middleware.NewAuthMiddleware(&conf.JWT)

	// 注册API路由
	apiV1 := router.Group("/api/v1/live")
	{
		// 健康检查
		liveDI.HealthHandler.RegisterRoutes(apiV1)

		// 直播间相关路由
		liveDI.LiveRoomHandler.RegisterRoutes(apiV1, authMiddleware)

		// 观看相关路由
		liveDI.LiveViewerHandler.RegisterRoutes(apiV1, authMiddleware)

		// 聊天相关路由
		liveDI.LiveChatHandler.RegisterRoutes(apiV1, authMiddleware)

		// 推流相关路由
		liveDI.PublishHandler.RegisterRoutes(apiV1, authMiddleware)

		// SRS认证回调路由
		liveDI.AuthHandler.RegisterRoutes(apiV1)

		// WebSocket路由
		liveDI.WebSocketHandler.RegisterRoutes(apiV1)

	}
	apiV2 := router.Group("/api/v2/live")
	{
		// WebSocket v2路由
		liveDI.WebSocketV2Handler.RegisterRoutes(apiV2)
	}
	apiSRS := router.Group("/api/v1/live/srs")
	{
		// SRS推流回调路由
		liveDI.SRSCallbackHandler.RegisterRoutes(apiSRS)
	}

	// 播放相关路由
	apiPlayback := router.Group("/api/v1/live")
	{
		// 视频播放路由
		liveDI.PlaybackHandler.RegisterRoutes(apiPlayback)
	}

	// 启动HTTP服务器
	srv := &http.Server{
		Addr:    ":" + conf.Server.Port,
		Handler: router,
	}

	// 优雅关闭
	go func() {
		logger.Info("Starting Live Service HTTP server", zap.String("port", conf.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down Live Service server...")

	// 创建一个5秒的超时上下文
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 关闭追踪中间件
	if tracingMiddleware != nil {
		tracingMiddleware.Close()
	}

	// 关闭WebSocket连接
	liveDI.WebSocketHandler.Close()

	// 关闭WebSocket v2连接
	liveDI.WebSocketV2Handler.Close()

	// 关闭HTTP服务器
	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Live Service server forced to shutdown", zap.Error(err))
	}

	logger.Info("Live Service server exiting")
}
