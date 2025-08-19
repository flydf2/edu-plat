package main

import (
	"fmt"
	"log"
	"net"
	"strconv"
	"time"

	"github.com/edt-platform/service-edt-plat/services/auth-service/internal/config"
	pb "github.com/edt-platform/service-edt-plat/services/auth-service/internal/grpc"
	"github.com/edt-platform/service-edt-plat/services/auth-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/auth-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/auth-service/pkg/database"
	grpcLib "google.golang.org/grpc"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("./configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化数据库
	db, err := database.NewMySQLDB(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 初始化Redis
	redisClient, err := database.NewRedisClient(cfg.Redis)
	if err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}

	// 初始化存储层
	authRepository := repository.NewAuthRepository(db, redisClient)

	// 初始化服务层
	// 解析JWT过期时间
	accessTokenExpiry, err := time.ParseDuration(cfg.JWT.AccessTokenTTL)
	if err != nil {
		log.Fatalf("Failed to parse access token expiry: %v", err)
	}
	refreshTokenExpiry, err := time.ParseDuration(cfg.JWT.RefreshTokenTTL)
	if err != nil {
		log.Fatalf("Failed to parse refresh token expiry: %v", err)
	}

	// 初始化服务层
	authService := service.NewAuthService(authRepository, cfg.JWT.Secret, accessTokenExpiry, refreshTokenExpiry)

	// 创建gRPC服务器实现
	grpcServer := pb.NewServer(authService)

	// 启动gRPC服务器
	grpcPort, err := strconv.Atoi(cfg.Server.GRPCPort)
	if err != nil {
		log.Fatalf("Failed to parse gRPC port: %v", err)
	}
	grpcAddr := fmt.Sprintf(":%d", grpcPort)
	listener, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	log.Printf("Starting gRPC server on %s", grpcAddr)

	// 创建gRPC服务器
	s := grpcLib.NewServer()

	// 注册服务
	pb.RegisterAuthServiceServer(s, grpcServer)

	// 启动服务
	if err := s.Serve(listener); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
