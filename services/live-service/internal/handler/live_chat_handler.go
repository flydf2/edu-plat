package handler

import (
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/live-service/pkg/utils"
	"github.com/gin-gonic/gin"
)

// LiveChatHandler 直播聊天处理器
type LiveChatHandler struct {
	chatService service.LiveChatService
}

// NewLiveChatHandler 创建直播聊天处理器实例
func NewLiveChatHandler(chatService service.LiveChatService) *LiveChatHandler {
	return &LiveChatHandler{
		chatService: chatService,
	}
}

// RegisterRoutes 注册直播聊天路由
func (h *LiveChatHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	chats := router.Group("/rooms/:roomId/chats")

	// 公开接口
	chats.GET("", h.GetRoomChats)          // 获取聊天记录
	chats.GET("/recent", h.GetRecentChats) // 获取最近消息

	// 需要认证的接口
	authorized := chats.Group("")
	authorized.Use(authMiddleware.JWTAuth())
	{
		authorized.POST("/message", h.SendMessage)        // 发送消息
		authorized.POST("/gift", h.SendGift)              // 发送礼物
		authorized.DELETE("/:messageId", h.DeleteMessage) // 删除消息
	}

	// 系统接口（需要管理员权限，这里简化处理）
	system := chats.Group("/system")
	system.Use(authMiddleware.JWTAuth())
	{
		system.POST("/message", h.SendSystemMessage) // 发送系统消息
	}
}

// SendMessageRequest 发送消息请求
type SendMessageRequest struct {
	Message string `json:"message" binding:"required,max=500"`
}

// SendGiftRequest 发送礼物请求
type SendGiftRequest struct {
	GiftID    uint `json:"gift_id" binding:"required"`
	GiftCount int  `json:"gift_count" binding:"required,min=1,max=999"`
}

// SendSystemMessageRequest 发送系统消息请求
type SendSystemMessageRequest struct {
	Message string `json:"message" binding:"required,max=500"`
}

// SendMessage 发送聊天消息
func (h *LiveChatHandler) SendMessage(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 获取用户信息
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

	username, _ := c.Get("username")
	usernameStr, _ := username.(string)

	// 这里简化处理，实际应该从用户服务获取头像
	avatar := ""

	chat, err := h.chatService.SendMessage(roomID, userID, usernameStr, avatar, req.Message)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, chat)
}

// SendGift 发送礼物
func (h *LiveChatHandler) SendGift(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	var req SendGiftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 获取用户信息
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

	username, _ := c.Get("username")
	usernameStr, _ := username.(string)

	// 这里简化处理，实际应该从用户服务获取头像
	avatar := ""

	chat, err := h.chatService.SendGift(roomID, userID, usernameStr, avatar, req.GiftID, req.GiftCount)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, chat)
}

// SendSystemMessage 发送系统消息
func (h *LiveChatHandler) SendSystemMessage(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	var req SendSystemMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 这里应该验证用户是否有发送系统消息的权限
	// 简化处理，实际应该检查用户角色

	chat, err := h.chatService.SendSystemMessage(roomID, req.Message)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, chat)
}

// GetRoomChats 获取直播间聊天记录
func (h *LiveChatHandler) GetRoomChats(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	chats, total, err := h.chatService.GetRoomChats(roomID, page, pageSize)
	if err != nil {
		response.InternalServerError(c, "获取聊天记录失败")
		return
	}

	response.Success(c, gin.H{
		"chats": chats,
		"pagination": gin.H{
			"page":      page,
			"page_size": pageSize,
			"total":     total,
		},
	})
}

// GetRecentChats 获取最近的聊天消息
func (h *LiveChatHandler) GetRecentChats(c *gin.Context) {
	roomID := c.Param("roomId")
	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if limit > 100 {
		limit = 100
	}

	chats, err := h.chatService.GetRecentChats(roomID, limit)
	if err != nil {
		response.InternalServerError(c, "获取最近消息失败")
		return
	}

	response.Success(c, gin.H{
		"chats": chats,
		"count": len(chats),
	})
}

// DeleteMessage 删除聊天消息
func (h *LiveChatHandler) DeleteMessage(c *gin.Context) {
	roomID := c.Param("roomId")
	messageIDStr := c.Param("messageId")

	if roomID == "" {
		response.BadRequest(c, "直播间ID不能为空")
		return
	}

	messageID, err := strconv.ParseUint(messageIDStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的消息ID")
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

	if err := h.chatService.DeleteMessage(uint(messageID), userID); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "删除成功"})
}
