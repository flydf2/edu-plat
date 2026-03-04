package main

import (
	"fmt"
	"log"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/grpc"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/user-service/pkg/database"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("/System/Volumes/Data/webcode/service-edt-plat/services/user-service/configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化数据库连接
	db, err := database.InitMySQL(cfg.Database.MySQL)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 创建仓库实例
	studentRepo := repository.NewStudentRepository(db)
	userRepo := repository.NewUserRepository(db)

	// 创建服务实例
	studentService := service.NewStudentService(studentRepo, userRepo)

	// 创建gRPC服务器
	server := grpc.NewServer(studentService)

	// 启动服务器
	grpcAddr := fmt.Sprintf(":%d", cfg.Server.GRPCPort)
	if grpcAddr == ":0" {
		grpcAddr = ":50051"
	}

	log.Printf("Starting gRPC server on %s", grpcAddr)
	if err := grpc.StartServer(server, grpcAddr); err != nil {
		log.Fatalf("Failed to start gRPC server: %v", err)
	}
}
