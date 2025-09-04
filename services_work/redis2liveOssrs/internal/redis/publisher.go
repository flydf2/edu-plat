package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"redis2liveOssrs/internal/config"
	"redis2liveOssrs/internal/models"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// Publisher Redis发布者
type Publisher struct {
	client *redis.Client
	config *config.Config
	logger *zap.Logger
}

// NewPublisher 创建新的Redis发布者
func NewPublisher(cfg *config.Config, logger *zap.Logger) *Publisher {
	// 创建Redis客户端
	rdb := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password:     cfg.Redis.Password,
		DB:           cfg.Redis.DB,
		PoolSize:     cfg.Redis.PoolSize,
		MinIdleConns: cfg.Redis.MinIdleConns,
		MaxRetries:   cfg.Redis.MaxRetries,
		DialTimeout:  cfg.Redis.DialTimeout,
		ReadTimeout:  cfg.Redis.ReadTimeout,
		WriteTimeout: cfg.Redis.WriteTimeout,
	})

	return &Publisher{
		client: rdb,
		config: cfg,
		logger: logger,
	}
}

// PublishFrame 发布视频帧到Redis Stream
func (p *Publisher) PublishFrame(streamKey string, frame *models.VideoFrame) error {
	if !p.config.Stream.TestPublish.Enabled {
		return nil // 如果测试推送未启用，直接返回
	}

	ctx := context.Background()

	// 构建测试Stream Key
	testStreamKey := streamKey + p.config.Stream.TestPublish.KeySuffix

	// 将视频帧数据序列化为JSON
	frameData, err := json.Marshal(frame)
	if err != nil {
		p.logger.Error("Failed to marshal frame data",
			zap.String("stream_key", testStreamKey),
			zap.String("frame_id", frame.FrameID),
			zap.Error(err))
		return fmt.Errorf("failed to marshal frame data: %w", err)
	}

	// 发布到Redis Stream
	messageID, err := p.client.XAdd(ctx, &redis.XAddArgs{
		Stream: testStreamKey,
		MaxLen: p.config.Stream.MaxLen,
		Approx: true, // 使用近似长度，提高性能
		Values: map[string]interface{}{
			"frame_data": string(frameData),
			"timestamp":  frame.Timestamp.UnixNano(),
		},
	}).Result()

	if err != nil {
		p.logger.Error("Failed to publish frame to Redis Stream",
			zap.String("stream_key", testStreamKey),
			zap.String("frame_id", frame.FrameID),
			zap.Error(err))
		return fmt.Errorf("failed to publish frame to Redis Stream: %w", err)
	}

	p.logger.Debug("Frame published to Redis Stream",
		zap.String("stream_key", testStreamKey),
		zap.String("frame_id", frame.FrameID),
		zap.String("message_id", messageID),
		zap.Int("data_size", len(frameData)))

	return nil
}

// IsConnected 检查Redis连接状态
func (p *Publisher) IsConnected() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := p.client.Ping(ctx).Result()
	return err == nil
}

// Close 关闭发布者
func (p *Publisher) Close() error {
	p.logger.Info("Closing Redis publisher")

	if err := p.client.Close(); err != nil {
		p.logger.Error("Error closing Redis client", zap.Error(err))
		return err
	}

	p.logger.Info("Redis publisher closed successfully")
	return nil
}

// GetStreamInfo 获取Stream信息
func (p *Publisher) GetStreamInfo(streamKey string) (map[string]interface{}, error) {
	if !p.config.Stream.TestPublish.Enabled {
		return nil, fmt.Errorf("test publish not enabled")
	}

	ctx := context.Background()
	testStreamKey := streamKey + p.config.Stream.TestPublish.KeySuffix

	// 获取Stream信息
	info, err := p.client.XInfoStream(ctx, testStreamKey).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get stream info: %w", err)
	}

	return map[string]interface{}{
		"stream_key": testStreamKey,
		"length":     info.Length,
		"groups":     info.Groups,
		"first_id":   info.FirstEntry.ID,
		"last_id":    info.LastEntry.ID,
	}, nil
}
