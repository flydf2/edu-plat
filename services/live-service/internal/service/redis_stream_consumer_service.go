package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// RedisStreamConsumerService Redis Stream消费者服务
// 从Redis Stream消费视频帧数据，并推送到SRS服务器
type RedisStreamConsumerService struct {
	redisClient  *redis.Client
	streamKey    string
	groupName    string
	consumerName string
	batchSize    int64
	blockTime    time.Duration

	// SRS推流提供者
	srsProvider ossrs.ProviderInterface

	// 控制
	ctx     context.Context
	cancel  context.CancelFunc
	running bool
	mutex   sync.RWMutex

	logger *zap.Logger

	// 统计信息
	stats map[string]interface{}
}

// RedisStreamFrame Redis Stream中的帧数据结构
type RedisStreamFrame struct {
	StreamKey string    `json:"stream_key"`
	FrameID   string    `json:"frame_id"`
	Timestamp time.Time `json:"timestamp"`
	Data      []byte    `json:"data"`
	Type      string    `json:"type"`  // video, audio, metadata
	Codec     string    `json:"codec"` // h264, aac, etc.
	Width     int       `json:"width,omitempty"`
	Height    int       `json:"height,omitempty"`
	FPS       float64   `json:"fps,omitempty"`
	Bitrate   int       `json:"bitrate,omitempty"`
}

// NewRedisStreamConsumerService 创建Redis Stream消费者服务
func NewRedisStreamConsumerService(
	redisClient *redis.Client,
	streamKey string,
	srsProvider ossrs.ProviderInterface,
	config map[string]interface{},
	logger *zap.Logger,
) *RedisStreamConsumerService {
	ctx, cancel := context.WithCancel(context.Background())

	service := &RedisStreamConsumerService{
		redisClient:  redisClient,
		streamKey:    fmt.Sprintf("goredis:stream:%s", streamKey),
		groupName:    "goredis_consumers",
		consumerName: "consumer_1",
		batchSize:    10,
		blockTime:    100 * time.Millisecond,
		srsProvider:  srsProvider,
		ctx:          ctx,
		cancel:       cancel,
		running:      false,
		logger:       logger,
		stats:        make(map[string]interface{}),
	}

	// 应用配置
	if config != nil {
		if groupName, ok := config["group_name"].(string); ok {
			service.groupName = groupName
		}
		if consumerName, ok := config["consumer_name"].(string); ok {
			service.consumerName = consumerName
		}
		if batchSize, ok := config["batch_size"].(int64); ok {
			service.batchSize = batchSize
		}
		if blockTime, ok := config["block_time"].(int); ok {
			service.blockTime = time.Duration(blockTime) * time.Millisecond
		}
	}

	return service
}

// Start 启动消费者服务
func (s *RedisStreamConsumerService) Start() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.running {
		return fmt.Errorf("consumer service already running")
	}

	s.logger.Info("Starting Redis Stream Consumer Service",
		zap.String("stream_key", s.streamKey),
		zap.String("group_name", s.groupName),
		zap.String("consumer_name", s.consumerName),
	)

	// 创建消费者组
	err := s.createConsumerGroup()
	if err != nil {
		s.logger.Error("Failed to create consumer group", zap.Error(err))
		return err
	}

	// 启动SRS推流
	if s.srsProvider != nil {
		err = s.srsProvider.Start()
		if err != nil {
			s.logger.Error("Failed to start SRS provider", zap.Error(err))
			return err
		}
	}

	s.running = true

	// 启动消费协程
	go s.consumeLoop()

	s.logger.Info("Redis Stream Consumer Service started successfully")
	return nil
}

// Stop 停止消费者服务
func (s *RedisStreamConsumerService) Stop() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.running {
		return nil
	}

	s.logger.Info("Stopping Redis Stream Consumer Service",
		zap.String("stream_key", s.streamKey),
	)

	// 取消上下文
	s.cancel()

	// 停止SRS推流
	if s.srsProvider != nil {
		err := s.srsProvider.Stop()
		if err != nil {
			s.logger.Error("Error stopping SRS provider", zap.Error(err))
		}
	}

	s.running = false

	// 重新创建上下文
	s.ctx, s.cancel = context.WithCancel(context.Background())

	s.logger.Info("Redis Stream Consumer Service stopped successfully")
	return nil
}

// IsRunning 检查服务是否运行中
func (s *RedisStreamConsumerService) IsRunning() bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.running
}

// GetStats 获取统计信息
func (s *RedisStreamConsumerService) GetStats() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	stats := make(map[string]interface{})
	for k, v := range s.stats {
		stats[k] = v
	}

	// 添加SRS提供者统计信息
	if s.srsProvider != nil {
		if srsStats := s.srsProvider.GetStats(); srsStats != nil {
			for k, v := range srsStats {
				stats["srs_"+k] = v
			}
		}
	}

	return stats
}

