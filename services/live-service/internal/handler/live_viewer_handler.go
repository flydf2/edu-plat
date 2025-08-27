package handler

import (
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/live-service/pkg/utils"
	"github.com/gin-gonic/gin"
)

// LiveViewerHandler 直播观看处理器
type LiveViewerHandler struct {
	viewerService service.LiveViewerService
}

// NewLiveViewerHandler 创建直播观看处理器实例
func NewLiveViewerHandler(viewerService service.LiveViewerService) *LiveViewerHandler {
	return &LiveViewerHandler{
		viewerService: viewerService,
	}
}

// RegisterRoutes 注册直播观看路由
func (h *LiveViewerHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	viewers := router.Group("/rooms/:roomId/viewers")

	// 公开接口
	viewers.GET("", h.GetRoomViewers)       // 获取观众列表
	viewers.GET("/count", h.GetViewerCount) // 获取观看人数

	// 需要认证的接口
	authorized := viewers.Group("")
	authorized.Use(authMiddleware.JWTAuth())
	{
		authorized.POST("/join", h.JoinRoom)       // 加入直播间
		authorized.POST("/leave", h.LeaveRoom)     // 离开直播间
		authorized.POST("/heartbeat", h.Heartbeat) // 心跳保活
	}
}

// JoinRoomRequest 加入直播间请求
type JoinRoomRequest struct {
	Platform string `json:"platform" binding:"required"` // web, mobile, app
}

// JoinRoom 加入直播间
func (h *LiveViewerHandler) JoinRoom(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	var req JoinRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 获取用户ID
	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "无效的用户信息")
		return
	}
	userID, err := utils.ParseUserID(userIDValue)
	if err != nil {
		response.Unauthorized(c, "无效的用户信息")
		return
	}

	// 获取请求信息
	userAgent := c.Request.UserAgent()
	ip := c.ClientIP()

	viewer, err := h.viewerService.JoinRoom(roomID, userID, userAgent, ip, req.Platform)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, viewer)
}

// LeaveRoom 离开直播间
func (h *LiveViewerHandler) LeaveRoom(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	// 获取用户ID
	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "无效的用户信息")
		return
	}
	userID, err := utils.ParseUserID(userIDValue)
	if err != nil {
		response.Unauthorized(c, "无效的用户信息")
		return
	}

	if err := h.viewerService.LeaveRoom(roomID, userID); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "离开成功"})
}

// Heartbeat 心跳保活
func (h *LiveViewerHandler) Heartbeat(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	// 获取用户ID
	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "无效的用户信息")
		return
	}
	userID, err := utils.ParseUserID(userIDValue)
	if err != nil {
		response.Unauthorized(c, "无效的用户信息")
		return
	}

	if err := h.viewerService.UpdateViewerActivity(roomID, userID); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "心跳成功"})
}

// GetRoomViewers 获取直播间观众列表
func (h *LiveViewerHandler) GetRoomViewers(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	viewers, total, err := h.viewerService.GetRoomViewers(roomID, page, pageSize)
	if err != nil {
		response.InternalServerError(c, "获取观众列表失败")
		return
	}

	response.Success(c, gin.H{
		"viewers": viewers,
		"pagination": gin.H{
			"page":      page,
			"page_size": pageSize,
			"total":     total,
		},
	})
}

// GetViewerCount 获取观看人数
func (h *LiveViewerHandler) GetViewerCount(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	count, err := h.viewerService.GetViewerCount(roomID)
	if err != nil {
		response.InternalServerError(c, "获取观看人数失败")
		return
	}

	response.Success(c, gin.H{
		"count":   count,
		"room_id": roomID,
	})
}
