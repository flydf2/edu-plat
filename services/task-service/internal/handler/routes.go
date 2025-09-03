package handler

import (
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/middleware"
	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置所有路由
func SetupRoutes(router *gin.Engine, authMiddleware *middleware.AuthMiddleware, 
	healthHandler *HealthHandler, 
	taskHandler *TaskHandler, 
	applicationHandler *ApplicationHandler, 
	interviewHandler *InterviewHandler, 
	locationHandler *LocationHandler, 
	transactionHandler *TransactionHandler) {

	// 注册健康检查路由
	healthGroup := router.Group("/")
	healthHandler.RegisterRoutes(healthGroup, nil)

	// 注册全局中间件
	router.Use(middleware.CorsMiddleware())

	api := router.Group("/api/v1")
	{
		// 注册任务路由
	taskHandler.RegisterRoutes(api, authMiddleware)

		// 注册申请路由
	applicationHandler.RegisterRoutes(api, authMiddleware)

		// 其他路由通过各自的Setup函数单独注册

		// 注册面试路由
		SetupInterviewRoutes(api, interviewHandler, authMiddleware)

		// 注册位置路由
		SetupLocationRoutes(api, locationHandler, authMiddleware)

		// 注册交易路由
		SetupTransactionRoutes(api, transactionHandler, authMiddleware)
	}
}

// SetupTaskRoutes 兼容旧版本的路由设置
func SetupTaskRoutes(router *gin.Engine, authMiddleware *middleware.AuthMiddleware, 
	healthHandler *HealthHandler, 
	taskHandler *TaskHandler, 
	applicationHandler *ApplicationHandler,
	interviewHandler *InterviewHandler,
	locationHandler *LocationHandler,
	transactionHandler *TransactionHandler) {
	SetupRoutes(router, authMiddleware, healthHandler, taskHandler, applicationHandler, interviewHandler, locationHandler, transactionHandler)
}
