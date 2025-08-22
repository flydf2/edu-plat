package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/edt-platform/service-edt-plat/services/task-service/internal/dto"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/task-service/pkg/utils"

	"github.com/gin-gonic/gin"
)

type InterviewHandler struct {
	interviewService *service.InterviewService
}

func NewInterviewHandler(interviewService *service.InterviewService) *InterviewHandler {
	return &InterviewHandler{
		interviewService: interviewService,
	}
}

// CreateInterview 创建面试安排
// @Summary 创建面试安排
// @Description 为任务申请创建面试安排
// @Tags 面试管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param request body dto.CreateInterviewRequest true "面试信息"
// @Success 200 {object} dto.APIResponse{data=dto.InterviewResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/interviews [post]
func (h *InterviewHandler) CreateInterview(c *gin.Context) {
	var req dto.CreateInterviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "参数错误", fmt.Sprintf("%v", err)))
		return
	}

	userID := getUserIDFromContext(c)
	interview, err := h.interviewService.CreateInterview(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "面试创建成功", interview))
}

// GetInterviewList 获取面试列表
// @Summary 获取面试列表
// @Description 获取用户的面试列表
// @Tags 面试管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param status query string false "面试状态" Enums(pending, confirmed, completed, cancelled)
// @Param role query string false "角色" Enums(interviewer, interviewee)
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} dto.APIResponse{data=dto.InterviewListResponse}
// @Failure 401 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/interviews [get]
func (h *InterviewHandler) GetInterviewList(c *gin.Context) {
	userID := getUserIDFromContext(c)

	params := dto.InterviewQueryParams{
		Status:   c.Query("status"),
		Role:     c.Query("role"),
		Page:     1,
		PageSize: 10,
	}

	if page, err := strconv.Atoi(c.Query("page")); err == nil && page > 0 {
		params.Page = page
	}
	if pageSize, err := strconv.Atoi(c.Query("pageSize")); err == nil && pageSize > 0 {
		params.PageSize = pageSize
	}

	interviews, err := h.interviewService.GetInterviewList(c.Request.Context(), userID, params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "获取成功", interviews))
}

// GetMyInterviewList 获取我的面试列表
// @Summary 获取我的面试列表
// @Description 获取当前用户的面试列表，支持多种筛选和排序
// @Tags 面试管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Param keyword query string false "关键词搜索"
// @Param status query string false "面试状态" Enums(pending, confirmed, completed, cancelled, no_show)
// @Param startDate query string false "开始日期" format(date)
// @Param endDate query string false "结束日期" format(date)
// @Param sort query string false "排序字段" default(interview_time) Enums(interview_time, created_at, duration)
// @Param order query string false "排序方向" default(asc) Enums(asc, desc)
// @Success 200 {object} dto.APIResponse{data=dto.InterviewListResponse}
// @Failure 401 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/interviews/my [get]
func (h *InterviewHandler) GetMyInterviewList(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(401, "Unauthorized", nil))
		return
	}

	params := dto.MyInterviewQueryParams{
		Page:     1,
		PageSize: 10,
		Sort:     "interview_time",
		Order:    "asc",
	}

	// 解析分页参数
	if page, err := strconv.Atoi(c.Query("page")); err == nil && page > 0 {
		params.Page = page
	}
	if pageSize, err := strconv.Atoi(c.Query("pageSize")); err == nil && pageSize > 0 {
		params.PageSize = pageSize
	}

	// 解析其他查询参数
	params.Keyword = c.Query("keyword")
	params.Status = c.Query("status")
	params.Sort = c.Query("sort")
	if params.Sort == "" {
		params.Sort = "interview_time"
	}
	params.Order = c.Query("order")
	if params.Order == "" {
		params.Order = "asc"
	}

	// 解析application_id参数
	if applicationIDStr := c.Query("application_id"); applicationIDStr != "" {
		if applicationID, err := strconv.ParseUint(applicationIDStr, 10, 32); err == nil {
			appID := uint(applicationID)
			params.ApplicationID = &appID
		}
	}

	// 解析日期参数
	if startDateStr := c.Query("startDate"); startDateStr != "" {
		if startDate, err := time.Parse("2006-01-02", startDateStr); err == nil {
			params.StartDate = &startDate
		}
	}
	if endDateStr := c.Query("endDate"); endDateStr != "" {
		if endDate, err := time.Parse("2006-01-02", endDateStr); err == nil {
			params.EndDate = &endDate
		}
	}

	interviews, err := h.interviewService.GetMyInterviewList(c.Request.Context(), uint(userID), params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "获取成功", interviews))
}

