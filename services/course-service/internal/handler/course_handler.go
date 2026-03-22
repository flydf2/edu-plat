package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/flydf2/edu-plat/services/course-service/internal/dto/request"
	"github.com/flydf2/edu-plat/services/course-service/internal/dto/response"
	"github.com/flydf2/edu-plat/services/course-service/internal/middleware"
	"github.com/flydf2/edu-plat/services/course-service/internal/model"
	"github.com/flydf2/edu-plat/services/course-service/internal/service"
	"github.com/flydf2/edu-plat/services/course-service/pkg/logger"
	"github.com/flydf2/edu-plat/services/course-service/pkg/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CourseHandler 课程处理器
type CourseHandler struct {
	service service.CourseService
}

// GetCourseStudents 获取课程

// NewCourseHandler 创建课程处理器实例
func NewCourseHandler(service service.CourseService) *CourseHandler {
	return &CourseHandler{
		service: service,
	}
}

// RegisterRoutes 注册路由
func (h *CourseHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	// 公开路由
	courses := router.Group("/courses")
	{
		courses.GET("", h.GetCourseList)
		courses.GET("/", h.GetCourseList)
		courses.GET("/:id", h.GetCourseByID)
		courses.GET("/:id/chapters", h.GetChaptersByCourseID)
		courses.GET("/chapters/:id/lessons", h.GetLessonsByChapterID)
		courses.GET("/date-range", h.GetCoursesByDateRange)
		courses.GET("/recommended", h.GetRecommendedCourses)
		courses.GET("/teachers/:teacher_id/students", h.GetTeacherCourseStudents)
		courses.GET("/teachers/:teacher_id/revenue", h.GetTeacherRevenue)
		// 教师统计相关路由
		courses.GET("/teachers/stats", h.GetTeacherStats)
		courses.GET("/teachers/:teacher_id/stats", h.GetTeacherDetailStats)
		courses.GET("/teachers/:teacher_id/similar", h.GetSimilarTeachers)

		// 课程分析相关路由
		courses.GET("/:id/analytics/progress", h.GetCourseProgressAnalytics)
		courses.GET("/:id/analytics/earnings", h.GetCourseEarningsAnalytics)
		courses.GET("/:id/analytics/behavior", h.GetCourseBehaviorAnalytics)

		// 按分类查询课程（包括子分类）
		courses.GET("/by-category/:id", h.GetCoursesByCategory)
	}

	// 外部API路由（无需认证）
	external := router.Group("/external/courses")
	{
		external.POST("", h.CreateCourseExternal)
		external.POST("/:id/chapters", h.CreateChapterExternal)
		external.POST("/chapters/:chapterId/lessons", h.CreateLessonExternal)
	}

	// 外部API路由 - 直接创建章节（无需认证，从请求体获取course_id）
	externalChapters := router.Group("/external/chapters")
	{
		externalChapters.POST("", h.CreateChapterExternal)
	}

	// 仪表板路由
	dashboard := router.Group("/dashboard")
	dashboard.Use(authMiddleware.JWTAuth())
	{
		dashboard.GET("/student", h.GetStudentDashboard)
		dashboard.GET("/teacher", h.GetTeacherDashboard)
	}

	// 受保护路由
	protected := router.Group("/courses")
	protected.Use(authMiddleware.JWTAuth())
	{
		protected.POST("/ext", h.CreateCourseExt)
		protected.POST("", h.CreateCourse)
		protected.POST("/", h.CreateCourse)
		protected.PUT("/:id", h.UpdateCourse)
		protected.DELETE("/:id", h.DeleteCourse)
		protected.DELETE("/:id/unenroll", h.UnEnrollCourse)
		protected.POST("/:id/enroll", h.EnrollCourse)
		protected.GET("/user/enrollments", h.GetUserEnrollments)
		protected.POST("/:id/status", h.UpdateCourseStatus)
		protected.POST("/status/batch", h.BatchUpdateCourseStatus)
		protected.GET("/:id/check-enrollment", h.CheckEnrollmentStatus)
		protected.GET("/user/teacher", h.GetTeacherCourses)
		protected.GET("/:id/reviews", h.GetCourseReviews)
		protected.GET("/:id/students", h.GetCourseStudents)
		protected.GET("/students/:student_id", h.GetStudentEnrollments)
		protected.GET("/students/:student_id/learning-stats", h.GetLearningStats)
		protected.GET("/students/:student_id/average-score", h.GetStudentAverageScore)
		protected.GET("/students/:student_id/upcoming-classes", h.GetUpcomingClasses)
		protected.GET("/students/:student_id/course-progress", h.GetCourseProgress)

		// 报名状态管理
		protected.PUT("/enrollments/:enrollmentId/status", h.UpdateEnrollmentStatus)

		// 学习进度管理
		protected.PUT("/:id/progress", h.UpdateLearningProgress)
		protected.GET("/:id/learning-progress", h.GetLearningProgress)
		protected.POST("/:id/lessons/:lessonId/complete", h.MarkLessonCompleted)

		// 学习笔记管理
		protected.POST("/:id/lessons/:lessonId/notes", h.SaveLearningNotes)
		protected.GET("/:id/lessons/:lessonId/notes", h.GetLearningNotes)

		// 测验和学习时长
		protected.POST("/:id/lessons/:lessonId/quiz", h.SubmitQuizAnswers)
		protected.POST("/:id/lessons/:lessonId/study-time", h.RecordStudyTime)

		// 章节管理路由
		protected.POST("/:id/chapter", h.CreateChapter)
		protected.PUT("/:id/chapter/:chapterId", h.UpdateChapter)
		protected.DELETE("/:id/chapter/:chapterId", h.DeleteChapter)
		// protected.GET("/:id/chapter/:chapterId", h.GetChapterByID)

		// 课时管理路由
		protected.POST("/chapter/:chapterId/lessons", h.CreateLesson)
		protected.PUT("/chapter/:chapterId/lessons/:lessonId", h.UpdateLesson)
		protected.DELETE("/chapter/:chapterId/lessons/:lessonId", h.DeleteLesson)

		// 教师分析数据路由
		protected.GET("/teacher/analytics", h.GetTeacherAnalytics)

		// 获取指定老师的指定学生的所有课程
		protected.GET("/teachers/:teacher_id/students/:student_id/courses", h.GetTeacherStudentCourses)
	}
}

