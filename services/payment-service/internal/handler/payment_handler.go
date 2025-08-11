package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/payment-service/pkg/logger"
	"github.com/edt-platform/service-edt-plat/services/payment-service/pkg/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CreatePaymentRequest 创建支付请求结构体
type CreatePaymentRequest struct {
	OrderID int64   `json:"order_id" binding:"required"`
	Amount  float64 `json:"amount" binding:"required,gt=0"`
	Channel string  `json:"channel" binding:"required,oneof=wechat alipay card"`
}

// PaymentResponse 支付响应结构体
type PaymentResponse struct {
	ID             int64      `json:"id"`
	OrderID        int64      `json:"order_id"`
	UserID         int64      `json:"user_id"`
	Amount         float64    `json:"amount"`
	Status         string     `json:"status"`
	Channel        string     `json:"channel"`
	TransactionID  string     `json:"transaction_id"`
	ChannelTradeNo string     `json:"channel_trade_no"`
	PaymentTime    *time.Time `json:"payment_time"`
	RefundAmount   float64    `json:"refund_amount"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// RefundRequest 退款请求结构体
type RefundRequest struct {
	PaymentID    int64   `json:"payment_id" binding:"required"`
	RefundAmount float64 `json:"refund_amount" binding:"required,gt=0"`
	Reason       string  `json:"reason" binding:"required,min=5"`
}

// PaymentHandler 支付处理器
type PaymentHandler struct {
	service service.PaymentService
	logger  logger.Logger
}

// NewPaymentHandler 创建支付处理器实例
func NewPaymentHandler(service service.PaymentService, logger logger.Logger) *PaymentHandler {
	return &PaymentHandler{
		service: service,
		logger:  logger,
	}
}

// RegisterRoutes 注册支付相关路由
func (h *PaymentHandler) RegisterRoutes(router *gin.Engine) {
	// 公开路由
	payment := router.Group("/api/v1/payments")
	{
		// 支付回调路由
		payment.POST("/callback", h.HandlePaymentCallback)
		payment.POST("/refund/callback", h.HandleRefundCallback)
	}

	// 受保护路由
	protected := router.Group("/api/v1/payments")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("", h.CreatePayment)
		protected.GET("/:id", h.GetPayment)
		protected.GET("/order/:order_id", h.GetPaymentsByOrderID)
		protected.GET("/user", h.GetUserPayments)
		protected.POST("/:id/refund", h.InitiateRefund)
	}
}

// CreatePayment 创建支付
func (h *PaymentHandler) CreatePayment(c *gin.Context) {
	var req CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid create payment request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取用户ID（从token中）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权访问"})
		return
	}

	// 转换用户ID类型
	userIDInt, ok := userID
	if !ok {
		// 尝试从string类型转换
		userIdStr, ok := userID.(string)
		if !ok {
			h.logger.Error("Invalid user ID type")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			return
		}
		parsedID, err := strconv.ParseInt(userIdStr, 10, 64)
		if err != nil {
			h.logger.Error("Failed to parse user ID", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			return
		}
		userIDInt = parsedID
	}

	// 转换支付渠道
	channel := model.PaymentChannel(req.Channel)

	// 创建支付
	payment, err := h.service.CreatePayment(context.Background(), req.OrderID, userIDInt, req.Amount, channel)
	if err != nil {
		h.logger.Error("Failed to create payment", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建支付失败"})
		return
	}

	// 构建响应
	resp := PaymentResponse{
		ID:             payment.ID,
		OrderID:        payment.OrderID,
		UserID:         payment.UserID,
		Amount:         payment.Amount,
		Status:         string(payment.Status),
		Channel:        string(payment.Channel),
		TransactionID:  payment.TransactionID,
		ChannelTradeNo: payment.ChannelTradeNo,
		PaymentTime:    payment.PaymentTime,
		RefundAmount:   payment.RefundAmount,
		CreatedAt:      payment.CreatedAt,
		UpdatedAt:      payment.UpdatedAt,
	}

	c.JSON(http.StatusCreated, resp)
}

// GetPayment 获取支付详情
func (h *PaymentHandler) GetPayment(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Error("Invalid payment ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的支付ID"})
		return
	}

	payment, err := h.service.GetPayment(context.Background(), id)
	if err != nil {
		h.logger.Error("Failed to get payment", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取支付详情失败"})
		return
	}

	if payment == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "支付不存在"})
		return
	}

	// 构建响应
	resp := PaymentResponse{
		ID:             payment.ID,
		OrderID:        payment.OrderID,
		UserID:         payment.UserID,
		Amount:         payment.Amount,
		Status:         string(payment.Status),
		Channel:        string(payment.Channel),
		TransactionID:  payment.TransactionID,
		ChannelTradeNo: payment.ChannelTradeNo,
		PaymentTime:    payment.PaymentTime,
		RefundAmount:   payment.RefundAmount,
		CreatedAt:      payment.CreatedAt,
		UpdatedAt:      payment.UpdatedAt,
	}

	c.JSON(http.StatusOK, resp)
}

// GetPaymentsByOrderID 获取订单的支付记录
func (h *PaymentHandler) GetPaymentsByOrderID(c *gin.Context) {
	orderIDStr := c.Param("order_id")
	orderID, err := strconv.ParseInt(orderIDStr, 10, 64)
	if err != nil {
		h.logger.Error("Invalid order ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的订单ID"})
		return
	}

	payments, err := h.service.GetPaymentsByOrderID(context.Background(), orderID)
	if err != nil {
		h.logger.Error("Failed to get payments by order ID", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取支付记录失败"})
		return
	}

	// 构建响应
	var resp []PaymentResponse
	for _, payment := range payments {
		resp = append(resp, PaymentResponse{
			ID:             payment.ID,
			OrderID:        payment.OrderID,
			UserID:         payment.UserID,
			Amount:         payment.Amount,
			Status:         string(payment.Status),
			Channel:        string(payment.Channel),
			TransactionID:  payment.TransactionID,
			ChannelTradeNo: payment.ChannelTradeNo,
			PaymentTime:    payment.PaymentTime,
			RefundAmount:   payment.RefundAmount,
			CreatedAt:      payment.CreatedAt,
			UpdatedAt:      payment.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, resp)
}

// GetUserPayments 获取用户的支付记录
func (h *PaymentHandler) GetUserPayments(c *gin.Context) {
	// 获取用户ID（从token中）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权访问"})
		return
	}

	// 转换用户ID类型
	userIDInt, ok := userID
	if !ok {
		// 尝试从string类型转换
		userIdStr, ok := userID.(string)
		if !ok {
			h.logger.Error("Invalid user ID type")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			return
		}
		parsedID, err := strconv.ParseInt(userIdStr, 10, 64)
		if err != nil {
			h.logger.Error("Failed to parse user ID", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			return
		}
		userIDInt = parsedID
	}

	payments, err := h.service.GetPaymentsByUserID(context.Background(), userIDInt)
	if err != nil {
		h.logger.Error("Failed to get user payments", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取支付记录失败"})
		return
	}

	// 构建响应
	var resp []PaymentResponse
	for _, payment := range payments {
		resp = append(resp, PaymentResponse{
			ID:             payment.ID,
			OrderID:        payment.OrderID,
			UserID:         payment.UserID,
			Amount:         payment.Amount,
			Status:         string(payment.Status),
			Channel:        string(payment.Channel),
			TransactionID:  payment.TransactionID,
			ChannelTradeNo: payment.ChannelTradeNo,
			PaymentTime:    payment.PaymentTime,
			RefundAmount:   payment.RefundAmount,
			CreatedAt:      payment.CreatedAt,
			UpdatedAt:      payment.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, resp)
}

// InitiateRefund 发起退款
func (h *PaymentHandler) InitiateRefund(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Error("Invalid payment ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的支付ID"})
		return
	}

	var req RefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid refund request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.PaymentID != id {
		h.logger.Error("Payment ID mismatch")
		c.JSON(http.StatusBadRequest, gin.H{"error": "支付ID不匹配"})
		return
	}

	// 获取用户ID（从token中）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权访问"})
		return
	}

	// 转换用户ID类型
	userIDInt, ok := userID
	if !ok {
		// 尝试从string类型转换
		userIdStr, ok := userID.(string)
		if !ok {
			h.logger.Error("Invalid user ID type")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			return
		}
		parsedID, err := strconv.ParseInt(userIdStr, 10, 64)
		if err != nil {
			h.logger.Error("Failed to parse user ID", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			return
		}
		userIDInt = parsedID
	}

	// 验证支付所属用户
	payment, err := h.service.GetPayment(context.Background(), id)
	if err != nil {
		h.logger.Error("Failed to get payment", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取支付详情失败"})
		return
	}

	if payment == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "支付不存在"})
		return
	}

	if payment.UserID != userIDInt {
		h.logger.Error("Unauthorized refund request", zap.Int64("paymentID", id), zap.Int64("userID", userIDInt))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "无权发起退款"})
		return
	}

	// 发起退款
	err = h.service.InitiateRefund(context.Background(), id, req.RefundAmount, req.Reason)
	if err != nil {
		h.logger.Error("Failed to initiate refund", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "发起退款失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

// HandlePaymentCallback 处理支付回调
func (h *PaymentHandler) HandlePaymentCallback(c *gin.Context) {
	// 从请求中获取回调数据
	// 这里需要根据不同支付渠道实现具体的解析逻辑
	_, err := c.GetRawData()
	if err != nil {
		h.logger.Error("Failed to get raw data", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "获取数据失败"})
		return
	}

	// 解析渠道类型
	channel := c.Query("channel")
	if channel == "" {
		channel = c.PostForm("channel")
	}

	// TODO: 根据不同渠道解析data获取以下参数
	var paymentID int64 = 0                // 实际应从data中解析
	var transactionID string = ""          // 实际应从data中解析
	var channelTradeNo string = ""         // 实际应从data中解析
	var success bool = false               // 实际应从data中解析
	var paymentTime time.Time = time.Now() // 实际应从data中解析

	// 处理支付结果
	err = h.service.HandlePaymentResult(context.Background(), paymentID, transactionID, channelTradeNo, success, paymentTime)
	if err != nil {
		h.logger.Error("Failed to handle payment callback", zap.Error(err))
		// 不同渠道可能需要不同的失败响应格式
		c.JSON(http.StatusOK, gin.H{"code": "FAIL", "message": "处理失败"})
		return
	}

	// 不同渠道可能需要不同的成功响应格式
	if success {
		c.JSON(http.StatusOK, gin.H{"code": "SUCCESS", "message": "处理成功"})
	} else {
		c.JSON(http.StatusOK, gin.H{"code": "FAIL", "message": "处理失败"})
	}
}

// HandleRefundCallback 处理退款回调
func (h *PaymentHandler) HandleRefundCallback(c *gin.Context) {
	// 从请求中获取回调数据
	// 这里需要根据不同支付渠道实现具体的解析逻辑
	_, err := c.GetRawData()
	if err != nil {
		h.logger.Error("Failed to get raw data", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "获取数据失败"})
		return
	}

	// 解析渠道类型
	channel := c.Query("channel")
	if channel == "" {
		channel = c.PostForm("channel")
	}

	// TODO: 根据不同渠道解析data获取以下参数
	var paymentID int64 = 0        // 实际应从data中解析
	var success bool = false       // 实际应从data中解析
	var refundAmount float64 = 0.0 // 实际应从data中解析

	// 处理退款结果
	err = h.service.HandleRefundResult(context.Background(), paymentID, success, refundAmount)
	if err != nil {
		h.logger.Error("Failed to handle refund callback", zap.Error(err))
		// 不同渠道可能需要不同的失败响应格式
		c.JSON(http.StatusOK, gin.H{"code": "FAIL", "message": "处理失败"})
		return
	}

	// 不同渠道可能需要不同的成功响应格式
	if success {
		c.JSON(http.StatusOK, gin.H{"code": "SUCCESS", "message": "处理成功"})
	} else {
		c.JSON(http.StatusOK, gin.H{"code": "FAIL", "message": "处理失败"})
	}
}
