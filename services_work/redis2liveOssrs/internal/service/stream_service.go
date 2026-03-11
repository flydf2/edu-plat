package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"redis2liveOssrs/internal/config"
	"redis2liveOssrs/internal/models"
	"redis2liveOssrs/internal/redis"
	"redis2liveOssrs/internal/streamer"

	"go.uber.org/zap"
)

// StreamService 视频流服务
type StreamService struct {
	config *config.Config
	logger *zap.Logger

	// 房间管理
	rooms     map[string]*RoomManager // roomID -> RoomManager
	roomMutex sync.RWMutex            // 保护rooms map的锁

	// 状态管理
	ctx    context.Context
	cancel context.CancelFunc
	mutex  sync.RWMutex
	status string

	// 统计信息
	stats *ServiceStats
}

// RoomInfo 房间信息
type RoomInfo struct {
	RoomID     string    `json:"room_id"`
	StreamKey  string    `json:"stream_key"`
	Status     string    `json:"status"`
	StartTime  time.Time `json:"start_time"`
	LastUpdate time.Time `json:"last_update"`
	FrameCount int64     `json:"frame_count"`
	ErrorCount int64     `json:"error_count"`
}

// RoomManager 房间管理器
type RoomManager struct {
	// 房间信息
	info *RoomInfo

	// 房间组件
	consumer  *redis.Consumer
	streamer  *streamer.FFmpegStreamer
	publisher *redis.Publisher

	// 房间锁
	mutex sync.RWMutex

	// 配置和日志
	config *config.Config
	logger *zap.Logger
}

// NewRoomManager 创建新的房间管理器
func NewRoomManager(roomID string, cfg *config.Config, logger *zap.Logger) *RoomManager {
	return &RoomManager{
		info: &RoomInfo{
			RoomID:     roomID,
			StreamKey:  fmt.Sprintf("goredis:stream:%s", roomID),
			Status:     "stopped",
			StartTime:  time.Now(),
			LastUpdate: time.Now(),
		},
		config: cfg,
		logger: logger,
	}
}

// Start 启动房间
func (rm *RoomManager) Start(messageHandler func(string, *models.VideoFrame) error) error {
	rm.mutex.Lock()

	if rm.info.Status == "active" {
		rm.mutex.Unlock()
		return fmt.Errorf("room %s already active", rm.info.RoomID)
	}

	rm.logger.Info("Starting room",
		zap.String("room_id", rm.info.RoomID),
		zap.String("stream_key", rm.info.StreamKey))

	// 创建消费者
	rm.consumer = redis.NewConsumer(rm.config, rm.logger)
	rm.consumer.SetStreamKey(rm.info.RoomID)

	// 设置消息处理回调
	rm.consumer.SetMessageHandler(func(frame *models.VideoFrame) error {
		return messageHandler(rm.info.RoomID, frame)
	})

	// 创建Redis Stream
	if err := rm.consumer.CreateStream(); err != nil {
		rm.mutex.Unlock()
		rm.logger.Error("Failed to create Redis Stream",
			zap.String("room_id", rm.info.RoomID),
			zap.Error(err))
		return fmt.Errorf("failed to create Redis Stream: %w", err)
	}

	// 创建推流器
	rm.streamer = streamer.NewFFmpegStreamer(rm.config, rm.logger, rm.info.RoomID)

	// 创建Redis发布者（用于测试）
	rm.publisher = redis.NewPublisher(rm.config, rm.logger)

	// 更新房间状态
	rm.info.Status = "active"
	rm.info.StartTime = time.Now()
	rm.info.LastUpdate = time.Now()

	// 释放锁，避免在启动消费者时发生死锁
	rm.mutex.Unlock()

	// 启动推流器
	if err := rm.streamer.Start(); err != nil {
		// 如果推流器启动失败，清理资源
		rm.mutex.Lock()
		rm.info.Status = "stopped"
		rm.mutex.Unlock()
		return fmt.Errorf("failed to start streamer: %w", err)
	}

	// 启动消费者（此时不持有锁，避免死锁）
	if err := rm.consumer.Start(); err != nil {
		// 如果消费者启动失败，停止推流器并清理资源
		rm.streamer.Stop()
		rm.streamer.Close()
		rm.mutex.Lock()
		rm.info.Status = "stopped"
		rm.mutex.Unlock()
		return fmt.Errorf("failed to start consumer: %w", err)
	}

	rm.logger.Info("Room started successfully",
		zap.String("room_id", rm.info.RoomID))

	return nil
}

