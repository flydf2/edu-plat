package repository

import (
	"context"
	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/model"
	"gorm.io/gorm"
)

// SQLPaymentRepository 实现PaymentRepository接口
type SQLPaymentRepository struct {
	db *gorm.DB
}

// NewSQLPaymentRepository 创建SQLPaymentRepository实例
func NewSQLPaymentRepository(db *gorm.DB) PaymentRepository {
	return &SQLPaymentRepository{
		db: db,
	}
}

// Create 创建支付记录
func (r *SQLPaymentRepository) Create(ctx context.Context, payment *model.Payment) error {
	return r.db.WithContext(ctx).Create(payment).Error
}

// GetByID 根据ID获取支付记录
func (r *SQLPaymentRepository) GetByID(ctx context.Context, id int64) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.WithContext(ctx).First(&payment, id).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

// GetByOrderID 根据订单ID获取支付记录
func (r *SQLPaymentRepository) GetByOrderID(ctx context.Context, orderID int64) ([]*model.Payment, error) {
	var payments []*model.Payment
	err := r.db.WithContext(ctx).Where("order_id = ?", orderID).Find(&payments).Error
	return payments, err
}

// GetByUserID 根据用户ID获取支付记录
func (r *SQLPaymentRepository) GetByUserID(ctx context.Context, userID int64) ([]*model.Payment, error) {
	var payments []*model.Payment
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&payments).Error
	return payments, err
}

// Update 更新支付记录
func (r *SQLPaymentRepository) Update(ctx context.Context, payment *model.Payment) error {
	return r.db.WithContext(ctx).Save(payment).Error
}

// UpdateStatus 更新支付状态
func (r *SQLPaymentRepository) UpdateStatus(ctx context.Context, id int64, status model.PaymentStatus) error {
	return r.db.WithContext(ctx).Model(&model.Payment{}).Where("id = ?", id).Update("status", status).Error
}

// UpdateRefundAmount 更新退款金额
func (r *SQLPaymentRepository) UpdateRefundAmount(ctx context.Context, id int64, refundAmount float64) error {
	return r.db.WithContext(ctx).Model(&model.Payment{}).Where("id = ?", id).Update("refund_amount", refundAmount).Error
}

// GetByTransactionID 根据交易ID获取支付记录
func (r *SQLPaymentRepository) GetByTransactionID(ctx context.Context, transactionID string) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.WithContext(ctx).Where("transaction_id = ?", transactionID).First(&payment).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}