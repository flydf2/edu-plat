package handler

import (
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/middleware"
	"github.com/gin-gonic/gin"
)

// SetupTransactionRoutes 设置交易管理相关路由
func SetupTransactionRoutes(router *gin.RouterGroup, transactionHandler *TransactionHandler, authMiddleware *middleware.AuthMiddleware) {
	transactionGroup := router.Group("/transactions")
	{
		// 需要认证的接口
		transactionGroup.Use(authMiddleware.JWTAuth())
		{
			transactionGroup.POST("", transactionHandler.CreateTransaction)
			transactionGroup.GET("", transactionHandler.GetTransactionList)
			transactionGroup.GET("/:id", transactionHandler.GetTransactionDetail)
			transactionGroup.PATCH("/:id/status", transactionHandler.UpdateTransactionStatus)
			transactionGroup.POST("/:id/payments", transactionHandler.CreatePayment)
			transactionGroup.GET("/payments/:paymentId", transactionHandler.GetPaymentDetail)
			transactionGroup.POST("/:id/refunds", transactionHandler.ProcessRefund)
		}
	}
}
