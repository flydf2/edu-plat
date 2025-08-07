package service

import (
	"context"
	"errors"
	"time"

	"github.com/edt-platform/service-edt-plat/services/order-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/order-service/pkg/client"
	"github.com/edt-platform/service-edt-plat/services/order-service/pkg/logger"
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

// OrderService 订单服务接口

type OrderService interface {
	// 创建订单
	CreateOrder(ctx context.Context, userID, courseID int64, totalAmount float64, startTime, endTime time.Time) (*model.Order, error)
	// 获取订单详情
	GetOrder(ctx context.Context, orderID int64) (*model.Order, error)
	// 获取用户订单列表
	GetUserOrders(ctx context.Context, userID int64, page, pageSize int) ([]*model.Order, int64, error)
	// 取消订单
	CancelOrder(ctx context.Context, orderID int64) error
	// 确认订单
	ConfirmOrder(ctx context.Context, orderID int64) error
	// 完成订单
	CompleteOrder(ctx context.Context, orderID int64) error
	// 申请退款
	ApplyRefund(ctx context.Context, userID, orderID int64, refundAmount float64, refundReason string) (*model.Refund, error)
	// 处理支付结果
	HandlePaymentResult(ctx context.Context, orderID int64, paymentMethod, transactionID string, success bool) error
	// 创建订单项目
	CreateOrderItem(ctx context.Context, orderID, courseID, teacherID int64, courseName, teacherName string, price float64, quantity int) (*model.OrderItem, error)
	// 获取订单的所有项目
	GetOrderItemsByOrderID(ctx context.Context, orderID int64) ([]*model.OrderItem, error)
}

// orderService 实现OrderService接口

type orderService struct {
	orderRepo     repository.OrderRepository
	orderItemRepo repository.OrderItemRepository
	refundRepo    repository.RefundRepository
	redisClient   *redis.Client
	cfg           *config.Config
	logger        logger.Logger
	paymentClient *client.PaymentClient
}

// NewOrderService 创建订单服务实例

func NewOrderService(orderRepo repository.OrderRepository, orderItemRepo repository.OrderItemRepository, refundRepo repository.RefundRepository, redisClient *redis.Client, cfg *config.Config, logger logger.Logger) OrderService {
	paymentClient := client.NewPaymentClient(cfg, logger)
	return &orderService{
		orderRepo:     orderRepo,
		orderItemRepo: orderItemRepo,
		refundRepo:    refundRepo,
		redisClient:   redisClient,
		cfg:           cfg,
		logger:        logger,
		paymentClient: paymentClient,
	}
}

// CreateOrder 创建订单

func (s *orderService) CreateOrder(ctx context.Context, userID, courseID int64, totalAmount float64, startTime, endTime time.Time) (*model.Order, error) {
	// 验证参数
	if userID <= 0 || courseID <= 0 || totalAmount <= 0 {
		return nil, errors.New("无效的订单参数")
	}

	// 创建订单
	order := &model.Order{
		UserID:      userID,
		CourseID:    courseID,
		TotalAmount: totalAmount,
		Status:      "pending",
		PaymentStatus: "unpaid",
		StartTime:   startTime,
		EndTime:     endTime,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := s.orderRepo.Create(ctx, order)
	if err != nil {
		s.logger.Error("Failed to create order", zap.Error(err), zap.Int64("userID", userID), zap.Int64("courseID", courseID))
		return nil, err
	}

	s.logger.Info("Order created successfully", zap.Int64("orderID", order.ID))
	return order, nil
}

// GetOrder 获取订单详情

func (s *orderService) GetOrder(ctx context.Context, orderID int64) (*model.Order, error) {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		s.logger.Error("Failed to get order", zap.Error(err), zap.Int64("orderID", orderID))
		return nil, errors.New("订单不存在")
	}
	return order, nil
}

// GetUserOrders 获取用户订单列表

func (s *orderService) GetUserOrders(ctx context.Context, userID int64, page, pageSize int) ([]*model.Order, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	orders, total, err := s.orderRepo.GetByUserID(ctx, userID, page, pageSize)
	if err != nil {
		s.logger.Error("Failed to get user orders", zap.Error(err), zap.Int64("userID", userID))
		return nil, 0, err
	}
	return orders, total, nil
}

// CancelOrder 取消订单

func (s *orderService) CancelOrder(ctx context.Context, orderID int64) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		s.logger.Error("Failed to get order for cancellation", zap.Error(err), zap.Int64("orderID", orderID))
		return errors.New("订单不存在")
	}

	// 检查订单状态
	if order.Status != "pending" && order.Status != "paid" {
		return errors.New("订单状态不允许取消")
	}

	// 更新订单状态
	err = s.orderRepo.UpdateStatus(ctx, orderID, "cancelled")
	if err != nil {
		s.logger.Error("Failed to cancel order", zap.Error(err), zap.Int64("orderID", orderID))
		return err
	}

	// 如果已支付，需要触发退款流程
	if order.PaymentStatus == "paid" {
		s.logger.Info("Order cancelled, triggering refund process", zap.Int64("orderID", orderID))
		// TODO: 调用支付服务进行退款
	}

	s.logger.Info("Order cancelled successfully", zap.Int64("orderID", orderID))
	return nil
}

