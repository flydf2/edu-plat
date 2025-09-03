package handler

import (
	"net/http"
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/service"
	"github.com/gin-gonic/gin"
)

// InstitutionHandler 机构控制器
type InstitutionHandler struct {
	service service.InstitutionService
}

// NewInstitutionHandler 创建机构控制器实例
func NewInstitutionHandler(service service.InstitutionService) *InstitutionHandler {
	return &InstitutionHandler{service: service}
}

// RegisterRoutes 注册机构相关路由
func (h *InstitutionHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	api := router.Group("/institutions")
	{
		// 创建机构 - 需要认证
		api.POST("", authMiddleware.Auth(), h.CreateInstitution)
		// 获取机构详情 - 不需要认证
		api.GET("/:id", h.GetInstitutionByID)
		// 获取机构列表 - 不需要认证
		api.GET("", h.GetInstitutionList)
		// 更新机构 - 需要认证
		api.PUT("/:id", authMiddleware.Auth(), h.UpdateInstitution)
		// 删除机构 - 需要认证
		api.DELETE("/:id", authMiddleware.Auth(), h.DeleteInstitution)
		// 批量删除机构 - 需要认证
		api.DELETE("/batch", authMiddleware.Auth(), h.BatchDeleteInstitutions)
		// 更新机构状态 - 需要认证
		api.PUT("/status", authMiddleware.Auth(), h.UpdateInstitutionStatus)
		// 更新机构排序权重 - 需要认证
		api.PUT("/:id/sort-weight", authMiddleware.Auth(), h.UpdateInstitutionSortWeight)
		// 获取热门机构 - 不需要认证
		api.GET("/hot", h.GetHotInstitutions)
		// 获取推荐机构 - 不需要认证
		api.GET("/recommended", h.GetRecommendedInstitutions)
		// 获取机构统计数据 - 不需要认证
		api.GET("/statistics", h.GetInstitutionStatistics)
		// 获取附近机构 - 不需要认证
		api.GET("/nearby", h.GetNearbyInstitutions)
	}
}

// CreateInstitution 创建机构
func (h *InstitutionHandler) CreateInstitution(c *gin.Context) {
	var institution model.Institution

	if err := c.ShouldBindJSON(&institution); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	result, err := h.service.CreateInstitution(&institution)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"code":    500,
			"message": "创建失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"code":    201,
		"message": "创建成功",
		"data":    result,
	})
}

// GetInstitutionByID 获取机构详情
func (h *InstitutionHandler) GetInstitutionByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "无效的机构ID",
			"data":    nil,
		})
		return
	}

	institution, err := h.service.GetInstitutionByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"code":    404,
			"message": "机构不存在: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    200,
		"message": "获取成功",
		"data":    institution,
	})
}

// GetInstitutionList 获取机构列表
func (h *InstitutionHandler) GetInstitutionList(c *gin.Context) {
	params := &model.InstitutionQueryParams{}

	// 解析分页参数
	pageNum, _ := strconv.Atoi(c.Query("pageNum"))
	pageSize, _ := strconv.Atoi(c.Query("pageSize"))
	params.PageNum = pageNum
	params.PageSize = pageSize

	// 解析查询参数
	params.Name = c.Query("keyword")
	params.Status = c.Query("status")
	params.Province = c.Query("province")
	params.City = c.Query("city")
	params.District = c.Query("district")

	institutions, total, err := h.service.GetInstitutionList(params)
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
			"list":     institutions,
			"total":    total,
			"pageNum":  params.PageNum,
			"pageSize": params.PageSize,
			"pages":    (total + int64(params.PageSize) - 1) / int64(params.PageSize),
		},
	})
}

// UpdateInstitution 更新机构
func (h *InstitutionHandler) UpdateInstitution(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "无效的机构ID",
			"data":    nil,
		})
		return
	}

	var institution model.Institution
	institution.ID = uint(id)

	if err := c.ShouldBindJSON(&institution); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	result, err := h.service.UpdateInstitution(&institution)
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
		"data":    result,
	})
}

// DeleteInstitution 删除机构
func (h *InstitutionHandler) DeleteInstitution(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "无效的机构ID",
			"data":    nil,
		})
		return
	}

	err = h.service.DeleteInstitution(uint(id))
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

// BatchDeleteInstitutions 批量删除机构
func (h *InstitutionHandler) BatchDeleteInstitutions(c *gin.Context) {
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

	err := h.service.BatchDeleteInstitutions(req.IDs)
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

// UpdateInstitutionStatus 更新机构状态
func (h *InstitutionHandler) UpdateInstitutionStatus(c *gin.Context) {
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

	err := h.service.UpdateInstitutionStatus(req.IDs, req.Status)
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

// UpdateInstitutionSortWeight 更新机构排序权重
func (h *InstitutionHandler) UpdateInstitutionSortWeight(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "无效的机构ID",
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

	err = h.service.UpdateInstitutionSortWeight(uint(id), req.SortWeight)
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

// GetHotInstitutions 获取热门机构
func (h *InstitutionHandler) GetHotInstitutions(c *gin.Context) {
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	institutions, err := h.service.GetHotInstitutions(limit)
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
		"data":    institutions,
	})
}

// GetRecommendedInstitutions 获取推荐机构
func (h *InstitutionHandler) GetRecommendedInstitutions(c *gin.Context) {
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	institutions, err := h.service.GetRecommendedInstitutions(limit)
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
		"data":    institutions,
	})
}

// GetInstitutionStatistics 获取机构统计数据
func (h *InstitutionHandler) GetInstitutionStatistics(c *gin.Context) {
	statistics, err := h.service.GetInstitutionStatistics()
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

// GetNearbyInstitutions 获取附近机构
func (h *InstitutionHandler) GetNearbyInstitutions(c *gin.Context) {
	// 解析查询参数
	latitudeStr := c.Query("latitude")
	longitudeStr := c.Query("longitude")
	radiusStr := c.Query("radius")

	if latitudeStr == "" || longitudeStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "经纬度参数不能为空",
			"data":    nil,
		})
		return
	}

	latitude, err := strconv.ParseFloat(latitudeStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "无效的纬度参数",
			"data":    nil,
		})
		return
	}

	longitude, err := strconv.ParseFloat(longitudeStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    400,
			"message": "无效的经度参数",
			"data":    nil,
		})
		return
	}

	radius := 5000.0 // 默认5公里
	if radiusStr != "" {
		if r, err := strconv.ParseFloat(radiusStr, 64); err == nil && r > 0 {
			radius = r
		}
	}

	institutions, err := h.service.GetNearbyInstitutions(latitude, longitude, radius)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"code":    500,
			"message": "获取附近机构失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    200,
		"message": "获取成功",
		"data":    institutions,
	})
}
