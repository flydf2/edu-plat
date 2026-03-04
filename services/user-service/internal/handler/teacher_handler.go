package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/dto/request"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/user-service/pkg/utils"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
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
	// 从上下文获取用户ID
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(401, "未授权访问", nil))
		return
	}

	var req request.TeacherCertificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// 处理验证错误，提取字段错误信息
		errMap := make(map[string]string)
		if ve, ok := err.(validator.ValidationErrors); ok {
			for _, fieldError := range ve {
				fieldName := fieldError.Field()
				tag := fieldError.Tag()
				param := fieldError.Param()

				// 根据字段名和验证标签生成错误信息
				switch fieldName {
				case "RealName":
					if tag == "required" {
						errMap["real_name"] = "真实姓名不能为空"
					} else if tag == "max" {
						errMap["real_name"] = "真实姓名长度不能超过" + param + "个字符"
					}
				case "Email":
					if tag == "required" {
						errMap["email"] = "电子邮箱不能为空"
					} else if tag == "email" {
						errMap["email"] = "请输入有效的电子邮箱地址"
					} else if tag == "max" {
						errMap["email"] = "电子邮箱长度不能超过" + param + "个字符"
					}
				case "Education":
					if tag == "required" {
						errMap["education"] = "教育程度不能为空"
					} else if tag == "max" {
						errMap["education"] = "教育程度长度不能超过" + param + "个字符"
					}
				case "Major":
					if tag == "required" {
						errMap["major"] = "专业不能为空"
					} else if tag == "max" {
						errMap["major"] = "专业长度不能超过" + param + "个字符"
					}
				case "University":
					if tag == "required" {
						errMap["university"] = "毕业院校不能为空"
					} else if tag == "max" {
						errMap["university"] = "毕业院校长度不能超过" + param + "个字符"
					}
				case "ExperienceYears":
					if tag == "required" {
						errMap["experience_years"] = "教学经验年限不能为空"
					} else if tag == "min" {
						errMap["experience_years"] = "教学经验年限不能为负数"
					}
				case "Subjects":
					if tag == "required" {
						errMap["subjects"] = "教授科目不能为空"
					} else if tag == "min" {
						errMap["subjects"] = "至少需要选择一个教授科目"
					}
				case "Introduction":
					if tag == "required" {
						errMap["introduction"] = "个人介绍不能为空"
					} else if tag == "max" {
						errMap["introduction"] = "个人介绍长度不能超过" + param + "个字符"
					}
				case "HourlyRate":
					if tag == "required" {
						errMap["hourly_rate"] = "小时费率不能为空"
					} else if tag == "min" {
						errMap["hourly_rate"] = "小时费率不能为负数"
					}
				case "AvatarURL":
					if tag == "max" {
						errMap["avatar_url"] = "头像URL长度不能超过" + param + "个字符"
					}
				case "Phone":
					if tag == "max" {
						errMap["phone"] = "电话号码长度不能超过" + param + "个字符"
					}
				case "Location":
					if tag == "max" {
						errMap["location"] = "所在地长度不能超过" + param + "个字符"
					}
				case "LinkedIn":
					if tag == "max" {
						errMap["linkedin"] = "LinkedIn链接长度不能超过" + param + "个字符"
					}
				case "Website":
					if tag == "max" {
						errMap["website"] = "个人网站链接长度不能超过" + param + "个字符"
					}
				case "WeChat":
					if tag == "max" {
						errMap["wechat"] = "微信账号长度不能超过" + param + "个字符"
					}
				case "TeachingPhilosophy":
					if tag == "max" {
						errMap["teaching_philosophy"] = "教学理念长度不能超过" + param + "个字符"
					}
				case "TeachingStyle":
					if tag == "max" {
						errMap["teaching_style"] = "教学风格长度不能超过" + param + "个字符"
					}
				default:
					errMap[fieldName] = "字段验证失败: " + tag
				}
			}
		} else {
			errMap["error"] = "参数格式错误"
		}

		// 使用NewErrorResponse返回详细的字段错误信息
		c.JSON(http.StatusBadRequest, response.NewErrorResponse(400, "参数验证失败", errMap))
		return
	}

	teacherProfile, err := h.teacherService.CertifyTeacher(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, err.Error(), err))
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
		// 解析验证错误
		if validationErrs, ok := err.(validator.ValidationErrors); ok {
			errMap := make(map[string]string)
			for _, e := range validationErrs {
				field := e.Field()
				tag := e.Tag()
				param := e.Param()

				// 根据不同的验证标签生成错误信息
				switch tag {
				case "required":
					errMap[field] = field + "是必填项"
				case "max":
					errMap[field] = field + "长度不能超过" + param + "个字符"
				case "min":
					errMap[field] = field + "值不能小于" + param
				case "email":
					errMap[field] = field + "格式不正确"
				default:
					errMap[field] = field + "验证失败: " + tag
				}
			}
			c.JSON(http.StatusBadRequest, response.NewErrorResponse(400, "参数验证失败", errMap))
		} else {
			c.JSON(http.StatusBadRequest, response.NewErrorResponse(400, "参数错误", err))
		}
		return
	}

	teacherProfile, err := h.teacherService.UpdateTeacherProfile(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse(500, "更新失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse(teacherProfile))
}

// ListTeachers 教师列表
func (h *TeacherHandler) ListTeachers(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("pageSize"))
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

// GetPendingTeacherCertifications 获取待审核教师认证申请列表
func (h *TeacherHandler) GetPendingTeacherCertifications(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("pageSize"))
	query := c.Query("query")

	// 默认值
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	certifications, total, err := h.teacherService.GetPendingTeacherCertifications(
		c.Request.Context(),
		page,
		pageSize,
		query,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse(500, "获取待审核列表失败", err))
		return
	}

	// 转换为前端需要的格式
	var items []map[string]interface{}
	for _, cert := range certifications {
		// 将JSONArray转换为[]string
		var subjects []string
		if len(cert.Subjects) > 0 {
			subjects = cert.Subjects
		}

		items = append(items, map[string]interface{}{
			"id":        cert.UserID,
			"name":      cert.RealName,
			"email":     cert.Email,
			"phone":     cert.Phone,
			"subjects":  subjects,
			"applyTime": cert.CreatedAt.Format(time.RFC3339),
			"status":    cert.VerificationStatus,
		})
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse(map[string]interface{}{
		"items": items,
		"total": total,
		"page":  page,
		"size":  pageSize,
	}))
}

// AddStudent 添加学生到老师
func (h *TeacherHandler) AddStudent(c *gin.Context) {
	teacherID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的老师ID", nil))
		return
	}

	var req struct {
		StudentUserID int64 `json:"student_user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "参数错误", err))
		return
	}

	err = h.teacherService.AddStudent(c.Request.Context(), teacherID, req.StudentUserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "添加失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(nil))
}

// RemoveStudent 从老师移除学生
func (h *TeacherHandler) RemoveStudent(c *gin.Context) {
	teacherID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的老师ID", nil))
		return
	}

	studentID, err := strconv.ParseInt(c.Param("studentId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的学生ID", nil))
		return
	}

	err = h.teacherService.RemoveStudent(c.Request.Context(), teacherID, studentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "移除失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(nil))
}

// UpdateStudentRelationStatus 更新关联状态
func (h *TeacherHandler) UpdateStudentRelationStatus(c *gin.Context) {
	teacherID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的老师ID", nil))
		return
	}

	studentID, err := strconv.ParseInt(c.Param("studentId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的学生ID", nil))
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "参数错误", err))
		return
	}

	err = h.teacherService.UpdateStudentRelationStatus(c.Request.Context(), teacherID, studentID, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "更新失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(nil))
}