// Stop 停止房间
func (rm *RoomManager) Stop() error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	if rm.info.Status != "active" {
		return fmt.Errorf("room %s not active", rm.info.RoomID)
	}

	rm.logger.Info("Stopping room",
		zap.String("room_id", rm.info.RoomID))

	// 停止消费者
	if rm.consumer != nil {
		if err := rm.consumer.Stop(); err != nil {
			rm.logger.Error("Error stopping consumer",
				zap.String("room_id", rm.info.RoomID),
				zap.Error(err))
		}
		if err := rm.consumer.Close(); err != nil {
			rm.logger.Error("Error closing consumer",
				zap.String("room_id", rm.info.RoomID),
				zap.Error(err))
		}
		rm.consumer = nil
	}

	// 停止推流器
	if rm.streamer != nil {
		if err := rm.streamer.Stop(); err != nil {
			rm.logger.Error("Error stopping streamer",
				zap.String("room_id", rm.info.RoomID),
				zap.Error(err))
		}
		if err := rm.streamer.Close(); err != nil {
			rm.logger.Error("Error closing streamer",
				zap.String("room_id", rm.info.RoomID),
				zap.Error(err))
		}
		rm.streamer = nil
	}

	// 关闭Redis发布者
	if rm.publisher != nil {
		if err := rm.publisher.Close(); err != nil {
			rm.logger.Error("Error closing publisher",
				zap.String("room_id", rm.info.RoomID),
				zap.Error(err))
		}
		rm.publisher = nil
	}

	// 更新房间状态
	rm.info.Status = "stopped"
	rm.info.LastUpdate = time.Now()

	rm.logger.Info("Room stopped successfully",
		zap.String("room_id", rm.info.RoomID))

	return nil
}

// GetInfo 获取房间信息
func (rm *RoomManager) GetInfo() *RoomInfo {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	// 返回副本，避免外部修改
	info := *rm.info
	return &info
}

// UpdateFrameCount 更新帧计数
func (rm *RoomManager) UpdateFrameCount() {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	rm.info.FrameCount++
	rm.info.LastUpdate = time.Now()
}

// UpdateErrorCount 更新错误计数
func (rm *RoomManager) UpdateErrorCount() {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	rm.info.ErrorCount++
	rm.info.LastUpdate = time.Now()
}

// IsActive 检查房间是否活跃
func (rm *RoomManager) IsActive() bool {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	return rm.info.Status == "active"
}

// GetConsumer 获取消费者
func (rm *RoomManager) GetConsumer() *redis.Consumer {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	return rm.consumer
}

// GetStreamer 获取推流器
func (rm *RoomManager) GetStreamer() *streamer.FFmpegStreamer {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	return rm.streamer
}

// GetPublisher 获取Redis发布者
func (rm *RoomManager) GetPublisher() *redis.Publisher {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	return rm.publisher
}

// ServiceStats 服务统计信息
type ServiceStats struct {
	TotalRooms  int       `json:"total_rooms"`
	ActiveRooms int       `json:"active_rooms"`
	TotalFrames int64     `json:"total_frames"`
	TotalErrors int64     `json:"total_errors"`
	StartTime   time.Time `json:"start_time"`
	LastUpdate  time.Time `json:"last_update"`
	Uptime      string    `json:"uptime"`
}

