package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/edt-platform/service-edt-plat/services/order-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/order-service/pkg/logger"
	"github.com/edt-platform/service-edt-plat/services/order-service/pkg/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CreateOrderRequest 创建订单请求结构体
type CreateOrderRequest struct {
	CourseID    int64   `json:"course_id" binding:"required"`
	TeacherID   int64   `json:"teacher_id" binding:"required"`
	CourseName  string  `json:"course_name" binding:"required"`
	TeacherName string  `json:"teacher_name" binding:"required"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Quantity    int     `json:"quantity" binding:"required,gt=0"`
	StartTime   string  `json:"start_time" binding:"required"`
	EndTime     string  `json:"end_time" binding:"required"`
}

// OrderItemResponse 订单项目响应结构体
type OrderItemResponse struct {
	ID          int64   `json:"id"`
	CourseID    int64   `json:"course_id"`
	CourseName  string  `json:"course_name"`
	TeacherID   int64   `json:"teacher_id"`
	TeacherName string  `json:"teacher_name"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	TotalPrice  float64 `json:"total_price"`
}

// OrderResponse 订单响应结构体
type OrderResponse struct {
	ID            int64                `json:"id"`
	UserID        int64                `json:"user_id"`
	TotalAmount   float64              `json:"total_amount"`
	Status        string               `json:"status"`
	PaymentStatus string               `json:"payment_status"`
	PaymentMethod string               `json:"payment_method"`
	TransactionID string               `json:"transaction_id"`
	StartTime     time.Time            `json:"start_time"`
	EndTime       time.Time            `json:"end_time"`
	CreatedAt     time.Time            `json:"created_at"`
	UpdatedAt     time.Time            `json:"updated_at"`
	OrderItems    []*OrderItemResponse `json:"order_items"`
}

// PaymentCallbackRequest 支付回调请求结构体
type PaymentCallbackRequest struct {
	OrderID       int64   `json:"order_id" binding:"required"`
	PaymentMethod string  `json:"payment_method" binding:"required"`
	TransactionID string  `json:"transaction_id" binding:"required"`
	Success       bool    `json:"success" binding:"required"`
	Amount        float64 `json:"amount" binding:"required,gt=0"`
	Timestamp     int64   `json:"timestamp" binding:"required"`
	Signature     string  `json:"signature" binding:"required"`
}

// OrderHandler 订单处理器
type OrderHandler struct {
	service service.OrderService
	logger  logger.Logger
}

// NewOrderHandler 创建订单处理器实例

func NewOrderHandler(service service.OrderService, logger logger.Logger) *OrderHandler {
	return &OrderHandler{
		service: service,
		logger:  logger,
	}
}

// RegisterRoutes 注册订单相关路由

func (h *OrderHandler) RegisterRoutes(router *gin.Engine) {
	// 公开路由
	order := router.Group("/api/v1/orders")
	{
		// 支付回调路由
		order.POST("/payment/callback", h.HandlePaymentCallback)
	}

	// 受保护路由
	protected := router.Group("/api/v1/orders")
	protected.Use(AuthMiddleware())
	{
		protected.POST("", h.CreateOrder)
		protected.GET("/:id", h.GetOrder)
		protected.GET("", h.GetUserOrders)
		protected.PUT("/:id/cancel", h.CancelOrder)
		protected.PUT("/:id/confirm", h.ConfirmOrder)
		protected.PUT("/:id/complete", h.CompleteOrder)
		protected.POST("/:id/refund", h.ApplyRefund)
	}
}

