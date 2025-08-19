package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/edt-platform/service-edt-plat/services/order-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/grpc"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/grpc/server"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/service"
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)}

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 设置命令行参数
	port := flag.Int("port", 50051, "gRPC server port")
	flag.Parse()

	// 创建数据库连接
	mysqlConfig := cfg.Database.Mysql
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		mysqlConfig.Username,
		mysqlConfig.Password,
		mysqlConfig.Host,
		mysqlConfig.Port,
		mysqlConfig.Database,
		mysqlConfig.Charset,
	)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 设置连接池
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get database instance: %v", err)
	}
	sqlDB.SetMaxIdleConns(mysqlConfig.MaxIdleConns)
	sqlDB.SetMaxOpenConns(mysqlConfig.MaxOpenConns)

	// 初始化Redis客户端
	redisClient := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// 初始化日志
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	// 初始化仓储层
	orderRepo := repository.NewOrderRepository(db)
	orderItemRepo := repository.NewOrderItemRepository(db)
	refundRepo := repository.NewRefundRepository(db)

	// 初始化服务层
	orderService := service.NewOrderService(orderRepo, orderItemRepo, refundRepo, redisClient, cfg, logger)

	// 初始化gRPC服务
	orderServer := grpc.NewOrderServer(orderService, logger)

	// 创建gRPC服务器
	s := grpc.NewServer()

	// 注册服务
	server.RegisterOrderServiceServer(s, orderServer)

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
		logger.Info("Starting gRPC server", zap.String("address", addr))
		if err := s.Serve(lis); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down gRPC server...")
	s.GracefulStop()
	logger.Info("gRPC server exited")
}