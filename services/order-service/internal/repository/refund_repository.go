package repository

import (
	"context"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/model"
)

// RefundRepository 定义退款仓储接口

type RefundRepository interface {
	// Create 创建退款记录
	Create(ctx context.Context, refund *model.Refund) error

	// GetByID 根据ID获取退款记录
	GetByID(ctx context.Context, id int64) (*model.Refund, error)

	// GetByOrderID 根据订单ID获取退款记录
	GetByOrderID(ctx context.Context, orderID int64) ([]*model.Refund, error)

	// GetByUserID 根据用户ID获取退款记录
	GetByUserID(ctx context.Context, userID int64) ([]*model.Refund, error)

	// Update 更新退款记录
	Update(ctx context.Context, refund *model.Refund) error

	// Delete 删除退款记录
	Delete(ctx context.Context, id int64) error

	// UpdateStatus 更新退款状态
	UpdateStatus(ctx context.Context, id int64, status model.RefundStatus) error
}