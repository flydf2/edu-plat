package repository

import (
	"context"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/model"
)

// OrderItemRepository 定义订单项目仓储接口

type OrderItemRepository interface {
	// Create 创建订单项目
	Create(ctx context.Context, orderItem *model.OrderItem) error

	// GetByID 根据ID获取订单项目
	GetByID(ctx context.Context, id int64) (*model.OrderItem, error)

	// GetByOrderID 根据订单ID获取订单项目列表
	GetByOrderID(ctx context.Context, orderID int64) ([]*model.OrderItem, error)

	// Update 更新订单项目
	Update(ctx context.Context, orderItem *model.OrderItem) error

	// Delete 删除订单项目
	Delete(ctx context.Context, id int64) error

	// DeleteByOrderID 根据订单ID删除订单项目
	DeleteByOrderID(ctx context.Context, orderID int64) error
}