package service

import (
	"fmt"
	"sync"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs/channel"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/repository"
	"go.uber.org/zap"
)

// StreamService 统一推流服务接口
type StreamService interface {
	// 推流管理
	StartStreamWithConfig(streamKey string, providerType string, config map[string]interface{}) error
	StartStream(streamKey string, providerType string) error // 兼容性方法，使用默认配置
	StopStream(streamKey string) error
	RestartStream(streamKey string) error

	// 数据推送
	PushData(streamKey string, data []byte) error
	PushFrame(streamKey string, frame *ossrs.StreamFrame) error

	// 状态查询
	GetStreamStatus(streamKey string) (ossrs.StreamingStatus, bool)
	GetAllStreamStatus() map[string]ossrs.StreamingStatus
	GetProviderInfo(streamKey string) (map[string]interface{}, bool)

	// 统计信息
	GetStats() map[string]interface{}
	GetProviderStats(streamKey string) (map[string]interface{}, bool)

	// 资源管理
	Close() error
	RemoveProvider(streamKey string) error

	// 兼容性方法 - 实现 ossrs.StreamManager 接口
	AddProvider(provider ossrs.ProviderInterface) error
	GetProvider(streamKey string) (ossrs.ProviderInterface, bool)
	GetAllProviders() map[string]ossrs.ProviderInterface
	StartStreamSimple(roomID string, userID uint64) error
	StopStreamSimple(roomID string, userID uint64) error
	GeneratePlayURL(roomID string, format string) error
	OnStreamPublish(roomID string, streamKey string) error
	OnStreamUnpublish(roomID string, streamKey string) error
}

// streamServiceImpl 统一推流服务实现
type streamServiceImpl struct {
	providers  map[string]ossrs.ProviderInterface // streamKey -> provider
	streamRepo *repository.LiveRoomStreamRepository
	mutex      sync.RWMutex
	logger     *zap.Logger

	// 统计信息
	stats map[string]interface{}
}

// NewStreamService 创建统一推流服务实例
func NewStreamService(streamRepo *repository.LiveRoomStreamRepository, logger *zap.Logger) StreamService {
	return &streamServiceImpl{
		providers:  make(map[string]ossrs.ProviderInterface),
		streamRepo: streamRepo,
		logger:     logger,
		stats:      make(map[string]interface{}),
	}
}

// StartStreamWithConfig 启动推流（带配置参数）
func (s *streamServiceImpl) StartStreamWithConfig(streamKey string, providerType string, config map[string]interface{}) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// 检查是否已存在
	if _, exists := s.providers[streamKey]; exists {
		return fmt.Errorf("streaming already in progress: %s", streamKey)
	}

	// 创建OSSRS配置
	ossrsConfig := ossrs.OSSRSConfig{
		ServerURL: "rtmp://localhost:1935",
		AppName:   "live",
		StreamKey: streamKey,
		Timeout:   30,
	}

	// 根据类型创建Provider
	var provider ossrs.ProviderInterface

	switch providerType {
	case "ffmpeg":
		ffmpegConfig := parseFFmpegConfig(config)
		provider = channel.NewFFmpegProvider(streamKey, ossrsConfig, ffmpegConfig, s.logger)
	case "redis":
		redisConfig := map[string]interface{}{
			"group_name":    "goredis_consumers",
			"consumer_name": "consumer_1",
			"max_len":       1000,
			"batch_size":    10,
			"block_time":    100,
		}
		provider = channel.NewRedisStreamProvider(streamKey, ossrsConfig, s.streamRepo, redisConfig, s.logger)
	case "ffmpeg_goav":
		// 使用条件编译，只有在 goav 标签下才编译这部分代码
		// 这里暂时注释掉，因为 goav 库有编译问题
		// 当 goav 库问题解决后，可以取消注释
		/*
			ffmpegConfig := parseFFmpegConfig(config)
			goavConfig := channel.ConvertFFmpegConfigToGoav(ffmpegConfig)
			provider = channel.NewFFmpegGoavProvider(streamKey, ossrsConfig, goavConfig, s.logger)
		*/
		return fmt.Errorf("ffmpeg_goav provider is temporarily disabled due to goav library compilation issues")

	case "rtmp":
		provider = channel.NewRTMPProvider(streamKey, ossrsConfig, s.logger)

	case "webrtc":
		webrtcConfig := parseWebRTCConfig(config)
		provider = channel.NewWebRTCProvider(streamKey, ossrsConfig, webrtcConfig, s.logger)

	default:
		return fmt.Errorf("unsupported streaming type: %s", providerType)
	}

	// 初始化Provider
	if err := provider.Initialize(config); err != nil {
		return fmt.Errorf("failed to initialize streaming provider: %v", err)
	}

	// 启动推流
	if err := provider.Start(); err != nil {
		return fmt.Errorf("failed to start streaming: %v", err)
	}

	// 存储Provider
	s.providers[streamKey] = provider

	// 更新统计信息
	s.updateStats()

	s.logger.Info("streaming started",
		zap.String("streamKey", streamKey),
		zap.String("providerType", providerType),
		zap.String("providerName", provider.GetProviderName()))

	return nil
}

