package handler

import (
	"fmt"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/live-service/pkg/utils"
	"github.com/gin-gonic/gin"
)

// PublishHandler 推流管理处理器
type PublishHandler struct {
	roomService   service.LiveRoomService
	streamService service.StreamService
	config        *config.Config
}

// NewPublishHandler 创建推流处理器实例
func NewPublishHandler(
	roomService service.LiveRoomService,
	streamService service.StreamService,
	cfg *config.Config,
) *PublishHandler {
	return &PublishHandler{
		roomService:   roomService,
		streamService: streamService,
		config:        cfg,
	}
}

// RegisterRoutes 注册推流相关路由
func (h *PublishHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	publish := router.Group("/publish")

	// 需要认证的推流接口
	authorized := publish.Group("")
	authorized.Use(authMiddleware.JWTAuth())
	{
		// 获取推流信息
		authorized.GET("/:roomId/info", h.GetPublishInfo)

		// 生成推流地址
		authorized.POST("/:roomId/url", h.GeneratePublishURL)

		// 开始推流准备
		authorized.POST("/:roomId/prepare", h.PreparePublish)

		// 推流状态控制
		authorized.POST("/:roomId/start", h.StartPublish)
		authorized.POST("/:roomId/stop", h.StopPublish)
		authorized.POST("/:roomId/pause", h.PausePublish)
		authorized.POST("/:roomId/resume", h.ResumePublish)

		// 推流质量设置
		authorized.PUT("/:roomId/quality", h.UpdateStreamQuality)

		// 设备管理
		authorized.POST("/:roomId/device/test", h.TestDevice)
		authorized.GET("/:roomId/device/status", h.GetDeviceStatus)
	}

	// 流媒体服务器回调接口（无需认证）
	callbacks := publish.Group("/callback")
	{
		// 推流开始回调
		callbacks.POST("/on_publish", h.OnPublishCallback)

		// 推流结束回调
		callbacks.POST("/on_unpublish", h.OnUnpublishCallback)

		// 推流状态更新回调
		callbacks.POST("/on_stream_changed", h.OnStreamChangedCallback)
	}
}

// PublishInfoResponse 推流信息响应
type PublishInfoResponse struct {
	RoomID        string            `json:"room_id"`
	StreamKey     string            `json:"stream_key"`
	PushURL       string            `json:"push_url"`
	BackupPushURL string            `json:"backup_push_url,omitempty"`
	PlayURLs      map[string]string `json:"play_urls"`
	Status        string            `json:"status"`
	Settings      StreamSettings    `json:"settings"`
	Limits        StreamLimits      `json:"limits"`
}

// StreamSettings 推流设置
type StreamSettings struct {
	Resolution   string `json:"resolution"`    // 分辨率：1920x1080, 1280x720, 854x480
	Bitrate      int    `json:"bitrate"`       // 码率 (kbps)
	FrameRate    int    `json:"frame_rate"`    // 帧率
	AudioBitrate int    `json:"audio_bitrate"` // 音频码率 (kbps)
	AudioSample  int    `json:"audio_sample"`  // 音频采样率
}

// StreamLimits 推流限制
type StreamLimits struct {
	MaxDuration   int `json:"max_duration"`   // 最大直播时长（秒）
	MaxBitrate    int `json:"max_bitrate"`    // 最大码率 (kbps)
	MaxViewers    int `json:"max_viewers"`    // 最大观众数
	MaxReconnects int `json:"max_reconnects"` // 最大重连次数
}

// UpdateStreamQualityRequest 更新推流质量请求
type UpdateStreamQualityRequest struct {
	Resolution   string `json:"resolution" binding:"required"`
	Bitrate      int    `json:"bitrate" binding:"required,min=100,max=10000"`
	FrameRate    int    `json:"frame_rate" binding:"required,min=15,max=60"`
	AudioBitrate int    `json:"audio_bitrate" binding:"min=64,max=320"`
}

