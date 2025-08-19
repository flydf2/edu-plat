package handler

import (
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterInterviewRoutes 注册面试相关路由
func RegisterInterviewRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware, interviewHandler *InterviewHandler) {
	interviewGroup := router.Group("/interviews")
	{
		// 需要认证的接口
		interviewGroup.Use(authMiddleware.JWTAuth())
		{
			interviewGroup.POST("", interviewHandler.CreateInterview)
			interviewGroup.GET("", interviewHandler.GetInterviewList)
			interviewGroup.GET("/:id", interviewHandler.GetInterviewDetail)
			interviewGroup.PUT("/:id", interviewHandler.UpdateInterview)
			interviewGroup.PATCH("/:id/status", interviewHandler.UpdateInterviewStatus)
			interviewGroup.DELETE("/:id", interviewHandler.CancelInterview)
		}
	}
}

// SetupInterviewRoutes 设置面试相关路由
func SetupInterviewRoutes(router *gin.RouterGroup, interviewHandler *InterviewHandler, authMiddleware *middleware.AuthMiddleware) {
	interviewGroup := router.Group("/interviews")
	{
		// 公开接口
		interviewGroup.GET("/public", interviewHandler.GetInterviewList)
		interviewGroup.GET("/public/:id", interviewHandler.GetInterviewDetail)

		// 需要认证的接口
		interviewGroup.Use(authMiddleware.JWTAuth())
		{
			interviewGroup.POST("", interviewHandler.CreateInterview)
			interviewGroup.GET("", interviewHandler.GetInterviewList)
			interviewGroup.GET("/:id", interviewHandler.GetInterviewDetail)
			interviewGroup.PUT("/:id", interviewHandler.UpdateInterview)
			interviewGroup.PATCH("/:id/status", interviewHandler.UpdateInterviewStatus)
			interviewGroup.DELETE("/:id", interviewHandler.CancelInterview)
		}
	}
}