// ConfirmOrder 确认订单

func (s *orderService) ConfirmOrder(ctx context.Context, orderID int64) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		s.logger.Error("Failed to get order for confirmation", zap.Error(err), zap.Int64("orderID", orderID))
		return errors.New("订单不存在")
	}

	// 检查订单状态
	if order.Status != "paid" {
		return errors.New("订单状态不允许确认")
	}

	// 更新订单状态
	err = s.orderRepo.UpdateStatus(ctx, orderID, "confirmed")
	if err != nil {
		s.logger.Error("Failed to confirm order", zap.Error(err), zap.Int64("orderID", orderID))
		return err
	}

	s.logger.Info("Order confirmed successfully", zap.Int64("orderID", orderID))
	return nil
}

// CompleteOrder 完成订单

func (s *orderService) CompleteOrder(ctx context.Context, orderID int64) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		s.logger.Error("Failed to get order for completion", zap.Error(err), zap.Int64("orderID", orderID))
		return errors.New("订单不存在")
	}

	// 检查订单状态
	if order.Status != "confirmed" {
		return errors.New("订单状态不允许完成")
	}

	// 更新订单状态
	err = s.orderRepo.UpdateStatus(ctx, orderID, "completed")
	if err != nil {
		s.logger.Error("Failed to complete order", zap.Error(err), zap.Int64("orderID", orderID))
		return err
	}

	s.logger.Info("Order completed successfully", zap.Int64("orderID", orderID))
	return nil
}

// getPaymentIDByOrderID 通过订单ID查询支付ID
func (s *orderService) getPaymentIDByOrderID(ctx context.Context, orderID int64) (int64, error) {
	return s.paymentClient.GetPaymentIDByOrderID(ctx, orderID)
}

// ApplyRefund 申请退款
func (s *orderService) ApplyRefund(ctx context.Context, userID, orderID int64, refundAmount float64, refundReason string) (*model.Refund, error) {
	// 验证参数
	if userID <= 0 || orderID <= 0 || refundAmount <= 0 || len(refundReason) < 5 {
		return nil, errors.New("无效的退款参数")
	}

	// 获取订单
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		s.logger.Error("Failed to get order for refund application", zap.Error(err), zap.Int64("orderID", orderID))
		return nil, errors.New("订单不存在")
	}

	// 验证订单是否属于用户
	if order.UserID != userID {
		s.logger.Error("Unauthorized refund request", zap.Int64("orderID", orderID), zap.Int64("userID", userID))
		return nil, errors.New("无权申请退款")
	}

	// 检查订单状态
	if order.Status != "paid" && order.Status != "confirmed" && order.Status != "completed" {
		return nil, errors.New("订单状态不允许申请退款")
	}

	if order.PaymentStatus != "paid" {
		return nil, errors.New("订单未支付，无法申请退款")
	}

	// 检查退款金额
	if refundAmount > order.TotalAmount {
		return nil, errors.New("退款金额不能超过订单总金额")
	}

	// 创建退款记录
	refund := &model.Refund{
		OrderID:      orderID,
		UserID:       userID,
		Amount:       refundAmount,
		Reason:       refundReason,
		Status:       model.RefundStatusPending,
		PaymentMethod: order.PaymentMethod,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	err = s.refundRepo.Create(ctx, refund)
	if err != nil {
		s.logger.Error("Failed to create refund record", zap.Error(err), zap.Int64("orderID", orderID))
		return nil, err
	}

	// 更新订单状态
	order.Status = "refunding"
	order.PaymentStatus = "refunding"

	err = s.orderRepo.Update(ctx, order)
	if err != nil {
		s.logger.Error("Failed to update order status for refund", zap.Error(err), zap.Int64("orderID", orderID))
		// 尝试删除退款记录
		_ = s.refundRepo.Delete(ctx, refund.ID)
		return nil, err
	}

	// 调用支付服务进行退款处理
	// 首先通过订单ID查询支付记录获取paymentID
	paymentID, err := s.getPaymentIDByOrderID(ctx, orderID)
	if err != nil {
		s.logger.Error("Failed to get payment ID", zap.Error(err), zap.Int64("orderID", orderID))
		return refund, err
	}

	// 调用支付服务发起退款
	err = s.paymentClient.InitiateRefund(ctx, paymentID, refundAmount, refundReason)
	if err != nil {
		s.logger.Error("Failed to initiate refund", zap.Error(err), zap.Int64("orderID", orderID), zap.Int64("paymentID", paymentID))
		// 回滚订单状态
		order.Status = "paid"
		order.PaymentStatus = "paid"
		_ = s.orderRepo.Update(ctx, order)
		return refund, err
	}

	// 更新退款状态为处理中
	refund.Status = model.RefundStatusProcessing
	err = s.refundRepo.Update(ctx, refund)
	if err != nil {
		s.logger.Error("Failed to update refund status", zap.Error(err), zap.Int64("refundID", refund.ID))
		// 这里不回滚，因为退款已经发起
	}
	s.logger.Info("Refund application submitted successfully", zap.Int64("orderID", orderID), zap.Int64("refundID", refund.ID))
	return refund, nil
}