// NewStreamService 创建新的流服务
func NewStreamService(cfg *config.Config, logger *zap.Logger) *StreamService {
	ctx, cancel := context.WithCancel(context.Background())

	return &StreamService{
		config: cfg,
		logger: logger,
		ctx:    ctx,
		cancel: cancel,
		status: "stopped",
		rooms:  make(map[string]*RoomManager),
		stats: &ServiceStats{
			StartTime: time.Now(),
		},
	}
}

// Start 启动服务
func (s *StreamService) Start() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.status == "running" {
		return fmt.Errorf("service already running")
	}

	s.logger.Info("Starting stream service")

	s.status = "running"

	// 启动监控协程
	go s.monitoringLoop()

	s.logger.Info("Stream service started successfully")
	return nil
}

// Stop 停止服务
func (s *StreamService) Stop() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.status == "stopped" {
		return nil
	}

	s.logger.Info("Stopping stream service")

	s.cancel()

	// 停止所有房间
	s.roomMutex.Lock()
	for roomID, roomManager := range s.rooms {
		if roomManager.IsActive() {
			if err := roomManager.Stop(); err != nil {
				s.logger.Error("Error stopping room",
					zap.String("room_id", roomID),
					zap.Error(err))
			}
		}
	}
	s.roomMutex.Unlock()

	s.status = "stopped"

	s.logger.Info("Stream service stopped successfully")
	return nil
}

// StartRoom 启动房间推流
func (s *StreamService) StartRoom(roomID string) error {
	s.roomMutex.Lock()

	// 检查房间是否已存在
	var roomManager *RoomManager
	if existingManager, exists := s.rooms[roomID]; exists {
		roomManager = existingManager
	} else {
		roomManager = NewRoomManager(roomID, s.config, s.logger)
		s.rooms[roomID] = roomManager
	}

	// 释放锁，避免在检查房间状态时发生死锁
	s.roomMutex.Unlock()

	// 检查房间是否已活跃（此时不持有锁）
	if roomManager.IsActive() {
		return fmt.Errorf("room %s already active", roomID)
	}

	// 启动房间（此时不持有锁，避免死锁）
	if err := roomManager.Start(s.handleVideoFrame); err != nil {
		return fmt.Errorf("failed to start room %s: %w", roomID, err)
	}

	// 异步更新统计信息，避免死锁
	go s.updateStats()

	s.logger.Info("Room stream started successfully",
		zap.String("room_id", roomID),
	)

	return nil
}

// StopRoom 停止房间推流
func (s *StreamService) StopRoom(roomID string) error {
	s.roomMutex.Lock()
	defer s.roomMutex.Unlock()

	roomManager, exists := s.rooms[roomID]
	if !exists {
		return fmt.Errorf("room %s not found", roomID)
	}

	if !roomManager.IsActive() {
		return fmt.Errorf("room %s not active", roomID)
	}

	// 停止房间
	if err := roomManager.Stop(); err != nil {
		return fmt.Errorf("failed to stop room %s: %w", roomID, err)
	}

	s.updateStats()

	s.logger.Info("Room stream stopped successfully",
		zap.String("room_id", roomID),
	)

	return nil
}

// GetRoomStatus 获取房间状态
func (s *StreamService) GetRoomStatus(roomID string) (*RoomInfo, error) {
	s.roomMutex.RLock()
	defer s.roomMutex.RUnlock()

	roomManager, exists := s.rooms[roomID]
	if !exists {
		return nil, fmt.Errorf("room %s not found", roomID)
	}

	return roomManager.GetInfo(), nil
}

// GetAllRooms 获取所有房间信息
func (s *StreamService) GetAllRooms() map[string]*RoomInfo {
	s.roomMutex.RLock()
	defer s.roomMutex.RUnlock()

	rooms := make(map[string]*RoomInfo)
	for roomID, roomManager := range s.rooms {
		rooms[roomID] = roomManager.GetInfo()
	}

	return rooms
}

// GetServiceStats 获取服务统计信息
func (s *StreamService) GetServiceStats() *ServiceStats {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	stats := *s.stats
	stats.LastUpdate = time.Now()
	stats.Uptime = time.Since(s.stats.StartTime).String()

	return &stats
}