// GetInterviewDetail 获取面试详情
// @Summary 获取面试详情
// @Description 获取面试详细信息
// @Tags 面试管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param id path int true "面试ID"
// @Success 200 {object} dto.APIResponse{data=dto.InterviewResponse}
// @Failure 401 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/interviews/{id} [get]
func (h *InterviewHandler) GetInterviewDetail(c *gin.Context) {
	interviewID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "无效的面试ID", nil))
		return
	}

	userID := getUserIDFromContext(c)
	interview, err := h.interviewService.GetInterviewDetail(c.Request.Context(), userID, uint(interviewID))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.NewAPIResponse(http.StatusNotFound, "面试不存在", nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "获取成功", interview))
}

// UpdateInterview 更新面试信息
// @Summary 更新面试信息
// @Description 更新面试信息
// @Tags 面试管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param id path int true "面试ID"
// @Param request body dto.UpdateInterviewRequest true "更新信息"
// @Success 200 {object} dto.APIResponse{data=dto.InterviewResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/interviews/{id} [put]
func (h *InterviewHandler) UpdateInterview(c *gin.Context) {
	interviewID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "无效的面试ID", nil))
		return
	}

	var req dto.UpdateInterviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "参数错误", nil))
		return
	}

	userID := getUserIDFromContext(c)
	interview, err := h.interviewService.UpdateInterview(c.Request.Context(), userID, uint(interviewID), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "更新成功", interview))
}

// UpdateInterviewStatus 更新面试状态
// @Summary 更新面试状态
// @Description 更新面试状态
// @Tags 面试管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param id path int true "面试ID"
// @Param request body dto.UpdateInterviewStatusRequest true "状态信息"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/interviews/{id}/status [patch]
func (h *InterviewHandler) UpdateInterviewStatus(c *gin.Context) {
	interviewID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "无效的面试ID", nil))
		return
	}

	var req dto.UpdateInterviewStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "参数错误", nil))
		return
	}

	userID := getUserIDFromContext(c)
	if err := h.interviewService.UpdateInterviewStatus(c.Request.Context(), userID, uint(interviewID), req); err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "状态更新成功", nil))
}

// CancelInterview 取消面试
// @Summary 取消面试
// @Description 取消面试
// @Tags 面试管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param id path int true "面试ID"
// @Param request body dto.CancelInterviewRequest true "取消原因"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/interviews/{id}/cancel [post]
func (h *InterviewHandler) CancelInterview(c *gin.Context) {
	interviewID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "无效的面试ID", nil))
		return
	}

	var req dto.CancelInterviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "参数错误", nil))
		return
	}

	userID := getUserIDFromContext(c)
	if err := h.interviewService.CancelInterview(c.Request.Context(), userID, uint(interviewID), req); err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "面试已取消", nil))
}

// GetInterviewResult 获取面试结果
// @Summary 获取面试结果
// @Description 获取指定面试的结果信息
// @Tags 面试管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param id path int true "面试ID"
// @Success 200 {object} dto.APIResponse{data=dto.InterviewResultResponse}
// @Failure 401 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/interviews/{id}/result [get]
func (h *InterviewHandler) GetInterviewResult(c *gin.Context) {
	interviewID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "无效的面试ID", nil))
		return
	}

	userID := getUserIDFromContext(c)
	result, err := h.interviewService.GetInterviewResult(c.Request.Context(), userID, uint(interviewID))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.NewAPIResponse(http.StatusNotFound, "面试结果不存在", nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "获取成功", result))
}

