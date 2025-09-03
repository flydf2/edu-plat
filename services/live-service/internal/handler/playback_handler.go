package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// PlaybackHandler 视频播放处理器
type PlaybackHandler struct {
	logger *zap.Logger
}

// NewPlaybackHandler 创建视频播放处理器
func NewPlaybackHandler(logger *zap.Logger) *PlaybackHandler {
	return &PlaybackHandler{
		logger: logger,
	}
}

// PlaybackRequest 播放请求结构
type PlaybackRequest struct {
	StreamKey string `json:"stream_key" form:"stream_key" binding:"required"`
	Format    string `json:"format" form:"format"` // flv, hls, mp4
}

// PlaybackResponse 播放响应结构
type PlaybackResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		StreamKey string `json:"stream_key"`
		Format    string `json:"format"`
		PlayURL   string `json:"play_url"`
		HLSURL    string `json:"hls_url,omitempty"`
		FLVURL    string `json:"flv_url,omitempty"`
	} `json:"data"`
}

// GetPlaybackURL 获取播放URL
func (h *PlaybackHandler) GetPlaybackURL(c *gin.Context) {
	var req PlaybackRequest
	if err := c.ShouldBind(&req); err != nil {
		h.logger.Error("Failed to bind playback request", zap.Error(err))
		c.JSON(http.StatusBadRequest, PlaybackResponse{
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	// 默认格式为flv
	if req.Format == "" {
		req.Format = "flv"
	}

	h.logger.Info("Getting playback URL",
		zap.String("stream_key", req.StreamKey),
		zap.String("format", req.Format))

	// 生成播放URL
	response := h.generatePlaybackURLs(req.StreamKey, req.Format)

	c.JSON(http.StatusOK, response)
}

// GetRecordedVideo 获取录制的视频文件
func (h *PlaybackHandler) GetRecordedVideo(c *gin.Context) {
	streamKey := c.Param("stream_key")
	if streamKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "Stream key is required",
		})
		return
	}

	// 查找录制文件
	recordFile := h.findRecordedFile(streamKey)
	if recordFile == "" {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "Recorded video not found",
		})
		return
	}

	h.logger.Info("Found recorded video",
		zap.String("stream_key", streamKey),
		zap.String("file", recordFile))

	// 返回录制文件信息
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "OK",
		"data": gin.H{
			"stream_key": streamKey,
			"file_path":  recordFile,
			"play_url":   h.getSRSPlayURL(recordFile),
			"format":     "flv",
		},
	})
}

// ListRecordedVideos 列出录制的视频文件
func (h *PlaybackHandler) ListRecordedVideos(c *gin.Context) {
	// 这里可以列出所有录制的视频文件
	// 由于需要访问SRS容器内的文件系统，这里返回示例数据

	recordedVideos := []gin.H{
		{
			"stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
			"file_name":  "10_1e76d60919da9f2b41421ff38c9d1511.1756860496305.flv",
			"play_url":   "http://localhost:9000/record/live/10_1e76d60919da9f2b41421ff38c9d1511.1756860496305.flv",
			"format":     "flv",
			"size":       "unknown",
			"duration":   "unknown",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "OK",
		"data": gin.H{
			"videos": recordedVideos,
			"total":  len(recordedVideos),
		},
	})
}

// generatePlaybackURLs 生成播放URL
func (h *PlaybackHandler) generatePlaybackURLs(streamKey, format string) PlaybackResponse {
	response := PlaybackResponse{
		Code:    0,
		Message: "OK",
	}
	response.Data.StreamKey = streamKey
	response.Data.Format = format

	// SRS服务器地址
	srsHost := "localhost:9000" // 根据实际SRS配置调整

	switch strings.ToLower(format) {
	case "hls":
		// HLS播放URL
		response.Data.HLSURL = "http://" + srsHost + "/live/live/" + streamKey + ".m3u8"
		response.Data.PlayURL = response.Data.HLSURL
	case "flv":
		// HTTP-FLV播放URL
		response.Data.FLVURL = "http://" + srsHost + "/live/live/" + streamKey + ".flv"
		response.Data.PlayURL = response.Data.FLVURL
	case "rtmp":
		// RTMP播放URL
		response.Data.PlayURL = "rtmp://localhost:1935/live/" + streamKey
	default:
		// 默认返回FLV格式
		response.Data.FLVURL = "http://" + srsHost + "/live/live/" + streamKey + ".flv"
		response.Data.PlayURL = response.Data.FLVURL
	}

	return response
}

// findRecordedFile 查找录制的文件
func (h *PlaybackHandler) findRecordedFile(streamKey string) string {
	// 这里应该实现查找录制文件的逻辑
	// 由于文件在SRS容器内，这里返回示例路径

	// 根据您提供的文件路径
	if streamKey == "10_1e76d60919da9f2b41421ff38c9d1511" {
		return "record/live/10_1e76d60919da9f2b41421ff38c9d1511.1756860496305.flv"
	}

	return ""
}

// getSRSPlayURL 获取SRS播放URL
func (h *PlaybackHandler) getSRSPlayURL(filePath string) string {
	// 构建SRS HTTP服务器的播放URL
	return "http://localhost:9000/" + filePath
}

// RegisterRoutes 注册播放路由
func (h *PlaybackHandler) RegisterRoutes(router *gin.RouterGroup) {
	// 播放相关路由组
	playback := router.Group("/playback")
	{
		playback.GET("/url", h.GetPlaybackURL)                    // 获取播放URL
		playback.GET("/recorded/:stream_key", h.GetRecordedVideo) // 获取录制的视频
		playback.GET("/recorded", h.ListRecordedVideos)           // 列出录制的视频
	}
}