// StopStream 停止推流
func (s *streamServiceImpl) StopStream(streamKey string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	provider, exists := s.providers[streamKey]
	if !exists {
		return fmt.Errorf("streaming not found: %s", streamKey)
	}

	// 停止推流
	if err := provider.Stop(); err != nil {
		return fmt.Errorf("failed to stop streaming: %v", err)
	}

	s.logger.Info("streaming stopped", zap.String("streamKey", streamKey))
	return nil
}

// RestartStream 重启推流
func (s *streamServiceImpl) RestartStream(streamKey string) error {
	provider, exists := s.GetProvider(streamKey)
	if !exists {
		return fmt.Errorf("streaming not found: %s", streamKey)
	}

	return provider.Restart()
}

// PushData 推送数据
func (s *streamServiceImpl) PushData(streamKey string, data []byte) error {
	provider, exists := s.GetProvider(streamKey)
	if !exists {
		return fmt.Errorf("streaming not found: %s", streamKey)
	}

	return provider.PushData(data)
}

// PushFrame 推送帧数据
func (s *streamServiceImpl) PushFrame(streamKey string, frame *ossrs.StreamFrame) error {
	provider, exists := s.GetProvider(streamKey)
	if !exists {
		return fmt.Errorf("streaming not found: %s", streamKey)
	}

	return provider.PushFrame(frame)
}

// GetStreamStatus 获取推流状态
func (s *streamServiceImpl) GetStreamStatus(streamKey string) (ossrs.StreamingStatus, bool) {
	provider, exists := s.GetProvider(streamKey)
	if !exists {
		return ossrs.StreamingStatus{}, false
	}

	return provider.GetStatus(), true
}

// GetAllStreamStatus 获取所有推流状态
func (s *streamServiceImpl) GetAllStreamStatus() map[string]ossrs.StreamingStatus {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	statuses := make(map[string]ossrs.StreamingStatus)
	for streamKey, provider := range s.providers {
		statuses[streamKey] = provider.GetStatus()
	}

	return statuses
}

// GetProviderInfo 获取Provider信息
func (s *streamServiceImpl) GetProviderInfo(streamKey string) (map[string]interface{}, bool) {
	provider, exists := s.GetProvider(streamKey)
	if !exists {
		return nil, false
	}

	info := map[string]interface{}{
		"provider_name": provider.GetProviderName(),
		"stream_key":    provider.GetStreamKey(),
		"status":        provider.GetStatus(),
		"is_connected":  provider.IsConnected(),
		"stats":         provider.GetStats(),
	}

	return info, true
}

// GetStats 获取统计信息
func (s *streamServiceImpl) GetStats() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	stats := make(map[string]interface{})

	// 基础统计
	stats["total_providers"] = len(s.providers)
	stats["timestamp"] = time.Now().Unix()

	// 提供者统计
	providerStats := make(map[string]interface{})
	for streamKey, provider := range s.providers {
		providerStats[streamKey] = map[string]interface{}{
			"provider_name": provider.GetProviderName(),
			"status":        provider.GetStatus(),
			"stats":         provider.GetStats(),
		}
	}
	stats["providers"] = providerStats

	// 状态统计
	runningCount := 0
	stoppedCount := 0
	errorCount := 0
	connectingCount := 0

	for _, provider := range s.providers {
		status := provider.GetStatus()
		switch status.Status {
		case ossrs.StatusRunning:
			runningCount++
		case ossrs.StatusStopped:
			stoppedCount++
		case ossrs.StatusError:
			errorCount++
		case ossrs.StatusConnecting:
			connectingCount++
		}
	}

	stats["status_summary"] = map[string]interface{}{
		"running":    runningCount,
		"stopped":    stoppedCount,
		"error":      errorCount,
		"connecting": connectingCount,
	}

	return stats
}

