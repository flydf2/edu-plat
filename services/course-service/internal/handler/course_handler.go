package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/course-service/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CourseHandler 课程处理器
type CourseHandler struct {
	service service.CourseService
}

// NewCourseHandler 创建课程处理器实例
func NewCourseHandler(service service.CourseService) *CourseHandler {
	return &CourseHandler{
		service: service,
	}
}

// RegisterRoutes 注册路由
func (h *CourseHandler) RegisterRoutes(router *gin.RouterGroup) {
	// 公开路由
	courses := router.Group("/courses")
	{
		courses.GET("/", h.GetCourseList)
		courses.GET("/:id", h.GetCourseByID)
		courses.GET("/:id/chapters", h.GetChaptersByCourseID)
		courses.GET("/chapters/:id/lessons", h.GetLessonsByChapterID)
		courses.GET("/search", h.SearchCourses)
		courses.GET("/date-range", h.GetCoursesByDateRange)
		courses.GET("/recommended", h.GetRecommendedCourses)
	}

	// 受保护路由
	protected := router.Group("/courses")
	protected.Use(AuthMiddleware())
	{
		protected.POST("/", h.CreateCourse)
		protected.PUT("/:id", h.UpdateCourse)
		protected.DELETE("/:id", h.DeleteCourse)
		protected.POST("/:id/enroll", h.EnrollCourse)
		protected.GET("/user/enrollments", h.GetUserEnrollments)
		protected.PATCH("/:id/status", h.UpdateCourseStatus)
	}
}

