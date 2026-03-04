package handler

import (
	"net/http"
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/dto/request"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/service"
	"github.com/gin-gonic/gin"
)

// StudentHandler 学生处理器
type StudentHandler struct {
	studentService service.StudentService
}

// NewStudentHandler 创建学生处理器实例
func NewStudentHandler(studentService service.StudentService) *StudentHandler {
	return &StudentHandler{studentService: studentService}
}

// GetStudentProfile 获取学生详情
func (h *StudentHandler) GetStudentProfile(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的用户ID", nil))
		return
	}

	studentProfile, err := h.studentService.GetStudentProfile(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, response.NewStandardErrorResponse(404, "学生资料不存在", nil))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(studentProfile))
}

// UpdateStudentProfile 更新学生信息
func (h *StudentHandler) UpdateStudentProfile(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse(400, "无效的用户ID", nil))
		return
	}

	var req request.UpdateStudentProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "参数错误", err))
		return
	}

	studentProfile, err := h.studentService.UpdateStudentProfile(
		c.Request.Context(),
		userID,
		req.Name,
		req.Age,
		req.Grade,
		req.School,
		req.LearningSubjects,
		req.AvatarURL,
		req.LearningGoals,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "更新失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(studentProfile))
}

// ListStudents 学生列表
func (h *StudentHandler) ListStudents(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("pageSize"))
	name := c.Query("name")
	age, _ := strconv.Atoi(c.Query("age"))
	grade := c.Query("grade")
	subject := c.Query("subject")

	// 默认值
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	students, total, err := h.studentService.ListStudents(
		c.Request.Context(),
		page,
		pageSize,
		name,
		age,
		grade,
		subject,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "获取失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse(map[string]interface{}{
		"list":  students,
		"total": total,
		"page":  page,
		"size":  pageSize,
	}))
}

// ListStudentsByTeacherID 根据老师ID获取学生列表
func (h *StudentHandler) ListStudentsByTeacherID(c *gin.Context) {
	teacherID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的老师ID", nil))
		return
	}

	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("pageSize"))

	// 默认值
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	students, total, err := h.studentService.ListStudentsByTeacherID(
		c.Request.Context(),
		teacherID,
		page,
		pageSize,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "获取失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse(map[string]interface{}{
		"list":  students,
		"total": total,
		"page":  page,
		"size":  pageSize,
	}))
}
