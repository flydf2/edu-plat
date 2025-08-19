package server

import (
	"context"
	"time"

	pb "github.com/edt-platform/service-edt-plat/services/payment-service/internal/grpc/proto"
	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/payment-service/pkg/logger"
	"google.golang.org/protobuf/types/known/emptypb"
	"go.uber.org/zap"
)

// convertModelPaymentStatusToProto 将model.PaymentStatus转换为proto.PaymentStatus
func convertModelPaymentStatusToProto(status model.PaymentStatus) pb.PaymentStatus {
	switch status {
	case model.PaymentStatusUnpaid:
		return pb.PaymentStatus_PAYMENT_STATUS_PENDING
	case model.PaymentStatusPaid:
		return pb.PaymentStatus_PAYMENT_STATUS_COMPLETED
	case model.PaymentStatusFailed:
		return pb.PaymentStatus_PAYMENT_STATUS_FAILED
	case model.PaymentStatusRefunded:
		return pb.PaymentStatus_PAYMENT_STATUS_REFUNDED
	case model.PaymentStatusRefunding:
		return pb.PaymentStatus_PAYMENT_STATUS_PENDING // 或者其他合适的映射
	default:
		return pb.PaymentStatus_PAYMENT_STATUS_UNSPECIFIED
	}
}

// convertModelPaymentChannelToProto 将model.PaymentChannel转换为proto.PaymentChannel
func convertModelPaymentChannelToProto(channel model.PaymentChannel) pb.PaymentChannel {
	switch channel {
	case model.PaymentChannelWechat:
		return pb.PaymentChannel_PAYMENT_CHANNEL_WECHAT
	case model.PaymentChannelAlipay:
		return pb.PaymentChannel_PAYMENT_CHANNEL_ALIPAY
	case model.PaymentChannelCard:
		return pb.PaymentChannel_PAYMENT_CHANNEL_CARD
	case model.PaymentChannelOffline:
		return pb.PaymentChannel_PAYMENT_CHANNEL_OFFLINE
	default:
		return pb.PaymentChannel_PAYMENT_CHANNEL_UNSPECIFIED
	}
}

// PaymentServer 实现pb.PaymentServiceServer接口
type PaymentServer struct {
	pb.UnimplementedPaymentServiceServer
	service service.PaymentService
	logger  logger.Logger
}

// NewPaymentServer 创建PaymentServer实例
func NewPaymentServer(service service.PaymentService, logger logger.Logger) *PaymentServer {
	return &PaymentServer{
		service: service,
		logger:  logger,
	}
}

// CreatePayment 创建支付
func (s *PaymentServer) CreatePayment(ctx context.Context, req *pb.CreatePaymentRequest) (*pb.CreatePaymentResponse, error) {
	// 从上下文中获取用户ID（需要实现认证中间件）
	// 这里假设通过认证中间件已经将用户ID存入上下文
	userID := int64(1) // 临时占位，实际应从上下文中获取

	// 调用服务层创建支付
	payment, err := s.service.CreatePayment(
		ctx,
		req.OrderId,
		userID,
		float64(req.Amount),
		model.PaymentChannel(req.Channel),
	)
	if err != nil {
		s.logger.Error("创建支付失败", zap.Error(err))
		return nil, err
	}

	// 转换为gRPC响应
	resp := &pb.CreatePaymentResponse{
		Id:             payment.ID,
		OrderId:        payment.OrderID,
		UserId:         payment.UserID,
		Amount:         float32(payment.Amount),
		Status:         convertModelPaymentStatusToProto(payment.Status),
		Channel:        convertModelPaymentChannelToProto(payment.Channel),
		TransactionId:  payment.TransactionID,
		ChannelTradeNo: payment.ChannelTradeNo,
		CreatedAt:      payment.CreatedAt.Unix(),
		UpdatedAt:      payment.UpdatedAt.Unix(),
	}

	if payment.PaymentTime != nil {
		resp.PaymentTime = payment.PaymentTime.Unix()
	}

	return resp, nil
}

