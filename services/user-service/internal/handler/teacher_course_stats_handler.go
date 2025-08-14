package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/dto/request"
	"/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/response"
	"/System/Volumes/Data/webcode/service-edt-plat/services/user-service/internal/service"
)

// TeacherCourseStatsHandler 课程统计处理器
type TeacherCourseStatsHandler struct {
	courseStatsService service.TeacherCourseStatsService
}

// NewTeacherCourseStatsHandler 创建课程统计处理器
func NewTeacherCourseStatsHandler(courseStatsService service.TeacherCourseStatsService) *TeacherCourseStatsHandler {
	return &TeacherCourseStatsHandler{
		courseStatsService: courseStatsService,
	}
}

// CreateCourseStats 创建课程统计
func (h *TeacherCourseStatsHandler) CreateCourseStats(c *gin.Context) {
	teacherID, err := strconv.ParseInt(c.Param("teacher_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的教师ID", nil))
		return
	}

	var req request.CourseStatsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "参数错误", err))
		return
	}

	stats, err := h.courseStatsService.CreateCourseStats(c.Request.Context(), teacherID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "创建课程统计失败", err))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(stats))
}

// UpdateCourseStats 更新课程统计
func (h *TeacherCourseStatsHandler) UpdateCourseStats(c *gin.Context) {
	statsID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的统计ID", nil))
		return
	}

	var req request.UpdateCourseStatsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "参数错误", err))
		return
	}

	stats, err := h.courseStatsService.UpdateCourseStats(c.Request.Context(), statsID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "更新课程统计失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(stats))
}

// DeleteCourseStats 删除课程统计
func (h *TeacherCourseStatsHandler) DeleteCourseStats(c *gin.Context) {
	statsID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的统计ID", nil))
		return
	}

	if err := h.courseStatsService.DeleteCourseStats(c.Request.Context(), statsID); err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "删除课程统计失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(nil))
}

// GetCourseStatsByTeacher 获取教师的课程统计列表
func (h *TeacherCourseStatsHandler) GetCourseStatsByTeacher(c *gin.Context) {
	teacherID, err := strconv.ParseInt(c.Param("teacher_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的教师ID", nil))
		return
	}

	stats, err := h.courseStatsService.GetCourseStatsByTeacher(c.Request.Context(), teacherID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "获取课程统计失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(stats))
}

// GetCourseStatsByID 根据ID获取课程统计详情
func (h *TeacherCourseStatsHandler) GetCourseStatsByID(c *gin.Context) {
	statsID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的统计ID", nil))
		return
	}

	stats, err := h.courseStatsService.GetCourseStatsByID(c.Request.Context(), statsID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "获取课程统计失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(stats))
}