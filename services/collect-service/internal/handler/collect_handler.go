package handler

import (
	"net/http"
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/collect-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/collect-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/collect-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/collect-service/pkg/utils"
	"github.com/gin-gonic/gin"
)

// CollectHandler 收藏处理器
type CollectHandler struct {
	collectService service.CollectService
}

// NewCollectHandler 创建收藏处理器实例
func NewCollectHandler(collectService service.CollectService) *CollectHandler {
	return &CollectHandler{
		collectService: collectService,
	}
}

// RegisterRoutes 注册收藏相关路由
func (h *CollectHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	collectRoutes := router.Group("/collects")
	{
		collectRoutes.GET("/count/:content_type/:content_id", h.GetCollectCountByContentTypeAndContentID)
		collectRoutes.Use(authMiddleware.JWTAuth())
		collectRoutes.POST("", h.CreateCollect)
		collectRoutes.DELETE("/:content_type/:content_id", h.CancelCollect)
		collectRoutes.GET("/status/:content_type/:content_id", h.CheckCollectStatus)
		collectRoutes.GET("", h.GetCollectList)
		collectRoutes.GET("/count", h.GetCollectCount)

	}
}

// CreateCollect 创建收藏
func (h *CollectHandler) CreateCollect(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	var req service.CreateCollectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	count, err := h.collectService.CreateCollect(c.Request.Context(), uint(userID), req.ContentID, req.ContentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"创建收藏失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(map[string]interface{}{
		"collect": "收藏成功",
		"count":   count,
	}))
}

// CancelCollect 取消收藏
func (h *CollectHandler) CancelCollect(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	contentType := c.Param("content_type")
	contentID, err := strconv.ParseUint(c.Param("content_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的内容ID",
			map[string]interface{}{"error": "内容ID格式不正确"},
		))
		return
	}

	count, err := h.collectService.CancelCollect(c.Request.Context(), uint(userID), uint(contentID), contentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"取消收藏失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"collect": "取消收藏成功",
		"count":   count,
	}))
}

// CheckCollectStatus 检查收藏状态
func (h *CollectHandler) CheckCollectStatus(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	contentType := c.Param("content_type")
	contentID, err := strconv.ParseUint(c.Param("content_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的内容ID",
			map[string]interface{}{"error": "内容ID格式不正确"},
		))
		return
	}

	isCollected, err := h.collectService.IsCollected(c.Request.Context(), uint(userID), uint(contentID), contentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"检查收藏状态失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	count, err := h.collectService.GetCollectCountByContentTypeAndContentID(c.Request.Context(), contentType, uint(contentID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取收藏数量失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"is_collected": isCollected,
		"count": count,
	}))
}

// GetCollectList 获取收藏列表
func (h *CollectHandler) GetCollectList(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	contentType := c.Query("content_type")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	collects, total, err := h.collectService.GetCollectList(c.Request.Context(), uint(userID), contentType, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取收藏列表失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":      collects,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}))
}

// GetCollectCount 获取收藏数量
func (h *CollectHandler) GetCollectCount(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	contentType := c.Query("content_type")

	count, err := h.collectService.GetCollectCount(c.Request.Context(), uint(userID), contentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取收藏数量失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"count": count,
	}))
}

// GetCollectCountByContentTypeAndContentID 获取指定内容对象的收藏数量
func (h *CollectHandler) GetCollectCountByContentTypeAndContentID(c *gin.Context) {
	contentType := c.Param("content_type")
	contentID, err := strconv.ParseUint(c.Param("content_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的内容ID",
			map[string]interface{}{"error": "内容ID格式不正确"},
		))
		return
	}

	count, err := h.collectService.GetCollectCountByContentTypeAndContentID(c.Request.Context(), contentType, uint(contentID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取收藏数量失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"count": count,
	}))
}
