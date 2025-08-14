package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/edt-platform/service-edt-plat/services/reminder-service/internal/dto"
	"github.com/edt-platform/service-edt-plat/services/reminder-service/internal/service"
	"github.com/gin-gonic/gin"
)

// ReminderHandler 日程处理器
type ReminderHandler struct {
	service service.ReminderService
}

// NewReminderHandler 创建新的日程处理器
func NewReminderHandler(service service.ReminderService) *ReminderHandler {
	return &ReminderHandler{service: service}
}

// CreateReminder 创建日程
// @Summary 创建日程
// @Description 创建一个新的日程
// @Tags 日程
// @Accept json
// @Produce json
// @Param reminder body dto.CreateReminderRequest true "日程信息"
// @Success 200 {object} dto.StandardResponse{data=dto.ReminderResponse}
// @Failure 400 {object} dto.StandardResponse
// @Failure 500 {object} dto.StandardResponse
// @Router /api/v1/reminders [post]
func (h *ReminderHandler) CreateReminder(c *gin.Context) {
	var req dto.CreateReminderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数验证失败",
			"error":   err.Error(),
		})
		return
	}

	// 从上下文中获取用户ID
	userID := c.GetInt64("user_id")
	if userID == 0 {
		userID = 1 // 临时使用，实际应该从JWT中获取
	}

	reminder, err := h.service.CreateReminder(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "创建日程失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "创建成功",
		"data":    reminder,
	})
}

// UpdateReminder 更新日程
// @Summary 更新日程
// @Description 更新指定ID的日程信息
// @Tags 日程
// @Accept json
// @Produce json
// @Param id path int true "日程ID"
// @Param reminder body dto.UpdateReminderRequest true "更新信息"
// @Success 200 {object} dto.StandardResponse{data=dto.ReminderResponse}
// @Failure 400 {object} dto.StandardResponse
// @Failure 404 {object} dto.StandardResponse
// @Failure 500 {object} dto.StandardResponse
// @Router /api/v1/reminders/{id} [put]
func (h *ReminderHandler) UpdateReminder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的日程ID",
		})
		return
	}

	var req dto.UpdateReminderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数验证失败",
			"error":   err.Error(),
		})
		return
	}

	reminder, err := h.service.UpdateReminder(c.Request.Context(), id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "更新日程失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
		"data":    reminder,
	})
}

// DeleteReminder 删除日程
// @Summary 删除日程
// @Description 删除指定ID的日程
// @Tags 日程
// @Param id path int true "日程ID"
// @Success 200 {object} dto.StandardResponse
// @Failure 400 {object} dto.StandardResponse
// @Failure 404 {object} dto.StandardResponse
// @Failure 500 {object} dto.StandardResponse
// @Router /api/v1/reminders/{id} [delete]
func (h *ReminderHandler) DeleteReminder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的日程ID",
		})
		return
	}

	if err := h.service.DeleteReminder(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "删除日程失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "删除成功",
	})
}

// GetReminder 获取日程详情
// @Summary 获取日程详情
// @Description 获取指定ID的日程详细信息
// @Tags 日程
// @Param id path int true "日程ID"
// @Success 200 {object} dto.StandardResponse{data=dto.ReminderResponse}
// @Failure 400 {object} dto.StandardResponse
// @Failure 404 {object} dto.StandardResponse
// @Failure 500 {object} dto.StandardResponse
// @Router /api/v1/reminders/{id} [get]
func (h *ReminderHandler) GetReminder(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的日程ID",
		})
		return
	}

	reminder, err := h.service.GetReminder(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "日程不存在",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    reminder,
	})
}

// ListReminders 获取日程列表
// @Summary 获取日程列表
// @Description 获取日程列表，支持分页和筛选
// @Tags 日程
// @Param start_time query string true "开始时间 (RFC3339格式)"
// @Param end_time query string true "结束时间 (RFC3339格式)"
// @Param status query string false "状态 (active, completed, cancelled)"
// @Param priority query string false "优先级 (low, medium, high, urgent)"
// @Param created_by query int false "创建者ID"
// @Param participant query int false "参与者ID"
// @Param page query int false "页码 (默认: 1)"
// @Param page_size query int false "每页数量 (默认: 10, 最大: 100)"
// @Success 200 {object} dto.StandardResponse{data=dto.ReminderListResponse}
// @Failure 400 {object} dto.StandardResponse
// @Failure 500 {object} dto.StandardResponse
// @Router /api/v1/reminders [get]
func (h *ReminderHandler) ListReminders(c *gin.Context) {
	var query dto.ReminderQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数验证失败",
			"error":   err.Error(),
		})
		return
	}

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 10
	}
	if query.PageSize > 100 {
		query.PageSize = 100
	}

	result, err := h.service.ListReminders(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取日程列表失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    result,
	})
}

// GetRemindersByDateRange 根据日期范围获取日程
// @Summary 根据日期范围获取日程
// @Description 获取指定日期范围内的所有日程
// @Tags 日程
// @Param start_time query string true "开始时间 (RFC3339格式)"
// @Param end_time query string true "结束时间 (RFC3339格式)"
// @Success 200 {object} dto.StandardResponse{data=[]dto.ReminderResponse}
// @Failure 400 {object} dto.StandardResponse
// @Failure 500 {object} dto.StandardResponse
// @Router /api/v1/reminders/range [get]
func (h *ReminderHandler) GetRemindersByDateRange(c *gin.Context) {
	startTimeStr := c.Query("start_time")
	endTimeStr := c.Query("end_time")

	startTime, err := time.Parse(time.RFC3339, startTimeStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的开始时间格式",
		})
		return
	}

	endTime, err := time.Parse(time.RFC3339, endTimeStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的结束时间格式",
		})
		return
	}

	// 从上下文中获取用户ID
	userID := c.GetInt64("user_id")
	if userID == 0 {
		userID = 1 // 临时使用
	}

	reminders, err := h.service.GetRemindersByDateRange(c.Request.Context(), startTime, endTime, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取日程失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    reminders,
	})
}