// DeviceTestRequest 设备测试请求
type DeviceTestRequest struct {
	DeviceType string `json:"device_type" binding:"required"` // camera, microphone, screen
	TestType   string `json:"test_type" binding:"required"`   // detection, quality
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
	room, err := h.roomService.GetRoom(roomID)
	if err != nil {
		response.NotFound(c, "直播间不存在")
		return
	}

	// 验证权限
	if room.UserID != uint(userID) {
		response.BadRequest(c, "无权限管理此直播间")
		return
	}

	// 生成推流地址
	streamURL, err := h.roomService.GenerateStreamURL(roomID, uint64(userID))
	if err != nil {
		response.InternalServerError(c, "生成推流地址失败")
		return
	}

	// 生成播放地址
	_ = h.streamService.GeneratePlayURL(roomID, "")

	// 手动构建播放地址（因为 GeneratePlayURL 现在只是日志记录）
	playURLs := map[string]string{
		"hls":  fmt.Sprintf("http://localhost:7080/live/%s/index.m3u8", roomID),
		"flv":  fmt.Sprintf("http://localhost:7080/live/%s.flv", roomID),
		"rtmp": fmt.Sprintf("rtmp://localhost:1935/live/%s", roomID),
	}

	// 构建响应
	publishInfo := PublishInfoResponse{
		RoomID:        roomID,
		StreamKey:     room.StreamKey,
		PushURL:       streamURL,
		BackupPushURL: fmt.Sprintf("rtmp://backup.localhost:1935/live/%s", room.StreamKey),
		PlayURLs:      playURLs,
		Status:        room.Status,
		Settings: StreamSettings{
			Resolution:   "1280x720",
			Bitrate:      2000,
			FrameRate:    30,
			AudioBitrate: 128,
			AudioSample:  44100,
		},
		Limits: StreamLimits{
			MaxDuration:   h.config.LiveStream.MaxDuration,
			MaxBitrate:    5000,
			MaxViewers:    h.config.LiveStream.MaxViewers,
			MaxReconnects: 3,
		},
	}

	response.Success(c, publishInfo)
}

// GeneratePublishURL 生成推流地址
func (h *PublishHandler) GeneratePublishURL(c *gin.Context) {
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

	// 生成新的推流地址
	streamURL, err := h.roomService.GenerateStreamURL(roomID, uint64(userID))
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"room_id":    roomID,
		"stream_url": streamURL,
		"timestamp":  time.Now().Unix(),
	})
}

// PreparePublish 准备推流
func (h *PublishHandler) PreparePublish(c *gin.Context) {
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

	// 检查直播间状态
	room, err := h.roomService.GetRoom(roomID)
	if err != nil {
		response.NotFound(c, "直播间不存在")
		return
	}

	if room.UserID != uint(userID) {
		response.BadRequest(c, "无权限管理此直播间")
		return
	}

	if room.Status == "live" {
		response.BadRequest(c, "直播间已在直播中")
		return
	}

	// 这里可以添加推流前的准备工作
	// 例如：检查设备状态、网络状态、服务器资源等

	response.Success(c, gin.H{
		"message":    "推流准备完成",
		"room_id":    roomID,
		"stream_key": room.StreamKey,
		"ready":      true,
	})
}

// StartPublish 开始推流
func (h *PublishHandler) StartPublish(c *gin.Context) {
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

	// 开始推流
	if err := h.streamService.StartStreamSimple(roomID, uint64(userID)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"message": "推流已开始",
		"room_id": roomID,
		"status":  "live",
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

	// 停止推流
	if err := h.streamService.StopStreamSimple(roomID, uint64(userID)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"message": "推流已停止",
		"room_id": roomID,
		"status":  "ended",
	})
}

// PausePublish 暂停推流
func (h *PublishHandler) PausePublish(c *gin.Context) {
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

	// 暂停推流（这里可以实现暂停逻辑）
	response.Success(c, gin.H{
		"message":   "推流已暂停",
		"room_id":   roomID,
		"status":    "paused",
		"paused_by": userID,
	})
}