// CreateOrder 创建订单

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	log := h.logger.WithContext(c.Request.Context())

	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid create order request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// 从上下文中获取用户ID
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 解析时间
	startTime, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		log.Error("Invalid start time format", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start time format"})
		return
	}

	endTime, err := time.Parse(time.RFC3339, req.EndTime)
	if err != nil {
		log.Error("Invalid end time format", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end time format"})
		return
	}

	// 计算总金额
	totalAmount := req.Price * float64(req.Quantity)

	// 调用服务层创建订单
	order, err := h.service.CreateOrder(c.Request.Context(), userID, req.CourseID, totalAmount, startTime, endTime)
	if err != nil {
		log.Error("Failed to create order", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	// 创建订单项目
	orderItem, err := h.service.CreateOrderItem(
		c.Request.Context(),
		order.ID,
		req.CourseID,
		req.TeacherID,
		req.CourseName,
		req.TeacherName,
		req.Price,
		req.Quantity,
	)
	if err != nil {
		log.Error("Failed to create order item", zap.Error(err))
		// 回滚订单
		// TODO: 实现订单回滚逻辑
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order item"})
		return
	}

	// 构建响应
	orderItems := []*OrderItemResponse{
		{
			ID:          orderItem.ID,
			CourseID:    orderItem.CourseID,
			CourseName:  orderItem.CourseName,
			TeacherID:   orderItem.TeacherID,
			TeacherName: orderItem.TeacherName,
			Price:       orderItem.Price,
			Quantity:    orderItem.Quantity,
			TotalPrice:  orderItem.Price * float64(orderItem.Quantity),
		},
	}

	response := &OrderResponse{
		ID:            order.ID,
		UserID:        order.UserID,
		TotalAmount:   order.TotalAmount,
		Status:        order.Status,
		PaymentStatus: order.PaymentStatus,
		PaymentMethod: order.PaymentMethod,
		TransactionID: order.TransactionID,
		StartTime:     order.StartTime,
		EndTime:       order.EndTime,
		CreatedAt:     order.CreatedAt,
		UpdatedAt:     order.UpdatedAt,
		OrderItems:    orderItems,
	}

	c.JSON(http.StatusCreated, response)
}

// GetOrder 获取订单详情

func (h *OrderHandler) GetOrder(c *gin.Context) {
	log := h.logger.WithContext(c.Request.Context())

	// 获取订单ID
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid order ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	// 从上下文中获取用户ID
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 调用服务层获取订单
	order, err := h.service.GetOrder(c.Request.Context(), orderID)
	if err != nil {
		log.Error("Failed to get order", zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	// 检查权限
	if order.UserID != userID {
		log.Error("Unauthorized access to order", zap.Int64("orderID", orderID), zap.Int64("userID", userID))
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized access"})
		return
	}

	// 获取订单项目
	orderItems, err := h.service.GetOrderItemsByOrderID(c.Request.Context(), orderID)
	if err != nil {
		log.Error("Failed to get order items", zap.Error(err))
		// 继续返回订单信息，即使获取订单项目失败
	}

	// 构建响应
	responseItems := make([]*OrderItemResponse, 0, len(orderItems))
	for _, item := range orderItems {
		responseItems = append(responseItems, &OrderItemResponse{
			ID:          item.ID,
			CourseID:    item.CourseID,
			CourseName:  item.CourseName,
			TeacherID:   item.TeacherID,
			TeacherName: item.TeacherName,
			Price:       item.Price,
			Quantity:    item.Quantity,
			TotalPrice:  item.Price * float64(item.Quantity),
		})
	}

	response := &OrderResponse{
		ID:            order.ID,
		UserID:        order.UserID,
		TotalAmount:   order.TotalAmount,
		Status:        order.Status,
		PaymentStatus: order.PaymentStatus,
		PaymentMethod: order.PaymentMethod,
		TransactionID: order.TransactionID,
		StartTime:     order.StartTime,
		EndTime:       order.EndTime,
		CreatedAt:     order.CreatedAt,
		UpdatedAt:     order.UpdatedAt,
		OrderItems:    responseItems,
	}

	c.JSON(http.StatusOK, response)
}

// GetUserOrders 获取用户订单列表

func (h *OrderHandler) GetUserOrders(c *gin.Context) {
	log := h.logger.WithContext(c.Request.Context())

	// 从上下文中获取用户ID
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("pageSize"))

	// 调用服务层获取订单列表
	orders, total, err := h.service.GetUserOrders(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		log.Error("Failed to get user orders", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get orders"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"orders":   orders,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// CancelOrder 取消订单

func (h *OrderHandler) CancelOrder(c *gin.Context) {
	log := h.logger.WithContext(c.Request.Context())

	// 获取订单ID
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid order ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	// 从上下文中获取用户ID
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 验证订单是否属于用户
	order, err := h.service.GetOrder(c.Request.Context(), orderID)
	if err != nil {
		log.Error("Failed to get order", zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	if order.UserID != userID {
		log.Error("Unauthorized access to order", zap.Int64("orderID", orderID), zap.Int64("userID", userID))
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized access"})
		return
	}

	// 调用服务层取消订单
	if err := h.service.CancelOrder(c.Request.Context(), orderID); err != nil {
		log.Error("Failed to cancel order", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order cancelled successfully"})
}

// ConfirmOrder 确认订单

func (h *OrderHandler) ConfirmOrder(c *gin.Context) {
	log := h.logger.WithContext(c.Request.Context())

	// 获取订单ID
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid order ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	// 从上下文中获取用户ID
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 验证订单是否属于用户
	order, err := h.service.GetOrder(c.Request.Context(), orderID)
	if err != nil {
		log.Error("Failed to get order", zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	if order.UserID != userID {
		log.Error("Unauthorized access to order", zap.Int64("orderID", orderID), zap.Int64("userID", userID))
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized access"})
		return
	}

	// 调用服务层确认订单
	if err := h.service.ConfirmOrder(c.Request.Context(), orderID); err != nil {
		log.Error("Failed to confirm order", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order confirmed successfully"})
}

// CompleteOrder 完成订单

func (h *OrderHandler) CompleteOrder(c *gin.Context) {
	log := h.logger.WithContext(c.Request.Context())

	// 获取订单ID
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid order ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	// 从上下文中获取用户ID
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 验证订单是否属于用户
	order, err := h.service.GetOrder(c.Request.Context(), orderID)
	if err != nil {
		log.Error("Failed to get order", zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	if order.UserID != userID {
		log.Error("Unauthorized access to order", zap.Int64("orderID", orderID), zap.Int64("userID", userID))
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized access"})
		return
	}

	// 调用服务层完成订单
	if err := h.service.CompleteOrder(c.Request.Context(), orderID); err != nil {
		log.Error("Failed to complete order", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order completed successfully"})
}

// ApplyRefundRequest 申请退款请求结构体
type ApplyRefundRequest struct {
	OrderID      int64   `json:"order_id" binding:"required"`
	RefundAmount float64 `json:"refund_amount" binding:"required,gt=0"`
	RefundReason string  `json:"refund_reason" binding:"required,min=5"`
}

// ApplyRefund 申请退款
func (h *OrderHandler) ApplyRefund(c *gin.Context) {
	log := h.logger.WithContext(c.Request.Context())

	var req ApplyRefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid apply refund request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// 从上下文中获取用户ID
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 验证订单是否属于用户
	order, err := h.service.GetOrder(c.Request.Context(), req.OrderID)
	if err != nil {
		log.Error("Failed to get order", zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	if order.UserID != userID {
		log.Error("Unauthorized access to order", zap.Int64("orderID", req.OrderID), zap.Int64("userID", userID))
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized access"})
		return
	}

	// 调用服务层申请退款
	refund, err := h.service.ApplyRefund(c.Request.Context(), userID, req.OrderID, req.RefundAmount, req.RefundReason)
	if err != nil {
		log.Error("Failed to apply refund", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Refund request processed successfully",
		"refund_id":     refund.ID,
		"refund_amount": refund.Amount,
		"status":        refund.Status,
	})
}

// HandlePaymentCallback 处理支付回调

func (h *OrderHandler) HandlePaymentCallback(c *gin.Context) {
	log := h.logger.WithContext(c.Request.Context())

	var req PaymentCallbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid payment callback request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// 调用服务层处理支付结果
	if err := h.service.HandlePaymentResult(c.Request.Context(), req.OrderID, req.PaymentMethod, req.TransactionID, req.Success); err != nil {
		log.Error("Failed to handle payment result", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to handle payment"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Payment processed successfully"})
}

// AuthMiddleware 认证中间件

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取令牌
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization token is required"})
			c.Abort()
			return
		}

		// 移除Bearer前缀
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		// 验证令牌 (此处应该调用认证服务验证令牌)
		// 为简化实现，这里假设令牌有效，并提取用户ID
		// 实际应用中应该调用auth-service进行验证

		// 假设令牌验证成功，提取用户ID
		// 这里简单模拟，实际应根据JWT或其他认证方式解析
		userID := int64(1) // 模拟用户ID

		// 将用户ID存入上下文
		c.Set("user_id", userID)

		c.Next()
	}
}
