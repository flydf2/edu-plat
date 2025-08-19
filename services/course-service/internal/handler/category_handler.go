package handler

import (
	"net/http"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/course-service/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CategoryHandler 课程分类处理器
type CategoryHandler struct {
	service service.CategoryService
}

// NewCategoryHandler 创建课程分类处理器实例
func NewCategoryHandler(service service.CategoryService) *CategoryHandler {
	return &CategoryHandler{
		service: service,
	}
}

// RegisterRoutes 注册课程分类路由
func (h *CategoryHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	// 公开路由
	category := router.Group("/courses/categories")
	{
		category.GET("", h.GetCategoryList)
		category.GET("/", h.GetCategoryList)
		category.GET("/:id", h.GetCategoryByID)
		category.GET("/all", h.GetAllCategories)
	}

	// 受保护路由
	adminCategory := router.Group("/categories")
	adminCategory.Use(authMiddleware.JWTAuth())
	{
		adminCategory.POST("/", h.CreateCategory)
		adminCategory.PUT("/:id", h.UpdateCategory)
		adminCategory.DELETE("/:id", h.DeleteCategory)
	}
}

// CreateCategory 创建分类
func (h *CategoryHandler) CreateCategory(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c)

	var category model.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		log.Error("Failed to bind category data", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid category data",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	if err := h.service.CreateCategory(c, &category); err != nil {
		log.Error("Failed to create category", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to create category",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(category))
}

// GetCategoryList 获取分类列表
func (h *CategoryHandler) GetCategoryList(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c)

	page := 1
	pageSize := 10
	parentID := int64(0)

	// 获取分页参数
	var query struct {
		Page     int   `form:"page"`
		PageSize int   `form:"pageSize"`
		ParentID int64 `form:"parentID"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		log.Warn("Invalid query parameters", zap.Error(err))
	} else {
		page = query.Page
		pageSize = query.PageSize
		parentID = query.ParentID
	}

	categories, total, err := h.service.GetCategoryList(c, page, pageSize, parentID)
	if err != nil {
		log.Error("Failed to get category list", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get category list",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":     categories,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}))
}

// GetCategoryByID 获取分类详情
func (h *CategoryHandler) GetCategoryByID(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c)

	var uri struct {
		ID int64 `uri:"id"`
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		log.Error("Failed to bind category ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
		return
	}
	id := uri.ID

	category, err := h.service.GetCategoryByID(c, id)
	if err != nil {
		log.Error("Failed to get category by ID", zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}

	c.JSON(http.StatusOK, category)
}

// UpdateCategory 更新分类
func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c)

	var uri struct {
		ID int64 `uri:"id"`
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		log.Error("Failed to bind category ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
		return
	}
	id := uri.ID

	var category model.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		log.Error("Failed to bind category data", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category data"})
		return
	}

	category.ID = id
	if err := h.service.UpdateCategory(c, &category); err != nil {
		log.Error("Failed to update category", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update category"})
		return
	}

	c.JSON(http.StatusOK, category)
}

// DeleteCategory 删除分类
func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c)

	var uri struct {
		ID int64 `uri:"id"`
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		log.Error("Failed to bind category ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
		return
	}
	id := uri.ID

	if err := h.service.DeleteCategory(c, id); err != nil {
		log.Error("Failed to delete category", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Category deleted successfully"})
}

// GetAllCategories 获取所有分类
func (h *CategoryHandler) GetAllCategories(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c)

	categories, err := h.service.GetAllCategories(c)
	if err != nil {
		log.Error("Failed to get all categories", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get all categories"})
		return
	}

	c.JSON(http.StatusOK, categories)
}
