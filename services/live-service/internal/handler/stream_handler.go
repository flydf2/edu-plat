package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/gin-gonic/gin"
)

// StreamHandler HLS流媒体文件处理器
type StreamHandler struct {
	streamService service.StreamServerService
	config        *config.Config
}

// NewStreamHandler 创建流媒体处理器实例
func NewStreamHandler(streamService service.StreamServerService, cfg *config.Config) *StreamHandler {
	return &StreamHandler{
		streamService: streamService,
		config:        cfg,
	}
}

// RegisterRoutes 注册流媒体路由
func (h *StreamHandler) RegisterRoutes(router *gin.RouterGroup) {
	// HLS 流媒体文件服务
	hls := router.Group("/live")
	{
		// HLS 播放列表文件 (.m3u8) - 默认清晰度
		hls.GET("/:roomId/index.m3u8", h.ServeHLSPlaylist)

		// HLS 播放列表文件 (.m3u8) - 指定清晰度
		hls.GET("/:roomId/quality/:quality/index.m3u8", h.ServeHLSPlaylistWithQuality)

		// HLS 视频片段文件 (.ts) - 默认清晰度
		hls.GET("/:roomId/segment/:segment", h.ServeHLSSegment)

		// HLS 视频片段文件 (.ts) - 指定清晰度
		hls.GET("/:roomId/quality/:quality/segment/:segment", h.ServeHLSSegmentWithQuality)
	}

	// 流状态查询接口
	stream := router.Group("/stream")
	{
		stream.GET("/:roomId/status", h.GetStreamStatus)
		stream.GET("/:roomId/urls", h.GetPlayURLs)
	}
}

// ServeHLSPlaylist 提供HLS播放列表文件服务
func (h *StreamHandler) ServeHLSPlaylist(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "房间ID不能为空")
		return
	}

	// 验证直播间状态
	status, err := h.streamService.GetStreamStatus(roomID)
	if err != nil {
		response.NotFound(c, "直播间不存在或未开播")
		return
	}

	if !status.IsLive {
		response.BadRequest(c, "直播间未开播")
		return
	}

	// 构建m3u8文件路径
	hlsPath := h.config.LiveStream.HLSPath
	m3u8File := filepath.Join(hlsPath, roomID, "index.m3u8")

	// 检查文件是否存在
	if _, err := os.Stat(m3u8File); os.IsNotExist(err) {
		// 如果文件不存在，生成一个基本的m3u8文件内容
		h.generateBasicM3U8(c, roomID)
		return
	}

	// 设置正确的Content-Type
	c.Header("Content-Type", "application/vnd.apple.mpegurl")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	c.Header("Access-Control-Allow-Headers", "*")
	c.Header("Cache-Control", "no-cache")

	// 提供文件服务
	c.File(m3u8File)
}

// ServeHLSPlaylistWithQuality 提供指定清晰度的HLS播放列表
func (h *StreamHandler) ServeHLSPlaylistWithQuality(c *gin.Context) {
	roomID := c.Param("roomId")
	quality := c.Param("quality")

	if roomID == "" {
		response.BadRequest(c, "房间ID不能为空")
		return
	}

	// 验证直播间状态
	status, err := h.streamService.GetStreamStatus(roomID)
	if err != nil {
		response.NotFound(c, "直播间不存在或未开播")
		return
	}

	if !status.IsLive {
		response.BadRequest(c, "直播间未开播")
		return
	}

	// 构建指定清晰度的m3u8文件路径
	hlsPath := h.config.LiveStream.HLSPath
	m3u8File := filepath.Join(hlsPath, roomID, quality, "index.m3u8")

	// 检查文件是否存在
	if _, err := os.Stat(m3u8File); os.IsNotExist(err) {
		response.NotFound(c, "指定清晰度的流不存在")
		return
	}

	// 设置正确的Content-Type
	c.Header("Content-Type", "application/vnd.apple.mpegurl")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	c.Header("Access-Control-Allow-Headers", "*")
	c.Header("Cache-Control", "no-cache")

	// 提供文件服务
	c.File(m3u8File)
}

