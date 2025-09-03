package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/edt-platform/service-edt-plat/services/task-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/di"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/task-service/pkg/database"
	"github.com/edt-platform/service-edt-plat/services/task-service/pkg/logger"
	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	conf, err := config.LoadConfig("./configs/config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 初始化数据库
	db, err := database.NewMySQLDB(conf.Database, conf.Log)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// 自动迁移
	// 迁移逻辑由 migration 文件处理

	// 创建依赖注入容器
	container := di.NewContainer(db)

	// 创建Gin引擎
	r := gin.Default()

	// 设置中间件
	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	authMiddleware := middleware.NewAuthMiddleware(&conf.JWT)

	// 初始化日志
	logger := logger.NewLogger(conf.Log.Level, conf.Log.Output)

	r.Use(middleware.LoggingMiddleware(logger))

	// 初始化追踪中间件
	tracingMiddleware := middleware.NewTracingMiddleware(conf.Tracing)

	// 添加追踪中间件
	if conf.Tracing.Enabled {
		r.Use(tracingMiddleware.Trace())
	}

	// 设置路由
	handler.SetupRoutes(r, authMiddleware, container.HealthHandler, container.TaskHandler, container.ApplicationHandler, container.InterviewHandler, container.LocationHandler, container.TransactionHandler)

	// 启动服务器
	srv := &http.Server{
		Addr:    ":" + conf.Server.Port,
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	log.Printf("Server started on port :%s", conf.Server.Port)

	// 等待中断信号优雅关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exiting")
}
