package channel

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/repository"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// RedisStreamProvider Redis Stream推流提供者
// 将视频帧数据推送到Redis Stream，供消费者消费并推送到SRS
type RedisStreamProvider struct {
	streamKey      string
	ossrsConfig    ossrs.OSSRSConfig
	redisClient    *redis.Client
	redisStreamKey string // Redis Stream的key
	groupName      string
	consumerName   string
	maxLen         int64
	batchSize      int64
	blockTime      time.Duration

	// 数据库访问层
	streamRepo *repository.LiveRoomStreamRepository

	// 数据库同步控制
	lastSyncTime  time.Time     // 最后同步时间
	syncInterval  time.Duration // 同步间隔
	firstSyncDone bool          // 是否已完成首次同步

	status string
	mutex  sync.RWMutex
	logger *zap.Logger

	// 统计信息
	stats map[string]interface{}

	// 控制
	ctx    context.Context
	cancel context.CancelFunc
}

// RedisStreamFrame Redis Stream中的帧数据结构（只存储视频二进制流）
type RedisStreamFrame struct {
	FrameID   string    `json:"frame_id"`
	Timestamp time.Time `json:"timestamp"`
	Data      []byte    `json:"data"`
	Type      string    `json:"type"` // video, audio, metadata
}

// StreamInfo 视频流信息结构（存储在Redis String中）
type StreamInfo struct {
	StreamKey  string    `json:"stream_key"`
	Codec      string    `json:"codec"` // h264, aac, etc.
	Width      int       `json:"width,omitempty"`
	Height     int       `json:"height,omitempty"`
	FPS        float64   `json:"fps,omitempty"`
	Bitrate    int       `json:"bitrate,omitempty"`
	StartTime  time.Time `json:"start_time"`
	LastUpdate time.Time `json:"last_update"`
	FrameCount int64     `json:"frame_count"`
}

// NewRedisStreamProvider 创建Redis Stream Provider实例
func NewRedisStreamProvider(streamKey string, ossrsConfig ossrs.OSSRSConfig, streamRepo *repository.LiveRoomStreamRepository, config map[string]interface{}, logger *zap.Logger) *RedisStreamProvider {
	ctx, cancel := context.WithCancel(context.Background())

	redisClient := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})
	// 读取房间信息数据，存储到reids中。key的前缀为streamKey:

	// 从数据库读取房间推流信息并存储到Redis
	if streamRepo != nil {
		// 获取推流信息
		streamInfo, err := streamRepo.GetStreamInfo(ctx, streamKey, streamKey)
		if err == nil && streamInfo != nil {
			// 转换为StreamInfo格式
			redisStreamInfo := &StreamInfo{
				StreamKey:  streamInfo.StreamKey,
				Codec:      streamInfo.Codec,
				Width:      streamInfo.Width,
				Height:     streamInfo.Height,
				FPS:        streamInfo.FPS,
				Bitrate:    streamInfo.Bitrate,
				StartTime:  *streamInfo.StartTime,
				LastUpdate: *streamInfo.LastUpdate,
				FrameCount: streamInfo.FrameCount,
			}

			// 存储到Redis
			infoKey := fmt.Sprintf("goredis:stream:%s:info", streamKey)
			infoData, err := json.Marshal(redisStreamInfo)
			if err == nil {
				redisClient.Set(ctx, infoKey, string(infoData), 0)
				logger.Info("Loaded stream info from database to Redis",
					zap.String("streamKey", streamKey),
					zap.String("infoKey", infoKey))
			}
		}

		// 获取推流格式信息
		streamFormat, err := streamRepo.GetStreamFormat(ctx, streamKey, streamKey)
		if err == nil && streamFormat != nil {
			// 存储推流格式信息到Redis
			formatKey := fmt.Sprintf("goredis:stream:%s:format", streamKey)
			formatData, err := json.Marshal(streamFormat)
			if err == nil {
				redisClient.Set(ctx, formatKey, string(formatData), 0)
				logger.Info("Loaded stream format from database to Redis",
					zap.String("streamKey", streamKey),
					zap.String("formatKey", formatKey))
			}
		}
	}

	provider := &RedisStreamProvider{
		streamKey:      streamKey,
		ossrsConfig:    ossrsConfig,
		redisClient:    redisClient,
		streamRepo:     streamRepo,
		redisStreamKey: fmt.Sprintf("goredis:stream:%s", streamKey), // 使用goredis作为管道名称
		groupName:      "goredis_consumers",
		consumerName:   "consumer_1",
		maxLen:         1000, // 默认最大长度
		batchSize:      10,   // 默认批处理大小
		blockTime:      100 * time.Millisecond,
		syncInterval:   30 * time.Second, // 数据库同步间隔30秒
		firstSyncDone:  false,            // 首次同步未完成
		status:         ossrs.StatusStopped,
		logger:         logger,
		stats:          make(map[string]interface{}),
		ctx:            ctx,
		cancel:         cancel,
	}

	// 应用配置
	if config != nil {
		if groupName, ok := config["group_name"].(string); ok {
			provider.groupName = groupName
		}
		if consumerName, ok := config["consumer_name"].(string); ok {
			provider.consumerName = consumerName
		}
		if maxLen, ok := config["max_len"].(int64); ok {
			provider.maxLen = maxLen
		}
		if batchSize, ok := config["batch_size"].(int64); ok {
			provider.batchSize = batchSize
		}
		if blockTime, ok := config["block_time"].(int); ok {
			provider.blockTime = time.Duration(blockTime) * time.Millisecond
		}
		if syncInterval, ok := config["sync_interval"].(int); ok {
			provider.syncInterval = time.Duration(syncInterval) * time.Second
		}
	}

	return provider
}