// GetProviderStats 获取指定Provider的统计信息
func (s *streamServiceImpl) GetProviderStats(streamKey string) (map[string]interface{}, bool) {
	provider, exists := s.GetProvider(streamKey)
	if !exists {
		return nil, false
	}

	return provider.GetStats(), true
}

// Close 关闭并清理资源
func (s *streamServiceImpl) Close() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for streamKey, provider := range s.providers {
		s.logger.Info("closing streaming provider", zap.String("streamKey", streamKey))

		if err := provider.Stop(); err != nil {
			s.logger.Error("failed to stop streaming provider",
				zap.Error(err),
				zap.String("streamKey", streamKey))
		}

		if err := provider.Close(); err != nil {
			s.logger.Error("failed to close streaming provider",
				zap.Error(err),
				zap.String("streamKey", streamKey))
		}
	}

	s.providers = make(map[string]ossrs.ProviderInterface)
	s.logger.Info("streaming service closed")

	return nil
}

// RemoveProvider 移除Provider
func (s *streamServiceImpl) RemoveProvider(streamKey string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	provider, exists := s.providers[streamKey]
	if !exists {
		return fmt.Errorf("streaming provider not found: %s", streamKey)
	}

	// 停止推流
	if err := provider.Stop(); err != nil {
		s.logger.Error("failed to stop streaming provider",
			zap.Error(err),
			zap.String("streamKey", streamKey))
	}

	// 清理资源
	if err := provider.Close(); err != nil {
		s.logger.Error("failed to close streaming provider",
			zap.Error(err),
			zap.String("streamKey", streamKey))
	}

	delete(s.providers, streamKey)
	s.logger.Info("removed streaming provider", zap.String("streamKey", streamKey))

	// 更新统计信息
	s.updateStats()

	return nil
}

// GetProvider 获取Provider（内部方法）
func (s *streamServiceImpl) GetProvider(streamKey string) (ossrs.ProviderInterface, bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	provider, exists := s.providers[streamKey]
	return provider, exists
}

// updateStats 更新统计信息
func (s *streamServiceImpl) updateStats() {
	s.stats["last_update"] = time.Now().Unix()
	s.stats["total_providers"] = len(s.providers)
}

// AddProvider 添加Provider（兼容性方法）
func (s *streamServiceImpl) AddProvider(provider ossrs.ProviderInterface) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	streamKey := provider.GetStreamKey()
	if _, exists := s.providers[streamKey]; exists {
		return fmt.Errorf("streaming provider already exists: %s", streamKey)
	}

	s.providers[streamKey] = provider
	s.logger.Info("added streaming provider",
		zap.String("streamKey", streamKey),
		zap.String("providerName", provider.GetProviderName()))

	// 更新统计信息
	s.updateStats()

	return nil
}

// GetAllProviders 获取所有Provider（兼容性方法）
func (s *streamServiceImpl) GetAllProviders() map[string]ossrs.ProviderInterface {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	providers := make(map[string]ossrs.ProviderInterface)
	for k, v := range s.providers {
		providers[k] = v
	}

	return providers
}

// StartStreamSimple 简单启动推流（兼容性方法）
func (s *streamServiceImpl) StartStreamSimple(roomID string, userID uint64) error {
	streamKey := fmt.Sprintf("%s_%d", roomID, userID)

	// 使用默认配置启动推流
	config := map[string]interface{}{
		"provider_type": "rtmp",
		"video_codec":   "libx264",
		"audio_codec":   "aac",
		"resolution":    "1280x720",
		"bitrate":       "2000k",
		"frame_rate":    "30",
	}

	return s.StartStreamWithConfig(streamKey, "rtmp", config)
}

