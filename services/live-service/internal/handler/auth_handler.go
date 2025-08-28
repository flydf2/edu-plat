package handler

import (
	"net/http"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/gin-gonic/gin"
)

// AuthHandler SRS认证回调处理器
type AuthHandler struct {
	streamService ossrs.StreamManager
	roomService   service.LiveRoomService
}

// NewAuthHandler 创建认证处理器实例
func NewAuthHandler(
	streamService service.StreamService,
	roomService service.LiveRoomService,
) *AuthHandler {
	return &AuthHandler{
		streamService: streamService,
		roomService:   roomService,
	}
}

// RegisterRoutes 注册认证回调路由
func (h *AuthHandler) RegisterRoutes(router *gin.RouterGroup) {
	auth := router.Group("/auth")
	{
		// SRS推流认证回调
		auth.POST("/publish", h.AuthorizePublish)

		// SRS播放认证回调
		auth.POST("/play", h.AuthorizePlay)
	}
}

// SRSAuthRequest SRS认证请求参数
type SRSAuthRequest struct {
	Action    string `json:"action" form:"action"`         // publish/play
	ClientID  string `json:"client_id" form:"client_id"`   // 客户端ID
	IP        string `json:"ip" form:"ip"`                 // 客户端IP
	VHost     string `json:"vhost" form:"vhost"`           // 虚拟主机
	App       string `json:"app" form:"app"`               // 应用名称
	Stream    string `json:"stream" form:"stream"`         // 流名称
	Param     string `json:"param" form:"param"`           // 参数
	StreamURL string `json:"stream_url" form:"stream_url"` // 流地址
	StreamID  string `json:"stream_id" form:"stream_id"`   // 流ID
}

// AuthorizePublish 推流认证回调
func (h *AuthHandler) AuthorizePublish(c *gin.Context) {
	var req SRSAuthRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 1,
			"msg":  "参数错误",
		})
		return
	}

	// 从流名称中提取房间ID和流密钥
	// 格式: roomID_streamKey 或 streamKey
	streamKey := req.Stream

	// 验证流密钥是否有效
	room, err := h.roomService.GetRoomByStreamKey(streamKey)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{
			"code": 1,
			"msg":  "无效的推流密钥",
		})
		return
	}

	// 检查房间状态
	if room.Status == "live" {
		c.JSON(http.StatusForbidden, gin.H{
			"code": 1,
			"msg":  "房间已在直播中",
		})
		return
	}

	// 验证通过，允许推流
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "认证成功",
		"data": gin.H{
			"room_id":    room.RoomID,
			"stream_key": streamKey,
			"client_id":  req.ClientID,
		},
	})
}

// AuthorizePlay 播放认证回调
func (h *AuthHandler) AuthorizePlay(c *gin.Context) {
	var req SRSAuthRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 1,
			"msg":  "参数错误",
		})
		return
	}

	// 从流名称中提取房间ID
	roomID := req.Stream

	// 检查房间是否存在且正在直播
	room, err := h.roomService.GetRoom(roomID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{
			"code": 1,
			"msg":  "房间不存在",
		})
		return
	}

	// 检查房间是否正在直播
	if room.Status != "live" {
		c.JSON(http.StatusForbidden, gin.H{
			"code": 1,
			"msg":  "房间未开播",
		})
		return
	}

	// 验证通过，允许播放
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "认证成功",
		"data": gin.H{
			"room_id":   roomID,
			"client_id": req.ClientID,
		},
	})
}
