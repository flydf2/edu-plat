package handler

import (
	"net/http"
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/service"
	"github.com/gin-gonic/gin"
)

// CourseHandler 课程控制器
type CourseHandler struct {
	courseService service.CourseService
}

// NewCourseHandler 创建课程控制器实例
func NewCourseHandler(courseService service.CourseService) *CourseHandler {
	return &CourseHandler{
		courseService: courseService,
	}
}

// RegisterRoutes 注册课程相关路由
func (h *CourseHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	courses := router.Group("/courses")
	{
		courses.POST("", authMiddleware.Auth(), h.CreateCourse)
		courses.GET("/:id", h.GetCourseByID) // 不需要认证
		courses.GET("", h.GetCourseList)     // 不需要认证
		courses.PUT("/:id", authMiddleware.Auth(), h.UpdateCourse)
		courses.DELETE("/:id", authMiddleware.Auth(), h.DeleteCourse)
		courses.DELETE("/batch", authMiddleware.Auth(), h.BatchDeleteCourses)
		courses.PUT("/status", authMiddleware.Auth(), h.UpdateCourseStatus)
		courses.PUT("/:id/sort", authMiddleware.Auth(), h.UpdateCourseSortWeight)
		courses.GET("/hot", h.GetHotCourses)                 // 不需要认证
		courses.GET("/recommended", h.GetRecommendedCourses) // 不需要认证
		courses.GET("/statistics", h.GetCourseStatistics)    // 不需要认证
	}
}

// CreateCourse 创建课程
func (h *CourseHandler) CreateCourse(c *gin.Context) {
	var course model.Course
	if err := c.ShouldBindJSON(&course); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	createdCourse, err := h.courseService.CreateCourse(&course)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"code":    500,
			"message": "创建失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    200,
		"message": "创建成功",
		"data":    createdCourse,
	})
}

// GetCourseByID 获取课程详情
func (h *CourseHandler) GetCourseByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "无效的课程ID",
			"data":    nil,
		})
		return
	}

	course, err := h.courseService.GetCourseByID(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"code":    500,
			"message": "获取失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    200,
		"message": "获取成功",
		"data":    course,
	})
}

// GetCourseList 获取课程列表
func (h *CourseHandler) GetCourseList(c *gin.Context) {
	params := &model.CourseQueryParams{}

	// 解析查询参数
	if name := c.Query("name"); name != "" {
		params.Name = name
	}
	if status := c.Query("status"); status != "" {
		params.Status = status
	}
	if institutionID := c.Query("institution_id"); institutionID != "" {
		id, _ := strconv.ParseUint(institutionID, 10, 64)
		params.InstitutionID = uint(id)
	}
	if pageNum := c.Query("page_num"); pageNum != "" {
		page, _ := strconv.Atoi(pageNum)
		params.PageNum = page
	}
	if pageSize := c.Query("page_size"); pageSize != "" {
		size, _ := strconv.Atoi(pageSize)
		params.PageSize = size
	}
	if sortBy := c.Query("sort_by"); sortBy != "" {
		params.SortBy = sortBy
	}
	if sortOrder := c.Query("sort_order"); sortOrder != "" {
		params.SortOrder = sortOrder
	}

	courses, total, err := h.courseService.GetCourseList(params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"code":    500,
			"message": "获取失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    200,
		"message": "获取成功",
		"data": gin.H{
			"list":     courses,
			"total":    total,
			"pageNum":  params.PageNum,
			"pageSize": params.PageSize,
			"pages":    (total + int64(params.PageSize) - 1) / int64(params.PageSize),
		},
	})
}

// UpdateCourse 更新课程
func (h *CourseHandler) UpdateCourse(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "无效的课程ID",
			"data":    nil,
		})
		return
	}

	var course model.Course
	course.ID = uint(id)
	if err := c.ShouldBindJSON(&course); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	updatedCourse, err := h.courseService.UpdateCourse(&course)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"code":    500,
			"message": "更新失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    200,
		"message": "更新成功",
		"data":    updatedCourse,
	})
}

// DeleteCourse 删除课程
func (h *CourseHandler) DeleteCourse(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "无效的课程ID",
			"data":    nil,
		})
		return
	}

	err = h.courseService.DeleteCourse(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"code":    500,
			"message": "删除失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    200,
		"message": "删除成功",
		"data":    true,
	})
}

// BatchDeleteCourses 批量删除课程
func (h *CourseHandler) BatchDeleteCourses(c *gin.Context) {
	var req struct {
		IDs []uint `json:"ids"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	err := h.courseService.BatchDeleteCourses(req.IDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"code":    500,
			"message": "批量删除失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    200,
		"message": "批量删除成功",
		"data":    true,
	})
}

// UpdateCourseStatus 更新课程状态
func (h *CourseHandler) UpdateCourseStatus(c *gin.Context) {
	var req struct {
		IDs    []uint `json:"ids"`
		Status string `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	err := h.courseService.UpdateCourseStatus(req.IDs, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"code":    500,
			"message": "状态更新失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    200,
		"message": "状态更新成功",
		"data":    true,
	})
}

// UpdateCourseSortWeight 更新课程排序权重
func (h *CourseHandler) UpdateCourseSortWeight(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "无效的课程ID",
			"data":    nil,
		})
		return
	}

	var req struct {
		SortWeight int `json:"sort_weight"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	err = h.courseService.UpdateCourseSortWeight(uint(id), req.SortWeight)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"code":    500,
			"message": "排序权重更新失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    200,
		"message": "排序权重更新成功",
		"data":    true,
	})
}

// GetHotCourses 获取热门课程
func (h *CourseHandler) GetHotCourses(c *gin.Context) {
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	courses, err := h.courseService.GetHotCourses(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"code":    500,
			"message": "获取失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    200,
		"message": "获取成功",
		"data":    courses,
	})
}

// GetRecommendedCourses 获取推荐课程
func (h *CourseHandler) GetRecommendedCourses(c *gin.Context) {
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	courses, err := h.courseService.GetRecommendedCourses(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"code":    500,
			"message": "获取失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    200,
		"message": "获取成功",
		"data":    courses,
	})
}

// GetCourseStatistics 获取课程统计数据
func (h *CourseHandler) GetCourseStatistics(c *gin.Context) {
	statistics, err := h.courseService.GetCourseStatistics()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"code":    500,
			"message": "获取失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    200,
		"message": "获取成功",
		"data":    statistics,
	})
}
