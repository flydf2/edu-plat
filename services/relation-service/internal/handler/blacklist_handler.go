package handler

import (
	"net/http"
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/relation-service/pkg/utils"
	"github.com/gin-gonic/gin"
)

// BlacklistHandler 黑名单处理器
type BlacklistHandler struct {
	blacklistService service.BlacklistService
}

// NewBlacklistHandler 创建黑名单处理器实例
func NewBlacklistHandler(blacklistService service.BlacklistService) *BlacklistHandler {
	return &BlacklistHandler{
		blacklistService: blacklistService,
	}
}

// RegisterRoutes 注册黑名单相关路由
func (h *BlacklistHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	// 黑名单相关路由
	blacklistRoutes := router.Group("/blacklists")
	{
		blacklistRoutes.Use(authMiddleware.JWTAuth())
		blacklistRoutes.POST("/:id", h.AddToBlacklist)
		blacklistRoutes.DELETE("/:id", h.RemoveFromBlacklist)
		blacklistRoutes.GET("/my", h.GetMyBlacklist)
		blacklistRoutes.GET("/check/:id", h.CheckBlacklist)
	}
}

// AddToBlacklist 添加到黑名单
func (h *BlacklistHandler) AddToBlacklist(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	blockedIDStr := c.Param("id")
	blockedID, err := strconv.ParseUint(blockedIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": "无效的用户ID"},
		))
		return
	}

	err = h.blacklistService.AddToBlacklist(uint(userID), uint(blockedID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"添加到黑名单失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message": "添加到黑名单成功",
	}))
}

// RemoveFromBlacklist 从黑名单移除
func (h *BlacklistHandler) RemoveFromBlacklist(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	blockedIDStr := c.Param("id")
	blockedID, err := strconv.ParseUint(blockedIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": "无效的用户ID"},
		))
		return
	}

	err = h.blacklistService.RemoveFromBlacklist(uint(userID), uint(blockedID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"从黑名单移除失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message": "从黑名单移除成功",
	}))
}

// GetMyBlacklist 获取我的黑名单
func (h *BlacklistHandler) GetMyBlacklist(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	blacklist, err := h.blacklistService.GetMyBlacklist(uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取黑名单失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(blacklist))
}

// CheckBlacklist 检查是否在黑名单中
func (h *BlacklistHandler) CheckBlacklist(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	checkedIDStr := c.Param("id")
	checkedID, err := strconv.ParseUint(checkedIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": "无效的用户ID"},
		))
		return
	}

	isBlocked, err := h.blacklistService.IsBlocked(uint(userID), uint(checkedID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"检查黑名单状态失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"is_blocked": isBlocked,
	}))
}