// CreateCourseExt
func (h *CourseHandler) CreateCourseExt(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	var course model.Course
	if err := c.ShouldBindJSON(&course); err != nil {
		log.Error("Invalid course creation request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}
	if course.TeacherID == 0 {
		teacherID, _ := utils.GetUserIDFromContext(c)
		course.TeacherID = teacherID
	}

	if err := h.service.CreateCourse(c.Request.Context(), &course); err != nil {
		log.Error("Failed to create course", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to create course",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(course))
}

// CreateCourseExternal 外部创建课程（无需认证）
func (h *CourseHandler) CreateCourseExternal(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	var course model.Course
	if err := c.ShouldBindJSON(&course); err != nil {
		log.Error("Invalid course creation request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}
	// 固定教师ID为1
	course.TeacherID = 1

	// 外部API创建的课程默认直接发布
	if course.Status == "" {
		course.Status = "published"
	}

	// 确保数组字段有默认值，避免JSON转换错误
	if course.CourseHighlights == nil {
		course.CourseHighlights = []string{}
	}
	if course.TeachingMethods == nil {
		course.TeachingMethods = []string{}
	}
	if course.SupportServices == nil {
		course.SupportServices = []string{}
	}
	if course.CareerProspects == nil {
		course.CareerProspects = []string{}
	}

	if err := h.service.CreateCourse(c.Request.Context(), &course); err != nil {
		log.Error("Failed to create course", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to create course",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(course))
}

// CreateCourse 创建课程
func (h *CourseHandler) CreateCourse(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	var course model.Course
	if err := c.ShouldBindJSON(&course); err != nil {
		log.Error("Invalid course creation request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}
	if course.TeacherID == 0 {
		teacherID, _ := utils.GetUserIDFromContext(c)
		course.TeacherID = teacherID
	}

	if err := h.service.CreateCourse(c.Request.Context(), &course); err != nil {
		log.Error("Failed to create course", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to create course",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(course))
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
	filters["status"] = "published"
	if status := c.Query("status"); status != "" {
		filters["status"] = status
	}

	courses, total, err := h.service.GetCourseList(c.Request.Context(), page, pageSize, filters)
	if err != nil {
		log.Error("Failed to get course list", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get course list",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":     courses,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}))
}

// GetCoursesByCategory 按分类查询课程（包括子分类）
func (h *CourseHandler) GetCoursesByCategory(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取分类ID
	categoryIDStr := c.Param("id")
	categoryID, err := strconv.ParseInt(categoryIDStr, 10, 64)
	if err != nil {
		log.Error("Invalid category ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid category ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// 调用服务获取课程列表
	courses, total, err := h.service.GetCoursesByCategory(c.Request.Context(), categoryID, page, pageSize)
	if err != nil {
		log.Error("Failed to get courses by category", zap.Error(err), zap.Int64("categoryID", categoryID))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get courses by category",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":     courses,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}))
}

// GetCourseByID 获取课程详情
func (h *CourseHandler) GetCourseByID(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	course, err := h.service.GetCourseByID(c.Request.Context(), id)
	if err != nil {
		log.Error("Failed to get course by ID", zap.Error(err))
		c.JSON(http.StatusNotFound, response.NewStandardErrorResponse(
			http.StatusNotFound,
			"Course not found",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(course))
}

// UpdateCourse 更新课程
func (h *CourseHandler) UpdateCourse(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	var course model.Course
	if err := c.ShouldBindJSON(&course); err != nil {
		log.Error("Invalid course update request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	course.ID = id
	if err := h.service.UpdateCourse(c.Request.Context(), &course); err != nil {
		log.Error("Failed to update course", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to update course",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(course))
}

// DeleteCourse 删除课程
func (h *CourseHandler) DeleteCourse(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	if err := h.service.DeleteCourse(c.Request.Context(), id); err != nil {
		log.Error("Failed to delete course", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to delete course",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message":   "Course deleted successfully",
		"course_id": id,
	}))
}

// GetChaptersByCourseID 获取课程章节
func (h *CourseHandler) GetChaptersByCourseID(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	chapters, err := h.service.GetChaptersByCourseID(c.Request.Context(), courseID)
	if err != nil {
		log.Error("Failed to get chapters by course ID", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get chapters",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(chapters))
}

// GetLessonsByChapterID 获取章节下的课时
func (h *CourseHandler) GetLessonsByChapterID(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	chapterID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid chapter ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid chapter ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	lessons, err := h.service.GetLessonsByChapterID(c.Request.Context(), chapterID)
	if err != nil {
		log.Error("Failed to get lessons by chapter ID", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get lessons",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(lessons))
}

func (h *CourseHandler) UnEnrollCourse(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
		return
	}

	// 从上下文中获取用户ID（假设通过认证中间件设置）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	if err := h.service.UnEnrollCourse(c.Request.Context(), userID, courseID); err != nil {
		log.Error("Failed to unenroll course", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Course enrolled successfully"})
}

// CreateChapter 创建章节
func (h *CourseHandler) CreateChapter(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	var chapter model.Chapter
	if err := c.ShouldBindJSON(&chapter); err != nil {
		log.Error("Invalid chapter creation request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	if err := h.service.CreateChapter(c.Request.Context(), &chapter); err != nil {
		log.Error("Failed to create chapter", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to create chapter",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(chapter))
}

// CreateChapterExternal 外部创建章节（无需认证）
func (h *CourseHandler) CreateChapterExternal(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	var chapter model.Chapter
	if err := c.ShouldBindJSON(&chapter); err != nil {
		log.Error("Invalid chapter creation request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 优先从路径参数获取课程ID，如果不存在则使用请求体中的course_id
	courseIDStr := c.Param("id")
	if courseIDStr != "" {
		courseID, err := strconv.ParseInt(courseIDStr, 10, 64)
		if err != nil {
			log.Error("Invalid course ID", zap.Error(err))
			c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
				http.StatusBadRequest,
				"Invalid course ID",
				map[string]interface{}{"error": err.Error()},
			))
			return
		}
		chapter.CourseID = courseID
	} else if chapter.CourseID == 0 {
		log.Error("Course ID is required")
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Course ID is required",
			map[string]interface{}{"error": "Course ID must be provided either in path parameter or request body"},
		))
		return
	}

	if err := h.service.CreateChapter(c.Request.Context(), &chapter); err != nil {
		log.Error("Failed to create chapter", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to create chapter",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(chapter))
}

// UpdateChapter 更新章节
func (h *CourseHandler) UpdateChapter(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	id, err := strconv.ParseInt(c.Param("chapterId"), 10, 64)
	if err != nil {
		log.Error("Invalid chapter ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid chapter ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	var chapter model.Chapter
	if err := c.ShouldBindJSON(&chapter); err != nil {
		log.Error("Invalid chapter update request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	chapter.ID = id
	if err := h.service.UpdateChapter(c.Request.Context(), &chapter); err != nil {
		log.Error("Failed to update chapter", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to update chapter",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(chapter))
}

// DeleteChapter 删除章节
func (h *CourseHandler) DeleteChapter(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	id, err := strconv.ParseInt(c.Param("chapterId"), 10, 64)
	if err != nil {
		log.Error("Invalid chapter ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid chapter ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	if err := h.service.DeleteChapter(c.Request.Context(), id); err != nil {
		log.Error("Failed to delete chapter", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to delete chapter",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message":    "Chapter deleted successfully",
		"chapter_id": id,
	}))
}

// CreateLesson 创建课时
func (h *CourseHandler) CreateLesson(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	var lesson model.Lesson
	if err := c.ShouldBindJSON(&lesson); err != nil {
		log.Error("Invalid lesson creation request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	if err := h.service.CreateLesson(c.Request.Context(), &lesson); err != nil {
		log.Error("Failed to create lesson", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to create lesson",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(lesson))
}

// CreateLessonExternal 外部创建课时（无需认证）
func (h *CourseHandler) CreateLessonExternal(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	var lesson model.Lesson
	if err := c.ShouldBindJSON(&lesson); err != nil {
		log.Error("Invalid lesson creation request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 从路径参数获取章节ID
	chapterID, err := strconv.ParseInt(c.Param("chapterId"), 10, 64)
	if err != nil {
		log.Error("Invalid chapter ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid chapter ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}
	lesson.ChapterID = chapterID

	if err := h.service.CreateLesson(c.Request.Context(), &lesson); err != nil {
		log.Error("Failed to create lesson", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to create lesson",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(lesson))
}

// UpdateLesson 更新课时
func (h *CourseHandler) UpdateLesson(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	id, err := strconv.ParseInt(c.Param("lessonId"), 10, 64)
	if err != nil {
		log.Error("Invalid lesson ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid lesson ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	var lesson model.Lesson
	if err := c.ShouldBindJSON(&lesson); err != nil {
		log.Error("Invalid lesson update request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	lesson.ID = id
	if err := h.service.UpdateLesson(c.Request.Context(), &lesson); err != nil {
		log.Error("Failed to update lesson", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to update lesson",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(lesson))
}

// DeleteLesson 删除课时
func (h *CourseHandler) DeleteLesson(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	id, err := strconv.ParseInt(c.Param("lessonId"), 10, 64)
	if err != nil {
		log.Error("Invalid lesson ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid lesson ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	if err := h.service.DeleteLesson(c.Request.Context(), id); err != nil {
		log.Error("Failed to delete lesson", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to delete lesson",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message":   "Lesson deleted successfully",
		"lesson_id": id,
	}))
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
	userID, exists := utils.GetUserIDFromContext(c)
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
		// 订单ID不能为空,设置随机值 req.OrderID
		req.OrderID = utils.GetRandomInt64()
		// log.Error("Invalid enrollment request", zap.Error(err))
		// c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		// return
	}

	enrollment := &model.Enrollment{
		UserID:        userID,
		CourseID:      courseID,
		OrderID:       req.OrderID,
		Status:        "active",
		LastStudyTime: time.Now(),
		// 假设有效期为365天
		ExpiresAt: time.Now().AddDate(1, 0, 0),
	}

	if err := h.service.EnrollCourse(c.Request.Context(), enrollment); err != nil {
		log.Error("Failed to enroll course", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 只返回基本报名信息，包含指定的字段
	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(enrollment))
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
		"list":       courses,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"start_date": startDate.Format("2006-01-02"),
		"end_date":   endDate.Format("2006-01-02"),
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
	if id, exists := utils.GetUserIDFromContext(c); exists {
		userID = id
	}

	courses, total, err := h.service.GetRecommendedCourses(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		log.Error("Failed to get recommended courses", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get recommended courses"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"list":     courses,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// UpdateCourseStatus 更新课程状态
// CheckEnrollmentStatus 检查用户课程报名状态
func (h *CourseHandler) CheckEnrollmentStatus(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 从上下文中获取用户ID
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"Unauthorized",
			map[string]interface{}{"error": "User ID not found in context"},
		))
		return
	}

	enrolled, err := h.service.CheckEnrollment(c.Request.Context(), userID, courseID)
	if err != nil {
		log.Error("Failed to check enrollment status", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to check enrollment status",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"course_id": courseID,
		"enrolled":  enrolled,
	}))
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

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message":   "Course status updated successfully",
		"course_id": courseID,
		"status":    req.Status,
	}))
}

// BatchUpdateCourseStatus 批量更新课程状态
func (h *CourseHandler) BatchUpdateCourseStatus(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 解析请求体
	var req struct {
		CourseIDs []int64 `json:"course_ids"`
		Status    string  `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid batch status update request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 验证请求参数
	if len(req.CourseIDs) == 0 {
		log.Error("Course ID list is empty")
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Course ID list cannot be empty",
			nil,
		))
		return
	}

	if req.Status == "" {
		log.Error("Status is required")
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Status is required",
			nil,
		))
		return
	}

	// 调用服务层批量更新课程状态
	if err := h.service.BatchUpdateCourseStatus(c.Request.Context(), req.CourseIDs, req.Status); err != nil {
		log.Error("Failed to batch update course status", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to batch update course status",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message":    "Batch course status updated successfully",
		"course_ids": req.CourseIDs,
		"status":     req.Status,
	}))
}

// GetUserEnrollments 获取用户报名课程
func (h *CourseHandler) GetUserEnrollments(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// 从上下文中获取用户ID（假设通过认证中间件设置）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	enrollments, total, err := h.service.GetUserEnrollments(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		log.Error("Failed to get user enrollments", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get enrollments"})
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":     enrollments,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}))
}

// GetTeacherCourses 获取当前登录用户创建的课程列表
func (h *CourseHandler) GetTeacherCourses(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// 获取查询参数
	keyword := c.Query("keyword")
	status := c.Query("status")

	// 从上下文中获取用户ID
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"Unauthorized",
			map[string]interface{}{"error": "User ID not found in context"},
		))
		return
	}

	// 准备过滤参数
	filters := make(map[string]interface{})
	filters["teacher_id"] = userID
	if status != "" {
		filters["status"] = status
	}

	// 先使用GetCourseList获取用户创建的课程
	courses, total, err := h.service.GetCourseList(c.Request.Context(), page, pageSize, filters)
	if err != nil {
		log.Error("Failed to get user created courses", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get user created courses",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 如果有关键字，进行内存过滤
	if keyword != "" {
		var filteredCourses []*model.Course
		for _, course := range courses {
			if strings.Contains(course.Title, keyword) || strings.Contains(course.Description, keyword) {
				filteredCourses = append(filteredCourses, course)
			}
		}
		courses = filteredCourses
		total = int64(len(filteredCourses))
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":     courses,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}))
}

// GetCourseStudents 获取课程报名的学生用户信息
func (h *CourseHandler) GetCourseStudents(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取课程ID
	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// 获取过滤参数
	status := c.Query("status")
	filters := make(map[string]interface{})
	if status != "" {
		filters["status"] = status
	}

	// 调用service层获取学生信息
	students, total, err := h.service.GetCourseStudents(c.Request.Context(), courseID, page, pageSize, filters)
	if err != nil {
		log.Error("Failed to get course students", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get course students",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":     students,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}))
}

// GetTeacherCourseStudents 获取指定老师所有课程的学生信息
func (h *CourseHandler) GetTeacherCourseStudents(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取老师ID
	teacherID, err := strconv.ParseInt(c.Param("teacher_id"), 10, 64)
	if err != nil {
		log.Error("Invalid teacher ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid teacher ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// 获取过滤参数
	status := c.Query("status")
	courseID := c.Query("course_id")
	filters := make(map[string]interface{})
	if status != "" {
		filters["status"] = status
	}
	if courseID != "" {
		if id, err := strconv.ParseInt(courseID, 10, 64); err == nil {
			filters["course_id"] = id
		}
	}

	// 调用service层获取学生信息
	students, total, err := h.service.GetTeacherCourseStudents(c.Request.Context(), teacherID, page, pageSize, filters)
	if err != nil {
		log.Error("Failed to get teacher course students", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get teacher course students",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":     students,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}))
}

// GetTeacherRevenue 获取教师收入
func (h *CourseHandler) GetTeacherRevenue(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取教师ID
	teacherID, err := strconv.ParseInt(c.Param("teacher_id"), 10, 64)
	if err != nil {
		log.Error("Invalid teacher ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid teacher ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 调用服务层获取教师收入数据
	revenueData, err := h.service.GetTeacherRevenue(c.Request.Context(), teacherID)
	if err != nil {
		log.Error("Failed to get teacher revenue", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get teacher revenue",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(revenueData))
}

func (h *CourseHandler) GetCourseReviews(c *gin.Context) {
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":     []map[string]interface{}{},
		"total":    0,
		"page":     1,
		"pageSize": 10,
	}))
	return
	// log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// // 获取课程ID
	// courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	// if err != nil {
	// 	log.Error("Invalid course ID", zap.Error(err))
	// 	c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
	// 		http.StatusBadRequest,
	// 		"Invalid course ID",
	// 		map[string]interface{}{"error": err.Error()},
	// 	))
	// 	return
	// }

	// // 获取分页参数
	// page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	// pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// // 调用service层获取评论
	// // reviews, total, err := h.service.GetCourseReviews(c.Request.Context(), courseID, page, pageSize)
	// // if err != nil {
	// // 	log.Error("Failed to get course reviews", zap.Error(err))
	// // 	c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
	// // 		http.StatusInternalServerError,
	// // 		"Failed to get course reviews",
	// // 		map[string]interface{}{"error": err.Error()},
	// // 	))
	// // 	return
	// // }

	// // 返回响应
	// c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
	// 	"list":     reviews,
	// 	"total":    total,
	// 	"page":     page,
	// 	"pageSize": pageSize,
	// }))
}

// GetStudentEnrollments 获取指定学生的所有报课信息
func (h *CourseHandler) GetStudentEnrollments(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取学生ID
	studentID, err := strconv.ParseInt(c.Param("student_id"), 10, 64)
	if err != nil {
		log.Error("Invalid student ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid student ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// 获取过滤参数
	status := c.Query("status")
	courseID := c.Query("course_id")
	teacherID := c.Query("teacher_id")
	filters := make(map[string]interface{})
	if status != "" {
		filters["status"] = status
	}
	if courseID != "" {
		if id, err := strconv.ParseInt(courseID, 10, 64); err == nil {
			filters["course_id"] = id
		}
	}
	if teacherID != "" {
		if id, err := strconv.ParseInt(teacherID, 10, 64); err == nil {
			filters["teacher_id"] = id
		}
	}

	// 调用service层获取报课信息
	enrollments, total, err := h.service.GetStudentEnrollments(c.Request.Context(), studentID, page, pageSize, filters)
	if err != nil {
		log.Error("Failed to get student enrollments", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get student enrollments",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":     enrollments,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}))
}

// GetLearningStats 获取学生学习统计
func (h *CourseHandler) GetLearningStats(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取学生ID
	studentID, err := strconv.ParseInt(c.Param("student_id"), 10, 64)
	if err != nil {
		log.Error("Invalid student ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid student ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 调用服务层获取学习统计数据
	stats, err := h.service.GetLearningStats(c.Request.Context(), studentID)
	if err != nil {
		log.Error("Failed to get learning stats", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get learning stats",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(stats))
}

// GetStudentAverageScore 获取学生平均成绩
func (h *CourseHandler) GetStudentAverageScore(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取学生ID
	studentID, err := strconv.ParseInt(c.Param("student_id"), 10, 64)
	if err != nil {
		log.Error("Invalid student ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid student ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 调用服务层获取平均成绩
	averageScore, err := h.service.GetStudentAverageScore(c.Request.Context(), studentID)
	if err != nil {
		log.Error("Failed to get student average score", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get student average score",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"average_score": averageScore,
	}))
}

// GetUpcomingClasses 获取学生近期课程
func (h *CourseHandler) GetUpcomingClasses(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取学生ID
	studentID, err := strconv.ParseInt(c.Param("student_id"), 10, 64)
	if err != nil {
		log.Error("Invalid student ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid student ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// 调用服务层获取近期课程
	classes, total, err := h.service.GetUpcomingClasses(c.Request.Context(), studentID, page, pageSize)
	if err != nil {
		log.Error("Failed to get upcoming classes", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get upcoming classes",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":     classes,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}))
}

// GetCourseProgress 获取学生课程进度
func (h *CourseHandler) GetCourseProgress(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取学生ID
	studentID, err := strconv.ParseInt(c.Param("student_id"), 10, 64)
	if err != nil {
		log.Error("Invalid student ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid student ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// 调用服务层获取课程进度
	progressList, total, err := h.service.GetCourseProgress(c.Request.Context(), studentID, page, pageSize)
	if err != nil {
		log.Error("Failed to get course progress", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get course progress",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":     progressList,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}))
}

// UpdateEnrollmentStatus 更新报名状态
func (h *CourseHandler) UpdateEnrollmentStatus(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	enrollmentID, err := strconv.ParseInt(c.Param("enrollmentId"), 10, 64)
	if err != nil {
		log.Error("Invalid enrollment ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid enrollment ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid status update request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	if err := h.service.UpdateEnrollmentStatus(c.Request.Context(), enrollmentID, req.Status); err != nil {
		log.Error("Failed to update enrollment status", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to update enrollment status",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message":       "Enrollment status updated successfully",
		"enrollment_id": enrollmentID,
		"status":        req.Status,
	}))
}

// UpdateLearningProgress 更新学习进度
func (h *CourseHandler) UpdateLearningProgress(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"Unauthorized",
			map[string]interface{}{"error": "User ID not found in context"},
		))
		return
	}

	var req struct {
		Progress        int    `json:"progress"`
		CurrentLessonID *int64 `json:"current_lesson_id"`
		LastStudyTime   string `json:"last_study_time"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid progress update request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 解析时间字符串
	var parsedTime *time.Time
	if req.LastStudyTime != "" {
		// 尝试解析ISO 8601格式的时间字符串
		parsed, err := time.Parse(time.RFC3339, req.LastStudyTime)
		if err != nil {
			// 如果RFC3339解析失败，尝试其他常见格式
			parsed, err = time.Parse("2006-01-02T15:04:05.000Z", req.LastStudyTime)
			if err != nil {
				// 如果还是失败，尝试不带毫秒的格式
				parsed, err = time.Parse("2006-01-02T15:04:05Z", req.LastStudyTime)
				if err != nil {
					log.Error("Failed to parse last study time", zap.String("lastStudyTime", req.LastStudyTime), zap.Error(err))
					c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
						http.StatusBadRequest,
						"Invalid time format",
						map[string]interface{}{"error": fmt.Sprintf("invalid time format: %s", req.LastStudyTime)},
					))
					return
				}
			}
		}
		parsedTime = &parsed
	}

	if err := h.service.UpdateLearningProgress(c.Request.Context(), userID, courseID, req.Progress, req.CurrentLessonID, parsedTime); err != nil {
		log.Error("Failed to update learning progress", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to update learning progress",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message":   "Learning progress updated successfully",
		"course_id": courseID,
		"progress":  req.Progress,
	}))
}

// GetLearningProgress 获取学习进度详情
func (h *CourseHandler) GetLearningProgress(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"Unauthorized",
			map[string]interface{}{"error": "User ID not found in context"},
		))
		return
	}

	progress, err := h.service.GetLearningProgress(c.Request.Context(), userID, courseID)
	if err != nil {
		log.Error("Failed to get learning progress", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get learning progress",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(progress))
}

// MarkLessonCompleted 标记课时完成
func (h *CourseHandler) MarkLessonCompleted(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	lessonID, err := strconv.ParseInt(c.Param("lessonId"), 10, 64)
	if err != nil {
		log.Error("Invalid lesson ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid lesson ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"Unauthorized",
			map[string]interface{}{"error": "User ID not found in context"},
		))
		return
	}

	if err := h.service.MarkLessonCompleted(c.Request.Context(), userID, courseID, lessonID); err != nil {
		log.Error("Failed to mark lesson completed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to mark lesson completed",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message":   "Lesson marked as completed successfully",
		"course_id": courseID,
		"lesson_id": lessonID,
	}))
}

// SaveLearningNotes 保存学习笔记
func (h *CourseHandler) SaveLearningNotes(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	lessonID, err := strconv.ParseInt(c.Param("lessonId"), 10, 64)
	if err != nil {
		log.Error("Invalid lesson ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid lesson ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"Unauthorized",
			map[string]interface{}{"error": "User ID not found in context"},
		))
		return
	}

	var req struct {
		Notes string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid notes request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	if err := h.service.SaveLearningNotes(c.Request.Context(), userID, courseID, lessonID, req.Notes); err != nil {
		log.Error("Failed to save learning notes", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to save learning notes",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message":   "Learning notes saved successfully",
		"course_id": courseID,
		"lesson_id": lessonID,
	}))
}

// GetLearningNotes 获取学习笔记
func (h *CourseHandler) GetLearningNotes(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	lessonID, err := strconv.ParseInt(c.Param("lessonId"), 10, 64)
	if err != nil {
		log.Error("Invalid lesson ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid lesson ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"Unauthorized",
			map[string]interface{}{"error": "User ID not found in context"},
		))
		return
	}

	notes, err := h.service.GetLearningNotes(c.Request.Context(), userID, courseID, lessonID)
	if err != nil {
		log.Error("Failed to get learning notes", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get learning notes",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"notes": notes,
	}))
}

// SubmitQuizAnswers 提交测验答案
func (h *CourseHandler) SubmitQuizAnswers(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	lessonID, err := strconv.ParseInt(c.Param("lessonId"), 10, 64)
	if err != nil {
		log.Error("Invalid lesson ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid lesson ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"Unauthorized",
			map[string]interface{}{"error": "User ID not found in context"},
		))
		return
	}

	var req struct {
		Answers []int `json:"answers"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid quiz answers request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	result, err := h.service.SubmitQuizAnswers(c.Request.Context(), userID, courseID, lessonID, req.Answers)
	if err != nil {
		log.Error("Failed to submit quiz answers", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to submit quiz answers",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(result))
}

// RecordStudyTime 记录学习时长
func (h *CourseHandler) RecordStudyTime(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	lessonID, err := strconv.ParseInt(c.Param("lessonId"), 10, 64)
	if err != nil {
		log.Error("Invalid lesson ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid lesson ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"Unauthorized",
			map[string]interface{}{"error": "User ID not found in context"},
		))
		return
	}

	var req struct {
		Duration int `json:"duration"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid study time request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	if err := h.service.RecordStudyTime(c.Request.Context(), userID, courseID, lessonID, req.Duration); err != nil {
		log.Error("Failed to record study time", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to record study time",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message":   "Study time recorded successfully",
		"course_id": courseID,
		"lesson_id": lessonID,
		"duration":  req.Duration,
	}))
}

// GetTeacherStats 获取教师统计信息
func (h *CourseHandler) GetTeacherStats(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取查询参数
	filters := make(map[string]interface{})

	if subjects := c.QueryArray("subjects"); len(subjects) > 0 {
		filters["subjects"] = subjects
	}
	if grades := c.QueryArray("grades"); len(grades) > 0 {
		filters["grades"] = grades
	}
	if priceMin := c.Query("price_min"); priceMin != "" {
		if price, err := strconv.ParseFloat(priceMin, 64); err == nil {
			filters["price_min"] = price
		}
	}
	if priceMax := c.Query("price_max"); priceMax != "" {
		if price, err := strconv.ParseFloat(priceMax, 64); err == nil {
			filters["price_max"] = price
		}
	}
	if ratingMin := c.Query("rating_min"); ratingMin != "" {
		if rating, err := strconv.ParseFloat(ratingMin, 64); err == nil {
			filters["rating_min"] = rating
		}
	}
	if experienceMin := c.Query("experience_min"); experienceMin != "" {
		if exp, err := strconv.ParseInt(experienceMin, 10, 64); err == nil {
			filters["experience_min"] = exp
		}
	}

	stats, err := h.service.GetTeacherStats(c.Request.Context(), filters)
	if err != nil {
		log.Error("Failed to get teacher stats", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get teacher stats",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(stats))
}

// GetTeacherDetailStats 获取教师详细统计
func (h *CourseHandler) GetTeacherDetailStats(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	teacherID, err := strconv.ParseInt(c.Param("teacher_id"), 10, 64)
	if err != nil {
		log.Error("Invalid teacher ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid teacher ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	stats, err := h.service.GetTeacherDetailStats(c.Request.Context(), teacherID)
	if err != nil {
		log.Error("Failed to get teacher detail stats", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get teacher detail stats",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(stats))
}

// GetSimilarTeachers 获取相似教师推荐
func (h *CourseHandler) GetSimilarTeachers(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	teacherID, err := strconv.ParseInt(c.Param("teacher_id"), 10, 64)
	if err != nil {
		log.Error("Invalid teacher ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid teacher ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	limit := 3 // 默认推荐3个相似教师
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.ParseInt(limitStr, 10, 64); err == nil && l > 0 {
			limit = int(l)
		}
	}

	teachers, err := h.service.GetSimilarTeachers(c.Request.Context(), teacherID, limit)
	if err != nil {
		log.Error("Failed to get similar teachers", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get similar teachers",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(teachers))
}

// GetCourseProgressAnalytics 获取课程学习进度分析数据
func (h *CourseHandler) GetCourseProgressAnalytics(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	analytics, err := h.service.GetCourseProgressAnalytics(c.Request.Context(), courseID)
	if err != nil {
		log.Error("Failed to get course progress analytics", zap.Error(err), zap.Int64("courseID", courseID))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get course progress analytics",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(analytics))
}

// GetCourseEarningsAnalytics 获取课程收入分析数据
func (h *CourseHandler) GetCourseEarningsAnalytics(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	period := c.DefaultQuery("period", "monthly")
	if period != "monthly" && period != "weekly" && period != "daily" {
		period = "monthly"
	}

	analytics, err := h.service.GetCourseEarningsAnalytics(c.Request.Context(), courseID, period)
	if err != nil {
		log.Error("Failed to get course earnings analytics", zap.Error(err), zap.Int64("courseID", courseID))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get course earnings analytics",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(analytics))
}

// GetCourseBehaviorAnalytics 获取课程学习行为分析数据
func (h *CourseHandler) GetCourseBehaviorAnalytics(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	analytics, err := h.service.GetCourseBehaviorAnalytics(c.Request.Context(), courseID)
	if err != nil {
		log.Error("Failed to get course behavior analytics", zap.Error(err), zap.Int64("courseID", courseID))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get course behavior analytics",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(analytics))
}

// GetTeacherAnalytics 获取教师分析数据
func (h *CourseHandler) GetTeacherAnalytics(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 1. 验证请求参数
	var req request.TeacherAnalyticsRequest
	if err := req.Validate(c); err != nil {
		log.Error("Invalid analytics request parameters", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request parameters",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 2. 获取当前用户ID（教师ID）
	teacherID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("Failed to get user ID from context")
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Unauthorized",
			nil,
		))
		return
	}

	// 3. 调用服务层获取分析数据
	analyticsData, err := h.service.GetTeacherAnalytics(c.Request.Context(), teacherID, req.TimeRange)
	if err != nil {
		log.Error("Failed to get teacher analytics data", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get analytics data",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 4. 返回成功响应
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(analyticsData))
}

// GetTeacherStudentCourses 获取指定老师的指定学生的所有课程
func (h *CourseHandler) GetTeacherStudentCourses(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 获取教师ID
	teacherID, err := strconv.ParseInt(c.Param("teacher_id"), 10, 64)
	if err != nil {
		log.Error("Invalid teacher ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid teacher ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取学生ID
	studentID, err := strconv.ParseInt(c.Param("student_id"), 10, 64)
	if err != nil {
		log.Error("Invalid student ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid student ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// 获取过滤参数
	status := c.Query("status")
	courseID := c.Query("course_id")
	filters := make(map[string]interface{})
	if status != "" {
		filters["status"] = status
	}
	if courseID != "" {
		if id, err := strconv.ParseInt(courseID, 10, 64); err == nil {
			filters["course_id"] = id
		}
	}

	// 调用service层获取课程信息
	enrollments, total, err := h.service.GetTeacherStudentCourses(c.Request.Context(), teacherID, studentID, page, pageSize, filters)
	if err != nil {
		log.Error("Failed to get teacher student courses", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get teacher student courses",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":     enrollments,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}))
}

// GetStudentDashboard 获取学生仪表板数据
func (h *CourseHandler) GetStudentDashboard(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 从上下文中获取用户ID
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"Unauthorized",
			map[string]interface{}{"error": "User ID not found in context"},
		))
		return
	}

	// 获取学生姓名（这里使用模拟数据，实际应该从用户服务获取）
	username := "张三"

	// 获取学习统计数据
	stats, err := h.service.GetLearningStats(c.Request.Context(), userID)
	if err != nil {
		log.Error("Failed to get learning stats", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get learning stats",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取即将到来的课程
	upcomingClasses, _, err := h.service.GetUpcomingClasses(c.Request.Context(), userID, 1, 10)
	if err != nil {
		log.Error("Failed to get upcoming classes", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get upcoming classes",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 转换即将到来的课程格式
	var formattedUpcomingClasses []map[string]interface{}
	for _, class := range upcomingClasses {
		courseName := ""
		if class.Course != nil {
			courseName = class.Course.Title
		}
		formattedUpcomingClasses = append(formattedUpcomingClasses, map[string]interface{}{
			"id":          class.ID,
			"courseName":  courseName,
			"teacherName": "", // 教师名称需要从教师服务获取
			"date":        class.StartTime.Format("2006-01-02"),
			"time":        class.StartTime.Format("15:04") + "-" + class.EndTime.Format("15:04"),
		})
	}

	// 获取课程进度
	courseProgress, _, err := h.service.GetCourseProgress(c.Request.Context(), userID, 1, 10)
	if err != nil {
		log.Error("Failed to get course progress", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get course progress",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 转换课程进度格式
	var formattedCourseProgress []map[string]interface{}
	for _, progress := range courseProgress {
		formattedCourseProgress = append(formattedCourseProgress, map[string]interface{}{
			"id":       progress.CourseID,
			"name":     progress.CourseName,
			"teacher":  progress.TeacherName,
			"progress": progress.Progress,
		})
	}

	// 构建响应数据
	dashboardData := map[string]interface{}{
		"username":         username,
		"stats":            stats,
		"upcoming_classes": formattedUpcomingClasses,
		"course_progress":  formattedCourseProgress,
	}

	// 返回响应
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(dashboardData))
}

// GetTeacherDashboard 获取教师仪表板数据
func (h *CourseHandler) GetTeacherDashboard(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 从上下文中获取用户ID
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"Unauthorized",
			map[string]interface{}{"error": "User ID not found in context"},
		))
		return
	}

	// 获取教师统计数据
	stats, err := h.service.GetTeacherDetailStats(c.Request.Context(), userID)
	if err != nil {
		log.Error("Failed to get teacher stats", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get teacher stats",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取最近学生（使用模拟数据）
	recentStudents := []map[string]interface{}{
		{
			"id":            1,
			"name":          "张三",
			"avatar":        "https://example.com/avatar1.jpg",
			"enrolled_date": "2023-11-01",
			"progress":      75,
		},
		{
			"id":            2,
			"name":          "李四",
			"enrolled_date": "2023-11-02",
			"progress":      45,
		},
	}

	// 获取即将到来的课程（使用模拟数据）
	upcomingClasses := []map[string]interface{}{
		{
			"id":           1,
			"course_id":    101,
			"course_title": "高等数学基础",
			"student_id":   1,
			"student_name": "张三",
			"start_time":   "2023-11-15 19:00:00",
			"status":       "scheduled",
		},
		{
			"id":           2,
			"course_id":    102,
			"course_title": "英语口语进阶",
			"student_id":   2,
			"student_name": "李四",
			"start_time":   "2023-11-16 15:00:00",
			"status":       "scheduled",
		},
	}

	// 构建响应数据
	dashboardData := map[string]interface{}{
		"stats":            stats,
		"recent_students":  recentStudents,
		"upcoming_classes": upcomingClasses,
	}

	// 返回响应
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(dashboardData))
}
