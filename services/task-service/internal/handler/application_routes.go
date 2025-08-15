package handler

import (
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/middleware"
	"github.com/gin-gonic/gin"
)

// ApplicationRoutes 定义申请相关的路由
func (h *ApplicationHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	// 任务相关的申请路由
	applications := router.Group("/tasks/:id/applications")
	{
		// 公开接口
		applications.GET("", h.GetApplications)

		// 需要认证的路由
		applications.Use(authMiddleware.JWTAuth())
		{
			applications.POST("", h.CreateApplication)
		}
	}

	// 申请管理路由
	appMgmt := router.Group("/applications")
	{
		appMgmt.Use(authMiddleware.JWTAuth())
		{
			appMgmt.GET("/my", h.GetMyApplications)
			appMgmt.GET("/:id", h.GetApplicationDetail)
			appMgmt.POST("/:id/handle", h.HandleApplication)
			appMgmt.POST("/:id/cancel", h.CancelApplication)
		}
	}
}

// RegisterApplicationRoutes 注册申请路由的便捷函数
func RegisterApplicationRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware, applicationHandler *ApplicationHandler) {
	applicationHandler.RegisterRoutes(router, authMiddleware)
}