// AddParticipant 添加参与者
// @Summary 添加参与者
// @Description 为指定日程添加参与者
// @Tags 日程参与者
// @Accept json
// @Produce json
// @Param id path int true "日程ID"
// @Param participant body dto.AddParticipantRequest true "参与者信息"
// @Success 200 {object} dto.StandardResponse
// @Failure 400 {object} dto.StandardResponse
// @Failure 500 {object} dto.StandardResponse
// @Router /api/v1/reminders/{id}/participants [post]
func (h *ReminderHandler) AddParticipant(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的日程ID",
		})
		return
	}

	var req dto.AddParticipantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数验证失败",
			"error":   err.Error(),
		})
		return
	}

	if err := h.service.AddParticipant(c.Request.Context(), id, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "添加参与者失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "添加成功",
	})
}

// UpdateParticipantStatus 更新参与者状态
// @Summary 更新参与者状态
// @Description 更新日程参与者的参与状态
// @Tags 日程参与者
// @Accept json
// @Produce json
// @Param id path int true "日程ID"
// @Param user_id path int true "用户ID"
// @Param status body dto.UpdateParticipantRequest true "状态信息"
// @Success 200 {object} dto.StandardResponse
// @Failure 400 {object} dto.StandardResponse
// @Failure 500 {object} dto.StandardResponse
// @Router /api/v1/reminders/{id}/participants/{user_id} [put]
func (h *ReminderHandler) UpdateParticipantStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的日程ID",
		})
		return
	}

	userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的用户ID",
		})
		return
	}

	var req dto.UpdateParticipantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数验证失败",
			"error":   err.Error(),
		})
		return
	}

	if err := h.service.UpdateParticipantStatus(c.Request.Context(), id, userID, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "更新参与者状态失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
	})
}

// RemoveParticipant 移除参与者
// @Summary 移除参与者
// @Description 从日程中移除参与者
// @Tags 日程参与者
// @Param id path int true "日程ID"
// @Param user_id path int true "用户ID"
// @Success 200 {object} dto.StandardResponse
// @Failure 400 {object} dto.StandardResponse
// @Failure 500 {object} dto.StandardResponse
// @Router /api/v1/reminders/{id}/participants/{user_id} [delete]
func (h *ReminderHandler) RemoveParticipant(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的日程ID",
		})
		return
	}

	userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的用户ID",
		})
		return
	}

	if err := h.service.RemoveParticipant(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "移除参与者失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "移除成功",
	})
}

// AddAttachment 添加附件
// @Summary 添加附件
// @Description 为指定日程添加附件
// @Tags 日程附件
// @Accept json
// @Produce json
// @Param id path int true "日程ID"
// @Param attachment body dto.AttachmentRequest true "附件信息"
// @Success 200 {object} dto.StandardResponse
// @Failure 400 {object} dto.StandardResponse
// @Failure 500 {object} dto.StandardResponse
// @Router /api/v1/reminders/{id}/attachments [post]
func (h *ReminderHandler) AddAttachment(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的日程ID",
		})
		return
	}

	var req dto.AttachmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数验证失败",
			"error":   err.Error(),
		})
		return
	}

	// 从上下文中获取用户ID
	userID := c.GetInt64("user_id")
	if userID == 0 {
		userID = 1 // 临时使用
	}

	if err := h.service.AddAttachment(c.Request.Context(), id, &req, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "添加附件失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "添加成功",
	})
}

// RemoveAttachment 移除附件
// @Summary 移除附件
// @Description 从日程中移除附件
// @Tags 日程附件
// @Param id path int true "日程ID"
// @Param attachment_id path int true "附件ID"
// @Success 200 {object} dto.StandardResponse
// @Failure 400 {object} dto.StandardResponse
// @Failure 500 {object} dto.StandardResponse
// @Router /api/v1/reminders/{id}/attachments/{attachment_id} [delete]
func (h *ReminderHandler) RemoveAttachment(c *gin.Context) {
	attachmentID, err := strconv.ParseInt(c.Param("attachment_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的附件ID",
		})
		return
	}

	if err := h.service.RemoveAttachment(c.Request.Context(), attachmentID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "移除附件失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "移除成功",
	})
}

// RegisterRoutes 注册日程相关路由
func (h *ReminderHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	// 日程相关路由 - 需要认证
	v1 := router.Group("/api/v1")
	v1.Use(authMiddleware)
	{
		reminders := v1.Group("/reminders")
		{
			reminders.GET("", h.ListReminders)
			reminders.GET("/range", h.GetRemindersByDateRange)
			reminders.POST("", h.CreateReminder)
			reminders.GET("/:id", h.GetReminder)
			reminders.PUT("/:id", h.UpdateReminder)
			reminders.DELETE("/:id", h.DeleteReminder)
			
			// 参与者相关路由
			reminders.POST("/:id/participants", h.AddParticipant)
			reminders.PUT("/:id/participants/:user_id", h.UpdateParticipantStatus)
			reminders.DELETE("/:id/participants/:user_id", h.RemoveParticipant)
			
			// 附件相关路由
			reminders.POST("/:id/attachments", h.AddAttachment)
			reminders.DELETE("/:id/attachments/:attachment_id", h.RemoveAttachment)
		}
	}
}