package handler

import (
	"net/http"
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/task-service/internal/dto"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/service"
	"github.com/gin-gonic/gin"
)

type LocationHandler struct {
	locationService *service.LocationService
}

func NewLocationHandler(locationService *service.LocationService) *LocationHandler {
	return &LocationHandler{
		locationService: locationService,
	}
}

// CreateLocation 创建位置信息
// @Summary 创建位置信息
// @Description 创建新的位置信息
// @Tags 位置管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param request body dto.CreateLocationRequest true "位置信息"
// @Success 200 {object} dto.APIResponse{data=dto.LocationResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/locations [post]
func (h *LocationHandler) CreateLocation(c *gin.Context) {
	var req dto.CreateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "参数错误", nil))
		return
	}

	userID := getUserIDFromContext(c)
	location, err := h.locationService.CreateLocation(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "位置创建成功", location))
}

// GetLocationList 获取位置列表
// @Summary 获取位置列表
// @Description 获取用户的位置列表
// @Tags 位置管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param type query string false "位置类型" Enums(home, school, office, other)
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} dto.APIResponse{data=dto.LocationListResponse}
// @Failure 401 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/locations [get]
func (h *LocationHandler) GetLocationList(c *gin.Context) {
	userID := getUserIDFromContext(c)

	params := dto.LocationQueryParams{
		Type:     c.Query("type"),
		Page:     1,
		PageSize: 10,
	}

	if page, err := strconv.Atoi(c.Query("page")); err == nil && page > 0 {
		params.Page = page
	}
	if pageSize, err := strconv.Atoi(c.Query("pageSize")); err == nil && pageSize > 0 {
		params.PageSize = pageSize
	}

	locations, err := h.locationService.GetLocationList(c.Request.Context(), userID, params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "获取成功", locations))
}

// GetLocationDetail 获取位置详情
// @Summary 获取位置详情
// @Description 获取位置详细信息
// @Tags 位置管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param id path int true "位置ID"
// @Success 200 {object} dto.APIResponse{data=dto.LocationResponse}
// @Failure 401 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/locations/{id} [get]
func (h *LocationHandler) GetLocationDetail(c *gin.Context) {
	locationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "无效的位置ID", nil))
		return
	}

	userID := getUserIDFromContext(c)
	location, err := h.locationService.GetLocationDetail(c.Request.Context(), userID, uint(locationID))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.NewAPIResponse(http.StatusNotFound, "位置不存在", nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "获取成功", location))
}

// UpdateLocation 更新位置信息
// @Summary 更新位置信息
// @Description 更新位置信息
// @Tags 位置管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param id path int true "位置ID"
// @Param request body dto.UpdateLocationRequest true "更新信息"
// @Success 200 {object} dto.APIResponse{data=dto.LocationResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/locations/{id} [put]
func (h *LocationHandler) UpdateLocation(c *gin.Context) {
	locationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "无效的位置ID", nil))
		return
	}

	var req dto.UpdateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "参数错误", nil))
		return
	}

	userID := getUserIDFromContext(c)
	location, err := h.locationService.UpdateLocation(c.Request.Context(), userID, uint(locationID), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "更新成功", location))
}

// DeleteLocation 删除位置信息
// @Summary 删除位置信息
// @Description 删除位置信息
// @Tags 位置管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param id path int true "位置ID"
// @Success 200 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/locations/{id} [delete]
func (h *LocationHandler) DeleteLocation(c *gin.Context) {
	locationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "无效的位置ID", nil))
		return
	}

	userID := getUserIDFromContext(c)
	if err := h.locationService.DeleteLocation(c.Request.Context(), userID, uint(locationID)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "删除成功", nil))
}

// GetNearbyLocations 获取附近的位置
// @Summary 获取附近的位置
// @Description 根据地理位置获取附近的位置
// @Tags 位置管理
// @Accept json
// @Produce json
// @Param latitude query number true "纬度"
// @Param longitude query number true "经度"
// @Param radius query int false "搜索半径(米)" default(5000)
// @Param limit query int false "返回数量" default(10)
// @Success 200 {object} dto.APIResponse{data=dto.LocationListResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/locations/nearby [get]
func (h *LocationHandler) GetNearbyLocations(c *gin.Context) {
	latitude, err := strconv.ParseFloat(c.Query("latitude"), 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "纬度参数错误", nil))
		return
	}

	longitude, err := strconv.ParseFloat(c.Query("longitude"), 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "经度参数错误", nil))
		return
	}

	radius, _ := strconv.Atoi(c.Query("radius"))
	if radius <= 0 {
		radius = 5000
	}

	limit, _ := strconv.Atoi(c.Query("limit"))
	if limit <= 0 {
		limit = 10
	}

	locations, err := h.locationService.GetNearbyLocations(c.Request.Context(), latitude, longitude, radius, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "获取成功", locations))
}

// ValidateAddress 验证地址信息
// @Summary 验证地址信息
// @Description 验证地址是否有效
// @Tags 位置管理
// @Accept json
// @Produce json
// @Param address query string true "地址"
// @Success 200 {object} dto.APIResponse{data=dto.AddressValidationResponse}
// @Failure 400 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/locations/validate [get]
func (h *LocationHandler) ValidateAddress(c *gin.Context) {
	address := c.Query("address")
	if address == "" {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "地址不能为空", nil))
		return
	}

	validation, err := h.locationService.ValidateAddress(c.Request.Context(), address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "验证成功", validation))
}

// RegisterRoutes 注册路由
func (h *LocationHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	locationGroup := router.Group("/locations")
	{
		locationGroup.POST("", authMiddleware, h.CreateLocation)
		locationGroup.GET("", authMiddleware, h.GetLocationList)
		locationGroup.GET("/nearby", h.GetNearbyLocations)
		locationGroup.GET("/validate", h.ValidateAddress)
		locationGroup.GET("/:id", authMiddleware, h.GetLocationDetail)
		locationGroup.PUT("/:id", authMiddleware, h.UpdateLocation)
		locationGroup.DELETE("/:id", authMiddleware, h.DeleteLocation)
	}
}