// GetProviderName 返回提供者名称
func (p *RedisStreamProvider) GetProviderName() string {
	return "redis_stream"
}

// GetStreamKey 返回流密钥
func (p *RedisStreamProvider) GetStreamKey() string {
	return p.streamKey
}

// GetStatus 返回当前状态
func (p *RedisStreamProvider) GetStatus() ossrs.StreamingStatus {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return ossrs.StreamingStatus{
		ProviderName: p.GetProviderName(),
		StreamKey:    p.streamKey,
		Status:       p.status,
		StartTime:    time.Time{},
		LastUpdate:   time.Now(),
		Stats:        p.stats,
	}
}

// GetStats 返回统计信息
func (p *RedisStreamProvider) GetStats() map[string]interface{} {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	stats := make(map[string]interface{})
	for k, v := range p.stats {
		stats[k] = v
	}

	return stats
}

// Initialize 初始化提供者
func (p *RedisStreamProvider) Initialize(config map[string]interface{}) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	p.logger.Info("Initializing Redis Stream Provider",
		zap.String("stream_key", p.streamKey),
		zap.String("redis_stream_key", p.redisStreamKey),
		zap.String("group_name", p.groupName),
		zap.String("consumer_name", p.consumerName),
	)

	// 创建消费者组
	err := p.createConsumerGroup()
	if err != nil {
		p.logger.Error("Failed to create consumer group", zap.Error(err))
		return err
	}

	p.status = ossrs.StatusStopped
	p.logger.Info("Redis Stream Provider initialized successfully")
	return nil
}

// Start 开始推流
func (p *RedisStreamProvider) Start() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if p.status == ossrs.StatusRunning {
		return fmt.Errorf("stream already running")
	}

	p.logger.Info("Starting Redis Stream Provider",
		zap.String("stream_key", p.streamKey),
	)

	p.status = ossrs.StatusRunning

	// 启动后台消费者协程
	go p.startConsumer()

	p.logger.Info("Redis Stream Provider started successfully")
	return nil
}

// Stop 停止推流
func (p *RedisStreamProvider) Stop() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if p.status == ossrs.StatusStopped {
		return nil
	}

	p.logger.Info("Stopping Redis Stream Provider",
		zap.String("stream_key", p.streamKey),
	)

	// 取消上下文
	p.cancel()

	p.status = ossrs.StatusStopped
	p.logger.Info("Redis Stream Provider stopped successfully")
	return nil
}

