package repository

import (
	"context"
	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/model"
)

// PaymentRepository 支付仓储接口
type PaymentRepository interface {
	// Create 创建支付记录
	Create(ctx context.Context, payment *model.Payment) error

	// GetByID 根据ID获取支付记录
	GetByID(ctx context.Context, id int64) (*model.Payment, error)

	// GetByOrderID 根据订单ID获取支付记录
	GetByOrderID(ctx context.Context, orderID int64) ([]*model.Payment, error)

	// GetByUserID 根据用户ID获取支付记录
	GetByUserID(ctx context.Context, userID int64) ([]*model.Payment, error)

	// Update 更新支付记录
	Update(ctx context.Context, payment *model.Payment) error

	// UpdateStatus 更新支付状态
	UpdateStatus(ctx context.Context, id int64, status model.PaymentStatus) error

	// UpdateRefundAmount 更新退款金额
	UpdateRefundAmount(ctx context.Context, id int64, refundAmount float64) error

	// GetByTransactionID 根据交易ID获取支付记录
	GetByTransactionID(ctx context.Context, transactionID string) (*model.Payment, error)
}