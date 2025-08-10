package handler

import (
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/dto/request"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)



// TeacherHandler 教师处理器
type TeacherHandler struct {
	teacherService service.TeacherService
}

// UpdateTeacherVerificationStatus 更新教师认证状态
func (h *TeacherHandler) UpdateTeacherVerificationStatus(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的用户ID", nil))
		return
	}

	var req request.UpdateTeacherVerificationStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "参数错误", err))
		return
	}

	err = h.teacherService.UpdateTeacherVerificationStatus(
		c.Request.Context(),
		userID,
		req.Status,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "更新认证状态失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(nil))
}

// NewTeacherHandler 创建教师处理器实例
func NewTeacherHandler(teacherService service.TeacherService) *TeacherHandler {
	return &TeacherHandler{teacherService: teacherService}
}

// Certification 教师认证申请
func (h *TeacherHandler) Certification(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的用户ID", nil))
		return
	}

	var req request.TeacherCertificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "参数错误", err))
		return
	}

	teacherProfile, err := h.teacherService.CertifyTeacher(
		c.Request.Context(),
		userID,
		req.Education,
		req.Major,
		req.University,
		req.ExperienceYears,
		req.Subjects,
		req.CertificateURLs,
		req.Introduction,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "认证申请失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(teacherProfile))
}

// GetTeacherProfile 获取教师详情
func (h *TeacherHandler) GetTeacherProfile(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的用户ID", nil))
		return
	}

	teacherProfile, err := h.teacherService.GetTeacherProfile(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, response.NewStandardErrorResponse(404, "教师资料不存在", nil))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(teacherProfile))
}

// GetTeacherByID 通过ID获取教师信息
func (h *TeacherHandler) GetTeacherByID(c *gin.Context) {
	teacherID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse(400, "无效的教师ID", nil))
		return
	}

	teacherProfile, err := h.teacherService.GetTeacherByID(c.Request.Context(), teacherID)
	if err != nil {
		c.JSON(http.StatusNotFound, response.NewErrorResponse(404, "教师资料不存在", nil))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse(teacherProfile))
}

// UpdateTeacherProfile 更新教师信息
func (h *TeacherHandler) UpdateTeacherProfile(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse(400, "无效的用户ID", nil))
		return
	}

	var req request.UpdateTeacherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse(400, "参数错误", err))
		return
	}

	teacherProfile, err := h.teacherService.UpdateTeacherProfile(
		c.Request.Context(),
		userID,
		req.Education,
		req.Major,
		req.University,
		req.ExperienceYears,
		req.Subjects,
		req.Introduction,
		req.HourlyRate,
		req.Location,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse(500, "更新失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse(teacherProfile))
}

// ListTeachers 教师列表
func (h *TeacherHandler) ListTeachers(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	subjects := c.QueryArray("subjects")
	location := c.Query("location")
	minRating, _ := strconv.ParseFloat(c.Query("min_rating"), 64)
	maxHourlyRate, _ := strconv.ParseFloat(c.Query("max_hourly_rate"), 64)

	// 默认值
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	teachers, total, err := h.teacherService.ListTeachers(
		c.Request.Context(),
		page,
		pageSize,
		subjects,
		location,
		minRating,
		maxHourlyRate,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse(500, "获取失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse(map[string]interface{}{
		"list":  teachers,
		"total": total,
		"page":  page,
		"size":  pageSize,
	}))
}