// Restart 重启推流
func (p *RedisStreamProvider) Restart() error {
	p.logger.Info("Restarting Redis Stream Provider",
		zap.String("stream_key", p.streamKey),
	)

	if err := p.Stop(); err != nil {
		return err
	}

	// 重新创建上下文
	p.ctx, p.cancel = context.WithCancel(context.Background())

	return p.Start()
}

// PushData 推送原始数据
func (p *RedisStreamProvider) PushData(data []byte) error {
	return p.PushFrame(&ossrs.StreamFrame{
		Data:      data,
		Timestamp: time.Now(),
		Type:      "raw",
	})
}

// PushFrame 推送帧数据
func (p *RedisStreamProvider) PushFrame(frame *ossrs.StreamFrame) error {
	if p.status != ossrs.StatusRunning {
		return fmt.Errorf("provider not in streaming status")
	}
	var err error
	ctx := context.Background()
	frameID := fmt.Sprintf("%d_%d", time.Now().UnixNano(), len(frame.Data))

	// 1. 推送视频二进制流到Redis Stream
	redisFrame := RedisStreamFrame{
		FrameID:   frameID,
		Timestamp: frame.Timestamp,
		Data:      frame.Data,
		Type:      frame.Type,
	}

	// 序列化帧数据
	frameData, err := json.Marshal(redisFrame)
	if err != nil {
		p.logger.Error("Failed to marshal frame data", zap.Error(err))
		return err
	}

	// 推送到Redis Stream
	_, err = p.redisClient.XAdd(ctx, &redis.XAddArgs{
		Stream: p.redisStreamKey,
		// Values: frame.Data,
		Values: map[string]interface{}{
			"frame_data": string(frameData),
			"timestamp":  time.Now().UnixNano(),
		},
		MaxLen: p.maxLen,
		Approx: true,
	}).Result()

	if err != nil {
		p.logger.Error("Failed to add frame to Redis Stream", zap.Error(err))
		return err
	}

	// 2. 更新视频流信息到Redis String
	err = p.updateStreamInfo(frame)
	if err != nil {
		p.logger.Error("Failed to update stream info", zap.Error(err))
		// 不返回错误，因为主要的数据推送已经成功
	}

	// 更新统计信息
	p.mutex.Lock()
	if p.stats["frames_pushed"] == nil {
		p.stats["frames_pushed"] = 0
	}
	p.stats["frames_pushed"] = p.stats["frames_pushed"].(int) + 1
	p.stats["last_push_time"] = time.Now()
	p.mutex.Unlock()

	return nil
}

// IsConnected 检查连接状态
func (p *RedisStreamProvider) IsConnected() bool {
	ctx := context.Background()
	_, err := p.redisClient.Ping(ctx).Result()
	return err == nil
}

// Reconnect 重连
func (p *RedisStreamProvider) Reconnect() error {
	p.logger.Info("Attempting to reconnect Redis Stream Provider")

	// 检查连接
	if p.IsConnected() {
		p.logger.Info("Redis connection is already established")
		return nil
	}

	// 等待一段时间后重试
	time.Sleep(1 * time.Second)

	if p.IsConnected() {
		p.logger.Info("Redis connection restored")
		return nil
	}

	return fmt.Errorf("failed to reconnect to Redis")
}

// Close 关闭提供者
func (p *RedisStreamProvider) Close() error {
	p.logger.Info("Closing Redis Stream Provider",
		zap.String("stream_key", p.streamKey),
	)

	// 停止推流
	if err := p.Stop(); err != nil {
		p.logger.Error("Error stopping provider", zap.Error(err))
	}

	// 清理资源
	p.mutex.Lock()
	p.stats = make(map[string]interface{})
	p.mutex.Unlock()

	p.logger.Info("Redis Stream Provider closed successfully")
	return nil
}

