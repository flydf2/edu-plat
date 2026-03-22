package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/flydf2/edu-plat/services/task-service/internal/config"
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
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":      401,
				"task":      "未提供认证token-task",
				"timestamp": time.Now().Format(time.RFC3339),
			})
			c.Abort()
			return
		}

		// 检查Bearer前缀
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":      401,
				"task":      "认证token格式错误-task",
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
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":      401,
				"task":      "认证token无效",
				"timestamp": time.Now().Format(time.RFC3339),
			})
			c.Abort()
			return
		}
		// 检查token是否过期
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			if claims["exp"].(float64) < float64(time.Now().Unix()) {
				c.JSON(http.StatusUnauthorized, gin.H{
					"code": 401,
					"task": "token已过期",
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

			// 检查is_admin字段
			if isAdmin, exists := claims["is_admin"]; exists {
				c.Set("is_admin", isAdmin)
			} else {
				// 检查user_data中的role字段
				if userData, exists := claims["user_data"]; exists {
					if userDataMap, ok := userData.(map[string]interface{}); ok {
						if role, exists := userDataMap["role"]; exists && role == "admin" {
							c.Set("is_admin", true)
						} else {
							c.Set("is_admin", false)
						}
					}
				} else {
					c.Set("is_admin", false)
				}
			}
		}

		c.Next()
	}
}

// AdminAuth 管理员权限验证中间件
func (a *AuthMiddleware) AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 先进行JWT认证
		a.JWTAuth()(c)
		if c.IsAborted() {
			return
		}

		// 检查是否为管理员
		isAdmin, exists := c.Get("is_admin")
		if !exists || isAdmin != true {
			c.JSON(http.StatusForbidden, gin.H{
				"code":      403,
				"task":      "权限不足，需要管理员权限",
				"timestamp": time.Now().Format(time.RFC3339),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