// StartStreamSimple 启动推流（兼容性方法 - 匹配 ossrs.StreamManager 接口）
// providerType 为空时，使用默认配置启动推流
func (s *streamServiceImpl) StartStream(streamKey string, providerType string) error {
	if providerType == "" {
		providerType = "rtmp"
	}

	// 使用默认配置启动推流
	config := map[string]interface{}{
		"provider_type": providerType,
		"video_codec":   "libx264",
		"audio_codec":   "aac",
		"resolution":    "1280x720",
		"bitrate":       "2000k",
		"frame_rate":    "30",
	}

	return s.StartStreamWithConfig(streamKey, providerType, config)
}

// StopStreamSimple 简单停止推流（兼容性方法）
func (s *streamServiceImpl) StopStreamSimple(roomID string, userID uint64) error {
	streamKey := fmt.Sprintf("%s_%d", roomID, userID)
	return s.StopStream(streamKey)
}

// GeneratePlayURL 生成播放URL（兼容性方法）
func (s *streamServiceImpl) GeneratePlayURL(roomID string, format string) error {
	// 这个方法现在只是记录日志，不返回URL
	s.logger.Info("生成播放URL",
		zap.String("roomID", roomID),
		zap.String("format", format))
	return nil
}

// OnStreamPublish 推流发布回调（兼容性方法）
func (s *streamServiceImpl) OnStreamPublish(roomID string, streamKey string) error {
	s.logger.Info("streaming published",
		zap.String("roomID", roomID),
		zap.String("streamKey", streamKey))
	return nil
}

// OnStreamUnpublish 推流取消发布回调（兼容性方法）
func (s *streamServiceImpl) OnStreamUnpublish(roomID string, streamKey string) error {
	s.logger.Info("streaming unpublished",
		zap.String("roomID", roomID),
		zap.String("streamKey", streamKey))
	return nil
}

// parseFFmpegConfig 解析FFmpeg配置
func parseFFmpegConfig(config map[string]interface{}) channel.FFmpegConfig {
	ffmpegConfig := channel.FFmpegConfig{
		InputSource:      "realtime",
		VideoCodec:       "libx264",
		AudioCodec:       "aac",
		Resolution:       "1280x720",
		Bitrate:          "2000k",
		FrameRate:        "30",
		Duration:         0,
		Preset:           "ultrafast",
		Tune:             "zerolatency",
		AudioBitrate:     "128k",
		KeyframeInterval: "60",
	}

	// 从配置中解析参数
	if input, exists := config["input_source"]; exists {
		if inputStr, ok := input.(string); ok {
			ffmpegConfig.InputSource = inputStr
		}
	}
	if inputFile, exists := config["input_file"]; exists {
		if inputFileStr, ok := inputFile.(string); ok {
			ffmpegConfig.InputFile = inputFileStr
		}
	}
	if codec, exists := config["video_codec"]; exists {
		if codecStr, ok := codec.(string); ok {
			ffmpegConfig.VideoCodec = codecStr
		}
	}
	if audio, exists := config["audio_codec"]; exists {
		if audioStr, ok := audio.(string); ok {
			ffmpegConfig.AudioCodec = audioStr
		}
	}
	if res, exists := config["resolution"]; exists {
		if resStr, ok := res.(string); ok {
			ffmpegConfig.Resolution = resStr
		}
	}
	if bitrate, exists := config["bitrate"]; exists {
		if bitrateStr, ok := bitrate.(string); ok {
			ffmpegConfig.Bitrate = bitrateStr
		}
	}
	if fps, exists := config["frame_rate"]; exists {
		if fpsStr, ok := fps.(string); ok {
			ffmpegConfig.FrameRate = fpsStr
		}
	}
	if duration, exists := config["duration"]; exists {
		if durationFloat, ok := duration.(float64); ok {
			ffmpegConfig.Duration = int(durationFloat)
		}
	}
	if preset, exists := config["preset"]; exists {
		if presetStr, ok := preset.(string); ok {
			ffmpegConfig.Preset = presetStr
		}
	}
	if tune, exists := config["tune"]; exists {
		if tuneStr, ok := tune.(string); ok {
			ffmpegConfig.Tune = tuneStr
		}
	}
	if audioBitrate, exists := config["audio_bitrate"]; exists {
		if audioBitrateStr, ok := audioBitrate.(string); ok {
			ffmpegConfig.AudioBitrate = audioBitrateStr
		}
	}
	if keyframeInterval, exists := config["keyframe_interval"]; exists {
		if keyframeIntervalStr, ok := keyframeInterval.(string); ok {
			ffmpegConfig.KeyframeInterval = keyframeIntervalStr
		}
	}

	return ffmpegConfig
}

