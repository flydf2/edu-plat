package handler

import (
	"net/http"
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/task-service/internal/dto"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/service"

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
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "参数错误", nil))
		return
	}

	userID := c.GetUint("user_id")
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
	userID := c.GetUint("user_id")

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

	userID := c.GetUint("user_id")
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

	userID := c.GetUint("user_id")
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

	userID := c.GetUint("user_id")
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

	userID := c.GetUint("user_id")
	if err := h.interviewService.CancelInterview(c.Request.Context(), userID, uint(interviewID), req); err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "面试已取消", nil))
}

// RegisterRoutes 注册路由
func (h *InterviewHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	interviewGroup := router.Group("/interviews")
	{
		interviewGroup.POST("", authMiddleware, h.CreateInterview)
		interviewGroup.GET("", authMiddleware, h.GetInterviewList)
		interviewGroup.GET("/:id", authMiddleware, h.GetInterviewDetail)
		interviewGroup.PUT("/:id", authMiddleware, h.UpdateInterview)
		interviewGroup.PATCH("/:id/status", authMiddleware, h.UpdateInterviewStatus)
		interviewGroup.POST("/:id/cancel", authMiddleware, h.CancelInterview)
	}
}
