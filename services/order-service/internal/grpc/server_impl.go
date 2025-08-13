package grpc

import (
	"context"
	"errors"
	"time"

	"github.com/edt-platform/service-edt-plat/services/order-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/grpc/server"
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)}

// OrderServer 实现gRPC服务接口

type OrderServer struct {
	server.UnimplementedOrderServiceServer
	orderService service.OrderService
	logger       *zap.Logger
}

// NewOrderServer 创建订单gRPC服务实例

func NewOrderServer(orderService service.OrderService, logger *zap.Logger) *OrderServer {
	return &OrderServer{
		orderService: orderService,
		logger:       logger,
	}
}

// CreateOrder 实现创建订单方法

func (s *OrderServer) CreateOrder(ctx context.Context, req *server.CreateOrderRequest) (*server.CreateOrderResponse, error) {
	// 转换请求参数
	startTime := time.Unix(req.StartTime.Seconds, int64(req.StartTime.Nanos))
	endTime := time.Unix(req.EndTime.Seconds, int64(req.EndTime.Nanos))

	// 调用服务层方法
	order, err := s.orderService.CreateOrder(ctx, req.UserId, req.CourseId, req.TotalAmount, startTime, endTime)
	if err != nil {
		s.logger.Error("Failed to create order", zap.Error(err), zap.Int64("userId", req.UserId), zap.Int64("courseId", req.CourseId))
		return nil, status.Errorf(codes.Internal, "创建订单失败: %v", err)
	}

	// 转换响应
	resp := &server.CreateOrderResponse{
		Order: &server.Order{
			Id:            order.ID,
			UserId:        order.UserID,
			CourseId:      order.CourseID,
			TotalAmount:   order.TotalAmount,
			Status:        server.OrderStatus(server.OrderStatus_value[order.Status]),
			PaymentMethod: order.PaymentMethod,
			PaymentStatus: server.PaymentStatus(server.PaymentStatus_value[order.PaymentStatus]),
			TransactionId: order.TransactionID,
			StartTime:     timestamppb.New(order.StartTime),
			EndTime:       timestamppb.New(order.EndTime),
			CreatedAt:     timestamppb.New(order.CreatedAt),
			UpdatedAt:     timestamppb.New(order.UpdatedAt),
		},
	}

	return resp, nil
}

// GetOrder 实现获取订单详情方法

func (s *OrderServer) GetOrder(ctx context.Context, req *server.GetOrderRequest) (*server.GetOrderResponse, error) {
	// 调用服务层方法
	order, err := s.orderService.GetOrder(ctx, req.OrderId)
	if err != nil {
		s.logger.Error("Failed to get order", zap.Error(err), zap.Int64("orderId", req.OrderId))
		return nil, status.Errorf(codes.NotFound, "订单不存在")
	}

	// 转换响应
	resp := &server.GetOrderResponse{
		Order: &server.Order{
			Id:            order.ID,
			UserId:        order.UserID,
			CourseId:      order.CourseID,
			TotalAmount:   order.TotalAmount,
			Status:        server.OrderStatus(server.OrderStatus_value[order.Status]),
			PaymentMethod: order.PaymentMethod,
			PaymentStatus: server.PaymentStatus(server.PaymentStatus_value[order.PaymentStatus]),
			TransactionId: order.TransactionID,
			StartTime:     timestamppb.New(order.StartTime),
			EndTime:       timestamppb.New(order.EndTime),
			CreatedAt:     timestamppb.New(order.CreatedAt),
			UpdatedAt:     timestamppb.New(order.UpdatedAt),
		},
	}

	return resp, nil
}

// GetUserOrders 实现获取用户订单列表方法