// updateStreamInfo 更新视频流信息到Redis String和MySQL数据库
func (p *RedisStreamProvider) updateStreamInfo(frame *ossrs.StreamFrame) error {
	ctx := context.Background()
	infoKey := p.redisStreamKey + ":info"

	// 获取当前流信息
	streamInfo, err := p.getStreamInfo()
	if err != nil {
		// 如果不存在，创建新的流信息
		streamInfo = &StreamInfo{
			StreamKey:  p.streamKey,
			StartTime:  time.Now(),
			FrameCount: 0,
		}
	}

	// 更新流信息
	streamInfo.Codec = frame.Codec
	streamInfo.Width = frame.Width
	streamInfo.Height = frame.Height
	streamInfo.Bitrate = frame.Bitrate
	streamInfo.LastUpdate = time.Now()
	streamInfo.FrameCount++

	// 序列化并存储到Redis
	infoData, err := json.Marshal(streamInfo)
	if err != nil {
		return err
	}

	// 存储到Redis
	err = p.redisClient.Set(ctx, infoKey, string(infoData), 0).Err()
	if err != nil {
		p.logger.Error("Failed to update stream info in Redis", zap.Error(err))
	}

	// 同步到MySQL数据库（带间隔控制）
	if p.streamRepo != nil {
		err = p.syncStreamInfoToDatabaseWithInterval(ctx, streamInfo)
		if err != nil {
			p.logger.Error("Failed to sync stream info to database", zap.Error(err))
			// 不返回错误，因为Redis更新已经成功
		}
	}

	return nil
}

// getStreamInfo 获取视频流信息
func (p *RedisStreamProvider) getStreamInfo() (*StreamInfo, error) {
	ctx := context.Background()
	infoKey := p.redisStreamKey + ":info"

	infoData, err := p.redisClient.Get(ctx, infoKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("stream info not found")
		}
		return nil, err
	}

	var streamInfo StreamInfo
	err = json.Unmarshal([]byte(infoData), &streamInfo)
	if err != nil {
		return nil, err
	}

	return &streamInfo, nil
}

// GetStreamInfo 公开方法：获取视频流信息
func (p *RedisStreamProvider) GetStreamInfo() (*StreamInfo, error) {
	return p.getStreamInfo()
}

// GetSyncStatus 获取数据库同步状态
func (p *RedisStreamProvider) GetSyncStatus() map[string]interface{} {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	now := time.Now()
	nextSyncTime := p.lastSyncTime.Add(p.syncInterval)
	remaining := nextSyncTime.Sub(now)
	if remaining < 0 {
		remaining = 0
	}

	return map[string]interface{}{
		"first_sync_done":   p.firstSyncDone,
		"last_sync_time":    p.lastSyncTime,
		"sync_interval":     p.syncInterval.Seconds(),
		"next_sync_time":    nextSyncTime,
		"remaining_seconds": remaining.Seconds(),
		"can_sync_now":      now.Sub(p.lastSyncTime) >= p.syncInterval,
	}
}

// ForceSyncToDatabase 强制同步到数据库（忽略间隔限制）
func (p *RedisStreamProvider) ForceSyncToDatabase(streamInfo *StreamInfo) error {
	if p.streamRepo == nil {
		return fmt.Errorf("stream repository not initialized")
	}

	ctx := context.Background()
	err := p.syncStreamInfoToDatabase(ctx, streamInfo)
	if err != nil {
		return err
	}

	p.mutex.Lock()
	p.lastSyncTime = time.Now()
	p.firstSyncDone = true
	p.mutex.Unlock()

	p.logger.Info("Force synced stream info to database",
		zap.String("streamKey", streamInfo.StreamKey))

	return nil
}

// SetStreamInfo 设置视频流信息
func (p *RedisStreamProvider) SetStreamInfo(info *StreamInfo) error {
	ctx := context.Background()
	infoKey := p.redisStreamKey + ":info"

	infoData, err := json.Marshal(info)
	if err != nil {
		return err
	}

	// 存储到Redis
	err = p.redisClient.Set(ctx, infoKey, string(infoData), 0).Err()
	if err != nil {
		return err
	}

	// 同步到MySQL数据库（带间隔控制）
	if p.streamRepo != nil {
		err = p.syncStreamInfoToDatabaseWithInterval(ctx, info)
		if err != nil {
			p.logger.Error("Failed to sync stream info to database", zap.Error(err))
			// 不返回错误，因为Redis更新已经成功
		}
	}

	return nil
}