// parseWebRTCConfig 解析WebRTC配置
func parseWebRTCConfig(config map[string]interface{}) channel.WebRTCConfig {
	webrtcConfig := channel.WebRTCConfig{
		DataChannelID:  1,
		MaxDataSize:    65536,
		EnableReliable: true,
		EnableOrdered:  true,
		MaxRetransmits: 3,
		Priority:       "normal",
	}

	// 从配置中解析参数
	if iceServers, exists := config["ice_servers"]; exists {
		if servers, ok := iceServers.([]string); ok {
			webrtcConfig.ICEServers = servers
		}
	}
	if dataChannelID, exists := config["data_channel_id"]; exists {
		if id, ok := dataChannelID.(float64); ok {
			webrtcConfig.DataChannelID = uint16(id)
		}
	}
	if maxDataSize, exists := config["max_data_size"]; exists {
		if size, ok := maxDataSize.(float64); ok {
			webrtcConfig.MaxDataSize = int(size)
		}
	}
	if enableReliable, exists := config["enable_reliable"]; exists {
		if reliable, ok := enableReliable.(bool); ok {
			webrtcConfig.EnableReliable = reliable
		}
	}
	if maxRetransmits, exists := config["max_retransmits"]; exists {
		if retransmits, ok := maxRetransmits.(float64); ok {
			webrtcConfig.MaxRetransmits = uint16(retransmits)
		}
	}
	if priority, exists := config["priority"]; exists {
		if priorityStr, ok := priority.(string); ok {
			webrtcConfig.Priority = priorityStr
		}
	}

	return webrtcConfig
}

// StartRedisStreamWithConfig 启动Redis Stream推流（带配置参数）
func (s *streamServiceImpl) StartRedisStreamWithConfig(streamKey string, redisClient interface{}, config map[string]interface{}) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// 检查是否已存在
	if _, exists := s.providers[streamKey]; exists {
		return fmt.Errorf("streaming already in progress: %s", streamKey)
	}

	// 创建OSSRS配置
	ossrsConfig := ossrs.OSSRSConfig{
		ServerURL: "rtmp://localhost:1935",
		AppName:   "live",
		StreamKey: streamKey,
		Timeout:   30,
	}

	// 创建Redis Stream Provider
	provider := channel.NewRedisStreamProvider(streamKey, ossrsConfig, s.streamRepo, config, s.logger)

	// 初始化Provider
	if err := provider.Initialize(config); err != nil {
		return fmt.Errorf("failed to initialize Redis Stream provider: %v", err)
	}

	// 启动推流
	if err := provider.Start(); err != nil {
		return fmt.Errorf("failed to start Redis Stream: %v", err)
	}

	// 存储Provider
	s.providers[streamKey] = provider

	// 更新统计信息
	s.updateStats()

	s.logger.Info("Redis Stream started",
		zap.String("streamKey", streamKey),
		zap.String("providerName", provider.GetProviderName()))

	return nil
}

// StartRedisStream 启动Redis Stream推流（使用默认配置）
func (s *streamServiceImpl) StartRedisStream(streamKey string, redisClient interface{}) error {
	return s.StartRedisStreamWithConfig(streamKey, redisClient, nil)
}

// GetRedisStreamStats 获取Redis Stream统计信息
func (s *streamServiceImpl) GetRedisStreamStats(streamKey string) (map[string]interface{}, bool) {
	provider, exists := s.GetProvider(streamKey)
	if !exists {
		return nil, false
	}

	if provider.GetProviderName() != "redis_stream" {
		return nil, false
	}

	return provider.GetStats(), true
}