// GetStatus 获取服务状态
func (s *StreamService) GetStatus() string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.status
}

// IsRunning 检查服务是否运行中
func (s *StreamService) IsRunning() bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.status == "running"
}

// HandleSignal 处理控制信号
func (s *StreamService) HandleSignal(signal string, roomID string) error {
	s.logger.Info("Handling signal",
		zap.String("signal", signal),
		zap.String("room_id", roomID))

	switch signal {
	case "start":
		return s.StartRoom(roomID)
	case "stop":
		return s.StopRoom(roomID)
	default:
		return fmt.Errorf("unknown signal: %s", signal)
	}
}

// GetActiveRooms 获取活跃房间列表
func (s *StreamService) GetActiveRooms() []string {
	s.roomMutex.RLock()
	defer s.roomMutex.RUnlock()

	var activeRooms []string
	for roomID, roomManager := range s.rooms {
		if roomManager.IsActive() {
			activeRooms = append(activeRooms, roomID)
		}
	}
	return activeRooms
}

// GetRoomConsumerStatus 获取房间消费者状态
func (s *StreamService) GetRoomConsumerStatus(roomID string) (bool, error) {
	s.roomMutex.RLock()
	defer s.roomMutex.RUnlock()

	roomManager, exists := s.rooms[roomID]
	if !exists {
		return false, fmt.Errorf("room not found: %s", roomID)
	}

	consumer := roomManager.GetConsumer()
	if consumer == nil {
		return false, fmt.Errorf("consumer not found for room %s", roomID)
	}

	return consumer.GetStatus() == "running", nil
}

// GetRoomStreamerStatus 获取房间推流器状态
func (s *StreamService) GetRoomStreamerStatus(roomID string) (bool, error) {
	s.roomMutex.RLock()
	defer s.roomMutex.RUnlock()

	roomManager, exists := s.rooms[roomID]
	if !exists {
		return false, fmt.Errorf("room not found: %s", roomID)
	}

	streamer := roomManager.GetStreamer()
	if streamer == nil {
		return false, fmt.Errorf("streamer not found for room %s", roomID)
	}

	return streamer.IsConnected(), nil
}

// GetTestStreamInfo 获取测试Stream信息
func (s *StreamService) GetTestStreamInfo(roomID string) (map[string]interface{}, error) {
	s.roomMutex.RLock()
	defer s.roomMutex.RUnlock()

	roomManager, exists := s.rooms[roomID]
	if !exists {
		return nil, fmt.Errorf("room not found: %s", roomID)
	}

	publisher := roomManager.GetPublisher()
	if publisher == nil {
		return nil, fmt.Errorf("publisher not found for room %s", roomID)
	}

	return publisher.GetStreamInfo(roomManager.info.StreamKey)
}

// Close 关闭服务
func (s *StreamService) Close() error {
	s.logger.Info("Closing stream service")

	if err := s.Stop(); err != nil {
		s.logger.Error("Error stopping service", zap.Error(err))
	}

	s.logger.Info("Stream service closed successfully")
	return nil
}

