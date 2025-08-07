package repository

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/order-service/internal/model"
	"gorm.io/gorm"
)

// SQLRefundRepository 实现RefundRepository接口

type SQLRefundRepository struct {
	db *gorm.DB
}

// NewSQLRefundRepository 创建SQLRefundRepository实例

func NewSQLRefundRepository(db *gorm.DB) RefundRepository {
	return &SQLRefundRepository{
		db: db,
	}
}

// Create 创建退款记录

func (r *SQLRefundRepository) Create(ctx context.Context, refund *model.Refund) error {
	return r.db.WithContext(ctx).Create(refund).Error
}

// GetByID 根据ID获取退款记录

func (r *SQLRefundRepository) GetByID(ctx context.Context, id int64) (*model.Refund, error) {
	var refund model.Refund
	err := r.db.WithContext(ctx).First(&refund, id).Error
	if err != nil {
		return nil, err
	}
	return &refund, nil
}

// GetByOrderID 根据订单ID获取退款记录

func (r *SQLRefundRepository) GetByOrderID(ctx context.Context, orderID int64) ([]*model.Refund, error) {
	var refunds []*model.Refund
	err := r.db.WithContext(ctx).Where("order_id = ?", orderID).Find(&refunds).Error
	return refunds, err
}

// GetByUserID 根据用户ID获取退款记录

func (r *SQLRefundRepository) GetByUserID(ctx context.Context, userID int64) ([]*model.Refund, error) {
	var refunds []*model.Refund
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&refunds).Error
	return refunds, err
}

// Update 更新退款记录

func (r *SQLRefundRepository) Update(ctx context.Context, refund *model.Refund) error {
	return r.db.WithContext(ctx).Save(refund).Error
}

// Delete 删除退款记录

func (r *SQLRefundRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&model.Refund{}, id).Error
}

// UpdateStatus 更新退款状态

func (r *SQLRefundRepository) UpdateStatus(ctx context.Context, id int64, status model.RefundStatus) error {
	return r.db.WithContext(ctx).Model(&model.Refund{}).Where("id = ?", id).Update("status", status).Error
}