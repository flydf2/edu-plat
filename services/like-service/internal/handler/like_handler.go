package handler

import (
	"net/http"
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/like-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/like-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/like-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/like-service/pkg/utils"
	"github.com/gin-gonic/gin"
)

// LikeHandler 点赞处理器
type LikeHandler struct {
	likeService service.LikeService
}

// NewLikeHandler 创建点赞处理器
func NewLikeHandler(likeService service.LikeService) *LikeHandler {
	return &LikeHandler{
		likeService: likeService,
	}
}

// RegisterRoutes 注册点赞相关路由
func (h *LikeHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	likeRoutes := router.Group("/likes")
	{
		likeRoutes.Use(authMiddleware.JWTAuth())
		likeRoutes.POST("", h.Like)
		likeRoutes.DELETE("", h.Unlike)
		likeRoutes.GET("/check", h.CheckLike)
		likeRoutes.GET("/count", h.GetLikeCount)
		likeRoutes.GET("/user", h.GetUserLikes)
	}
}

// Like 点赞
type LikeRequest struct {
	TargetID   uint   `json:"target_id" binding:"required"`
	TargetType string `json:"target_type" binding:"required,oneof=comment article course teacher"`
}

// Like 处理点赞请求
func (h *LikeHandler) Like(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	var req LikeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	count, err := h.likeService.Like(c.Request.Context(), uint(userID), req.TargetID, req.TargetType)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "点赞失败"

		if err.Error() == "already liked" {
			statusCode = http.StatusBadRequest
			message = "已经点赞过"
		}

		c.JSON(statusCode, response.NewStandardErrorResponse(
			statusCode,
			message,
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(map[string]interface{}{
		"success": true,
		"count":   count,
	}))
}

// Unlike 取消点赞
func (h *LikeHandler) Unlike(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	var req LikeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	count, err := h.likeService.Unlike(c.Request.Context(), uint(userID), req.TargetID, req.TargetType)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "取消点赞失败"

		if err.Error() == "not liked yet" {
			statusCode = http.StatusBadRequest
			message = "尚未点赞"
		}

		c.JSON(statusCode, response.NewStandardErrorResponse(
			statusCode,
			message,
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"count": count,
	}))
}

// CheckLike 检查是否点赞
func (h *LikeHandler) CheckLike(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	targetIDStr := c.Query("target_id")
	targetType := c.Query("target_type")

	// 验证参数
	if targetIDStr == "" || targetType == "" {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": "target_id和target_type是必填参数"},
		))
		return
	}

	targetID, err := strconv.ParseUint(targetIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": "target_id必须是有效的数字"},
		))
		return
	}

	liked, err := h.likeService.CheckLike(c.Request.Context(), uint(userID), uint(targetID), targetType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"检查点赞状态失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	count, err := h.likeService.GetLikeCount(c.Request.Context(), uint(targetID), targetType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取点赞数量失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"liked": liked,
		"count": count,
	}))
}

// GetLikeCount 获取点赞数
func (h *LikeHandler) GetLikeCount(c *gin.Context) {
	targetIDStr := c.Query("target_id")
	targetType := c.Query("target_type")

	// 验证参数
	if targetIDStr == "" || targetType == "" {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": "target_id和target_type是必填参数"},
		))
		return
	}

	targetID, err := strconv.ParseUint(targetIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": "target_id必须是有效的数字"},
		))
		return
	}

	count, err := h.likeService.GetLikeCount(c.Request.Context(), uint(targetID), targetType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取点赞数失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"count": count,
	}))
}

// GetUserLikes 获取用户的点赞列表
func (h *LikeHandler) GetUserLikes(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	pageStr := c.Query("page")
	pageSizeStr := c.Query("page_size")

	// 默认参数
	page := 1
	pageSize := 10

	// 解析分页参数
	if pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err == nil && p > 0 {
			page = p
		}
	}

	if pageSizeStr != "" {
		ps, err := strconv.Atoi(pageSizeStr)
		if err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	likes, total, err := h.likeService.GetUserLikes(c.Request.Context(), uint(userID), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取点赞列表失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":      likes,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}))
}
