package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthHandler 健康检查处理器
type HealthHandler struct{}

// NewHealthHandler 创建健康检查处理器实例
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// RegisterRoutes 注册健康检查路由
func (h *HealthHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	// 公开的健康检查端点
	router.GET("/health", h.HealthCheck)
	router.GET("/api/v1/tasks/health", h.HealthCheck)
}

// HealthCheck 健康检查处理函数
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "UP",
		"task":   "task service is running normally",
	})
}
