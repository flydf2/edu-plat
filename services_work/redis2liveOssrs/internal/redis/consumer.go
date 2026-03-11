package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"redis2liveOssrs/internal/config"
	"redis2liveOssrs/internal/models"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// Consumer Redis消费者
type Consumer struct {
	client       *redis.Client
	config       *config.Config
	logger       *zap.Logger
	streamKey    string
	groupName    string
	consumerName string
	batchSize    int64
	blockTime    time.Duration

	// 状态管理
	ctx    context.Context
	cancel context.CancelFunc
	mutex  sync.RWMutex
	status string

	// 统计信息
	stats *models.ConsumerStats

	// 消息处理回调
	messageHandler func(*models.VideoFrame) error

	// 流格式信息缓存
	formatCache     map[string]*models.LiveRoomStreamFormat
	formatCacheTime map[string]time.Time
	formatCacheTTL  time.Duration
}

// NewConsumer 创建新的Redis消费者
func NewConsumer(cfg *config.Config, logger *zap.Logger) *Consumer {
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

	ctx, cancel := context.WithCancel(context.Background())

	return &Consumer{
		client:       rdb,
		config:       cfg,
		logger:       logger,
		streamKey:    "goredis:stream", // 默认stream key
		groupName:    cfg.Stream.GroupName,
		consumerName: cfg.Stream.ConsumerName,
		batchSize:    cfg.Stream.BatchSize,
		blockTime:    cfg.Stream.BlockTime,
		ctx:          ctx,
		cancel:       cancel,
		status:       "stopped",
		stats: &models.ConsumerStats{
			StartTime: time.Now(),
		},
		formatCache:     make(map[string]*models.LiveRoomStreamFormat),
		formatCacheTime: make(map[string]time.Time),
		formatCacheTTL:  5 * time.Minute, // 缓存5分钟
	}
}

// SetStreamKey 设置要消费的stream key
func (c *Consumer) SetStreamKey(streamKey string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.streamKey = fmt.Sprintf("goredis:stream:%s", streamKey)
}

// SetMessageHandler 设置消息处理回调
func (c *Consumer) SetMessageHandler(handler func(*models.VideoFrame) error) {
	c.messageHandler = handler
}

// Start 开始消费
func (c *Consumer) Start() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.status == "running" {
		return fmt.Errorf("consumer already running")
	}

	c.logger.Info("Starting Redis consumer",
		zap.String("stream_key", c.streamKey),
		zap.String("group_name", c.groupName),
		zap.String("consumer_name", c.consumerName),
	)

	c.status = "running"

	// 启动消费协程
	go c.consume()

	c.logger.Info("Redis consumer started successfully")
	return nil
}

// Stop 停止消费
func (c *Consumer) Stop() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.status == "stopped" {
		return nil
	}

	c.logger.Info("Stopping Redis consumer")

	c.cancel()
	c.status = "stopped"

	c.logger.Info("Redis consumer stopped successfully")
	return nil
}

// GetStatus 获取状态
func (c *Consumer) GetStatus() string {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return c.status
}

// GetStats 获取统计信息
func (c *Consumer) GetStats() *models.ConsumerStats {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	stats := *c.stats
	stats.Uptime = time.Since(c.stats.StartTime).String()
	return &stats
}

// IsConnected 检查Redis连接状态
func (c *Consumer) IsConnected() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := c.client.Ping(ctx).Result()
	return err == nil
}

// Close 关闭消费者
func (c *Consumer) Close() error {
	c.logger.Info("Closing Redis consumer")

	if err := c.Stop(); err != nil {
		c.logger.Error("Error stopping consumer", zap.Error(err))
	}

	if err := c.client.Close(); err != nil {
		c.logger.Error("Error closing Redis client", zap.Error(err))
		return err
	}

	c.logger.Info("Redis consumer closed successfully")
	return nil
}