// HandlePaymentResult 处理支付结果

func (s *orderService) HandlePaymentResult(ctx context.Context, orderID int64, paymentMethod, transactionID string, success bool) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		s.logger.Error("Failed to get order for payment result handling", zap.Error(err), zap.Int64("orderID", orderID))
		return errors.New("订单不存在")
	}

	if success {
		// 更新订单为已支付
		order.Status = "paid"
		order.PaymentStatus = "paid"
		order.PaymentMethod = paymentMethod
		order.TransactionID = transactionID
	} else {
		// 支付失败
		order.Status = "cancelled"
		s.logger.Warn("Payment failed, order cancelled", zap.Int64("orderID", orderID))
	}

	err = s.orderRepo.Update(ctx, order)
	if err != nil {
		s.logger.Error("Failed to update order status after payment", zap.Error(err), zap.Int64("orderID", orderID))
		return err
	}

	s.logger.Info("Payment result handled successfully", zap.Int64("orderID", orderID), zap.Bool("success", success))
	return nil
}

// CreateOrderItem 创建订单项目

func (s *orderService) CreateOrderItem(ctx context.Context, orderID, courseID, teacherID int64, courseName, teacherName string, price float64, quantity int) (*model.OrderItem, error) {
	// 验证参数
	if orderID <= 0 || courseID <= 0 || teacherID <= 0 || price <= 0 || quantity <= 0 {
		return nil, errors.New("无效的订单项目参数")
	}

	// 创建订单项目
	orderItem := &model.OrderItem{
		OrderID:     orderID,
		CourseID:    courseID,
		CourseName:  courseName,
		TeacherID:   teacherID,
		TeacherName: teacherName,
		Price:       price,
		Quantity:    quantity,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 调用订单项目仓储层方法创建订单项目
	err := s.orderItemRepo.Create(ctx, orderItem)
	if err != nil {
		s.logger.Error("Failed to create order item", zap.Error(err), zap.Int64("orderID", orderID), zap.Int64("courseID", courseID))
		return nil, err
	}

	s.logger.Info("Order item created successfully", zap.Int64("orderID", orderID), zap.Int64("courseID", courseID))
	return orderItem, nil
}

// GetOrderItemsByOrderID 获取订单的所有项目

func (s *orderService) GetOrderItemsByOrderID(ctx context.Context, orderID int64) ([]*model.OrderItem, error) {
	if orderID <= 0 {
		return nil, errors.New("无效的订单ID")
	}

	orderItems, err := s.orderItemRepo.GetByOrderID(ctx, orderID)
	if err != nil {
		s.logger.Error("Failed to get order items", zap.Error(err), zap.Int64("orderID", orderID))
		return nil, err
	}

	return orderItems, nil
}