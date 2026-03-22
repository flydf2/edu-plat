package service

import (
	"context"
	"time"

	"github.com/flydf2/edu-plat/services/payment-service/internal/model"
)

// PaymentService 支付服务接口
type PaymentService interface {
	// 创建支付
	CreatePayment(ctx context.Context, orderID, userID int64, amount float64, channel model.PaymentChannel) (*model.Payment, error)

	// 获取支付详情
	GetPayment(ctx context.Context, paymentID int64) (*model.Payment, error)

	// 获取订单的支付记录
	GetPaymentsByOrderID(ctx context.Context, orderID int64) ([]*model.Payment, error)

	// 获取用户的支付记录
	GetPaymentsByUserID(ctx context.Context, userID int64) ([]*model.Payment, error)

	// 获取所有支付记录，支持分页
	GetAllPayments(ctx context.Context, page, pageSize int) ([]*model.Payment, int64, error)

	// 处理支付结果
	HandlePaymentResult(ctx context.Context, paymentID int64, transactionID, channelTradeNo string, success bool, paymentTime time.Time) error

	// 发起退款
	InitiateRefund(ctx context.Context, paymentID int64, refundAmount float64, reason string) error

	// 处理退款结果
	HandleRefundResult(ctx context.Context, paymentID int64, success bool, refundAmount float64) error

	// 获取支付状态
	GetPaymentStatus(ctx context.Context, paymentID int64) (model.PaymentStatus, error)

	// 确认线下支付
	ConfirmOfflinePayment(ctx context.Context, orderID, userID int64) (*model.Payment, error)
	ConfirmOfflinePaymentByPaymentID(ctx context.Context, paymentID, userID int64) (*model.Payment, error)
}