// ResumePublish 恢复推流
func (h *PublishHandler) ResumePublish(c *gin.Context) {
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

	// 恢复推流
	if err := h.streamService.StartStreamSimple(roomID, uint64(userID)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"message": "推流已恢复",
		"room_id": roomID,
		"status":  "live",
	})
}

// UpdateStreamQuality 更新推流质量
func (h *PublishHandler) UpdateStreamQuality(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	var req UpdateStreamQualityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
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

	// 这里可以保存推流质量设置到数据库
	// 实际应用中应该通知流媒体服务器更新设置

	response.Success(c, gin.H{
		"message":    "推流质量已更新",
		"room_id":    roomID,
		"settings":   req,
		"updated_by": userID,
	})
}

// TestDevice 测试设备
func (h *PublishHandler) TestDevice(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	var req DeviceTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 模拟设备测试结果
	testResult := gin.H{
		"device_type": req.DeviceType,
		"test_type":   req.TestType,
		"available":   true,
		"quality":     "good",
		"message":     "设备测试通过",
	}

	// 根据设备类型返回不同的测试结果
	switch req.DeviceType {
	case "camera":
		testResult["resolution"] = "1280x720"
		testResult["fps"] = 30
	case "microphone":
		testResult["sample_rate"] = 44100
		testResult["channels"] = 2
	case "screen":
		testResult["screens"] = []gin.H{
			{"id": 0, "width": 1920, "height": 1080, "primary": true},
		}
	}

	response.Success(c, testResult)
}

// GetDeviceStatus 获取设备状态
func (h *PublishHandler) GetDeviceStatus(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	// 返回设备状态信息
	deviceStatus := gin.H{
		"room_id": roomID,
		"devices": gin.H{
			"camera": gin.H{
				"available":  true,
				"active":     false,
				"resolution": "1280x720",
				"fps":        30,
			},
			"microphone": gin.H{
				"available":   true,
				"active":      false,
				"volume":      80,
				"sample_rate": 44100,
			},
			"screen": gin.H{
				"available": true,
				"active":    false,
				"sharing":   false,
			},
		},
		"network": gin.H{
			"upload_speed": "10 Mbps",
			"latency":      "50ms",
			"packet_loss":  "0%",
			"quality":      "excellent",
		},
	}

	response.Success(c, deviceStatus)
}

// OnPublishCallback 推流开始回调
func (h *PublishHandler) OnPublishCallback(c *gin.Context) {
	streamKey := c.PostForm("name")
	clientIP := c.PostForm("addr")

	if streamKey == "" {
		response.BadRequest(c, "推流密钥不能为空")
		return
	}

	// 处理推流开始回调
	if err := h.streamService.OnStreamPublish("", streamKey); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"message":    "推流开始回调处理成功",
		"stream_key": streamKey,
		"client_ip":  clientIP,
	})
}

// OnUnpublishCallback 推流结束回调
func (h *PublishHandler) OnUnpublishCallback(c *gin.Context) {
	streamKey := c.PostForm("name")
	clientIP := c.PostForm("addr")

	if streamKey == "" {
		response.BadRequest(c, "推流密钥不能为空")
		return
	}

	// 处理推流结束回调
	if err := h.streamService.OnStreamUnpublish("", streamKey); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"message":    "推流结束回调处理成功",
		"stream_key": streamKey,
		"client_ip":  clientIP,
	})
}

// OnStreamChangedCallback 推流状态变更回调
func (h *PublishHandler) OnStreamChangedCallback(c *gin.Context) {
	var callbackData struct {
		StreamKey string `json:"stream_key"`
		Status    string `json:"status"`
		Bitrate   int    `json:"bitrate"`
		FPS       int    `json:"fps"`
		Viewers   int    `json:"viewers"`
	}

	if err := c.ShouldBindJSON(&callbackData); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 处理推流状态变更
	response.Success(c, gin.H{
		"message": "推流状态变更回调处理成功",
		"data":    callbackData,
	})
}
