package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/dto/request"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/user-service/pkg/utils"
	"github.com/gin-gonic/gin"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService service.UserService
}

// NewUserHandler 创建用户处理器实例
func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// Register 用户注册
func (h *UserHandler) Register(c *gin.Context) {
	var req request.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "参数错误", err))
		return
	}

	user, err := h.userService.Register(c.Request.Context(), req.Username, req.Email, req.Password, req.Phone, req.Role)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(user))
}

// Login 用户登录
func (h *UserHandler) Login(c *gin.Context) {
	var req request.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse(400, "参数错误", err))
		return
	}

	user, token, err := h.userService.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(401, err.Error(), nil))
		return
	}

	// 设置token到Cookie
	c.SetCookie("token", token, 3600*24, "/", "", false, true)

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"user":  user,
		"token": token,
	}))
}
func (h *UserHandler) GetUserProfile(c *gin.Context) {
	// 从上下文获取用户ID
	userIDInt, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(401, "未授权访问", nil))
		return
	}
	user, err := h.userService.GetUserInfo(c.Request.Context(), userIDInt)
	if err != nil {
		c.JSON(http.StatusNotFound, response.NewStandardErrorResponse(404, "用户不存在", nil))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(user))
}

// GetUserInfo 获取用户信息
func (h *UserHandler) GetUserInfo(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的用户ID", nil))
		return
	}

	user, err := h.userService.GetUserInfo(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, response.NewStandardErrorResponse(404, "用户不存在", nil))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(user))
}

// UpdateUserInfo 更新用户信息
func (h *UserHandler) UpdateUserInfo(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse(400, "无效的用户ID", nil))
		return
	}

	var req request.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse(400, "参数错误", err))
		return
	}

	// 解析出生日期
	birthDate, err := time.Parse("2006-01-02", req.BirthDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "无效的出生日期格式", nil))
		return
	}

	user, err := h.userService.UpdateUserInfo(c.Request.Context(), userID, req.RealName, req.AvatarURL, req.Gender, birthDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "更新失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse(user))
}

// UploadAvatar 上传头像
func (h *UserHandler) UploadAvatar(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse(400, "无效的用户ID", nil))
		return
	}

	// 这里简化处理，实际应用中应该处理文件上传
	avatarURL := c.PostForm("avatar_url")
	if avatarURL == "" {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "头像URL不能为空", nil))
		return
	}

	user, err := h.userService.UploadAvatar(c.Request.Context(), userID, avatarURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "上传失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse(user))
}

// ListUsers 用户列表
func (h *UserHandler) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("pageSize"))
	role := c.Query("role")
	status := c.Query("status")
	idsStr := c.Query("ids")

	// 解析ids参数
	var ids []int64
	if idsStr != "" {
		idStrs := strings.Split(idsStr, ",")
		for _, idStr := range idStrs {
			id, err := strconv.ParseInt(idStr, 10, 64)
			if err == nil {
				ids = append(ids, id)
			}
		}
	}

	// 默认值
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	users, total, err := h.userService.ListUsers(c.Request.Context(), page, pageSize, role, status, ids)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "获取失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":  users,
		"total": total,
		"page":  page,
		"size":  pageSize,
	}))
}

// DeleteUser 删除用户
func (h *UserHandler) DeleteUser(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse(400, "无效的用户ID", nil))
		return
	}

	err = h.userService.DeleteUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "删除失败", err))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(nil))
}
