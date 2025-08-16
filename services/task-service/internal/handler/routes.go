package handler

import (
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/middleware"
	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置所有路由
func SetupRoutes(router *gin.Engine, authMiddleware *middleware.AuthMiddleware, healthHandler *HealthHandler, taskHandler *TaskHandler, applicationHandler *ApplicationHandler) {

	root := router.Group("/")
	healthHandler.RegisterRoutes(root)

	// 注册全局中间件
	router.Use(middleware.CorsMiddleware())

	api := router.Group("/api/v1")
	{
		// 注册任务路由
		taskHandler.RegisterRoutes(api, authMiddleware)

		// 注册申请路由
		applicationHandler.RegisterRoutes(api, authMiddleware)
	}
}

// SetupTaskRoutes 兼容旧版本的路由设置
func SetupTaskRoutes(router *gin.Engine, authMiddleware *middleware.AuthMiddleware, healthHandler *HealthHandler, taskHandler *TaskHandler, applicationHandler *ApplicationHandler) {
	SetupRoutes(router, authMiddleware, healthHandler, taskHandler, applicationHandler)
}
