package service

import (
	"fmt"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/repository"
)

// StreamServerService 流媒体服务器服务接口
type StreamServerService interface {
	// 生成推流地址
	GenerateStreamURL(roomID string, userID uint64, streamKey string) (string, error)
	// 生成播放地址
	GeneratePlayURL(roomID string, format string) (map[string]string, error)
	// 开始推流
	StartStream(roomID string, userID uint64) error
	// 停止推流
	StopStream(roomID string, userID uint64) error
	// 获取流状态
	GetStreamStatus(roomID string) (*StreamStatus, error)
	// 推流回调处理
	OnStreamPublish(roomID string, streamKey string) error
	// 停流回调处理
	OnStreamUnpublish(roomID string, streamKey string) error
}

// StreamStatus 流状态
type StreamStatus struct {
	RoomID      string            `json:"room_id"`
	IsLive      bool              `json:"is_live"`
	ViewerCount int64             `json:"viewer_count"`
	StartTime   time.Time         `json:"start_time,omitempty"`
	Duration    int64             `json:"duration"` // 秒
	StreamKey   string            `json:"stream_key,omitempty"`
	StreamURL   string            `json:"stream_url,omitempty"`
	PlayURLs    map[string]string `json:"play_urls,omitempty"`
	Quality     string            `json:"quality,omitempty"`
	Bitrate     int               `json:"bitrate,omitempty"`
	Resolution  string            `json:"resolution,omitempty"`
}

// streamServerService 流媒体服务器服务实现
type streamServerService struct {
	roomRepo   repository.LiveRoomRepository
	streamRepo repository.StreamRepository
	rtmpServer string
	hlsServer  string
	flvServer  string
}

// NewStreamServerService 创建流媒体服务器服务实例
func NewStreamServerService(
	roomRepo repository.LiveRoomRepository,
	streamRepo repository.StreamRepository,
) StreamServerService {
	return &streamServerService{
		roomRepo:   roomRepo,
		streamRepo: streamRepo,
		rtmpServer: "rtmp://localhost:1935/live",
		hlsServer:  "http://localhost:7080/hls",
		flvServer:  "http://localhost:7080/flv",
	}
}

// GenerateStreamURL 生成推流地址
func (s *streamServerService) GenerateStreamURL(roomID string, userID uint64, streamKey string) (string, error) {
	// 验证房间是否存在且属于该用户
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return "", fmt.Errorf("房间不存在: %v", err)
	}

	if room.UserID != uint(userID) {
		return "", fmt.Errorf("无权限推流到该房间")
	}

	// 生成RTMP推流地址
	// 格式: rtmp://server:port/app/streamkey?token=xxx
	streamURL := fmt.Sprintf("%s/%s?token=%s", s.rtmpServer, streamKey, generateStreamToken(roomID, userID))

	// 更新房间推流地址
	room.StreamURL = streamURL
	if err := s.roomRepo.Update(room); err != nil {
		return "", fmt.Errorf("更新房间信息失败: %v", err)
	}

	return streamURL, nil
}

// GeneratePlayURL 生成播放地址
func (s *streamServerService) GeneratePlayURL(roomID string, format string) (map[string]string, error) {
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return nil, fmt.Errorf("房间不存在: %v", err)
	}

	if room.Status != model.LiveRoomStatusLive {
		return nil, fmt.Errorf("房间未开播")
	}

	playURLs := make(map[string]string)

	switch format {
	case "hls":
		// HLS播放地址 (适用于移动端和Web) - 使用新的路由结构
		playURLs["hls"] = fmt.Sprintf("%s/live/%s/index.m3u8", s.hlsServer, roomID)
	case "flv":
		// FLV播放地址 (适用于Web Flash播放器)
		playURLs["flv"] = fmt.Sprintf("%s/flv/%s.flv", s.flvServer, roomID)
	case "rtmp":
		// RTMP播放地址 (适用于客户端)
		playURLs["rtmp"] = fmt.Sprintf("%s/live/%s", s.rtmpServer, roomID)
	default:
		// 返回所有格式 - 使用新的路由结构
		playURLs["hls"] = fmt.Sprintf("%s/live/%s/index.m3u8", s.hlsServer, roomID)
		playURLs["flv"] = fmt.Sprintf("%s/flv/%s.flv", s.flvServer, roomID)
		playURLs["rtmp"] = fmt.Sprintf("%s/live/%s", s.rtmpServer, roomID)
	}

	// 添加不同清晰度版本 - 使用新的路由结构
	for quality := range map[string]string{
		"720p": "高清",
		"480p": "标清",
		"360p": "流畅",
	} {
		if format == "hls" || format == "" {
			playURLs["hls_"+quality] = fmt.Sprintf("%s/live/%s/quality/%s/index.m3u8", s.hlsServer, roomID, quality)
		}
		if format == "flv" || format == "" {
			playURLs["flv_"+quality] = fmt.Sprintf("%s/flv/%s_%s.flv", s.flvServer, roomID, quality)
		}
	}

	return playURLs, nil
}