// createConsumerGroup 创建消费者组
func (c *Consumer) createConsumerGroup() error {
	ctx := context.Background()

	// 检查Stream是否存在，不存在则创建
	exists, err := c.client.Exists(ctx, c.streamKey).Result()
	if err != nil {
		return err
	}

	if exists == 0 {
		// 创建空的Stream
		_, err = c.client.XAdd(ctx, &redis.XAddArgs{
			Stream: c.streamKey,
			Values: map[string]interface{}{
				"init": "true",
			},
		}).Result()
		if err != nil {
			return err
		}
	}

	// 创建消费者组
	err = c.client.XGroupCreate(ctx, c.streamKey, c.groupName, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return err
	}

	return nil
}

// CreateStream 创建Redis Stream
func (c *Consumer) CreateStream() error {
	ctx := context.Background()

	// 检查Stream是否存在
	exists, err := c.client.Exists(ctx, c.streamKey).Result()
	if err != nil {
		return err
	}

	if exists == 0 {
		// 创建空的Stream
		_, err = c.client.XAdd(ctx, &redis.XAddArgs{
			Stream: c.streamKey,
			Values: map[string]interface{}{
				"init": "true",
			},
		}).Result()
		if err != nil {
			return err
		}

		c.logger.Info("Created Redis Stream",
			zap.String("stream_key", c.streamKey),
		)
	}

	return nil
}

// consume 消费消息的主循环
func (c *Consumer) consume() {
	c.logger.Info("开始消息消费主循环",
		zap.String("stream_key", c.streamKey),
		zap.String("group_name", c.groupName),
		zap.String("consumer_name", c.consumerName),
		zap.Duration("block_time", c.blockTime))

	loopCount := 0
	for {
		select {
		case <-c.ctx.Done():
			c.logger.Info("消息消费主循环已停止",
				zap.Int("total_loops", loopCount))
			return
		default:
			loopCount++
			c.logger.Debug("开始新一轮消息处理",
				zap.Int("loop_count", loopCount))
			c.processMessages()
		}
	}
}

// processMessages 处理消息
func (c *Consumer) processMessages() {
	ctx := context.Background()

	// 首先尝试创建消费者组（如果不存在）
	if err := c.createConsumerGroup(); err != nil {
		c.logger.Debug("Failed to create consumer group, stream may not exist yet", zap.Error(err))
		return
	}

	c.logger.Info("开始从Redis Stream读取消息",
		zap.String("stream_key", c.streamKey),
		zap.String("group_name", c.groupName),
		zap.String("consumer_name", c.consumerName),
		zap.Int64("batch_size", c.batchSize),
		zap.Duration("block_time", c.blockTime))

	// 首先处理pending消息
	if err := c.processPendingMessages(); err != nil {
		c.logger.Warn("处理pending消息时出错", zap.Error(err))
	}

	// 使用阻塞读取，持续监听新消息
	// 检查是否有历史消息需要处理
	streams, err := c.client.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    c.groupName,
		Consumer: c.consumerName,
		Streams:  []string{c.streamKey, ">"}, // 只读取新消息
		Count:    c.batchSize,
		Block:    c.blockTime, // 阻塞等待新消息
	}).Result()

	if err != nil {
		if err == redis.Nil {
			c.logger.Debug("Redis Stream中没有新消息，继续等待")
			return // 没有消息时返回，让主循环继续
		}

		// 检查是否是NOGROUP错误
		if strings.Contains(err.Error(), "NOGROUP") {
			c.logger.Warn("Consumer group not found, attempting to recreate",
				zap.String("stream_key", c.streamKey),
				zap.String("group_name", c.groupName),
				zap.Error(err))

			// 尝试重新创建消费者组
			if createErr := c.createConsumerGroup(); createErr != nil {
				c.logger.Error("Failed to recreate consumer group", zap.Error(createErr))
				c.updateErrorStats()
			}
			return
		}

		c.logger.Error("Error reading from Redis Stream", zap.Error(err))
		c.updateErrorStats()
		return
	}

	// 处理消息
	for _, stream := range streams {
		c.logger.Info("处理Stream中的消息",
			zap.String("stream_name", stream.Stream),
			zap.Int("message_count", len(stream.Messages)))

		for _, message := range stream.Messages {
			c.logger.Info("开始处理消息",
				zap.String("message_id", message.ID),
				zap.Any("message_values", message.Values))

			if err := c.processMessage(message); err != nil {
				c.logger.Error("Error processing message",
					zap.String("message_id", message.ID),
					zap.Error(err))
				c.updateErrorStats()
			} else {
				// 确认消息已处理
				c.client.XAck(ctx, c.streamKey, c.groupName, message.ID)
				c.logger.Info("消息处理完成并已确认",
					zap.String("message_id", message.ID))
				c.updateProcessStats()
			}
		}
	}
}