// syncStreamInfoToDatabaseWithInterval 带间隔控制的同步流信息到MySQL数据库
func (p *RedisStreamProvider) syncStreamInfoToDatabaseWithInterval(ctx context.Context, streamInfo *StreamInfo) error {
	if p.streamRepo == nil {
		return fmt.Errorf("stream repository not initialized")
	}

	p.mutex.Lock()
	defer p.mutex.Unlock()

	now := time.Now()

	// 检查是否需要同步
	shouldSync := false
	if !p.firstSyncDone {
		// 首次同步
		shouldSync = true
		p.firstSyncDone = true
		p.logger.Info("First sync to database", zap.String("streamKey", streamInfo.StreamKey))
	} else if now.Sub(p.lastSyncTime) >= p.syncInterval {
		// 距离上次同步已超过间隔时间
		shouldSync = true
		p.logger.Debug("Sync interval reached, syncing to database",
			zap.String("streamKey", streamInfo.StreamKey),
			zap.Duration("interval", p.syncInterval),
			zap.Duration("elapsed", now.Sub(p.lastSyncTime)))
	} else {
		// 未到同步时间，跳过
		remaining := p.syncInterval - now.Sub(p.lastSyncTime)
		p.logger.Debug("Sync interval not reached, skipping database sync",
			zap.String("streamKey", streamInfo.StreamKey),
			zap.Duration("remaining", remaining))
		return nil
	}

	if !shouldSync {
		return nil
	}

	// 转换为数据库模型
	dbStreamInfo := &model.LiveRoomStreamInfo{
		RoomID:     streamInfo.StreamKey, // 使用streamKey作为roomID
		StreamKey:  streamInfo.StreamKey,
		Codec:      streamInfo.Codec,
		Width:      streamInfo.Width,
		Height:     streamInfo.Height,
		FPS:        streamInfo.FPS,
		Bitrate:    streamInfo.Bitrate,
		StartTime:  &streamInfo.StartTime,
		LastUpdate: &streamInfo.LastUpdate,
		FrameCount: streamInfo.FrameCount,
		Status:     "active",
	}

	// 创建或更新数据库记录
	err := p.streamRepo.CreateOrUpdateStreamInfo(ctx, dbStreamInfo)
	if err != nil {
		return err
	}

	// 更新最后同步时间
	p.lastSyncTime = now
	p.logger.Info("Successfully synced stream info to database",
		zap.String("streamKey", streamInfo.StreamKey),
		zap.Time("syncTime", now))

	return nil
}

// syncStreamInfoToDatabase 同步流信息到MySQL数据库（无间隔控制，用于兼容性）
func (p *RedisStreamProvider) syncStreamInfoToDatabase(ctx context.Context, streamInfo *StreamInfo) error {
	if p.streamRepo == nil {
		return fmt.Errorf("stream repository not initialized")
	}

	// 转换为数据库模型
	dbStreamInfo := &model.LiveRoomStreamInfo{
		RoomID:     streamInfo.StreamKey, // 使用streamKey作为roomID
		StreamKey:  streamInfo.StreamKey,
		Codec:      streamInfo.Codec,
		Width:      streamInfo.Width,
		Height:     streamInfo.Height,
		FPS:        streamInfo.FPS,
		Bitrate:    streamInfo.Bitrate,
		StartTime:  &streamInfo.StartTime,
		LastUpdate: &streamInfo.LastUpdate,
		FrameCount: streamInfo.FrameCount,
		Status:     "active",
	}

	// 创建或更新数据库记录
	return p.streamRepo.CreateOrUpdateStreamInfo(ctx, dbStreamInfo)
}

// createConsumerGroup 创建消费者组
func (p *RedisStreamProvider) createConsumerGroup() error {
	ctx := context.Background()

	// 检查Stream是否存在，不存在则创建
	exists, err := p.redisClient.Exists(ctx, p.redisStreamKey).Result()
	if err != nil {
		return err
	}

	if exists == 0 {
		// 创建空的Stream
		_, err = p.redisClient.XAdd(ctx, &redis.XAddArgs{
			Stream: p.redisStreamKey,
			Values: map[string]interface{}{
				"init": "true",
			},
		}).Result()
		if err != nil {
			return err
		}
	}

	// 创建消费者组
	err = p.redisClient.XGroupCreate(ctx, p.redisStreamKey, p.groupName, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return err
	}

	return nil
}