// GetPayment 获取支付详情
func (s *PaymentServer) GetPayment(ctx context.Context, req *pb.GetPaymentRequest) (*pb.GetPaymentResponse, error) {
	payment, err := s.service.GetPayment(ctx, req.PaymentId)
	if err != nil {
		s.logger.Error("获取支付详情失败", zap.Error(err))
		return nil, err
	}

	resp := &pb.GetPaymentResponse{
		Id:             payment.ID,
		OrderId:        payment.OrderID,
		UserId:         payment.UserID,
		Amount:         float32(payment.Amount),
		Status:         convertModelPaymentStatusToProto(payment.Status),
		Channel:        convertModelPaymentChannelToProto(payment.Channel),
		TransactionId:  payment.TransactionID,
		ChannelTradeNo: payment.ChannelTradeNo,
		CreatedAt:      payment.CreatedAt.Unix(),
		UpdatedAt:      payment.UpdatedAt.Unix(),
	}

	if payment.PaymentTime != nil {
		resp.PaymentTime = payment.PaymentTime.Unix()
	}

	return resp, nil
}

// GetPaymentsByOrderID 获取订单的支付记录
func (s *PaymentServer) GetPaymentsByOrderID(ctx context.Context, req *pb.GetPaymentsByOrderIDRequest) (*pb.GetPaymentsByOrderIDResponse, error) {
	payments, err := s.service.GetPaymentsByOrderID(ctx, req.OrderId)
	if err != nil {
		s.logger.Error("获取订单支付记录失败", zap.Error(err))
		return nil, err
	}

	resp := &pb.GetPaymentsByOrderIDResponse{}
	for _, payment := range payments {
		paymentResp := &pb.GetPaymentResponse{
			Id:             payment.ID,
			OrderId:        payment.OrderID,
			UserId:         payment.UserID,
			Amount:         float32(payment.Amount),
			Status:         convertModelPaymentStatusToProto(payment.Status),
			Channel:        convertModelPaymentChannelToProto(payment.Channel),
			TransactionId:  payment.TransactionID,
			ChannelTradeNo: payment.ChannelTradeNo,
			CreatedAt:      payment.CreatedAt.Unix(),
			UpdatedAt:      payment.UpdatedAt.Unix(),
		}

		if payment.PaymentTime != nil {
			paymentResp.PaymentTime = payment.PaymentTime.Unix()
		}

		resp.Payments = append(resp.Payments, paymentResp)
	}

	return resp, nil
}

// GetUserPayments 获取用户的支付记录
func (s *PaymentServer) GetUserPayments(ctx context.Context, req *pb.GetUserPaymentsRequest) (*pb.GetUserPaymentsResponse, error) {
	// 这里需要实现分页逻辑
	payments, err := s.service.GetPaymentsByUserID(ctx, req.UserId)
	if err != nil {
		s.logger.Error("获取用户支付记录失败", zap.Error(err))
		return nil, err
	}

	resp := &pb.GetUserPaymentsResponse{
		Total: int32(len(payments)),
	}

	// 处理分页
	start := (req.Page - 1) * req.PageSize
	end := start + req.PageSize
	if int(start) > len(payments) {
		return resp, nil
	}

	if int(end) > len(payments) {
		end = int32(len(payments))
	}

	for _, payment := range payments[start:end] {
		paymentResp := &pb.GetPaymentResponse{
			Id:             payment.ID,
			OrderId:        payment.OrderID,
			UserId:         payment.UserID,
			Amount:         float32(payment.Amount),
			Status:         convertModelPaymentStatusToProto(payment.Status),
			Channel:        convertModelPaymentChannelToProto(payment.Channel),
			TransactionId:  payment.TransactionID,
			ChannelTradeNo: payment.ChannelTradeNo,
			CreatedAt:      payment.CreatedAt.Unix(),
			UpdatedAt:      payment.UpdatedAt.Unix(),
		}

		if payment.PaymentTime != nil {
			paymentResp.PaymentTime = payment.PaymentTime.Unix()
		}

		resp.Payments = append(resp.Payments, paymentResp)
	}

	return resp, nil
}