// processMessage 处理单个消息
func (c *Consumer) processMessage(message redis.XMessage) error {
	c.logger.Info("开始处理单个消息",
		zap.String("message_id", message.ID),
		zap.String("stream_key", c.streamKey),
		zap.Int("values_count", len(message.Values)))

	// 解析消息数据
	frameData, err := c.parseMessage(message)
	if err != nil {
		c.logger.Error("解析消息失败",
			zap.String("message_id", message.ID),
			zap.Error(err))
		return fmt.Errorf("failed to parse message: %w", err)
	}

	c.logger.Info("消息解析成功，准备调用处理回调",
		zap.String("message_id", message.ID),
		zap.String("frame_id", frameData.FrameID),
		zap.String("frame_type", frameData.Type),
		zap.Int("data_size", len(frameData.Data)))

	// 读取流格式信息
	streamFormat, err := c.getStreamFormat(c.streamKey)
	if err != nil {
		c.logger.Error("读取流格式信息失败",
			zap.String("message_id", message.ID),
			zap.String("stream_key", c.streamKey),
			zap.Error(err))
		// 不返回错误，继续处理消息
	} else if streamFormat != nil {
		c.logger.Info("获取到流格式信息",
			zap.String("message_id", message.ID),
			zap.String("room_id", streamFormat.RoomID),
			zap.String("video_codec", streamFormat.VideoCodec),
			zap.String("audio_codec", streamFormat.AudioCodec),
			zap.Int("video_width", streamFormat.VideoWidth),
			zap.Int("video_height", streamFormat.VideoHeight),
			zap.Float64("frame_rate", streamFormat.FrameRate))
	}

	// 调用消息处理回调
	if c.messageHandler != nil {
		c.logger.Info("调用消息处理回调",
			zap.String("message_id", message.ID))

		if err := c.messageHandler(frameData); err != nil {
			c.logger.Error("消息处理回调执行失败",
				zap.String("message_id", message.ID),
				zap.Error(err))
			return fmt.Errorf("message handler error: %w", err)
		}

		c.logger.Info("消息处理回调执行成功",
			zap.String("message_id", message.ID))
	} else {
		c.logger.Warn("没有设置消息处理回调",
			zap.String("message_id", message.ID))
	}

	return nil
}

