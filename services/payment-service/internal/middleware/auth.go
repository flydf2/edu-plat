package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/payment-service/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"go.uber.org/zap"
)

var (
	log logger.Logger
	cfg *config.Config
)

// Init 初始化中间件
func Init(logger logger.Logger, config *config.Config) {
	log = logger
	cfg = config
}

// AuthMiddleware JWT认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取Authorization头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			log.Warn("Authorization header is empty")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

		// 检查Bearer前缀
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			log.Warn("Authorization header format must be Bearer {token}")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header format must be Bearer {token}"})
			c.Abort()
			return
		}

		// 解析JWT
		tokenStr := parts[1]
		claims := &jwt.RegisteredClaims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(cfg.JWT.Secret), nil
		})

		if err != nil || !token.Valid {
			log.Warn("Invalid or expired token", zap.Error(err))
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// 检查令牌是否过期
		if claims.ExpiresAt != nil && claims.ExpiresAt.Before(time.Now()) {
			log.Warn("Token has expired")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token has expired"})
			c.Abort()
			return
		}

		// 提取用户ID
		userID := claims.Subject
		if userID == "" {
			log.Warn("User ID not found in token")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token: user ID not found"})
			c.Abort()
			return
		}

		// 将用户ID存储在上下文中
		c.Set("user_id", userID)

		// 继续处理请求
		c.Next()
	}
}
