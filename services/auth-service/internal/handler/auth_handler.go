package handler

import (
	"net/http"

	"github.com/edt-platform/service-edt-plat/services/auth-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/auth-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/auth-service/pkg/logger"
	"github.com/edt-platform/service-edt-plat/services/auth-service/pkg/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	service service.AuthService
}

// NewAuthHandler 创建认证处理器实例
func NewAuthHandler(service service.AuthService) *AuthHandler {
	return &AuthHandler{
		service: service,
	}
}

// RegisterRoutes 注册认证相关路由
func (h *AuthHandler) RegisterRoutes(router *gin.Engine) {
	// 公开路由
	auth := router.Group("/api/v1/auth")
	{
		auth.POST("/login", h.Login)
		auth.POST("/logout", h.Logout)
		auth.POST("/refresh", h.RefreshToken)
		auth.GET("/captcha", h.GenerateCaptcha)
		auth.POST("/verify-captcha", h.VerifyCaptcha)
	}

	// 受保护路由
	protected := router.Group("/api/v1/auth")
	protected.Use(AuthMiddleware(h.service))
	{
		protected.GET("/validate", h.ValidateToken)
		protected.POST("/permanent-token", h.GeneratePermanentToken)
		protected.DELETE("/permanent-token", h.RevokePermanentToken)
		protected.GET("/permanent-tokens", h.GetUserPermanentTokens)
	}
}

// Login 处理登录请求
func (h *AuthHandler) Login(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid login request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "Invalid request body", nil))
		return
	}

	// 获取IP地址和用户代理
	ipAddress := c.ClientIP()
	userAgent := c.Request.UserAgent()

	// 验证码验证
	// verify := h.service.VerifyCaptcha(c.Request.Context(), req.CaptchaId, req.CaptchaCode)
	// if !verify {
	// 	log.Error("Invalid captcha")
	// 	c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(401, "Invalid captcha", nil))
	// 	return
	// }

	// 调用服务层登录方法
	accessToken, refreshToken, err := h.service.Login(c.Request.Context(), req.Username, req.Password, ipAddress, userAgent)
	if err != nil {
		log.Error("Login failed", zap.Error(err))
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(401, "Invalid username or password", nil))
		return
	}

	// 返回令牌
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	}))
}

// Logout 处理登出请求
func (h *AuthHandler) Logout(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 从请求头获取令牌
	token := c.GetHeader("Authorization")
	if token == "" {
		log.Warn("No token provided for logout")
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "Authorization token is required", nil))
		return
	}

	// 移除Bearer前缀
	if len(token) > 7 && token[:7] == "Bearer " {
		token = token[7:]
	}

	// 调用服务层登出方法
	if err := h.service.Logout(c.Request.Context(), token); err != nil {
		log.Error("Logout failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "Failed to logout", nil))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message": "Successfully logged out",
	}))
}

// RefreshToken 处理刷新令牌请求
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid refresh token request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "Invalid request body", nil))
		return
	}

	// 调用服务层刷新令牌方法
	newAccessToken, newRefreshToken, err := h.service.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		log.Error("Failed to refresh token", zap.Error(err))
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(401, "Invalid or expired refresh token", nil))
		return
	}

	// 返回新令牌
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"access_token":  newAccessToken,
		"refresh_token": newRefreshToken,
	}))
}

// ValidateToken 验证令牌
func (h *AuthHandler) ValidateToken(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 从上下文中获取用户ID（由中间件设置）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Warn("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(401, "Unauthorized", nil))
		return
	}

	username, exists := c.Get("username")
	if !exists {
		username = ""
	}
	userInfo, exists := c.Get("userInfo")
	if !exists {
		userInfo = nil
	}
	userInfoMap, ok := userInfo.(map[string]interface{})
	if !ok {
		userInfoMap = nil
	}
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"user_id":  userID,
		"username": username,
		"role":     userInfoMap["role"],
		"avatar":   userInfoMap["avatar_url"],
		"phone":    userInfoMap["phone"],
		"email":    userInfoMap["email"],
		"status":   userInfoMap["status"],
	}))
}

