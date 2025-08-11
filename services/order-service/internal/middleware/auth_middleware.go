package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware 认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取令牌
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization token is required"})
			c.Abort()
			return
		}

		// 移除Bearer前缀
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		// 这里应该调用认证服务验证令牌
		// 为简化实现，这里假设令牌有效，并提取用户ID
		userID := int64(1) // 模拟用户ID

		// 将用户ID存入上下文
		c.Set("user_id", userID)

		c.Next()
	}
}
