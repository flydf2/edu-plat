package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/router"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/user-service/pkg/database"
	"github.com/edt-platform/service-edt-plat/services/user-service/pkg/logger"
	"github.com/edt-platform/service-edt-plat/services/user-service/pkg/redis"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		logger.Fatal("Failed to load configuration: %v", err)
	}

	// 初始化日志
	logger.InitLogger(cfg.Log.Level, cfg.Log.Format, cfg.Log.Output)

	// 初始化数据库
	db, err := database.InitMySQL(cfg.Database)
	if err != nil {
		logger.Fatal("Failed to initialize database: %v", err)
	}
	defer database.Close(db)

	// 初始化Redis
	redisClient, err := redis.InitRedis(cfg.Redis)
	if err != nil {
		logger.Fatal("Failed to initialize Redis: %v", err)
	}
	defer redis.Close(redisClient)

	// 初始化仓库
	userRepo := repository.NewUserRepository(db)
	teacherRepo := repository.NewTeacherRepository(db)
	studentRepo := repository.NewStudentRepository(db)

	// 初始化服务
	userService := service.NewUserService(cfg, userRepo, teacherRepo, studentRepo, redisClient)
	teacherService := service.NewTeacherService(teacherRepo, userRepo)
	studentService := service.NewStudentService(studentRepo, userRepo)

	// 初始化追踪中间件
	tracingMiddleware := middleware.NewTracingMiddleware(cfg.Tracing)

	// 初始化路由
	r := router.InitRouter(cfg, userService, teacherService, studentService)

	// 添加追踪中间件
	if cfg.Tracing.Enabled {
		r.Use(tracingMiddleware.Trace())
	}

	// 启动服务器
	go func() {
		addr := fmt.Sprintf(":%d", cfg.Server.HTTPPort)
		logger.Info("Starting HTTP server on %s", addr)
		if err := r.Run(addr); err != nil {
			logger.Fatal("Failed to start HTTP server: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down server...")
}