// parseMessage 解析消息数据
func (c *Consumer) parseMessage(message redis.XMessage) (*models.VideoFrame, error) {
	c.logger.Info("开始解析消息数据",
		zap.String("message_id", message.ID),
		zap.Any("available_fields", getMapKeys(message.Values)))

	// 优先从 frame_data 字段获取数据（新的推流格式）
	if frameDataStr, exists := message.Values["frame_data"]; exists {
		c.logger.Info("发现frame_data字段，使用新格式解析",
			zap.String("message_id", message.ID))

		if jsonStr, ok := frameDataStr.(string); ok {
			c.logger.Debug("frame_data内容",
				zap.String("message_id", message.ID),
				zap.String("frame_data", jsonStr))

			// 解析 RedisStreamFrame 结构
			var redisFrame models.RedisStreamFrame
			if err := json.Unmarshal([]byte(jsonStr), &redisFrame); err != nil {
				c.logger.Error("解析RedisStreamFrame失败",
					zap.String("message_id", message.ID),
					zap.Error(err))
				return nil, fmt.Errorf("failed to unmarshal RedisStreamFrame: %w", err)
			}

			c.logger.Info("成功解析RedisStreamFrame",
				zap.String("message_id", message.ID),
				zap.String("frame_id", redisFrame.FrameID),
				zap.String("type", redisFrame.Type),
				zap.Int("data_size", len(redisFrame.Data)),
				zap.Time("timestamp", redisFrame.Timestamp))

			// 转换为 VideoFrame 结构
			frame := &models.VideoFrame{
				FrameID:   redisFrame.FrameID,
				Timestamp: redisFrame.Timestamp,
				Data:      redisFrame.Data,
				Type:      redisFrame.Type,
			}

			return frame, nil
		} else {
			c.logger.Warn("frame_data字段不是字符串类型",
				zap.String("message_id", message.ID),
				zap.Any("frame_data_type", fmt.Sprintf("%T", frameDataStr)))
		}
	}

	// 兼容旧格式：直接从message.Values中获取
	if data, exists := message.Values["data"]; exists {
		c.logger.Info("发现data字段，使用旧格式解析",
			zap.String("message_id", message.ID))

		if dataStr, ok := data.(string); ok {
			frameData, err := c.parseFrameData(dataStr)
			if err == nil {
				c.logger.Info("成功解析旧格式数据",
					zap.String("message_id", message.ID),
					zap.String("frame_id", frameData.FrameID))
				return frameData, nil
			}
		}
	}

	// 兼容旧格式：尝试解析整个message.Values
	c.logger.Info("尝试解析整个message.Values",
		zap.String("message_id", message.ID))

	jsonBytes, err := json.Marshal(message.Values)
	if err != nil {
		c.logger.Error("序列化message.Values失败",
			zap.String("message_id", message.ID),
			zap.Error(err))
		return nil, fmt.Errorf("failed to marshal message values: %w", err)
	}

	frameData, err := c.parseFrameData(string(jsonBytes))
	if err != nil {
		c.logger.Error("解析帧数据失败",
			zap.String("message_id", message.ID),
			zap.Error(err))
		return nil, fmt.Errorf("failed to parse frame data: %w", err)
	}

	c.logger.Info("成功解析帧数据",
		zap.String("message_id", message.ID),
		zap.String("frame_id", frameData.FrameID))

	return frameData, nil
}

// parseFrameData 解析帧数据（兼容旧格式）
func (c *Consumer) parseFrameData(data string) (*models.VideoFrame, error) {
	var frame models.VideoFrame

	// 尝试JSON解析
	if err := json.Unmarshal([]byte(data), &frame); err != nil {
		// 如果不是JSON格式，尝试其他解析方式
		return nil, fmt.Errorf("failed to unmarshal frame data: %w", err)
	}

	// 验证必要字段
	if frame.FrameID == "" {
		frame.FrameID = fmt.Sprintf("%d", time.Now().UnixNano())
	}
	if frame.Timestamp.IsZero() {
		frame.Timestamp = time.Now()
	}
	if frame.Type == "" {
		frame.Type = "video"
	}

	c.logger.Debug("Parsed frame data",
		zap.String("frame_id", frame.FrameID),
		zap.String("type", frame.Type),
		zap.Int("data_size", len(frame.Data)),
		zap.Time("timestamp", frame.Timestamp),
	)

	return &frame, nil
}

