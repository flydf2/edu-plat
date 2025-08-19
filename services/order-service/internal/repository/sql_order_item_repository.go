package repository

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/order-service/internal/model"
	"gorm.io/gorm"
)

// SQLOrderItemRepository 实现OrderItemRepository接口

type SQLOrderItemRepository struct {
	db *gorm.DB
}

// NewOrderItemRepository 创建SQLOrderItemRepository实例

func NewOrderItemRepository(db *gorm.DB) OrderItemRepository {
	return &SQLOrderItemRepository{
	db: db,
	}
}

// Create 创建订单项目

func (r *SQLOrderItemRepository) Create(ctx context.Context, orderItem *model.OrderItem) error {
	return r.db.WithContext(ctx).Create(orderItem).Error
}

// GetByID 根据ID获取订单项目

func (r *SQLOrderItemRepository) GetByID(ctx context.Context, id int64) (*model.OrderItem, error) {
	var orderItem model.OrderItem
	err := r.db.WithContext(ctx).First(&orderItem, id).Error
	if err != nil {
		return nil, err
	}
	return &orderItem, nil
}

// GetByOrderID 根据订单ID获取订单项目列表

func (r *SQLOrderItemRepository) GetByOrderID(ctx context.Context, orderID int64) ([]*model.OrderItem, error) {
	var orderItems []*model.OrderItem
	err := r.db.WithContext(ctx).Where("order_id = ?", orderID).Find(&orderItems).Error
	return orderItems, err
}

// Update 更新订单项目

func (r *SQLOrderItemRepository) Update(ctx context.Context, orderItem *model.OrderItem) error {
	return r.db.WithContext(ctx).Save(orderItem).Error
}

// Delete 删除订单项目

func (r *SQLOrderItemRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&model.OrderItem{}, id).Error
}

// DeleteByOrderID 根据订单ID删除订单项目

func (r *SQLOrderItemRepository) DeleteByOrderID(ctx context.Context, orderID int64) error {
	return r.db.WithContext(ctx).Where("order_id = ?", orderID).Delete(&model.OrderItem{}).Error
}