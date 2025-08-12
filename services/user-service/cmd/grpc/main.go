package main

import (
	"fmt"
	"log"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/grpc"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("/System/Volumes/Data/webcode/service-edt-plat/services/user-service/configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 创建gRPC服务器
	server := grpc.NewServer()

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
