package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/config"
	pb "github.com/edt-platform/service-edt-plat/services/payment-service/internal/grpc/proto"
	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/grpc/server"
	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/payment-service/pkg/logger"

	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
	"gorm.io/driver/mysql"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"go.uber.org/zap"
)

var configPath string

func init() {
	flag.StringVar(&configPath, "config", "configs/config.yaml", "配置文件路径")
}

func main() {
	flag.Parse()

	// 加载配置
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		// 创建临时logger用于初始化阶段的错误处理
		zapLogger := logger.NewLogger("error", "stderr")
		zapLogger.Fatal("Failed to load config", zap.Error(err))
	}

	// 初始化logger
	logger := logger.NewLogger(cfg.Log.Level, cfg.Log.Output)

	// 初始化数据库
	db, err := initDB(cfg)
	if err != nil {
		logger.Fatal("Failed to initialize database", zap.Error(err))
	}
	// 获取底层sql.DB对象并关闭
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	// 初始化Redis
	redisClient := initRedis(cfg)
	_ = redisClient // 使用redisClient变量

	// 初始化仓储层
	paymentRepo := repository.NewSQLPaymentRepository(db)

	// 初始化服务层
	paymentService := service.NewSQLPaymentService(paymentRepo, cfg)

	// 初始化gRPC服务器
	grpcServer := initGRPCServer(paymentService, cfg)

	// 启动服务
	startServer(grpcServer, cfg, logger)
}

func initDB(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Database.MySQL.Username,
		cfg.Database.MySQL.Password,
		cfg.Database.MySQL.Host,
		cfg.Database.MySQL.Port,
		cfg.Database.MySQL.Database,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	// 设置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}

func initRedis(cfg *config.Config) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := client.Ping(ctx).Result()
	if err != nil {
		// 创建临时logger用于初始化阶段的错误处理
		zapLogger := logger.NewLogger("error", "stderr")
		zapLogger.Fatal("Failed to connect to Redis", zap.Error(err))
	}

	return client
}

func initGRPCServer(paymentService service.PaymentService, cfg *config.Config) *grpc.Server {
	// 创建gRPC服务器
	s := grpc.NewServer()

	// 初始化logger
	log := logger.NewLogger(cfg.Log.Level, cfg.Log.Output)

	// 注册支付服务
	pb.RegisterPaymentServiceServer(s, server.NewPaymentServer(paymentService, log))

	// 注册健康检查服务
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(s, healthServer)
	healthServer.SetServingStatus("payment_service", grpc_health_v1.HealthCheckResponse_SERVING)

	// 注册反射服务，便于调试
	reflection.Register(s)

	return s
}

func startServer(grpcServer *grpc.Server, cfg *config.Config, log logger.Logger) {
	// 监听端口
	addr := fmt.Sprintf(":%d", cfg.Server.GRPCPort)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal("Failed to listen", zap.Error(err))
	}

	// 启动服务
	go func() {
		log.Info("Starting gRPC server on " + addr)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatal("Failed to serve", zap.Error(err))
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("Shutting down server...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	grpcServer.GracefulStop()

	<-ctx.Done()
	log.Info("Server exiting")
}