package handler

import (
	"net/http"
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/service"
	"github.com/gin-gonic/gin"
)

// LessonHandler 课时控制器
type LessonHandler struct {
	lessonService service.LessonService
}

// NewLessonHandler 创建课时控制器实例
func NewLessonHandler(lessonService service.LessonService) *LessonHandler {
	return &LessonHandler{
		lessonService: lessonService,
	}
}

// RegisterRoutes 注册课时相关路由
func (h *LessonHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	lessons := router.Group("/lessons")
	{
		lessons.POST("", authMiddleware.Auth(), h.CreateLesson)
		lessons.GET("/:id", h.GetLessonByID)                        // 不需要认证
		lessons.GET("", h.GetLessonList)                            // 不需要认证
		lessons.GET("/course/:courseId", h.GetLessonListByCourseID) // 不需要认证
		lessons.PUT("/:id", authMiddleware.Auth(), h.UpdateLesson)
		lessons.DELETE("/:id", authMiddleware.Auth(), h.DeleteLesson)
		lessons.DELETE("/batch", authMiddleware.Auth(), h.BatchDeleteLessons)
		lessons.PUT("/status", authMiddleware.Auth(), h.UpdateLessonStatus)
		lessons.PUT("/:id/sort", authMiddleware.Auth(), h.UpdateLessonSortWeight)
		lessons.PUT("/orders", authMiddleware.Auth(), h.UpdateLessonOrders)
		lessons.GET("/statistics", h.GetLessonStatistics) // 不需要认证
	}
}

// CreateLesson 创建课时
func (h *LessonHandler) CreateLesson(c *gin.Context) {
	var lesson model.Lesson
	if err := c.ShouldBindJSON(&lesson); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	createdLesson, err := h.lessonService.CreateLesson(&lesson)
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
		"data":    createdLesson,
	})
}

// GetLessonByID 获取课时详情
func (h *LessonHandler) GetLessonByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "无效的课时ID",
			"data":    nil,
		})
		return
	}

	lesson, err := h.lessonService.GetLessonByID(uint(id))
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
		"data":    lesson,
	})
}

// GetLessonList 获取课时列表
func (h *LessonHandler) GetLessonList(c *gin.Context) {
	params := &model.LessonQueryParams{}

	// 解析查询参数
	if name := c.Query("name"); name != "" {
		params.Name = name
	}
	if status := c.Query("status"); status != "" {
		params.Status = status
	}
	if isFree := c.Query("is_free"); isFree != "" {
		params.IsFree, _ = strconv.ParseBool(isFree)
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

	lessons, total, err := h.lessonService.GetLessonList(params)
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
			"list":     lessons,
			"total":    total,
			"pageNum":  params.PageNum,
			"pageSize": params.PageSize,
			"pages":    (total + int64(params.PageSize) - 1) / int64(params.PageSize),
		},
	})
}

// GetLessonListByCourseID 获取指定课程的课时列表
func (h *LessonHandler) GetLessonListByCourseID(c *gin.Context) {
	courseId, err := strconv.ParseUint(c.Param("courseId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "无效的课程ID",
			"data":    nil,
		})
		return
	}

	params := &model.LessonQueryParams{}

	// 解析查询参数
	if name := c.Query("name"); name != "" {
		params.Name = name
	}
	if status := c.Query("status"); status != "" {
		params.Status = status
	}
	if isFree := c.Query("is_free"); isFree != "" {
		params.IsFree, _ = strconv.ParseBool(isFree)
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

	lessons, total, err := h.lessonService.GetLessonListByCourseID(uint(courseId), params)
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
			"list":     lessons,
			"total":    total,
			"pageNum":  params.PageNum,
			"pageSize": params.PageSize,
			"pages":    (total + int64(params.PageSize) - 1) / int64(params.PageSize),
		},
	})
}

// UpdateLesson 更新课时
func (h *LessonHandler) UpdateLesson(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "无效的课时ID",
			"data":    nil,
		})
		return
	}

	var lesson model.Lesson
	lesson.ID = uint(id)
	if err := c.ShouldBindJSON(&lesson); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	updatedLesson, err := h.lessonService.UpdateLesson(&lesson)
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
		"data":    updatedLesson,
	})
}

// DeleteLesson 删除课时
func (h *LessonHandler) DeleteLesson(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "无效的课时ID",
			"data":    nil,
		})
		return
	}

	err = h.lessonService.DeleteLesson(uint(id))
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

// BatchDeleteLessons 批量删除课时
func (h *LessonHandler) BatchDeleteLessons(c *gin.Context) {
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

	err := h.lessonService.BatchDeleteLessons(req.IDs)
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

// UpdateLessonStatus 更新课时状态
func (h *LessonHandler) UpdateLessonStatus(c *gin.Context) {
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

	err := h.lessonService.UpdateLessonStatus(req.IDs, req.Status)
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

// UpdateLessonSortWeight 更新课时排序权重
func (h *LessonHandler) UpdateLessonSortWeight(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "无效的课时ID",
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

	err = h.lessonService.UpdateLessonSortWeight(uint(id), req.SortWeight)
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

// UpdateLessonOrders 更新课时顺序
func (h *LessonHandler) UpdateLessonOrders(c *gin.Context) {
	var req model.LessonOrderUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	err := h.lessonService.UpdateLessonOrders(req.CourseID, req.Lessons)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"code":    500,
			"message": "课时顺序更新失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    200,
		"message": "课时顺序更新成功",
		"data":    true,
	})
}

// GetLessonStatistics 获取课时统计数据
func (h *LessonHandler) GetLessonStatistics(c *gin.Context) {
	statistics, err := h.lessonService.GetLessonStatistics()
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