// HandlePaymentResult 处理支付结果
func (s *PaymentServer) HandlePaymentResult(ctx context.Context, req *pb.HandlePaymentResultRequest) (*pb.HandlePaymentResultResponse, error) {
	paymentTime := time.Unix(req.PaymentTime, 0)

	err := s.service.HandlePaymentResult(
		ctx,
		req.PaymentId,
		req.TransactionId,
		req.ChannelTradeNo,
		req.Success,
		paymentTime,
	)
	if err != nil {
		s.logger.Error("处理支付结果失败", zap.Error(err))
		return &pb.HandlePaymentResultResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &pb.HandlePaymentResultResponse{
		Success: true,
		Message: "处理成功",
	}, nil
}

// InitiateRefund 发起退款
func (s *PaymentServer) InitiateRefund(ctx context.Context, req *pb.InitiateRefundRequest) (*pb.InitiateRefundResponse, error) {
	err := s.service.InitiateRefund(
		ctx,
		req.PaymentId,
		float64(req.RefundAmount),
		req.Reason,
	)
	if err != nil {
		s.logger.Error("发起退款失败", zap.Error(err))
		return &pb.InitiateRefundResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &pb.InitiateRefundResponse{
		Success: true,
		Message: "退款申请已提交",
	}, nil
}

// HandleRefundResult 处理退款结果
func (s *PaymentServer) HandleRefundResult(ctx context.Context, req *pb.HandleRefundResultRequest) (*pb.HandleRefundResultResponse, error) {
	err := s.service.HandleRefundResult(
		ctx,
		req.PaymentId,
		req.Success,
		float64(req.RefundAmount),
	)
	if err != nil {
		s.logger.Error("处理退款结果失败", zap.Error(err))
		return &pb.HandleRefundResultResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &pb.HandleRefundResultResponse{
		Success: true,
		Message: "处理成功",
	}, nil
}

// ConfirmOfflinePayment 确认线下支付
func (s *PaymentServer) ConfirmOfflinePayment(ctx context.Context, req *pb.ConfirmOfflinePaymentRequest) (*pb.ConfirmOfflinePaymentResponse, error) {
	_, err := s.service.ConfirmOfflinePayment(ctx, req.OrderId, req.UserId)
	if err != nil {
		s.logger.Error("确认线下支付失败", zap.Error(err))
		return &pb.ConfirmOfflinePaymentResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &pb.ConfirmOfflinePaymentResponse{
		Success: true,
		Message: "确认成功",
	}, nil
}

// GetPaymentMethods 获取支付方式
func (s *PaymentServer) GetPaymentMethods(ctx context.Context, _ *emptypb.Empty) (*pb.GetPaymentMethodsResponse, error) {
	resp := &pb.GetPaymentMethodsResponse{}

	// 这里应该从配置或数据库中获取支付方式
	paymentMethods := []struct {
		ID   int64
		Name string
		Code string
	}{{
		ID:   1,
		Name: "微信支付",
		Code: "wechat",
	}, {
		ID:   2,
		Name: "支付宝支付",
		Code: "alipay",
	}, {
		ID:   3,
		Name: "银行卡支付",
		Code: "card",
	}, {
		ID:   4,
		Name: "线下支付",
		Code: "offline",
	}}

	for _, method := range paymentMethods {
		resp.List = append(resp.List, &pb.GetPaymentMethodsResponse_PaymentMethod{
			Id:   method.ID,
			Name: method.Name,
			Code: method.Code,
		})
	}

	return resp, nil
}