func (s *OrderServer) GetUserOrders(ctx context.Context, req *server.GetUserOrdersRequest) (*server.GetUserOrdersResponse, error) {
	// 调用服务层方法
	orders, total, err := s.orderService.GetUserOrders(ctx, req.UserId, int(req.Page), int(req.PageSize))
	if err != nil {
		s.logger.Error("Failed to get user orders", zap.Error(err), zap.Int64("userId", req.UserId))
		return nil, status.Errorf(codes.Internal, "获取用户订单列表失败: %v", err)
	}

	// 转换响应
	resp := &server.GetUserOrdersResponse{
		Total: total,
	}

	for _, order := range orders {
		resp.Orders = append(resp.Orders, &server.Order{
			Id:            order.ID,
			UserId:        order.UserID,
			CourseId:      order.CourseID,
			TotalAmount:   order.TotalAmount,
			Status:        server.OrderStatus(server.OrderStatus_value[order.Status]),
			PaymentMethod: order.PaymentMethod,
			PaymentStatus: server.PaymentStatus(server.PaymentStatus_value[order.PaymentStatus]),
			TransactionId: order.TransactionID,
			StartTime:     timestamppb.New(order.StartTime),
			EndTime:       timestamppb.New(order.EndTime),
			CreatedAt:     timestamppb.New(order.CreatedAt),
			UpdatedAt:     timestamppb.New(order.UpdatedAt),
		})
	}

	return resp, nil
}

// CancelOrder 实现取消订单方法

func (s *OrderServer) CancelOrder(ctx context.Context, req *server.CancelOrderRequest) (*emptypb.Empty, error) {
	// 调用服务层方法
	err := s.orderService.CancelOrder(ctx, req.OrderId)
	if err != nil {
		s.logger.Error("Failed to cancel order", zap.Error(err), zap.Int64("orderId", req.OrderId))
		return nil, status.Errorf(codes.Internal, "取消订单失败: %v", err)
	}

	return &emptypb.Empty{}, nil
}

// ConfirmOrder 实现确认订单方法

func (s *OrderServer) ConfirmOrder(ctx context.Context, req *server.ConfirmOrderRequest) (*emptypb.Empty, error) {
	// 调用服务层方法
	err := s.orderService.ConfirmOrder(ctx, req.OrderId)
	if err != nil {
		s.logger.Error("Failed to confirm order", zap.Error(err), zap.Int64("orderId", req.OrderId))
		return nil, status.Errorf(codes.Internal, "确认订单失败: %v", err)
	}

	return &emptypb.Empty{}, nil
}

// CompleteOrder 实现完成订单方法

func (s *OrderServer) CompleteOrder(ctx context.Context, req *server.CompleteOrderRequest) (*emptypb.Empty, error) {
	// 调用服务层方法
	err := s.orderService.CompleteOrder(ctx, req.OrderId)
	if err != nil {
		s.logger.Error("Failed to complete order", zap.Error(err), zap.Int64("orderId", req.OrderId))
		return nil, status.Errorf(codes.Internal, "完成订单失败: %v", err)
	}

	return &emptypb.Empty{}, nil
}

// ApplyRefund 实现申请退款方法

func (s *OrderServer) ApplyRefund(ctx context.Context, req *server.ApplyRefundRequest) (*server.ApplyRefundResponse, error) {
	// 调用服务层方法
	refund, err := s.orderService.ApplyRefund(ctx, req.UserId, req.OrderId, req.RefundAmount, req.RefundReason)
	if err != nil {
		s.logger.Error("Failed to apply refund", zap.Error(err), zap.Int64("userId", req.UserId), zap.Int64("orderId", req.OrderId))
		return nil, status.Errorf(codes.Internal, "申请退款失败: %v", err)
	}

	// 转换响应
	var completedAt *timestamppb.Timestamp
	if refund.CompletedAt != nil {
		completedAt = timestamppb.New(*refund.CompletedAt)
	}

	resp := &server.ApplyRefundResponse{
		Refund: &server.Refund{
			Id:            refund.ID,
			OrderId:       refund.OrderID,
			UserId:        refund.UserID,
			Amount:        refund.Amount,
			Reason:        refund.Reason,
			Status:        server.RefundStatus(server.RefundStatus_value[string(refund.Status)]),
			PaymentMethod: refund.PaymentMethod,
			TransactionId: refund.TransactionID,
			CreatedAt:     timestamppb.New(refund.CreatedAt),
			UpdatedAt:     timestamppb.New(refund.UpdatedAt),
			CompletedAt:   completedAt,
		},
	}

	return resp, nil
}

