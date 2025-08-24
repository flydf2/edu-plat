package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthMiddleware struct {
	jwtSecret string
	skipPaths []string
}

func NewAuthMiddleware(cfg *config.JWTConfig) *AuthMiddleware {
	middleware := &AuthMiddleware{
		jwtSecret: cfg.Secret,
		skipPaths: cfg.SkipPaths,
	}

	return middleware
}

func (a *AuthMiddleware) JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查是否为跳过路径
		path := c.Request.URL.Path
		for _, skipPath := range a.skipPaths {
			if path == skipPath || strings.HasPrefix(path, skipPath) {
				c.Next()
				return
			}
		}

		// 获取Authorization头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			// 设置CORS头
			c.Header("Access-Control-Allow-Origin", "*")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":      401,
				"message":   "未提供认证token",
				"timestamp": time.Now().Format(time.RFC3339),
			})
			c.Abort()
			return
		}

		// 检查Bearer前缀
		if !strings.HasPrefix(authHeader, "Bearer ") {
			// 设置CORS头
			c.Header("Access-Control-Allow-Origin", "*")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":      401,
				"message":   "认证token格式错误",
				"timestamp": time.Now().Format(time.RFC3339),
			})
			c.Abort()
			return
		}

		// 提取token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// 验证token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(a.jwtSecret), nil
		})

		if err != nil || !token.Valid {
			// 设置CORS头
			c.Header("Access-Control-Allow-Origin", "*")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":      401,
				"message":   "认证token无效",
				"timestamp": time.Now().Format(time.RFC3339),
			})
			c.Abort()
			return
		}
		// 检查token是否过期
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			if claims["exp"].(float64) < float64(time.Now().Unix()) {
					// 设置CORS头
					c.Header("Access-Control-Allow-Origin", "*")
					c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
					c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
					c.JSON(http.StatusUnauthorized, gin.H{
						"code":    401,
						"message": "token已过期",
					})
					c.Abort()
					return
				}
		}

		// 提取用户信息
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			c.Set("user_id", claims["user_id"])
			c.Set("username", claims["username"])
			c.Set("user_type", claims["user_type"])
		}

		c.Next()
	}
}
