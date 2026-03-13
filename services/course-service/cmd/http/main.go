package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/middleware"
	courseRepo "github.com/edt-platform/service-edt-plat/services/course-service/internal/repository"
	courseService "github.com/edt-platform/service-edt-plat/services/course-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/course-service/pkg/database"
	"github.com/edt-platform/service-edt-plat/services/course-service/pkg/logger"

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

	// 运行数据库迁移
	// if err := migrations.RunMigrations(db); err != nil {
	// 	logger.Fatal("Failed to run database migrations", zap.Error(err))
	// }
	// if err := migrations.RunMigrationsScoreRecords(db); err != nil {
	// 	logger.Fatal("Failed to run score records migrations", zap.Error(err))
	// }
	// logger.Info("Database migrations completed successfully")

	// 初始化Redis
	redisClient, err := database.NewRedisClient(conf.Redis)
	if err != nil {
		logger.Fatal("Failed to initialize Redis", zap.Error(err))
	}
	// 使用redisClient以避免未使用变量错误
	_ = redisClient

	// 初始化存储层
	courseRepository := courseRepo.NewCourseRepository(db, *conf)
	categoryRepository := courseRepo.NewCategoryRepository(db)
	earningsRepository := courseRepo.NewEarningsRepository(db)

	// 初始化服务层
	courseServiceInstance := courseService.NewCourseService(courseRepository)
	categoryServiceInstance := courseService.NewCategoryService(categoryRepository)
	earningsServiceInstance := courseService.NewEarningsService(earningsRepository)

	// 初始化处理器
	courseHandler := handler.NewCourseHandler(courseServiceInstance)
	categoryHandler := handler.NewCategoryHandler(categoryServiceInstance)
	healthHandler := handler.NewHealthHandler()
	earningsHandler := handler.NewEarningsHandler(earningsServiceInstance)

	// 初始化追踪中间件
	tracingMiddleware := middleware.NewTracingMiddleware(conf.Tracing)

	// 设置路由
	router := gin.Default()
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
			"service":   "course-service",
		})
	})

	// JWT认证中间件
	authMiddleware := middleware.NewAuthMiddleware(&conf.JWT)
	// 注册路由
	healthHandler.RegisterRoutes(router.Group("/api/v1"))
	earningsHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)
	courseHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)
	categoryHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)

	// 启动服务器
	srv := &http.Server{
		Addr:    ":" + conf.Server.Port,
		Handler: router,
	}

	// 优雅关闭
	go func() {
		logger.Info("Starting HTTP server", zap.String("port", conf.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down server...")

	// 创建一个5秒的超时上下文
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exiting")
}
