package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/edt-platform/service-edt-plat/services/news-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/news-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/news-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/news-service/internal/migrations"
	"github.com/edt-platform/service-edt-plat/services/news-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/news-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/news-service/pkg/database"
	"github.com/edt-platform/service-edt-plat/services/news-service/pkg/logger"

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
	if err := migrations.RunMigrations(db); err != nil {
		logger.Fatal("Failed to run database migrations", zap.Error(err))
	}
	logger.Info("Database migrations completed successfully")

	// 初始化Redis
	redisClient, err := database.NewRedisClient(conf.Redis)
	if err != nil {
		logger.Fatal("Failed to initialize Redis", zap.Error(err))
	}
	// 使用redisClient以避免未使用变量错误
	_ = redisClient

	healthHandler := handler.NewHealthHandler()

	// 创建分类存储库
	categoryRepo := repository.NewCategoryRepository(db)

	// 创建标签存储库
	tagRepo := repository.NewTagRepository(db)

	// 创建新闻存储库
	newsArticleRepo := repository.NewNewsRepository(db)

	// 创建分类服务
	categoryService := service.NewCategoryService(categoryRepo)

	// 创建新闻服务
	newsArticleService := service.NewNewsService(newsArticleRepo, categoryRepo, tagRepo)

	// 创建标签服务
	tagService := service.NewTagService(tagRepo)

	// 创建分类处理器
	categoryHandler := handler.NewCategoryHandler(categoryService)

	// 创建标签处理器
	tagHandler := handler.NewTagHandler(tagService)

	// 创建新闻文章处理器
	newsArticleHandler := handler.NewNewsArticleHandler(newsArticleService)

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
			"timestamp": time.Now().Format(time.RFC3339),
			"version":   "1.0.0",
			"service":   "news-service",
		})
	})

	// 由于使用URL存储文件，移除文件存储目录相关配置

	// 创建JWT认证中间件
	authMiddleware := middleware.NewAuthMiddleware(&conf.JWT)

	// 注册路由
	healthHandler.RegisterRoutes(router.Group("/api/v1"))
	categoryHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)
	tagHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)
	newsArticleHandler.RegisterRoutes(router.Group("/api/v1"), authMiddleware)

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