// CreateCourse 创建课程
func (h *CourseHandler) CreateCourse(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	var course model.Course
	if err := c.ShouldBindJSON(&course); err != nil {
		log.Error("Invalid course creation request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := h.service.CreateCourse(c.Request.Context(), &course); err != nil {
		log.Error("Failed to create course", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create course"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": course})
}

// GetCourseList 获取课程列表
func (h *CourseHandler) GetCourseList(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// 获取过滤参数
	filters := make(map[string]interface{})
	if categoryID := c.Query("category_id"); categoryID != "" {
		if id, err := strconv.ParseInt(categoryID, 10, 64); err == nil {
			filters["category_id"] = id
		}
	}
	if teacherID := c.Query("teacher_id"); teacherID != "" {
		if id, err := strconv.ParseInt(teacherID, 10, 64); err == nil {
			filters["teacher_id"] = id
		}
	}
	if status := c.Query("status"); status != "" {
		filters["status"] = status
	}

	courses, total, err := h.service.GetCourseList(c.Request.Context(), page, pageSize, filters)
	if err != nil {
		log.Error("Failed to get course list", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get course list"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     courses,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// GetCourseByID 获取课程详情
func (h *CourseHandler) GetCourseByID(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
		return
	}

	course, err := h.service.GetCourseByID(c.Request.Context(), id)
	if err != nil {
		log.Error("Failed to get course by ID", zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": course})
}

// UpdateCourse 更新课程
func (h *CourseHandler) UpdateCourse(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
		return
	}

	var course model.Course
	if err := c.ShouldBindJSON(&course); err != nil {
		log.Error("Invalid course update request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	course.ID = id
	if err := h.service.UpdateCourse(c.Request.Context(), &course); err != nil {
		log.Error("Failed to update course", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update course"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": course})
}

// DeleteCourse 删除课程
func (h *CourseHandler) DeleteCourse(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
		return
	}

	if err := h.service.DeleteCourse(c.Request.Context(), id); err != nil {
		log.Error("Failed to delete course", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete course"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Course deleted successfully"})
}

// GetChaptersByCourseID 获取课程章节
func (h *CourseHandler) GetChaptersByCourseID(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
		return
	}

	chapters, err := h.service.GetChaptersByCourseID(c.Request.Context(), courseID)
	if err != nil {
		log.Error("Failed to get chapters by course ID", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get chapters"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": chapters})
}

// GetLessonsByChapterID 获取章节下的课时
func (h *CourseHandler) GetLessonsByChapterID(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	chapterID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid chapter ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid chapter ID"})
		return
	}

	lessons, err := h.service.GetLessonsByChapterID(c.Request.Context(), chapterID)
	if err != nil {
		log.Error("Failed to get lessons by chapter ID", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get lessons"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": lessons})
}

// EnrollCourse 学员报名课程
func (h *CourseHandler) EnrollCourse(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
		return
	}

	// 从上下文中获取用户ID（假设通过认证中间件设置）
	userID, exists := c.Get("userID")
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 解析订单ID（从请求体中）
	var req struct {
		OrderID int64 `json:"order_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid enrollment request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	enrollment := &model.Enrollment{
		UserID:   userID.(int64),
		CourseID: courseID,
		OrderID:  req.OrderID,
		Status:   "active",
		// 假设有效期为365天
		ExpiresAt: time.Now().AddDate(1, 0, 0),
	}

	if err := h.service.EnrollCourse(c.Request.Context(), enrollment); err != nil {
		log.Error("Failed to enroll course", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": enrollment})
}

// GetCoursesByDateRange 按日期范围查询课程
func (h *CourseHandler) GetCoursesByDateRange(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c)

	var err error
	var startDate, endDate time.Time
	page := 1
	pageSize := 10

	// 获取日期参数
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr != "" {
		startDate, err = time.Parse("2006-01-02", startDateStr)
		if err != nil {
			log.Warn("Invalid start date format", zap.Error(err))
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start date format, should be YYYY-MM-DD"})
			return
		}
	} else {
		// 默认起始日期为今天
		startDate = time.Now().Truncate(24 * time.Hour)
	}

	if endDateStr != "" {
		endDate, err = time.Parse("2006-01-02", endDateStr)
		if err != nil {
			log.Warn("Invalid end date format", zap.Error(err))
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end date format, should be YYYY-MM-DD"})
			return
		}
	} else {
		// 默认结束日期为今天后30天
		endDate = time.Now().Truncate(24*time.Hour).AddDate(0, 0, 30)
	}

	// 获取分页参数
	var query struct {
		Page     int `form:"page"`
		PageSize int `form:"pageSize"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		log.Warn("Invalid query parameters", zap.Error(err))
	} else {
		page = query.Page
		pageSize = query.PageSize
	}

	// Update date strings with formatted values
	startDateStr = startDate.Format("2006-01-02")
	endDateStr = endDate.Format("2006-01-02")

	courses, total, err := h.service.GetCoursesByDateRange(c, startDateStr, endDateStr, page, pageSize)
	if err != nil {
		log.Error("Failed to get courses by date range", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get courses by date range"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       courses,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"start_date": startDate.Format("2006-01-02"),
		"end_date":   endDate.Format("2006-01-02"),
	})
}

// SearchCourses 搜索课程
func (h *CourseHandler) SearchCourses(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c)

	keyword := c.Query("keyword")
	page := 1
	pageSize := 10

	// 获取分页参数
	var query struct {
		Page     int `form:"page"`
		PageSize int `form:"pageSize"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		log.Warn("Invalid query parameters", zap.Error(err))
	} else {
		page = query.Page
		pageSize = query.PageSize
	}

	courses, total, err := h.service.SearchCourses(c, keyword, page, pageSize)
	if err != nil {
		log.Error("Failed to search courses", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search courses"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     courses,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// GetRecommendedCourses 获取推荐课程
func (h *CourseHandler) GetRecommendedCourses(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// 尝试从上下文中获取用户ID（如果用户已认证）
	userID := int64(0)
	if id, exists := c.Get("userID"); exists {
		userID = id.(int64)
	}

	courses, total, err := h.service.GetRecommendedCourses(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		log.Error("Failed to get recommended courses", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get recommended courses"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     courses,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// UpdateCourseStatus 更新课程状态
func (h *CourseHandler) UpdateCourseStatus(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
		return
	}

	// 解析请求体中的状态
	var req struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid status update request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := h.service.UpdateCourseStatus(c.Request.Context(), courseID, req.Status); err != nil {
		log.Error("Failed to update course status", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Course status updated successfully",
		"course_id": courseID,
		"status":    req.Status,
	})
}

// GetUserEnrollments 获取用户报名课程
func (h *CourseHandler) GetUserEnrollments(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// 从上下文中获取用户ID（假设通过认证中间件设置）
	userID, exists := c.Get("userID")
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	enrollments, total, err := h.service.GetUserEnrollments(c.Request.Context(), userID.(int64), page, pageSize)
	if err != nil {
		log.Error("Failed to get user enrollments", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get enrollments"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     enrollments,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// AuthMiddleware 认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 这里应该实现JWT认证逻辑
		// 为了简化示例，我们假设用户ID已经在上下文中设置
		// 在实际应用中，您需要从请求头中获取令牌并验证

		// 模拟认证 - 在实际应用中应该移除这段代码
		c.Set("userID", int64(1))

		c.Next()
	}
}
