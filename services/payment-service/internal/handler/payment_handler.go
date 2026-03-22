package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/flydf2/edu-plat/services/payment-service/internal/dto/response"
	"github.com/flydf2/edu-plat/services/payment-service/internal/middleware"
	"github.com/flydf2/edu-plat/services/payment-service/internal/model"
	"github.com/flydf2/edu-plat/services/payment-service/internal/service"
	"github.com/flydf2/edu-plat/services/payment-service/pkg/logger"
	"github.com/flydf2/edu-plat/services/payment-service/pkg/utils"
	"github.com/flydf2/edu-plat/services/payment-service/remote/orderservice"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CreatePaymentRequest 创建支付请求结构体
type CreatePaymentRequest struct {
	OrderID int64   `json:"order_id" binding:"required"`
	Amount  float64 `json:"amount" binding:"required,gt=0"`
	Channel string  `json:"channel" binding:"required,oneof=wechat alipay card offline"`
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
func (h *PaymentHandler) RegisterRoutes(router *gin.Engine, authMiddleware *middleware.AuthMiddleware) {
	// 公开路由
	payment := router.Group("/api/v1/payments")
	{
		// 支付回调路由
		payment.POST("/callback", h.HandlePaymentCallback)
		payment.POST("/refund/callback", h.HandleRefundCallback)
		payment.GET("/methods", h.GetPaymentMethods)
	}

	// 受保护路由
	protected := router.Group("/api/v1/payments")
	protected.Use(authMiddleware.JWTAuth())
	{
		protected.POST("", h.CreatePayment)
		protected.GET("/:id", h.GetPayment)
		protected.GET("/order/:order_id", h.GetPaymentsByOrderID)
		protected.GET("/user", h.GetUserPayments)
		protected.POST("/:id/refund", h.InitiateRefund)
		protected.POST("/:id/confirm-offline", h.ConfirmOfflinePayment)
	}

	// 后台管理员路由
	admin := router.Group("/api/v1/payments/admin")
	admin.Use(authMiddleware.JWTAuth()) // 假设使用相同的认证，实际项目中可能需要管理员权限验证
	{
		admin.GET("", h.GetAllPayments) // 获取所有支付记录（分页）
		admin.GET("/:id", h.GetPayment) // 获取支付详情
	}
}

func (h *PaymentHandler) GetPaymentMethods(c *gin.Context) {
	type PaymentMethod struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
		Code string `json:"code"`
	}
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(gin.H{"list": []PaymentMethod{
		{ID: 1, Name: "微信支付", Code: "wechat"},
		{ID: 2, Name: "支付宝支付", Code: "alipay"},
		{ID: 3, Name: "银行卡支付", Code: "card"},
		{ID: 4, Name: "线下支付", Code: "offline"},
	}}))
}

// CreatePayment 创建支付
func (h *PaymentHandler) CreatePayment(c *gin.Context) {
	var req CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid create payment request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid create payment request",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取用户ID（从token中）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			nil,
		))
		return
	}

	// 转换支付渠道
	channel := model.PaymentChannel(req.Channel)

	// 创建支付
	payment, err := h.service.CreatePayment(context.Background(), req.OrderID, userID, req.Amount, channel)
	if err != nil {
		h.logger.Error("Failed to create payment", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"创建支付失败",
			map[string]interface{}{"error": err.Error()},
		))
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

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(resp))
}

// GetPayment 获取支付详情
func (h *PaymentHandler) GetPayment(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Error("Invalid payment ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的支付ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	payment, err := h.service.GetPayment(context.Background(), id)
	if err != nil {
		h.logger.Error("Failed to get payment", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取支付详情失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	if payment == nil {
		c.JSON(http.StatusNotFound, response.NewStandardErrorResponse(
			http.StatusNotFound,
			"支付不存在",
			nil,
		))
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

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(resp))
}

// GetPaymentsByOrderID 获取订单的支付记录
func (h *PaymentHandler) GetPaymentsByOrderID(c *gin.Context) {
	orderIDStr := c.Param("order_id")
	orderID, err := strconv.ParseInt(orderIDStr, 10, 64)
	if err != nil {
		h.logger.Error("Invalid order ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的订单ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	payments, err := h.service.GetPaymentsByOrderID(context.Background(), orderID)
	if err != nil {
		h.logger.Error("Failed to get payments by order ID", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取支付记录失败",
			map[string]interface{}{"error": err.Error()},
		))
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

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(resp))
}

// GetUserPayments 获取用户的支付记录
func (h *PaymentHandler) GetUserPayments(c *gin.Context) {
	// 获取用户ID（从token中）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			nil,
		))
		return
	}

	payments, err := h.service.GetPaymentsByUserID(context.Background(), userID)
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

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(resp))
}