// HandlePaymentResult 实现处理支付结果方法

func (s *OrderServer) HandlePaymentResult(ctx context.Context, req *server.HandlePaymentResultRequest) (*emptypb.Empty, error) {
	// 调用服务层方法
	err := s.orderService.HandlePaymentResult(ctx, req.OrderId, req.PaymentMethod, req.TransactionId, req.Success)
	if err != nil {
		s.logger.Error("Failed to handle payment result", zap.Error(err), zap.Int64("orderId", req.OrderId))
		return nil, status.Errorf(codes.Internal, "处理支付结果失败: %v", err)
	}

	return &emptypb.Empty{}, nil
}

// CreateOrderItem 实现创建订单项方法

func (s *OrderServer) CreateOrderItem(ctx context.Context, req *server.CreateOrderItemRequest) (*server.CreateOrderItemResponse, error) {
	// 调用服务层方法
	orderItem, err := s.orderService.CreateOrderItem(ctx, req.OrderId, req.CourseId, req.TeacherId, req.CourseName, req.TeacherName, req.Price, int(req.Quantity))
	if err != nil {
		s.logger.Error("Failed to create order item", zap.Error(err), zap.Int64("orderId", req.OrderId))
		return nil, status.Errorf(codes.Internal, "创建订单项失败: %v", err)
	}

	// 转换响应
	resp := &server.CreateOrderItemResponse{
		OrderItem: &server.OrderItem{
			Id:          orderItem.ID,
			OrderId:     orderItem.OrderID,
			CourseId:    orderItem.CourseID,
			CourseName:  orderItem.CourseName,
			TeacherId:   orderItem.TeacherID,
			TeacherName: orderItem.TeacherName,
			Price:       orderItem.Price,
			Quantity:    int32(orderItem.Quantity),
			CreatedAt:   timestamppb.New(orderItem.CreatedAt),
			UpdatedAt:   timestamppb.New(orderItem.UpdatedAt),
		},
	}

	return resp, nil
}

// GetOrderItems 实现获取订单项目方法

func (s *OrderServer) GetOrderItems(ctx context.Context, req *server.GetOrderItemsRequest) (*server.GetOrderItemsResponse, error) {
	// 调用服务层方法
	orderItems, err := s.orderService.GetOrderItemsByOrderID(ctx, req.OrderId)
	if err != nil {
		s.logger.Error("Failed to get order items", zap.Error(err), zap.Int64("orderId", req.OrderId))
		return nil, status.Errorf(codes.Internal, "获取订单项失败: %v", err)
	}

	// 转换响应
	resp := &server.GetOrderItemsResponse{}

	for _, item := range orderItems {
		resp.OrderItems = append(resp.OrderItems, &server.OrderItem{
			Id:          item.ID,
			OrderId:     item.OrderID,
			CourseId:    item.CourseID,
			CourseName:  item.CourseName,
			TeacherId:   item.TeacherID,
			TeacherName: item.TeacherName,
			Price:       item.Price,
			Quantity:    int32(item.Quantity),
			CreatedAt:   timestamppb.New(item.CreatedAt),
			UpdatedAt:   timestamppb.New(item.UpdatedAt),
		})
	}

	return resp, nil
}

// 注册gRPC服务

func RegisterServer(s *grpc.Server, orderService service.OrderService, logger *zap.Logger) {
	server.RegisterOrderServiceServer(s, NewOrderServer(orderService, logger))
}