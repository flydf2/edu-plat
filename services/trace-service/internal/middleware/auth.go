package middleware

import (
	"github.com/gin-gonic/gin"
)

// AuthMiddleware JWT认证中间件（已禁用）
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 临时禁用JWT验证，直接通过
		c.Next()
	}
}

// OptionalAuthMiddleware 可选认证中间件（已禁用）
func OptionalAuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 临时禁用JWT验证，直接通过
		c.Next()
	}
}