// ServeHLSSegment 提供HLS视频片段文件服务
func (h *StreamHandler) ServeHLSSegment(c *gin.Context) {
	roomID := c.Param("roomId")
	segment := c.Param("segment")

	if roomID == "" || segment == "" {
		response.BadRequest(c, "参数不完整")
		return
	}

	// 安全检查：确保segment只包含安全的文件名字符
	if !isValidSegmentName(segment) {
		response.BadRequest(c, "无效的片段文件名")
		return
	}

	// 构建片段文件路径
	hlsPath := h.config.LiveStream.HLSPath
	segmentFile := filepath.Join(hlsPath, roomID, segment)

	// 检查文件是否存在
	if _, err := os.Stat(segmentFile); os.IsNotExist(err) {
		response.NotFound(c, "视频片段不存在")
		return
	}

	// 设置正确的Content-Type
	if strings.HasSuffix(segment, ".ts") {
		c.Header("Content-Type", "video/mp2t")
	} else if strings.HasSuffix(segment, ".m4s") {
		c.Header("Content-Type", "video/iso.segment")
	}

	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	c.Header("Access-Control-Allow-Headers", "*")
	c.Header("Cache-Control", "public, max-age=31536000")

	// 提供文件服务
	c.File(segmentFile)
}

// ServeHLSSegmentWithQuality 提供指定清晰度的HLS视频片段
func (h *StreamHandler) ServeHLSSegmentWithQuality(c *gin.Context) {
	roomID := c.Param("roomId")
	quality := c.Param("quality")
	segment := c.Param("segment")

	if roomID == "" || quality == "" || segment == "" {
		response.BadRequest(c, "参数不完整")
		return
	}

	// 安全检查
	if !isValidSegmentName(segment) {
		response.BadRequest(c, "无效的片段文件名")
		return
	}

	// 构建片段文件路径
	hlsPath := h.config.LiveStream.HLSPath
	segmentFile := filepath.Join(hlsPath, roomID, quality, segment)

	// 检查文件是否存在
	if _, err := os.Stat(segmentFile); os.IsNotExist(err) {
		response.NotFound(c, "视频片段不存在")
		return
	}

	// 设置正确的Content-Type
	if strings.HasSuffix(segment, ".ts") {
		c.Header("Content-Type", "video/mp2t")
	} else if strings.HasSuffix(segment, ".m4s") {
		c.Header("Content-Type", "video/iso.segment")
	}

	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	c.Header("Access-Control-Allow-Headers", "*")
	c.Header("Cache-Control", "public, max-age=31536000")

	// 提供文件服务
	c.File(segmentFile)
}

// GetStreamStatus 获取流状态
func (h *StreamHandler) GetStreamStatus(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "房间ID不能为空")
		return
	}

	status, err := h.streamService.GetStreamStatus(roomID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, status)
}

// GetPlayURLs 获取播放地址
func (h *StreamHandler) GetPlayURLs(c *gin.Context) {
	roomID := c.Param("roomId")
	format := c.DefaultQuery("format", "")

	if roomID == "" {
		response.BadRequest(c, "房间ID不能为空")
		return
	}

	playURLs, err := h.streamService.GeneratePlayURL(roomID, format)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"room_id":   roomID,
		"play_urls": playURLs,
	})
}

// generateBasicM3U8 生成基本的m3u8文件内容
func (h *StreamHandler) generateBasicM3U8(c *gin.Context, roomID string) {
	// 生成基本的HLS播放列表内容
	m3u8Content := fmt.Sprintf(`#EXTM3U
#EXT-X-VERSION:3
#EXT-X-TARGETDURATION:%d
#EXT-X-MEDIA-SEQUENCE:0
#EXT-X-PLAYLIST-TYPE:EVENT
`, h.config.LiveStream.SegmentDuration)

	c.Header("Content-Type", "application/vnd.apple.mpegurl")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	c.Header("Access-Control-Allow-Headers", "*")
	c.Header("Cache-Control", "no-cache")

	c.String(http.StatusOK, m3u8Content)
}

// isValidSegmentName 验证片段文件名是否安全
func isValidSegmentName(segment string) bool {
	// 只允许字母、数字、点、下划线、连字符
	for _, char := range segment {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '.' || char == '_' || char == '-') {
			return false
		}
	}

	// 检查文件扩展名
	return strings.HasSuffix(segment, ".ts") ||
		strings.HasSuffix(segment, ".m4s") ||
		strings.HasSuffix(segment, ".m3u8")
}
