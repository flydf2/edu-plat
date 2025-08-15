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

// FollowHandler 关注处理器
type FollowHandler struct {
	followService service.FollowService
}

// NewFollowHandler 创建关注处理器实例
func NewFollowHandler(followService service.FollowService) *FollowHandler {
	return &FollowHandler{
		followService: followService,
	}
}

// RegisterRoutes 注册关注相关路由
func (h *FollowHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	// 关注相关路由
	followRoutes := router.Group("/follows")
	{
		followRoutes.Use(authMiddleware.JWTAuth())
		followRoutes.POST("/:id", h.FollowUser)
		followRoutes.DELETE("/:id", h.UnfollowUser)
		followRoutes.GET("/my", h.GetMyFollows)
		followRoutes.GET("/followers/my", h.GetMyFollowers)
		followRoutes.GET("/check/:id", h.CheckFollowing)
		followRoutes.GET("/mutual/:id", h.CheckMutualFollowing)
	}
}

// FollowUser 关注用户
func (h *FollowHandler) FollowUser(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	followIDStr := c.Param("id")
	followID, err := strconv.ParseUint(followIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": "无效的用户ID"},
		))
		return
	}

	err := h.followService.FollowUser(uint(userID), uint(followID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"关注用户失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message": "关注成功",
	}))
}

// UnfollowUser 取消关注
func (h *FollowHandler) UnfollowUser(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	followIDStr := c.Param("id")
	followID, err := strconv.ParseUint(followIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": "无效的用户ID"},
		))
		return
	}

	err := h.followService.UnfollowUser(uint(userID), uint(followID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"取消关注失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message": "取消关注成功",
	}))
}

// GetMyFollows 获取我的关注列表
func (h *FollowHandler) GetMyFollows(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	follows, err := h.followService.GetMyFollows(uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取关注列表失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(follows))
}

// GetMyFollowers 获取我的粉丝列表
func (h *FollowHandler) GetMyFollowers(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	followers, err := h.followService.GetMyFollowers(uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取粉丝列表失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(followers))
}

// CheckFollowing 检查是否关注
func (h *FollowHandler) CheckFollowing(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	followIDStr := c.Param("id")
	followID, err := strconv.ParseUint(followIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": "无效的用户ID"},
		))
		return
	}

	isFollowing, err := h.followService.IsFollowing(uint(userID), uint(followID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"检查关注状态失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"is_following": isFollowing,
	}))
}

// CheckMutualFollowing 检查是否互相关注
func (h *FollowHandler) CheckMutualFollowing(c *gin.Context) {
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			map[string]interface{}{"error": "请先登录"},
		))
		return
	}

	otherIDStr := c.Param("id")
	otherID, err := strconv.ParseUint(otherIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"请求参数错误",
			map[string]interface{}{"error": "无效的用户ID"},
		))
		return
	}

	isMutual, err := h.followService.IsMutualFollowing(uint(userID), uint(otherID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"检查互相关注状态失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"is_mutual": isMutual,
	}))
}