// StartStream 开始推流
func (s *streamServerService) StartStream(roomID string, userID uint64) error {
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return fmt.Errorf("房间不存在: %v", err)
	}

	if room.UserID != uint(userID) {
		return fmt.Errorf("无权限操作该房间")
	}

	// 更新房间状态为直播中
	room.Status = model.LiveRoomStatusLive
	now := time.Now()
	room.StartedAt = &now

	if err := s.roomRepo.Update(room); err != nil {
		return fmt.Errorf("更新房间状态失败: %v", err)
	}

	// 记录推流开始事件
	streamRecord := &model.StreamRecord{
		RoomID:    roomID,
		UserID:    userID,
		Action:    "start",
		Timestamp: time.Now(),
		Details:   fmt.Sprintf("开始推流到房间 %s", roomID),
	}

	if err := s.streamRepo.CreateRecord(streamRecord); err != nil {
		// 记录失败不影响推流，只记录日志
		fmt.Printf("记录推流事件失败: %v\n", err)
	}

	return nil
}

// StopStream 停止推流
func (s *streamServerService) StopStream(roomID string, userID uint64) error {
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return fmt.Errorf("房间不存在: %v", err)
	}

	if room.UserID != uint(userID) {
		return fmt.Errorf("无权限操作该房间")
	}

	// 更新房间状态为结束
	room.Status = model.LiveRoomStatusEnded
	now := time.Now()
	room.EndedAt = &now

	if err := s.roomRepo.Update(room); err != nil {
		return fmt.Errorf("更新房间状态失败: %v", err)
	}

	// 记录推流结束事件
	streamRecord := &model.StreamRecord{
		RoomID:    roomID,
		UserID:    userID,
		Action:    "stop",
		Timestamp: time.Now(),
		Details:   fmt.Sprintf("停止推流房间 %s", roomID),
	}

	if err := s.streamRepo.CreateRecord(streamRecord); err != nil {
		fmt.Printf("记录推流事件失败: %v\n", err)
	}

	return nil
}

// GetStreamStatus 获取流状态
func (s *streamServerService) GetStreamStatus(roomID string) (*StreamStatus, error) {
	room, err := s.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return nil, fmt.Errorf("房间不存在: %v", err)
	}

	status := &StreamStatus{
		RoomID:      roomID,
		IsLive:      room.Status == model.LiveRoomStatusLive,
		ViewerCount: int64(room.ViewerCount),
		StreamKey:   room.StreamKey,
	}

	if status.IsLive {
		if room.StartedAt != nil {
			status.StartTime = *room.StartedAt
			status.Duration = int64(time.Since(*room.StartedAt).Seconds())
		}
		status.StreamURL = room.StreamURL

		// 获取播放地址
		playURLs, err := s.GeneratePlayURL(roomID, "")
		if err == nil {
			status.PlayURLs = playURLs
		}

		// 模拟获取流媒体质量信息（实际应该从流媒体服务器获取）
		status.Quality = "高清"
		status.Bitrate = 2000
		status.Resolution = "1280x720"
	}

	return status, nil
}

// OnStreamPublish 推流回调处理
func (s *streamServerService) OnStreamPublish(roomID string, streamKey string) error {
	// 流媒体服务器推流回调
	// 验证streamKey是否有效
	room, err := s.roomRepo.GetByStreamKey(streamKey)
	if err != nil {
		return fmt.Errorf("无效的流密钥: %v", err)
	}

	// 更新房间状态
	room.Status = model.LiveRoomStatusLive
	now := time.Now()
	room.StartedAt = &now

	return s.roomRepo.Update(room)
}

// OnStreamUnpublish 停流回调处理
func (s *streamServerService) OnStreamUnpublish(roomID string, streamKey string) error {
	// 流媒体服务器停流回调
	room, err := s.roomRepo.GetByStreamKey(streamKey)
	if err != nil {
		return fmt.Errorf("无效的流密钥: %v", err)
	}

	// 更新房间状态
	room.Status = model.LiveRoomStatusEnded
	now := time.Now()
	room.EndedAt = &now

	return s.roomRepo.Update(room)
}

// generateStreamToken 生成推流令牌
func generateStreamToken(roomID string, userID uint64) string {
	// 实际应该使用更安全的token生成算法
	return fmt.Sprintf("%s_%d_%d", roomID, userID, time.Now().Unix())
}