// getMapKeys 获取map的所有键
func getMapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// getStreamFormat 获取流格式信息（带缓存）
func (c *Consumer) getStreamFormat(streamKey string) (*models.LiveRoomStreamFormat, error) {
	formatKey := fmt.Sprintf("%s:format", streamKey)

	// 检查缓存
	c.mutex.RLock()
	if cachedFormat, exists := c.formatCache[formatKey]; exists {
		if cacheTime, timeExists := c.formatCacheTime[formatKey]; timeExists {
			if time.Since(cacheTime) < c.formatCacheTTL {
				c.mutex.RUnlock()
				c.logger.Debug("从缓存获取流格式信息",
					zap.String("format_key", formatKey),
					zap.String("room_id", cachedFormat.RoomID))
				return cachedFormat, nil
			}
		}
	}
	c.mutex.RUnlock()

	c.logger.Debug("从Redis读取流格式信息",
		zap.String("format_key", formatKey))

	ctx := context.Background()
	formatData, err := c.client.Get(ctx, formatKey).Result()
	if err != nil {
		if err == redis.Nil {
			c.logger.Warn("流格式信息不存在",
				zap.String("format_key", formatKey))
			return nil, nil // 没有格式信息，不是错误
		}
		c.logger.Error("读取流格式信息失败",
			zap.String("format_key", formatKey),
			zap.Error(err))
		return nil, fmt.Errorf("failed to get stream format: %w", err)
	}

	var format models.LiveRoomStreamFormat
	if err := json.Unmarshal([]byte(formatData), &format); err != nil {
		c.logger.Error("解析流格式信息失败",
			zap.String("format_key", formatKey),
			zap.String("format_data", formatData),
			zap.Error(err))
		return nil, fmt.Errorf("failed to unmarshal stream format: %w", err)
	}

	// 更新缓存
	c.mutex.Lock()
	c.formatCache[formatKey] = &format
	c.formatCacheTime[formatKey] = time.Now()
	c.mutex.Unlock()

	c.logger.Info("成功读取流格式信息并更新缓存",
		zap.String("format_key", formatKey),
		zap.String("room_id", format.RoomID),
		zap.String("stream_key", format.StreamKey),
		zap.String("video_codec", format.VideoCodec),
		zap.String("audio_codec", format.AudioCodec),
		zap.Int("video_width", format.VideoWidth),
		zap.Int("video_height", format.VideoHeight),
		zap.Float64("frame_rate", format.FrameRate))

	return &format, nil
}

// updateProcessStats 更新处理统计
func (c *Consumer) updateProcessStats() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.stats.MessagesProcessed++
	c.stats.FramesProcessed++
	c.stats.LastProcessTime = time.Now()
}

// updateErrorStats 更新错误统计
func (c *Consumer) updateErrorStats() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.stats.ErrorsCount++
	c.stats.LastProcessTime = time.Now()
}

// processPendingMessages 处理pending消息
func (c *Consumer) processPendingMessages() error {
	ctx := context.Background()

	// 获取pending消息
	pending, err := c.client.XPending(ctx, c.streamKey, c.groupName).Result()
	if err != nil {
		return fmt.Errorf("failed to get pending messages: %w", err)
	}

	if pending.Count == 0 {
		c.logger.Debug("没有pending消息需要处理")
		return nil
	}

	c.logger.Info("发现pending消息，开始处理",
		zap.Int64("count", pending.Count),
		zap.String("start_id", pending.Lower),
		zap.String("end_id", pending.Higher))

	// 读取pending消息
	streams, err := c.client.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    c.groupName,
		Consumer: c.consumerName,
		Streams:  []string{c.streamKey, "0"}, // 从0开始读取所有消息
		Count:    c.batchSize,
		Block:    0, // 非阻塞
	}).Result()

	if err != nil {
		if err == redis.Nil {
			c.logger.Debug("没有消息可读取")
			return nil
		}
		return fmt.Errorf("failed to read pending messages: %w", err)
	}

	// 处理读取到的消息
	for _, stream := range streams {
		for _, message := range stream.Messages {
			if err := c.processMessage(message); err != nil {
				c.logger.Error("处理pending消息失败",
					zap.String("message_id", message.ID),
					zap.Error(err))
				continue
			}

			// 确认消息
			if err := c.client.XAck(ctx, c.streamKey, c.groupName, message.ID).Err(); err != nil {
				c.logger.Error("确认pending消息失败",
					zap.String("message_id", message.ID),
					zap.Error(err))
			}
		}
	}

	return nil
}
