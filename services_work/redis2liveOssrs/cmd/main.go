package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"redis2liveOssrs/internal/api"
	"redis2liveOssrs/internal/config"
	"redis2liveOssrs/internal/logger"
	"redis2liveOssrs/internal/service"

	"go.uber.org/zap"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 创建日志器
	log, err := logger.NewLogger(logger.Config{
		Level:      cfg.Log.Level,
		Format:     cfg.Log.Format,
		Output:     cfg.Log.Output,
		FilePath:   cfg.Log.FilePath,
		MaxSize:    cfg.Log.MaxSize,
		MaxBackups: cfg.Log.MaxBackups,
		MaxAge:     cfg.Log.MaxAge,
	})
	if err != nil {
		fmt.Printf("Failed to create logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	log.Info("Starting Redis2LiveOssrs service",
		zap.String("version", "1.0.0"),
		zap.String("config_file", "configs/config.yaml"),
	)

	// 创建流服务
	streamService := service.NewStreamService(cfg, log)

	// 创建API服务器
	apiServer := api.NewServer(cfg, log, streamService)

	// 创建上下文用于优雅关闭
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 启动服务
	if err := startServices(ctx, streamService, apiServer, log); err != nil {
		log.Error("Failed to start services", zap.Error(err))
		os.Exit(1)
	}

	// 等待中断信号
	waitForShutdown(ctx, streamService, apiServer, log)
}

// startServices 启动所有服务
func startServices(ctx context.Context, streamService *service.StreamService, apiServer *api.Server, log *zap.Logger) error {
	log.Info("Starting services...")

	// 启动流服务
	if err := streamService.Start(); err != nil {
		return fmt.Errorf("failed to start stream service: %w", err)
	}
	log.Info("Stream service started successfully")

	// 启动API服务器
	go func() {
		if err := apiServer.Start(); err != nil {
			log.Error("Failed to start API server", zap.Error(err))
		}
	}()
	log.Info("API server started successfully")

	// 等待一下确保服务启动
	time.Sleep(1 * time.Second)

	return nil
}

// waitForShutdown 等待关闭信号
func waitForShutdown(ctx context.Context, streamService *service.StreamService, apiServer *api.Server, log *zap.Logger) {
	// 创建信号通道
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 等待信号
	sig := <-sigChan
	log.Info("Received shutdown signal", zap.String("signal", sig.String()))

	// 创建关闭上下文，30秒超时
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// 启动关闭协程
	done := make(chan struct{})
	go func() {
		defer close(done)

		log.Info("Shutting down services...")

		// 停止流服务
		if err := streamService.Stop(); err != nil {
			log.Error("Error stopping stream service", zap.Error(err))
		} else {
			log.Info("Stream service stopped successfully")
		}

		// 停止API服务器
		if err := apiServer.Stop(); err != nil {
			log.Error("Error stopping API server", zap.Error(err))
		} else {
			log.Info("API server stopped successfully")
		}

		// 关闭流服务
		if err := streamService.Close(); err != nil {
			log.Error("Error closing stream service", zap.Error(err))
		} else {
			log.Info("Stream service closed successfully")
		}
	}()

	// 等待关闭完成或超时
	select {
	case <-done:
		log.Info("All services shut down successfully")
	case <-shutdownCtx.Done():
		log.Error("Shutdown timeout exceeded, forcing exit")
	}

	log.Info("Redis2LiveOssrs service stopped")
}
