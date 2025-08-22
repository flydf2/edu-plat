package middleware

import (
	"net/http"

	"github.com/edt-platform/service-edt-plat/services/auth-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/auth-service/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AuthMiddleware 认证中间件
func AuthMiddleware(authService service.AuthService, log logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取令牌
		token := c.GetHeader("Authorization")
		if token == "" {
			log.Warn("No authorization token provided")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization token is required"})
			c.Abort()
			return
		}
		//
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

		// 将用户信息添加到上下文中
		c.Set("user_id", userID)
		c.Set("username", username)
		c.Set("userInfo", userData)

		c.Next()
	}
}