// Close 关闭服务
func (s *RedisStreamConsumerService) Close() error {
	s.logger.Info("Closing Redis Stream Consumer Service",
		zap.String("stream_key", s.streamKey),
	)

	// 停止服务
	if err := s.Stop(); err != nil {
		s.logger.Error("Error stopping service", zap.Error(err))
	}

	// 关闭SRS提供者
	if s.srsProvider != nil {
		err := s.srsProvider.Close()
		if err != nil {
			s.logger.Error("Error closing SRS provider", zap.Error(err))
		}
	}

	// 清理统计信息
	s.mutex.Lock()
	s.stats = make(map[string]interface{})
	s.mutex.Unlock()

	s.logger.Info("Redis Stream Consumer Service closed successfully")
	return nil
}

// createConsumerGroup 创建消费者组
func (s *RedisStreamConsumerService) createConsumerGroup() error {
	ctx := context.Background()

	// 检查Stream是否存在，不存在则创建
	exists, err := s.redisClient.Exists(ctx, s.streamKey).Result()
	if err != nil {
		return err
	}

	if exists == 0 {
		// 创建空的Stream
		_, err = s.redisClient.XAdd(ctx, &redis.XAddArgs{
			Stream: s.streamKey,
			Values: map[string]interface{}{
				"init": "true",
			},
		}).Result()
		if err != nil {
			return err
		}
	}

	// 创建消费者组
	err = s.redisClient.XGroupCreate(ctx, s.streamKey, s.groupName, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return err
	}

	return nil
}

// consumeLoop 消费循环
func (s *RedisStreamConsumerService) consumeLoop() {
	s.logger.Info("Starting Redis Stream consumption loop",
		zap.String("stream_key", s.streamKey),
		zap.String("group_name", s.groupName),
		zap.String("consumer_name", s.consumerName),
	)

	ticker := time.NewTicker(s.blockTime)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			s.logger.Info("Redis Stream consumption loop stopped")
			return
		case <-ticker.C:
			// 消费消息
			s.consumeMessages()
		}
	}
}

// consumeMessages 消费消息
func (s *RedisStreamConsumerService) consumeMessages() {
	ctx := context.Background()

	// 从消费者组读取消息
	streams, err := s.redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    s.groupName,
		Consumer: s.consumerName,
		Streams:  []string{s.streamKey, ">"},
		Count:    s.batchSize,
		Block:    s.blockTime,
	}).Result()

	if err != nil {
		if err == redis.Nil {
			return // 没有消息
		}
		s.logger.Error("Error reading from Redis Stream", zap.Error(err))
		return
	}

	for _, stream := range streams {
		for _, message := range stream.Messages {
			// 处理消息
			err := s.processMessage(message)
			if err != nil {
				s.logger.Error("Error processing message",
					zap.String("message_id", message.ID),
					zap.Error(err),
				)
				continue
			}

			// 确认消息已处理
			s.redisClient.XAck(ctx, s.streamKey, s.groupName, message.ID)

			// 更新统计信息
			s.mutex.Lock()
			if s.stats["messages_processed"] == nil {
				s.stats["messages_processed"] = 0
			}
			s.stats["messages_processed"] = s.stats["messages_processed"].(int) + 1
			s.stats["last_process_time"] = time.Now()
			s.mutex.Unlock()
		}
	}
}

// processMessage 处理消息
func (s *RedisStreamConsumerService) processMessage(message redis.XMessage) error {
	// 解析帧数据
	frameData, ok := message.Values["frame_data"].(string)
	if !ok {
		return fmt.Errorf("invalid frame data in message")
	}

	// 反序列化帧数据
	var redisFrame RedisStreamFrame
	err := json.Unmarshal([]byte(frameData), &redisFrame)
	if err != nil {
		return fmt.Errorf("failed to unmarshal frame data: %w", err)
	}

	// 转换为SRS帧格式
	srsFrame := &ossrs.StreamFrame{
		Type:      redisFrame.Type,
		Timestamp: redisFrame.Timestamp,
		Data:      redisFrame.Data,
		Size:      len(redisFrame.Data),
		Codec:     redisFrame.Codec,
		Width:     redisFrame.Width,
		Height:    redisFrame.Height,
		Bitrate:   redisFrame.Bitrate,
	}

	// 推送到SRS
	if s.srsProvider != nil {
		err = s.srsProvider.PushFrame(srsFrame)
		if err != nil {
			return fmt.Errorf("failed to push frame to SRS: %w", err)
		}

		// 更新统计信息
		s.mutex.Lock()
		if s.stats["frames_pushed_to_srs"] == nil {
			s.stats["frames_pushed_to_srs"] = 0
		}
		s.stats["frames_pushed_to_srs"] = s.stats["frames_pushed_to_srs"].(int) + 1
		s.stats["last_srs_push_time"] = time.Now()
		s.mutex.Unlock()
	}

	s.logger.Debug("Processed Redis Stream message",
		zap.String("message_id", message.ID),
		zap.String("frame_id", redisFrame.FrameID),
		zap.String("frame_type", redisFrame.Type),
		zap.Int("frame_size", len(redisFrame.Data)),
	)

	return nil
}

// GetStreamKey 获取流密钥
func (s *RedisStreamConsumerService) GetStreamKey() string {
	return s.streamKey
}

// GetGroupName 获取消费者组名称
func (s *RedisStreamConsumerService) GetGroupName() string {
	return s.groupName
}

// GetConsumerName 获取消费者名称
func (s *RedisStreamConsumerService) GetConsumerName() string {
	return s.consumerName
}
