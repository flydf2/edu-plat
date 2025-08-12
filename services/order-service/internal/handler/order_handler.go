package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/edt-platform/service-edt-plat/services/order-service/internal/dto/request"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/order-service/pkg/logger"
	"github.com/edt-platform/service-edt-plat/services/order-service/pkg/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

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

	var req request.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid create order request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			nil,
		))
		return
	}

	// 从上下文中获取用户ID
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Error("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
			http.StatusUnauthorized,
			"Unauthorized",
			nil,
		))
		return
	}

	// 解析时间
	startTime := time.Now()
	endTime := startTime.AddDate(0, 0, 7)

	// 计算总金额
	totalAmount := req.Price * float64(req.Quantity)

	// 调用服务层创建订单
	order, err := h.service.CreateOrder(c.Request.Context(), userID, req.CourseID, totalAmount, startTime, endTime)
	if err != nil {
		log.Error("Failed to create order", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to create order",
			nil,
		))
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
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to create order item",
			nil,
		))
		return
	}

	// 构建响应
	orderItems := []*response.OrderItemResponse{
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

	responseBody := &response.OrderResponse{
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

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(responseBody))
}

// GetOrder 获取订单详情

func (h *OrderHandler) GetOrder(c *gin.Context) {
	log := h.logger.WithContext(c.Request.Context())

	// 获取订单ID
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid order ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid order ID",
			nil,
		))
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
		c.JSON(http.StatusNotFound, response.NewStandardErrorResponse(
			http.StatusNotFound,
			"Order not found",
			nil,
		))
		return
	}

	// 检查权限
	if order.UserID != userID {
		log.Error("Unauthorized access to order", zap.Int64("orderID", orderID), zap.Int64("userID", userID))
		c.JSON(http.StatusForbidden, response.NewStandardErrorResponse(
			http.StatusForbidden,
			"Unauthorized access",
			nil,
		))
		return
	}

	// 获取订单项目
	orderItems, err := h.service.GetOrderItemsByOrderID(c.Request.Context(), orderID)
	if err != nil {
		log.Error("Failed to get order items", zap.Error(err))
		// 继续返回订单信息，即使获取订单项目失败
	}

	// 构建响应
	responseItems := make([]*response.OrderItemResponse, 0, len(orderItems))
	for _, item := range orderItems {
		responseItems = append(responseItems, &response.OrderItemResponse{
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

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(
		&response.OrderResponse{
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
		},
	))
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
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get orders",
			nil,
		))
		return
	}

	responseData := gin.H{
		"orders":   orders,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(responseData))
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
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			err.Error(),
			nil,
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(gin.H{"message": "Order cancelled successfully"}))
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

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(
		&response.OrderResponse{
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
		},
	))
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

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(gin.H{"message": "Order completed successfully"}))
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
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			err.Error(),
			nil,
		))
		return
	}

	responseData := gin.H{
		"message":       "Refund request processed successfully",
		"refund_id":     refund.ID,
		"refund_amount": refund.Amount,
		"status":        refund.Status,
	}
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(responseData))
}

// HandlePaymentCallback 处理支付回调

func (h *OrderHandler) HandlePaymentCallback(c *gin.Context) {
	log := h.logger.WithContext(c.Request.Context())

	var req request.PaymentCallbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid payment callback request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// 调用服务层处理支付结果
	if err := h.service.HandlePaymentResult(c.Request.Context(), req.OrderID, req.PaymentMethod, req.TransactionID, req.Success); err != nil {
		log.Error("Failed to handle payment result", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to handle payment",
			nil,
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(gin.H{"message": "Payment processed successfully"}))
}

// AuthMiddleware 认证中间件

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取令牌
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(
				http.StatusUnauthorized,
				"Authorization token is required",
				nil,
			))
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
