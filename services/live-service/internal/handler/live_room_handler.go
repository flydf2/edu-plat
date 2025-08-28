package handler

import (
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/live-service/pkg/utils"
	"github.com/gin-gonic/gin"
)

// LiveRoomHandler 直播间处理器
type LiveRoomHandler struct {
	roomService service.LiveRoomService
}

// NewLiveRoomHandler 创建直播间处理器实例
func NewLiveRoomHandler(roomService service.LiveRoomService) *LiveRoomHandler {
	return &LiveRoomHandler{
		roomService: roomService,
	}
}

// RegisterRoutes 注册直播间路由
func (h *LiveRoomHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	rooms := router.Group("/rooms")

	// 公开接口
	rooms.GET("", h.GetLiveRooms)               // 获取直播间列表
	rooms.GET("/all", h.GetAllRooms)            // 获取所有房间列表
	rooms.GET("/:roomId", h.GetRoom)            // 获取直播间详情
	rooms.POST("/:roomId/like", h.LikeRoom)     // 点赞直播间
	rooms.POST("/:roomId/share", h.ShareRoom)   // 分享直播间
	rooms.GET("/:roomId/stats", h.GetRoomStats) // 获取直播间统计

	// 需要认证的接口
	authorized := rooms.Group("")
	authorized.Use(authMiddleware.JWTAuth())
	{
		authorized.POST("", h.CreateRoom)              // 创建直播间
		authorized.PUT("/:roomId", h.UpdateRoom)       // 更新直播间
		authorized.DELETE("/:roomId", h.DeleteRoom)    // 删除直播间
		authorized.POST("/:roomId/start", h.StartLive) // 开始直播
		authorized.POST("/:roomId/stop", h.StopLive)   // 结束直播
		authorized.POST("/:roomId/pause", h.PauseLive) // 暂停直播
		authorized.GET("/my", h.GetMyRooms)            // 获取我的直播间
	}
}

// CreateRoomRequest 创建直播间请求
type CreateRoomRequest struct {
	Title       string `json:"title" binding:"required,max=100"`
	Description string `json:"description" binding:"max=500"`
	Category    string `json:"category" binding:"max=50"`
	Tags        string `json:"tags" binding:"max=500"`
}

// UpdateRoomRequest 更新直播间请求
type UpdateRoomRequest struct {
	Title       string `json:"title" binding:"required,max=100"`
	Description string `json:"description" binding:"max=500"`
	Category    string `json:"category" binding:"max=50"`
	Tags        string `json:"tags" binding:"max=500"`
}

// CreateRoom 创建直播间
func (h *LiveRoomHandler) CreateRoom(c *gin.Context) {
	var req CreateRoomRequest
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

	// 将uint转换为uint64
	userID64 := uint64(userID)

	room, err := h.roomService.CreateRoom(userID64, req.Title, req.Description, req.Category)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, room)
}

// GetRoom 获取直播间详情
func (h *LiveRoomHandler) GetRoom(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	room, err := h.roomService.GetRoom(roomID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, room)
}

// UpdateRoom 更新直播间
func (h *LiveRoomHandler) UpdateRoom(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	var req UpdateRoomRequest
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

	// 将uint转换为uint64
	userID64 := uint64(userID)

	err = h.roomService.UpdateRoom(roomID, userID64, req.Title, req.Description, req.Category)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "更新成功"})
}

// DeleteRoom 删除直播间
func (h *LiveRoomHandler) DeleteRoom(c *gin.Context) {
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

	// 将uint转换为uint64
	userID64 := uint64(userID)
	if err := h.roomService.DeleteRoom(roomID, userID64); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "删除成功"})
}

// StartLive 开始直播
func (h *LiveRoomHandler) StartLive(c *gin.Context) {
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

	// 将uint转换为uint64
	userID64 := uint64(userID)
	if err := h.roomService.StartLive(roomID, userID64); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 重新获取房间信息返回给前端
	room, err := h.roomService.GetRoom(roomID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, room)
}

// StopLive 结束直播
func (h *LiveRoomHandler) StopLive(c *gin.Context) {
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

	// 将uint转换为uint64
	userID64 := uint64(userID)
	if err := h.roomService.StopLive(roomID, userID64); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 重新获取房间信息返回给前端
	room, err := h.roomService.GetRoom(roomID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, room)
}

// PauseLive 暂停直播
func (h *LiveRoomHandler) PauseLive(c *gin.Context) {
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

	// 将uint转换为uint64
	userID64 := uint64(userID)
	if err := h.roomService.PauseLive(roomID, userID64); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 重新获取房间信息返回给前端
	room, err := h.roomService.GetRoom(roomID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, room)
}

// GetLiveRooms 获取直播间列表
func (h *LiveRoomHandler) GetLiveRooms(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	rooms, total, err := h.roomService.GetLiveRooms(page, pageSize)
	if err != nil {
		response.InternalServerError(c, "获取直播间列表失败")
		return
	}

	response.Success(c, gin.H{
		"rooms": rooms,
		"pagination": gin.H{
			"page":      page,
			"page_size": pageSize,
			"total":     total,
		},
	})
}

// GetAllRooms 获取所有房间列表
func (h *LiveRoomHandler) GetAllRooms(c *gin.Context) {
	rooms, err := h.roomService.GetAllRooms()
	if err != nil {
		response.InternalServerError(c, "获取所有房间列表失败")
		return
	}

	response.Success(c, rooms)
}

// GetMyRooms 获取我的直播间
func (h *LiveRoomHandler) GetMyRooms(c *gin.Context) {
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

	// 将uint转换为uint64
	userID64 := uint64(userID)
	rooms, err := h.roomService.GetUserRooms(userID64)
	if err != nil {
		response.InternalServerError(c, "获取直播间列表失败")
		return
	}

	response.Success(c, gin.H{
		"rooms": rooms,
	})
}

// LikeRoom 点赞直播间
func (h *LiveRoomHandler) LikeRoom(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	if err := h.roomService.LikeRoom(roomID); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "点赞成功"})
}

// ShareRoom 分享直播间
func (h *LiveRoomHandler) ShareRoom(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	if err := h.roomService.ShareRoom(roomID); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "分享成功"})
}

// GetRoomStats 获取直播间统计
func (h *LiveRoomHandler) GetRoomStats(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	stats, err := h.roomService.GetRoomStats(roomID)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, stats)
}