// GenerateCaptcha 生成验证码
func (h *AuthHandler) GenerateCaptcha(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	captchaId, imageBase64, err := h.service.GenerateCaptcha(c.Request.Context())
	if err != nil {
		log.Error("Failed to generate captcha", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "Failed to generate captcha", nil))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"captcha_id":   captchaId,
		"image_base64": imageBase64,
	}))
}

// VerifyCaptcha 验证验证码
func (h *AuthHandler) VerifyCaptcha(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	var req VerifyCaptchaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid verify captcha request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "Invalid request body", nil))
		return
	}

	isValid := h.service.VerifyCaptcha(c.Request.Context(), req.CaptchaId, req.CaptchaCode)

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"valid": isValid,
	}))
}

// AuthMiddleware 认证中间件
func AuthMiddleware(authService service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

		// 从请求头获取令牌
		token := c.GetHeader("Authorization")
		if token == "" {
			log.Warn("No authorization token provided")
			c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(401, "Authorization token is required", nil))
			c.Abort()
			return
		}

		// 移除Bearer前缀
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		// 验证令牌
		userID, username, userData, err := authService.ValidateToken(c.Request.Context(), token)
		if err != nil {
			log.Error("Token validation failed", zap.Error(err))
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// 将用户信息存储在上下文中
		c.Set("user_id", userID)
		c.Set("username", username)
		c.Set("userInfo", userData)

		c.Next()
	}
}

// LoginRequest 登录请求结构体
type LoginRequest struct {
	Username    string `json:"username" binding:"required"`
	Password    string `json:"password" binding:"required"`
	CaptchaId   string `json:"captcha_id" binding:"required"`
	CaptchaCode string `json:"captcha_code" binding:"required"`
}

// RefreshTokenRequest 刷新令牌请求结构体
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// VerifyCaptchaRequest 验证验证码请求结构体
type VerifyCaptchaRequest struct {
	CaptchaId   string `json:"captcha_id" binding:"required"`
	CaptchaCode string `json:"captcha_code" binding:"required"`
}

// GeneratePermanentTokenRequest 生成永久令牌请求结构体
type GeneratePermanentTokenRequest struct {
	AccessToken string `json:"access_token" binding:"required"`
	Description string `json:"description" binding:"required"`
}

// RevokePermanentTokenRequest 撤销永久令牌请求结构体
type RevokePermanentTokenRequest struct {
	Token string `json:"token" binding:"required"`
}

// GeneratePermanentToken 处理生成永久令牌请求
func (h *AuthHandler) GeneratePermanentToken(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	var req GeneratePermanentTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid generate permanent token request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "Invalid request body", nil))
		return
	}

	// 调用服务层生成永久令牌方法
	permanentToken, err := h.service.GeneratePermanentToken(c.Request.Context(), req.AccessToken, req.Description)
	if err != nil {
		log.Error("Failed to generate permanent token", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "Failed to generate permanent token", nil))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"permanent_token": permanentToken,
	}))
}

// RevokePermanentToken 处理撤销永久令牌请求
func (h *AuthHandler) RevokePermanentToken(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	var req RevokePermanentTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid revoke permanent token request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(400, "Invalid request body", nil))
		return
	}

	// 调用服务层撤销永久令牌方法
	if err := h.service.RevokePermanentToken(c.Request.Context(), req.Token); err != nil {
		log.Error("Failed to revoke permanent token", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "Failed to revoke permanent token", nil))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"message": "Permanent token revoked successfully",
	}))
}

// GetUserPermanentTokens 处理获取用户永久令牌列表请求
func (h *AuthHandler) GetUserPermanentTokens(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 从上下文中获取用户ID（由中间件设置）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Warn("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(401, "Unauthorized", nil))
		return
	}

	// 调用服务层获取用户永久令牌列表方法
	tokens, err := h.service.GetUserPermanentTokens(c.Request.Context(), userID)
	if err != nil {
		log.Error("Failed to get user permanent tokens", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(500, "Failed to get permanent tokens", nil))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"tokens": tokens,
	}))
}