// InitiateRefund 发起退款
func (h *PaymentHandler) InitiateRefund(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Error("Invalid payment ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的支付ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	var req RefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid refund request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			err.Error(),
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	if req.PaymentID != id {
		h.logger.Error("Payment ID mismatch")
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"支付ID不匹配",
			nil,
		))
		return
	}

	// 获取用户ID（从token中）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权访问"})
		return
	}

	// 验证支付所属用户
	payment, err := h.service.GetPayment(context.Background(), id)
	if err != nil {
		h.logger.Error("Failed to get payment", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取支付详情失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	if payment == nil {
		c.JSON(http.StatusNotFound, response.NewStandardErrorResponse(
			http.StatusNotFound,
			"支付不存在",
			nil,
		))
		return
	}

	if payment.UserID != userID {
		h.logger.Error("Unauthorized refund request", zap.Int64("paymentID", id), zap.Int64("userID", userID))
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"无权发起退款",
			nil,
		))
		return
	}

	// 发起退款
	err = h.service.InitiateRefund(context.Background(), id, req.RefundAmount, req.Reason)
	if err != nil {
		h.logger.Error("Failed to initiate refund", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"发起退款失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(gin.H{"success": true}))
}

// HandlePaymentCallback 处理支付回调
func (h *PaymentHandler) HandlePaymentCallback(c *gin.Context) {
	// 从请求中获取回调数据
	// 这里需要根据不同支付渠道实现具体的解析逻辑
	_, err := c.GetRawData()
	if err != nil {
		h.logger.Error("Failed to get raw data", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"获取数据失败",
			map[string]interface{}{"error": err.Error()},
		))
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
		c.JSON(http.StatusOK, response.NewStandardErrorResponse(
			http.StatusOK,
			"处理失败",
			map[string]interface{}{"code": "FAIL"},
		))
		return
	}

	// 不同渠道可能需要不同的成功响应格式
	if success {
		c.JSON(http.StatusOK, response.NewStandardSuccessResponse(gin.H{"code": "SUCCESS", "message": "处理成功"}))
	} else {
		c.JSON(http.StatusOK, response.NewStandardErrorResponse(
			http.StatusOK,
			"处理失败",
			map[string]interface{}{"code": "FAIL"},
		))
	}
}

// HandleRefundCallback 处理退款回调
func (h *PaymentHandler) HandleRefundCallback(c *gin.Context) {
	// 从请求中获取回调数据
	// 这里需要根据不同支付渠道实现具体的解析逻辑
	_, err := c.GetRawData()
	if err != nil {
		h.logger.Error("Failed to get raw data", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"获取数据失败",
			map[string]interface{}{"error": err.Error()},
		))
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
		c.JSON(http.StatusOK, response.NewStandardErrorResponse(
			http.StatusOK,
			"处理失败",
			map[string]interface{}{"code": "FAIL"},
		))
		return
	}

	// 不同渠道可能需要不同的成功响应格式
	if success {
		c.JSON(http.StatusOK, response.NewStandardSuccessResponse(gin.H{"code": "SUCCESS", "message": "处理成功"}))
	} else {
		c.JSON(http.StatusOK, response.NewStandardErrorResponse(
			http.StatusOK,
			"处理失败",
			map[string]interface{}{"code": "FAIL"},
		))
	}
}

// ConfirmOfflinePayment 确认线下支付
func (h *PaymentHandler) ConfirmOfflinePayment(c *gin.Context) {
	type ConfirmOfflinePaymentRequest struct {
		OrderID   int64 `json:"order_id" binding:"required"`
		PaymentID int64 `json:"payment_id" binding:"required"`
	}
	var params ConfirmOfflinePaymentRequest
	if err := c.ShouldBindJSON(&params); err != nil {
		h.logger.Error("Invalid order ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的订单ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}
	orderID := params.OrderID
	paymentID := params.PaymentID
	if orderID == 0 && paymentID == 0 {
		h.logger.Error("Invalid order ID", zap.Int64("order_id", orderID), zap.Int64("payment_id", paymentID))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的订单ID或支付ID",
			nil,
		))
	}
	// 获取用户ID（从token中）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"未授权访问",
			nil,
		))
		return
	}
	var err error
	var payment *model.Payment
	if paymentID > 10 {
		payment, err = h.service.ConfirmOfflinePaymentByPaymentID(context.Background(), paymentID, userID)
	} else {
		payment, err = h.service.ConfirmOfflinePayment(context.Background(), orderID, userID)
	}
	if err != nil {
		h.logger.Error("Failed to confirm offline payment", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"确认线下支付失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}
	// 回调order服务
	_, err = orderservice.NewOrderServiceClient().OrderCallback(context.Background(), orderservice.PaymentCallbackRequest{
		OrderID:       orderID,
		PaymentMethod: string(payment.Channel),
		TransactionID: payment.ChannelTradeNo,
		Success:       true,
		Amount:        payment.Amount,
		Timestamp:     time.Now().Unix(),
		Signature:     "_",
	})
	if err != nil {
		h.logger.Error("Failed to callback order service", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"回调订单服务失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(gin.H{"success": true, "message": "线下支付确认成功"}))
}

// GetAllPayments 获取所有支付记录（后台管理员使用）
func (h *PaymentHandler) GetAllPayments(c *gin.Context) {
	// 获取分页参数
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// 调用服务获取所有支付记录
	payments, total, err := h.service.GetAllPayments(context.Background(), page, pageSize)
	if err != nil {
		h.logger.Error("Failed to get all payments", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取支付记录失败",
			map[string]interface{}{"error": err.Error()},
		))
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

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(gin.H{
		"list":  resp,
		"total": total,
		"page":  page,
		"size":  pageSize,
	}))
}
