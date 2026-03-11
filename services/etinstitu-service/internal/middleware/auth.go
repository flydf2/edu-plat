package middleware

import (
	"net/http"
	"strings"

	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware JWT认证中间件
type AuthMiddleware struct {
	config *config.JWTConfig
}

// NewAuthMiddleware 创建新的认证中间件
func NewAuthMiddleware(config *config.JWTConfig) *AuthMiddleware {
	return &AuthMiddleware{
		config: config,
	}
}

// Auth 认证中间件
func (a *AuthMiddleware) Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查是否跳过认证
		if a.shouldSkipAuth(c.Request.URL.Path) {
			c.Next()
			return
		}

		// 获取Authorization头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

		// 检查Bearer前缀
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		// 提取token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// 验证token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// 验证签名方法
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(a.config.Secret), nil
		})

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		if !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// 提取claims
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			// 将用户ID添加到上下文
			if userID, exists := claims["user_id"]; exists {
				c.Set("user_id", userID)
			}
		}

		c.Next()
	}
}

// shouldSkipAuth 检查是否应该跳过认证
func (a *AuthMiddleware) shouldSkipAuth(path string) bool {
	for _, skipPath := range a.config.SkipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}