// handleVideoFrame 处理视频帧
func (s *StreamService) handleVideoFrame(roomID string, frame *models.VideoFrame) error {
	s.logger.Debug("Handling video frame",
		zap.String("room_id", roomID),
		zap.String("frame_id", frame.FrameID),
		zap.String("type", frame.Type),
		zap.Int("data_size", len(frame.Data)),
	)

	// 获取房间管理器
	s.roomMutex.RLock()
	roomManager, exists := s.rooms[roomID]
	s.roomMutex.RUnlock()

	if !exists {
		s.logger.Warn("Room not found, cannot process frame",
			zap.String("room_id", roomID),
		)
		return fmt.Errorf("room %s not found", roomID)
	}

	if !roomManager.IsActive() {
		s.logger.Warn("Room not active, cannot process frame",
			zap.String("room_id", roomID),
		)
		return fmt.Errorf("room %s not active", roomID)
	}

	// 获取推流器
	streamer := roomManager.GetStreamer()
	if streamer == nil {
		s.logger.Warn("Streamer not available for room",
			zap.String("room_id", roomID),
		)
		return fmt.Errorf("streamer not available for room %s", roomID)
	}

	// 推送帧到推流器
	if err := streamer.PushFrame(frame); err != nil {
		s.logger.Error("Failed to push frame",
			zap.String("room_id", roomID),
			zap.String("frame_id", frame.FrameID),
			zap.Error(err))

		// 更新错误统计
		roomManager.UpdateErrorCount()

		return err
	}

	// 同时推送到Redis进行测试（如果启用）
	publisher := roomManager.GetPublisher()
	if publisher != nil {
		if err := publisher.PublishFrame(roomManager.info.StreamKey, frame); err != nil {
			s.logger.Warn("Failed to publish frame to Redis for testing",
				zap.String("room_id", roomID),
				zap.String("frame_id", frame.FrameID),
				zap.Error(err))
			// 注意：这里不返回错误，因为Redis测试推送失败不应该影响主流程
		}
	}

	// 更新帧统计
	roomManager.UpdateFrameCount()

	// 异步更新统计信息，避免死锁
	go s.updateStats()

	return nil
}

// monitoringLoop 监控循环
func (s *StreamService) monitoringLoop() {
	s.logger.Info("Starting monitoring loop")

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			s.logger.Info("Monitoring loop stopped")
			return
		case <-ticker.C:
			s.performHealthCheck()
		}
	}
}

// performHealthCheck 执行健康检查
func (s *StreamService) performHealthCheck() {
	s.logger.Debug("Performing health check")

	s.roomMutex.RLock()
	for roomID, roomManager := range s.rooms {
		if roomManager.IsActive() {
			// 检查Redis连接
			consumer := roomManager.GetConsumer()
			if consumer != nil && !consumer.IsConnected() {
				s.logger.Warn("Redis connection lost for room",
					zap.String("room_id", roomID))
			}

			// 检查推流器状态
			streamer := roomManager.GetStreamer()
			if streamer != nil && !streamer.IsConnected() {
				s.logger.Warn("Streamer connection lost for room",
					zap.String("room_id", roomID))
			}
		}
	}
	s.roomMutex.RUnlock()

	// 更新统计信息
	s.updateStats()

	// 清理非活跃房间
	s.cleanupInactiveRooms()
}

// updateStats 更新统计信息
func (s *StreamService) updateStats() {
	// 先获取roomMutex，再获取mutex，避免死锁
	s.roomMutex.RLock()
	activeRooms := 0
	totalFrames := int64(0)
	totalErrors := int64(0)
	totalRooms := len(s.rooms)

	for _, roomManager := range s.rooms {
		roomInfo := roomManager.GetInfo()
		if roomInfo.Status == "active" {
			activeRooms++
		}
		totalFrames += roomInfo.FrameCount
		totalErrors += roomInfo.ErrorCount
	}
	s.roomMutex.RUnlock()

	// 然后获取mutex更新统计信息
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.stats.TotalRooms = totalRooms
	s.stats.ActiveRooms = activeRooms
	s.stats.TotalFrames = totalFrames
	s.stats.TotalErrors = totalErrors
	s.stats.LastUpdate = time.Now()
}

// cleanupInactiveRooms 清理非活跃房间
func (s *StreamService) cleanupInactiveRooms() {
	s.roomMutex.Lock()
	defer s.roomMutex.Unlock()

	now := time.Now()
	for roomID, roomManager := range s.rooms {
		roomInfo := roomManager.GetInfo()
		// 清理超过1小时未更新的非活跃房间
		if roomInfo.Status != "active" && now.Sub(roomInfo.LastUpdate) > time.Hour {
			s.logger.Info("Cleaning up inactive room",
				zap.String("room_id", roomID),
				zap.Time("last_update", roomInfo.LastUpdate),
			)
			delete(s.rooms, roomID)
		}
	}
}
