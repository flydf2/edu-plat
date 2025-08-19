package handler

import (
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/middleware"
	"github.com/gin-gonic/gin"
)

// SetupLocationRoutes 设置位置管理相关路由
func SetupLocationRoutes(router *gin.RouterGroup, locationHandler *LocationHandler, authMiddleware *middleware.AuthMiddleware) {
	locationGroup := router.Group("/locations")
	{
		// 公开接口
		locationGroup.GET("/nearby", locationHandler.GetNearbyLocations)
		locationGroup.POST("/validate", locationHandler.ValidateAddress)

		// 需要认证的接口
		locationGroup.Use(authMiddleware.JWTAuth())
		{
			locationGroup.POST("", locationHandler.CreateLocation)
			locationGroup.GET("", locationHandler.GetLocationList)
			locationGroup.GET("/:id", locationHandler.GetLocationDetail)
			locationGroup.PUT("/:id", locationHandler.UpdateLocation)
			locationGroup.DELETE("/:id", locationHandler.DeleteLocation)
		}
	}
}
