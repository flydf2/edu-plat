package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs/channel"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func main() {
	// 创建日志记录器
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	// 创建Redis客户端
	redisClient := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	// 测试Redis连接
	ctx := context.Background()
	_, err := redisClient.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	logger.Info("Connected to Redis successfully")

	// 创建OSSRS配置
	ossrsConfig := ossrs.OSSRSConfig{
		ServerURL: "rtmp://localhost:1935",
		AppName:   "live",
		StreamKey: "test_stream",
		Timeout:   30,
	}

	// 创建Redis Stream Provider
	redisProvider := channel.NewRedisStreamProvider(
		"test_stream",
		ossrsConfig,
		redisClient,
		map[string]interface{}{
			"group_name":    "goredis_consumers",
			"consumer_name": "consumer_1",
			"max_len":       1000,
			"batch_size":    10,
			"block_time":    100,
		},
		logger,
	)

	// 初始化Provider
	err = redisProvider.Initialize(nil)
	if err != nil {
		log.Fatalf("Failed to initialize Redis Stream Provider: %v", err)
	}

	// 启动推流
	err = redisProvider.Start()
	if err != nil {
		log.Fatalf("Failed to start Redis Stream Provider: %v", err)
	}

	logger.Info("Redis Stream Provider started successfully")

	// 模拟推送视频帧数据
	go func() {
		for i := 0; i < 10; i++ {
			// 创建模拟的视频帧数据
			frame := &ossrs.StreamFrame{
				Type:      "video",
				Timestamp: time.Now(),
				Data:      []byte(fmt.Sprintf("video_frame_%d", i)),
				Size:      len(fmt.Sprintf("video_frame_%d", i)),
				Codec:     "h264",
				Width:     1920,
				Height:    1080,
				Bitrate:   2000000,
			}

			// 推送到Redis Stream
			err := redisProvider.PushFrame(frame)
			if err != nil {
				logger.Error("Failed to push frame", zap.Error(err))
			} else {
				logger.Info("Frame pushed successfully", zap.Int("frame_number", i))
			}

			time.Sleep(100 * time.Millisecond)
		}
	}()

	// 等待一段时间让数据推送完成
	time.Sleep(2 * time.Second)

	// 获取统计信息
	stats := redisProvider.GetStats()
	statsJSON, _ := json.MarshalIndent(stats, "", "  ")
	logger.Info("Provider statistics", zap.String("stats", string(statsJSON)))

	// 停止推流
	err = redisProvider.Stop()
	if err != nil {
		logger.Error("Failed to stop Redis Stream Provider", zap.Error(err))
	}

	// 关闭Provider
	err = redisProvider.Close()
	if err != nil {
		logger.Error("Failed to close Redis Stream Provider", zap.Error(err))
	}

	logger.Info("Redis Stream Provider stopped and closed successfully")

	// 演示消费者服务
	demonstrateConsumerService(redisClient, logger)
}

// demonstrateConsumerService 演示消费者服务的使用
func demonstrateConsumerService(redisClient *redis.Client, logger *zap.Logger) {
	logger.Info("Demonstrating Redis Stream Consumer Service")

	// 创建OSSRS配置
	ossrsConfig := ossrs.OSSRSConfig{
		ServerURL: "rtmp://localhost:1935",
		AppName:   "live",
		StreamKey: "test_stream",
		Timeout:   30,
	}

	// 创建一个简单的SRS Provider（这里使用RTMP Provider作为示例）
	srsProvider := channel.NewRTMPProvider("test_stream", ossrsConfig, logger)

	// 创建Redis Stream消费者服务
	consumerService := service.NewRedisStreamConsumerService(
		redisClient,
		"test_stream",
		srsProvider,
		map[string]interface{}{
			"group_name":    "goredis_consumers",
			"consumer_name": "consumer_2",
			"batch_size":    5,
			"block_time":    50,
		},
		logger,
	)

	// 启动消费者服务
	err := consumerService.Start()
	if err != nil {
		logger.Error("Failed to start consumer service", zap.Error(err))
		return
	}

	logger.Info("Consumer service started successfully")

	// 等待一段时间让消费者处理消息
	time.Sleep(3 * time.Second)

	// 获取统计信息
	stats := consumerService.GetStats()
	statsJSON, _ := json.MarshalIndent(stats, "", "  ")
	logger.Info("Consumer service statistics", zap.String("stats", string(statsJSON)))

	// 停止消费者服务
	err = consumerService.Stop()
	if err != nil {
		logger.Error("Failed to stop consumer service", zap.Error(err))
	}

	// 关闭消费者服务
	err = consumerService.Close()
	if err != nil {
		logger.Error("Failed to close consumer service", zap.Error(err))
	}

	logger.Info("Consumer service stopped and closed successfully")
}
