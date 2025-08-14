package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/edt-platform/service-edt-plat/services/message-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/message-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/message-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/message-service/pkg/utils"
	"github.com/gin-gonic/gin"
)

// MessageHandler 消息处理器
type MessageHandler struct {
	messageService service.MessageService
}

// NewMessageHandler 创建消息处理器实例
func NewMessageHandler(messageService service.MessageService) *MessageHandler {
	return &MessageHandler{
		messageService: messageService,
	}
}

// RegisterRoutes 注册消息相关路由
func (h *MessageHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	// 消息相关路由
	messageRoutes := router.Group("/messages")
	{
		messageRoutes.Use(authMiddleware.JWTAuth())
		messageRoutes.POST("", h.SendMessage)
		messageRoutes.GET("/chat/:chat_id", h.GetMessages)
		messageRoutes.DELETE("/:id", h.DeleteMessage)
		messageRoutes.POST("/:id/read", h.MarkAsRead)
	}

	// 聊天室相关路由
	chatRoutes := router.Group("/chats")
	{
		chatRoutes.Use(authMiddleware.JWTAuth())
		chatRoutes.POST("/private", h.CreatePrivateChat)
		chatRoutes.POST("/group", h.CreateGroupChat)
		chatRoutes.GET("/:id", h.GetChat)
		chatRoutes.GET("", h.GetUserChats)
		chatRoutes.POST("/:id/members", h.AddChatMember)
		chatRoutes.DELETE("/:id/members/:user_id", h.RemoveChatMember)
		chatRoutes.DELETE("/:id/session", h.DeleteChatSession)
		chatRoutes.POST("/:id/leave", h.LeaveChat)
	}

	// 统计相关路由
	statsRoutes := router.Group("/stats")
	{
		statsRoutes.Use(authMiddleware.JWTAuth())
		statsRoutes.GET("/unread/:chat_id", h.GetUnreadCount)
		statsRoutes.GET("/unread/total", h.GetTotalUnreadCount)
	}
}

// SendMessage 发送消息
func (h *MessageHandler) SendMessage(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	var req service.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	message, err := h.messageService.SendMessage(c.Request.Context(), uint(userID), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"发送消息失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(message))
}

// GetMessages 获取聊天消息
func (h *MessageHandler) GetMessages(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	chatID, err := strconv.ParseUint(c.Param("chat_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的聊天室ID",
			map[string]interface{}{"error": "聊天室ID格式不正确"},
		))
		return
	}

	beforeStr := c.Query("before")
	var before time.Time
	if beforeStr != "" {
		before, err = time.Parse(time.RFC3339, beforeStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
				http.StatusBadRequest,
				"时间格式错误",
				map[string]interface{}{"error": "before参数格式不正确"},
			))
			return
		}
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	messages, err := h.messageService.GetMessages(c.Request.Context(), uint(chatID), uint(userID), before, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取消息失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(messages))
}

// DeleteMessage 删除消息
func (h *MessageHandler) DeleteMessage(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	messageID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的消息ID",
			map[string]interface{}{"error": "消息ID格式不正确"},
		))
		return
	}

	if err := h.messageService.DeleteMessage(c.Request.Context(), uint(messageID), uint(userID)); err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"删除消息失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message": "消息删除成功",
	}))
}

// MarkAsRead 标记消息为已读
func (h *MessageHandler) MarkAsRead(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	messageID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的消息ID",
			map[string]interface{}{"error": "消息ID格式不正确"},
		))
		return
	}

	if err := h.messageService.MarkMessageAsRead(c.Request.Context(), uint(messageID), uint(userID)); err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"标记已读失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message": "标记已读成功",
	}))
}

// CreatePrivateChat 创建私聊
func (h *MessageHandler) CreatePrivateChat(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	var req struct {
		UserID uint `json:"user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	chat, err := h.messageService.CreatePrivateChat(c.Request.Context(), uint(userID), req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"创建私聊失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(chat))
}

// CreateGroupChat 创建群聊
func (h *MessageHandler) CreateGroupChat(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	var req service.CreateGroupChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	chat, err := h.messageService.CreateGroupChat(c.Request.Context(), uint(userID), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"创建群聊失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(chat))
}

// GetChat 获取聊天室详情
func (h *MessageHandler) GetChat(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	chatID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的聊天室ID",
			map[string]interface{}{"error": "聊天室ID格式不正确"},
		))
		return
	}

	chat, err := h.messageService.GetChat(c.Request.Context(), uint(chatID), uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取聊天室失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(chat))
}

// GetUserChats 获取用户聊天列表
func (h *MessageHandler) GetUserChats(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	chats, total, err := h.messageService.GetUserChats(c.Request.Context(), uint(userID), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取聊天列表失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"chats":    chats,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}))
}

// AddChatMember 添加聊天成员
func (h *MessageHandler) AddChatMember(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	chatID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的聊天室ID",
			map[string]interface{}{"error": "聊天室ID格式不正确"},
		))
		return
	}

	var req struct {
		UserID uint `json:"user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	if err := h.messageService.AddChatMember(c.Request.Context(), uint(chatID), uint(userID), req.UserID); err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"添加成员失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message": "添加成员成功",
	}))
}

// RemoveChatMember 移除聊天成员
func (h *MessageHandler) RemoveChatMember(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	chatID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的聊天室ID",
			map[string]interface{}{"error": "聊天室ID格式不正确"},
		))
		return
	}

	userIDToRemove, err := strconv.ParseUint(c.Param("user_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的用户ID",
			map[string]interface{}{"error": "用户ID格式不正确"},
		))
		return
	}

	if err := h.messageService.RemoveChatMember(c.Request.Context(), uint(chatID), uint(userID), uint(userIDToRemove)); err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"移除成员失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message": "移除成员成功",
	}))
}

// LeaveChat 离开聊天室
func (h *MessageHandler) LeaveChat(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	chatID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的聊天室ID",
			map[string]interface{}{"error": "聊天室ID格式不正确"},
		))
		return
	}

	if err := h.messageService.LeaveChat(c.Request.Context(), uint(chatID), uint(userID)); err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"离开聊天室失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message": "离开聊天室成功",
	}))
}

// DeleteChatSession 删除聊天会话
func (h *MessageHandler) DeleteChatSession(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	chatID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的聊天室ID",
			map[string]interface{}{"error": "聊天室ID格式不正确"},
		))
		return
	}

	if err := h.messageService.DeleteChatSession(c.Request.Context(), uint(chatID), uint(userID)); err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"删除会话失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message": "删除会话成功",
	}))
}

// GetUnreadCount 获取未读消息数量
func (h *MessageHandler) GetUnreadCount(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	chatID, err := strconv.ParseUint(c.Param("chat_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的聊天室ID",
			map[string]interface{}{"error": "聊天室ID格式不正确"},
		))
		return
	}

	count, err := h.messageService.GetUnreadCount(c.Request.Context(), uint(chatID), uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取未读数量失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"unread_count": count,
	}))
}

// GetTotalUnreadCount 获取总未读消息数量
func (h *MessageHandler) GetTotalUnreadCount(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	count, err := h.messageService.GetTotalUnreadCount(c.Request.Context(), uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取总未读数量失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"total_unread_count": count,
	}))
}
