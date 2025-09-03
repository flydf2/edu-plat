package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/config"
	grpc_impl "github.com/edt-platform/service-edt-plat/services/course-service/internal/grpc"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/grpc/server"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// 加载配置
	cfg, err := config.Load("../../configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 设置命令行参数
	port := flag.Int("port", cfg.GRPC.Port, "gRPC server port")
	flag.Parse()

	// 创建数据库连接
	db, err := repository.NewDBConnection(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// 初始化仓储层
	courseRepo := repository.NewCourseRepository(db)
	chapterRepo := repository.NewChapterRepository(db)
	lessonRepo := repository.NewLessonRepository(db)
	enrollmentRepo := repository.NewEnrollmentRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)

	// 初始化服务层
	courseService := service.NewCourseService(courseRepo, chapterRepo, lessonRepo, enrollmentRepo, categoryRepo)

	// 初始化gRPC服务
	courseServer := grpc_impl.NewCourseServer(courseService)

	// 创建gRPC服务器
	s := grpc.NewServer()

	// 注册服务
	server.RegisterCourseServiceServer(s, courseServer)

	// 启用反射服务，便于调试
	reflection.Register(s)

	// 设置监听
	addr := fmt.Sprintf(":%d", *port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// 启动服务器
	go func() {
		log.Printf("Starting gRPC server on %s", addr)
		if err := s.Serve(lis); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down gRPC server...")
	s.GracefulStop()
	log.Println("gRPC server exited")
}