// ContinueInterview 加入/继续面试
// @Summary 加入/继续面试
// @Description 加入或继续指定的面试
// @Tags 面试管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param id path int true "面试ID"
// @Param request body dto.ContinueInterviewRequest true "继续面试信息"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/interviews/{id}/continue [post]
func (h *InterviewHandler) ContinueInterview(c *gin.Context) {
	interviewID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "无效的面试ID", nil))
		return
	}

	var req dto.ContinueInterviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "参数错误", nil))
		return
	}

	userID := getUserIDFromContext(c)
	if err := h.interviewService.ContinueInterview(c.Request.Context(), userID, uint(interviewID), req); err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "成功加入面试", nil))
}

// UpdateInterviewSchedule 更新面试时间
// @Summary 更新面试时间
// @Description 更新指定面试的预约时间
// @Tags 面试管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param id path int true "面试ID"
// @Param request body dto.UpdateInterviewScheduleRequest true "更新面试时间信息"
// @Success 200 {object} dto.APIResponse{data=dto.InterviewResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/interviews/{id}/schedule [put]
func (h *InterviewHandler) UpdateInterviewSchedule(c *gin.Context) {
	interviewID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "无效的面试ID", nil))
		return
	}

	var req dto.UpdateInterviewScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "参数错误", fmt.Sprintf("%v", err)))
		return
	}

	// 验证面试时间不能早于当前时间
	if req.ScheduledAt.Before(time.Now()) {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "面试时间不能早于当前时间", nil))
		return
	}

	userID := getUserIDFromContext(c)
	interview, err := h.interviewService.UpdateInterviewSchedule(c.Request.Context(), userID, uint(interviewID), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "面试时间更新成功", interview))
}

// ConfirmInterview 确认面试
// @Summary 确认面试
// @Description 确认指定的面试安排
// @Tags 面试管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param id path int true "面试ID"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/interviews/{id}/confirm [post]
func (h *InterviewHandler) ConfirmInterview(c *gin.Context) {
	interviewID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "无效的面试ID", nil))
		return
	}

	userID := getUserIDFromContext(c)
	if err := h.interviewService.ConfirmInterview(c.Request.Context(), userID, uint(interviewID)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "面试已确认", nil))
}

// CompleteInterview 完成面试
// @Summary 完成面试
// @Description 完成指定的面试并记录结果
// @Tags 面试管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param id path int true "面试ID"
// @Param request body dto.CompleteInterviewRequest true "完成面试信息"
// @Success 200 {object} dto.APIResponse{data=dto.InterviewResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/interviews/{id}/complete [post]
func (h *InterviewHandler) CompleteInterview(c *gin.Context) {
	interviewID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "无效的面试ID", nil))
		return
	}

	var req dto.CompleteInterviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "参数错误", fmt.Sprintf("%v", err)))
		return
	}

	userID := getUserIDFromContext(c)
	interview, err := h.interviewService.CompleteInterview(c.Request.Context(), userID, uint(interviewID), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "面试已完成", interview))
}

// RegisterRoutes 注册路由
func (h *InterviewHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	interviewGroup := router.Group("/interviews")
	{
		interviewGroup.POST("", authMiddleware, h.CreateInterview)
		interviewGroup.GET("", authMiddleware, h.GetInterviewList)
		interviewGroup.GET("/my", authMiddleware, h.GetMyInterviewList) // Added new route
		interviewGroup.GET("/:id", authMiddleware, h.GetInterviewDetail)
		interviewGroup.PUT("/:id", authMiddleware, h.UpdateInterview)
		interviewGroup.PATCH("/:id/status", authMiddleware, h.UpdateInterviewStatus)
		interviewGroup.POST("/:id/cancel", authMiddleware, h.CancelInterview)
		interviewGroup.GET("/:id/result", authMiddleware, h.GetInterviewResult)
		interviewGroup.POST("/:id/continue", authMiddleware, h.ContinueInterview)
		interviewGroup.POST("/:id/start", authMiddleware, h.StartInterview) // Added new route
	}
}

// StartInterview 开始面试
// @Summary 开始面试
// @Description 开始指定的面试
// @Tags 面试管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param id path int true "面试ID"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/interviews/{id}/start [post]
func (h *InterviewHandler) StartInterview(c *gin.Context) {
	interviewID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "无效的面试ID", nil))
		return
	}

	userID := getUserIDFromContext(c)
	if err := h.interviewService.StartInterview(c.Request.Context(), userID, uint(interviewID)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "面试已开始", nil))
}