// startConsumer 启动消费者协程
func (p *RedisStreamProvider) startConsumer() {
	p.logger.Info("Starting Redis Stream consumer",
		zap.String("stream_key", p.streamKey),
		zap.String("group_name", p.groupName),
		zap.String("consumer_name", p.consumerName),
	)

	ticker := time.NewTicker(p.blockTime)
	defer ticker.Stop()

	for {
		select {
		case <-p.ctx.Done():
			p.logger.Info("Redis Stream consumer stopped")
			return
		case <-ticker.C:
			// 消费消息
			p.consumeMessages()
		}
	}
}

// consumeMessages 消费消息
func (p *RedisStreamProvider) consumeMessages() {
	ctx := context.Background()

	// 从消费者组读取消息
	streams, err := p.redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    p.groupName,
		Consumer: p.consumerName,
		Streams:  []string{p.redisStreamKey, ">"},
		Count:    p.batchSize,
		Block:    p.blockTime,
	}).Result()

	if err != nil {
		if err == redis.Nil {
			return // 没有消息
		}
		p.logger.Error("Error reading from Redis Stream", zap.Error(err))
		return
	}

	for _, stream := range streams {
		for _, message := range stream.Messages {
			// 处理消息
			p.processMessage(message)

			// 确认消息已处理
			p.redisClient.XAck(ctx, p.redisStreamKey, p.groupName, message.ID)
		}
	}
}

// processMessage 处理消息
func (p *RedisStreamProvider) processMessage(message redis.XMessage) {
	p.logger.Debug("Processing Redis Stream message",
		zap.String("message_id", message.ID),
		zap.String("stream_key", p.streamKey),
	)

	// 解析帧数据
	frameDataStr, exists := message.Values["frame_data"]
	if !exists {
		p.logger.Warn("Message missing frame_data", zap.String("message_id", message.ID))
		return
	}

	var redisFrame RedisStreamFrame
	err := json.Unmarshal([]byte(frameDataStr.(string)), &redisFrame)
	if err != nil {
		p.logger.Error("Failed to unmarshal frame data",
			zap.String("message_id", message.ID),
			zap.Error(err))
		return
	}

	// 获取流信息
	streamInfo, err := p.getStreamInfo()
	if err != nil {
		p.logger.Warn("Failed to get stream info",
			zap.String("message_id", message.ID),
			zap.Error(err))
		// 继续处理，即使没有流信息
	}

	// 处理视频帧数据
	p.handleVideoFrame(&redisFrame, streamInfo)

	// 更新统计信息
	p.mutex.Lock()
	if p.stats["messages_processed"] == nil {
		p.stats["messages_processed"] = 0
	}
	p.stats["messages_processed"] = p.stats["messages_processed"].(int) + 1
	p.stats["last_process_time"] = time.Now()
	p.mutex.Unlock()
}

// handleVideoFrame 处理视频帧数据
func (p *RedisStreamProvider) handleVideoFrame(frame *RedisStreamFrame, streamInfo *StreamInfo) {
	p.logger.Debug("Handling video frame",
		zap.String("frame_id", frame.FrameID),
		zap.String("type", frame.Type),
		zap.Int("data_size", len(frame.Data)),
	)

	// 这里可以添加具体的视频帧处理逻辑
	// 例如：
	// 1. 将视频帧推送到SRS服务器
	// 2. 进行视频转码
	// 3. 生成缩略图
	// 4. 进行视频分析等

	// 如果有流信息，记录更多详细信息
	if streamInfo != nil {
		p.logger.Debug("Frame processing with stream info",
			zap.String("codec", streamInfo.Codec),
			zap.Int("width", streamInfo.Width),
			zap.Int("height", streamInfo.Height),
			zap.Int64("frame_count", streamInfo.FrameCount),
		)
	}

	// 更新处理统计
	p.mutex.Lock()
	if p.stats["frames_processed"] == nil {
		p.stats["frames_processed"] = 0
	}
	p.stats["frames_processed"] = p.stats["frames_processed"].(int) + 1
	p.stats["last_frame_process_time"] = time.Now()
	p.mutex.Unlock()
}
