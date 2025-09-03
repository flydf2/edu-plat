package handler

import (
	"net/http"
	"strconv"

	"errors"

	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/dto/request"
	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/notice-service/pkg/utils"
	"github.com/gin-gonic/gin"
)

// NotificationHandler 通知处理器
type NotificationHandler struct {
	notificationService service.NotificationService
}

// NewNotificationHandler 创建通知处理器实例
func NewNotificationHandler(notificationService service.NotificationService) *NotificationHandler {
	return &NotificationHandler{
		notificationService: notificationService,
	}
}

// checkNotificationAccess 检查通知访问权限
// 全局通知（target_user_id = 0）所有用户都可以访问
// 用户专属通知（target_user_id != 0）只有目标用户可以访问
func (h *NotificationHandler) checkNotificationAccess(c *gin.Context, userID uint, notificationID uint) (*model.Notification, error) {
	// 获取通知详情
	notification, err := h.notificationService.GetNotification(c.Request.Context(), notificationID)
	if err != nil {
		return nil, err
	}

	// 检查访问权限
	if notification.IsGlobalNotification() {
		// 全局通知：所有用户都可以访问
		return notification, nil
	} else if notification.IsUserSpecificNotification() {
		// 用户专属通知：检查目标用户ID是否匹配当前用户
		if notification.TargetUserID != userID {
			return nil, errors.New("无权访问此通知")
		}
		return notification, nil
	}

	// 其他情况：拒绝访问
	return nil, errors.New("无权访问此通知")
}

// RegisterRoutes 注册通知相关路由
func (h *NotificationHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	// 通知相关路由
	notificationRoutes := router.Group("/notifications")
	{
		notificationRoutes.Use(authMiddleware.JWTAuth())
		notificationRoutes.GET("", h.GetUserNotifications)
		notificationRoutes.GET("/with-read-status", h.GetUserNotificationsWithReadStatus) // 新增：带已读状态的通知列表
		notificationRoutes.GET("/:id", h.GetNotification)
		notificationRoutes.POST("", h.CreateNotification)
		notificationRoutes.PUT("/:id/read", h.MarkAsRead)
		notificationRoutes.POST("/batch-read", h.MarkBatchAsRead)
		notificationRoutes.DELETE("/:id", h.DeleteNotification)
		notificationRoutes.GET("/unread-count", h.GetUnreadCount)
	}
}

// GetUserNotifications 获取用户通知列表
func (h *NotificationHandler) GetUserNotifications(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	// 获取用户通知列表，包括全局通知（target_user_id = 0）和用户专属通知（target_user_id = userID）
	notifications, total, err := h.notificationService.GetUserNotifications(c.Request.Context(), uint(userID), page, pageSize, true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取通知列表失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":      notifications,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}))
}

// GetUserNotificationsWithReadStatus 获取用户通知列表（带已读状态）
func (h *NotificationHandler) GetUserNotificationsWithReadStatus(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	// 获取用户通知列表，包括全局通知和用户专属通知，带已读状态
	notifications, total, err := h.notificationService.GetUserNotificationsWithReadStatus(c.Request.Context(), uint(userID), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取通知列表失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":      notifications,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}))
}

// GetNotification 获取通知详情
func (h *NotificationHandler) GetNotification(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的通知ID",
			map[string]interface{}{"error": "通知ID必须是正整数"},
		))
		return
	}

	// 检查通知访问权限（包括全局通知和用户专属通知）
	notification, err := h.checkNotificationAccess(c, uint(userID), uint(id))
	if err != nil {
		c.JSON(http.StatusForbidden, response.NewStandardErrorResponse(
			http.StatusForbidden,
			"无权访问此通知",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(notification))
}

// MarkAsRead 标记通知为已读
func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的通知ID",
			map[string]interface{}{"error": "通知ID必须是正整数"},
		))
		return
	}

	// 检查通知访问权限（包括全局通知和用户专属通知）
	_, err = h.checkNotificationAccess(c, uint(userID), uint(id))
	if err != nil {
		c.JSON(http.StatusForbidden, response.NewStandardErrorResponse(
			http.StatusForbidden,
			"无权访问此通知",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	err = h.notificationService.MarkNotificationAsRead(c.Request.Context(), uint(userID), uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"标记通知失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"notice": "通知已标记为已读",
	}))
}

// MarkBatchAsRead 批量标记通知为已读
func (h *NotificationHandler) MarkBatchAsRead(c *gin.Context) {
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
		IDs []uint `json:"ids" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	err := h.notificationService.MarkNotificationsAsRead(c.Request.Context(), uint(userID), req.IDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"批量标记通知失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"notice": "通知已批量标记为已读",
		"count":  len(req.IDs),
	}))
}

// DeleteNotification 删除通知
func (h *NotificationHandler) DeleteNotification(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的通知ID",
			map[string]interface{}{"error": "通知ID必须是正整数"},
		))
		return
	}

	// 检查通知访问权限（包括全局通知和用户专属通知）
	_, err = h.checkNotificationAccess(c, uint(userID), uint(id))
	if err != nil {
		c.JSON(http.StatusForbidden, response.NewStandardErrorResponse(
			http.StatusForbidden,
			"无权访问此通知",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	err = h.notificationService.DeleteNotification(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"删除通知失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"notice": "通知已删除",
	}))
}

// GetUnreadCount 获取未读通知数量
func (h *NotificationHandler) GetUnreadCount(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	count, err := h.notificationService.GetUnreadNotificationCount(c.Request.Context(), uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取未读通知数量失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"count": count,
	}))
}

// CreateNotification 创建通知
func (h *NotificationHandler) CreateNotification(c *gin.Context) {
	// 获取当前登录用户ID
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	// 绑定并验证请求参数
	var req request.CreateNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 验证请求参数
	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"参数验证失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 验证用户ID是否匹配当前登录用户
	if req.UserID != uint(userID) {
		c.JSON(http.StatusForbidden, response.NewStandardErrorResponse(
			http.StatusForbidden,
			"无权操作",
			map[string]interface{}{"error": "只能以自己的身份发送通知"},
		))
		return
	}

	// 转换为模型对象
	notification := req.ToModel()

	// 调用服务层创建通知
	err := h.notificationService.CreateNotification(c.Request.Context(), notification)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"创建通知失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 返回成功响应
	successResponse := response.NewCreateNotificationSuccessResponse(notification.ID, notification.CreatedAt)
	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(successResponse))
}
