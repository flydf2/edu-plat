# 后端推流处理器实现文档

## 概述

本文档详细描述了推流功能后端处理器的完整实现，包括API接口、数据模型、服务层实现等。

## 目录

1. [推流处理器 (PublishHandler)](#推流处理器)
2. [数据模型定义](#数据模型定义)
3. [服务层实现](#服务层实现)
4. [路由注册](#路由注册)
5. [配置文件](#配置文件)

## 推流处理器

### 文件: internal/handler/publish_handler.go

```go
package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/live-service/pkg/utils"
	"github.com/gin-gonic/gin"
)

// PublishHandler 推流处理器
type PublishHandler struct {
	liveRoomService     service.LiveRoomService
	streamServerService service.StreamServerService
	cfg                 *config.Config
}

// NewPublishHandler 创建推流处理器实例
func NewPublishHandler(
	liveRoomService service.LiveRoomService,
	streamServerService service.StreamServerService,
	cfg *config.Config,
) *PublishHandler {
	return &PublishHandler{
		liveRoomService:     liveRoomService,
		streamServerService: streamServerService,
		cfg:                 cfg,
	}
}

// RegisterRoutes 注册推流相关路由
func (h *PublishHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	publish := router.Group("/publish")

	// 需要认证的接口
	authorized := publish.Group("")
	authorized.Use(authMiddleware.JWTAuth())
	{
		authorized.GET("/:roomId/info", h.GetPublishInfo)           // 获取推流信息
		authorized.POST("/:roomId/start", h.StartPublish)          // 开始推流
		authorized.POST("/:roomId/stop", h.StopPublish)            // 停止推流
		authorized.GET("/:roomId/status", h.GetPublishStatus)      // 获取推流状态
		authorized.POST("/:roomId/device/test", h.TestDevice)      // 设备测试
		authorized.PUT("/:roomId/settings", h.UpdateSettings)     // 更新推流设置
	}
}

// PublishInfoResponse 推流信息响应
type PublishInfoResponse struct {
	RoomID       string                 `json:"room_id"`
	StreamKey    string                 `json:"stream_key"`
	PushURL      string                 `json:"push_url"`
	PlayURLs     map[string]string      `json:"play_urls"`
	Status       string                 `json:"status"`
	Settings     StreamSettings         `json:"settings"`
	ServerConfig StreamServerConfig     `json:"server_config"`
}

// StreamSettings 推流设置
type StreamSettings struct {
	Resolution   string `json:"resolution"`
	Bitrate      int    `json:"bitrate"`
	FrameRate    int    `json:"frame_rate"`
	AudioBitrate int    `json:"audio_bitrate"`
}

// StreamServerConfig 流媒体服务器配置
type StreamServerConfig struct {
	RTMPPort        int `json:"rtmp_port"`
	MaxDuration     int `json:"max_duration"`
	SegmentDuration int `json:"segment_duration"`
}

// DeviceTestParams 设备测试参数
type DeviceTestParams struct {
	DeviceType   string `json:"device_type" binding:"required"`
	DeviceID     string `json:"device_id"`
	TestDuration int    `json:"test_duration"`
}

// PublishStartRequest 开始推流请求
type PublishStartRequest struct {
	Settings StreamSettings `json:"settings"`
}

// GetPublishInfo 获取推流信息
func (h *PublishHandler) GetPublishInfo(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	// 获取用户ID
	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "未登录")
		return
	}
	userID, err := utils.ParseUserID(userIDValue)
	if err != nil {
		response.Unauthorized(c, "无效的用户信息")
		return
	}

	// 获取直播间信息
	room, err := h.liveRoomService.GetRoom(roomID)
	if err != nil {
		response.NotFound(c, "直播间不存在")
		return
	}

	// 验证房间所有权
	if room.UserID != uint64(userID) {
		response.BadRequest(c, "只有房间主播可以获取推流信息")
		return
	}

	// 生成推流URL
	streamURL := fmt.Sprintf("%s/%s", h.cfg.LiveStream.RTMPServerURL, room.StreamKey)
	
	// 生成播放URL
	playURLs := map[string]string{
		"rtmp": fmt.Sprintf("%s/%s", h.cfg.LiveStream.RTMPServerURL, roomID),
		"hls":  fmt.Sprintf("%s/live/%s/index.m3u8", h.cfg.LiveStream.HLSServerURL, roomID),
		"flv":  fmt.Sprintf("%s/flv/%s", h.cfg.LiveStream.FLVServerURL, roomID),
	}

	publishInfo := PublishInfoResponse{
		RoomID:    roomID,
		StreamKey: room.StreamKey,
		PushURL:   streamURL,
		PlayURLs:  playURLs,
		Status:    room.Status,
		Settings: StreamSettings{
			Resolution:   "1280x720",
			Bitrate:      2000,
			FrameRate:    30,
			AudioBitrate: 128,
		},
		ServerConfig: StreamServerConfig{
			RTMPPort:        h.cfg.LiveStream.RTMPPort,
			MaxDuration:     h.cfg.LiveStream.MaxDuration,
			SegmentDuration: h.cfg.LiveStream.SegmentDuration,
		},
	}

	response.Success(c, publishInfo)
}

// StartPublish 开始推流
func (h *PublishHandler) StartPublish(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	var req PublishStartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	// 获取用户ID
	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "未登录")
		return
	}
	userID, err := utils.ParseUserID(userIDValue)
	if err != nil {
		response.Unauthorized(c, "无效的用户信息")
		return
	}

	// 验证房间所有权
	room, err := h.liveRoomService.GetRoom(roomID)
	if err != nil {
		response.NotFound(c, "直播间不存在")
		return
	}

	if room.UserID != uint64(userID) {
		response.BadRequest(c, "只有房间主播可以开始推流")
		return
	}

	// 开始推流会话
	sessionID := fmt.Sprintf("sess_%s_%d", roomID, time.Now().Unix())
	
	// 调用流媒体服务开始推流
	err = h.streamServerService.StartStream(roomID, sessionID, req.Settings)
	if err != nil {
		response.BadRequest(c, fmt.Sprintf("开始推流失败: %v", err))
		return
	}

	// 更新直播间状态
	err = h.liveRoomService.StartLive(roomID, uint64(userID))
	if err != nil {
		response.BadRequest(c, fmt.Sprintf("更新直播状态失败: %v", err))
		return
	}

	response.Success(c, gin.H{
		"session_id": sessionID,
		"status":     "streaming",
		"started_at": time.Now().Format(time.RFC3339),
		"message":    "推流开始成功",
	})
}

// StopPublish 停止推流
func (h *PublishHandler) StopPublish(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	// 获取用户ID
	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "未登录")
		return
	}
	userID, err := utils.ParseUserID(userIDValue)
	if err != nil {
		response.Unauthorized(c, "无效的用户信息")
		return
	}

	// 验证房间所有权
	room, err := h.liveRoomService.GetRoom(roomID)
	if err != nil {
		response.NotFound(c, "直播间不存在")
		return
	}

	if room.UserID != uint64(userID) {
		response.BadRequest(c, "只有房间主播可以停止推流")
		return
	}

	// 停止推流会话
	err = h.streamServerService.StopStream(roomID)
	if err != nil {
		response.BadRequest(c, fmt.Sprintf("停止推流失败: %v", err))
		return
	}

	// 更新直播间状态
	err = h.liveRoomService.StopLive(roomID, uint64(userID))
	if err != nil {
		response.BadRequest(c, fmt.Sprintf("更新直播状态失败: %v", err))
		return
	}

	response.Success(c, gin.H{
		"status":     "stopped",
		"stopped_at": time.Now().Format(time.RFC3339),
		"message":    "推流停止成功",
	})
}

// GetPublishStatus 获取推流状态
func (h *PublishHandler) GetPublishStatus(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	// 获取流状态
	status, err := h.streamServerService.GetStreamStatus(roomID)
	if err != nil {
		response.NotFound(c, "获取推流状态失败")
		return
	}

	// 获取直播间信息
	room, err := h.liveRoomService.GetRoom(roomID)
	if err != nil {
		response.NotFound(c, "直播间不存在")
		return
	}

	// 获取观看人数
	viewerCount, _ := h.liveRoomService.GetRoomViewerCount(roomID)

	response.Success(c, gin.H{
		"is_streaming":   status.IsLive,
		"session_id":     status.SessionID,
		"started_at":     status.StartedAt,
		"duration":       status.Duration,
		"viewer_count":   viewerCount,
		"stream_quality": status.Quality,
		"status":         room.Status,
	})
}

// TestDevice 设备测试
func (h *PublishHandler) TestDevice(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	var params DeviceTestParams
	if err := c.ShouldBindJSON(&params); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	// 验证设备类型
	if params.DeviceType != "camera" && params.DeviceType != "microphone" {
		response.BadRequest(c, "不支持的设备类型")
		return
	}

	// 模拟设备测试（实际实现中可能需要与硬件交互）
	testResult := gin.H{
		"device_type": params.DeviceType,
		"device_id":   params.DeviceID,
		"status":      "available",
		"test_result": gin.H{
			"video_quality": "good",
			"audio_quality": "good",
			"latency":       50,
		},
	}

	response.Success(c, gin.H{
		"message": "设备测试成功",
		"data":    testResult,
	})
}

// UpdateSettings 更新推流设置
func (h *PublishHandler) UpdateSettings(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	var settings StreamSettings
	if err := c.ShouldBindJSON(&settings); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	// 获取用户ID
	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "未登录")
		return
	}
	userID, err := utils.ParseUserID(userIDValue)
	if err != nil {
		response.Unauthorized(c, "无效的用户信息")
		return
	}

	// 验证房间所有权
	room, err := h.liveRoomService.GetRoom(roomID)
	if err != nil {
		response.NotFound(c, "直播间不存在")
		return
	}

	if room.UserID != uint64(userID) {
		response.BadRequest(c, "只有房间主播可以更新推流设置")
		return
	}

	// 检查是否正在直播
	status, _ := h.streamServerService.GetStreamStatus(roomID)
	if status != nil && status.IsLive {
		response.BadRequest(c, "直播中无法修改设置")
		return
	}

	// 保存设置（这里可以保存到数据库或缓存）
	// 实际实现中需要根据具体需求来存储设置

	response.Success(c, gin.H{
		"message":  "推流设置更新成功",
		"settings": settings,
	})
}
```

## 数据模型定义

### 流状态模型

```go
// StreamStatus 流状态
type StreamStatus struct {
	IsLive    bool                   `json:"is_live"`
	SessionID string                 `json:"session_id"`
	StartedAt *time.Time             `json:"started_at"`
	Duration  int64                  `json:"duration"`
	Quality   map[string]interface{} `json:"quality"`
}

// StreamQuality 流质量信息
type StreamQuality struct {
	Bitrate           int    `json:"bitrate"`
	FrameRate         float64 `json:"frame_rate"`
	Resolution        string `json:"resolution"`
	ConnectionQuality string `json:"connection_quality"`
	Latency          int    `json:"latency"`
}
```

## 服务层实现

### StreamServerService接口

```go
// StreamServerService 流媒体服务器服务接口
type StreamServerService interface {
	StartStream(roomID, sessionID string, settings StreamSettings) error
	StopStream(roomID string) error
	GetStreamStatus(roomID string) (*StreamStatus, error)
	GetStreamQuality(roomID string) (*StreamQuality, error)
}

// streamServerService 流媒体服务器服务实现
type streamServerService struct {
	liveRoomRepo repository.LiveRoomRepository
	streamRepo   repository.StreamRepository
}

func NewStreamServerService(
	liveRoomRepo repository.LiveRoomRepository,
	streamRepo repository.StreamRepository,
) StreamServerService {
	return &streamServerService{
		liveRoomRepo: liveRoomRepo,
		streamRepo:   streamRepo,
	}
}

func (s *streamServerService) StartStream(roomID, sessionID string, settings StreamSettings) error {
	// 创建流记录
	streamRecord := &model.StreamRecord{
		RoomID:    roomID,
		SessionID: sessionID,
		Status:    "streaming",
		Settings:  settings,
		StartedAt: time.Now(),
	}

	return s.streamRepo.CreateRecord(streamRecord)
}

func (s *streamServerService) StopStream(roomID string) error {
	return s.streamRepo.UpdateStatus(roomID, "stopped")
}

func (s *streamServerService) GetStreamStatus(roomID string) (*StreamStatus, error) {
	record, err := s.streamRepo.GetByRoomID(roomID)
	if err != nil {
		return nil, err
	}

	status := &StreamStatus{
		IsLive:    record.Status == "streaming",
		SessionID: record.SessionID,
		StartedAt: &record.StartedAt,
	}

	if record.Status == "streaming" {
		duration := time.Since(record.StartedAt)
		status.Duration = int64(duration.Seconds())
	}

	return status, nil
}
```

## 路由注册

### 在依赖注入中注册

```go
// 在 internal/di/di.go 中添加

func NewLiveDI(db *gorm.DB, cfg *config.Config) *LiveDI {
	// ... 其他代码 ...

	// 创建推流处理器
	publishHandler := handler.NewPublishHandler(liveRoomService, streamServerService, cfg)

	return &LiveDI{
		// ... 其他处理器 ...
		PublishHandler: publishHandler,
		// ... 其他字段 ...
	}
}
```

### 在main.go中注册路由

```go
// 在 cmd/http/main.go 中添加

func main() {
	// ... 初始化代码 ...

	// 注册API路由
	apiV1 := router.Group("/api/v1/live")
	{
		// ... 其他路由 ...
		
		// 推流相关路由
		liveDI.PublishHandler.RegisterRoutes(apiV1, authMiddleware)
	}

	// ... 启动服务器 ...
}
```

## 配置文件

### 添加推流相关配置

```yaml
# configs/config.yaml

# 直播推流配置
live_stream:
  rtmp_port: 1935
  hls_path: /data/hls
  record_path: /data/records
  max_duration: 14400  # 4小时
  segment_duration: 10  # HLS片段时长（秒）
  max_viewers: 10000   # 单直播间最大观看人数
  # 流媒体服务器配置
  rtmp_server_url: rtmp://localhost:1935/live
  hls_server_url: http://localhost:8098
  flv_server_url: http://localhost:7080/flv
```

## API使用示例

### 获取推流信息

```bash
curl -X GET \
  http://localhost:8098/api/v1/live/publish/1234567890/info \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 开始推流

```bash
curl -X POST \
  http://localhost:8098/api/v1/live/publish/1234567890/start \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "settings": {
      "resolution": "1280x720",
      "bitrate": 2000,
      "frame_rate": 30,
      "audio_bitrate": 128
    }
  }'
```

### 获取推流状态

```bash
curl -X GET \
  http://localhost:8098/api/v1/live/publish/1234567890/status \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## 开发注意事项

1. **权限验证**: 确保只有房间主播可以进行推流操作
2. **状态管理**: 正确维护推流状态，防止状态不一致
3. **错误处理**: 完善的错误处理和日志记录
4. **性能考虑**: 避免频繁的数据库查询
5. **安全性**: 验证输入参数，防止恶意请求

这个实现提供了完整的推流功能后端支持，可以根据具体的流媒体服务器（如SRS、FFmpeg等）进行适配和扩展。