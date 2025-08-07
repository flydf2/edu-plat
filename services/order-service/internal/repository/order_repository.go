package repository

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/order-service/internal/model"
	"gorm.io/gorm"
)

// OrderRepository 订单仓库接口
type OrderRepository interface {
	// 创建订单
	Create(ctx context.Context, order *model.Order) error
	// 根据ID获取订单
	GetByID(ctx context.Context, id int64) (*model.Order, error)
	// 根据用户ID获取订单列表
	GetByUserID(ctx context.Context, userID int64, page, pageSize int) ([]*model.Order, int64, error)
	// 更新订单
	Update(ctx context.Context, order *model.Order) error
	// 更新订单状态
	UpdateStatus(ctx context.Context, id int64, status string) error
	// 更新支付状态
	UpdatePaymentStatus(ctx context.Context, id int64, paymentStatus string) error
	// 获取订单列表
	List(ctx context.Context, page, pageSize int, status, paymentStatus string) ([]*model.Order, int64, error)
}

// orderRepository 实现OrderRepository接口

type orderRepository struct {
	db *gorm.DB
}

// NewOrderRepository 创建订单仓库实例

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

// Create 创建订单

func (r *orderRepository) Create(ctx context.Context, order *model.Order) error {
	return r.db.WithContext(ctx).Create(order).Error
}

// GetByID 根据ID获取订单

func (r *orderRepository) GetByID(ctx context.Context, id int64) (*model.Order, error) {
	var order model.Order
	err := r.db.WithContext(ctx).First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// GetByUserID 根据用户ID获取订单列表

func (r *orderRepository) GetByUserID(ctx context.Context, userID int64, page, pageSize int) ([]*model.Order, int64, error) {
	var orders []*model.Order
	query := r.db.WithContext(ctx).Where("user_id = ?", userID)

	var total int64
	err := query.Model(&model.Order{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&orders).Error
	return orders, total, err
}

// Update 更新订单

func (r *orderRepository) Update(ctx context.Context, order *model.Order) error {
	return r.db.WithContext(ctx).Save(order).Error
}

// UpdateStatus 更新订单状态

func (r *orderRepository) UpdateStatus(ctx context.Context, id int64, status string) error {
	return r.db.WithContext(ctx).Model(&model.Order{}).Where("id = ?", id).Update("status", status).Error
}

// UpdatePaymentStatus 更新支付状态

func (r *orderRepository) UpdatePaymentStatus(ctx context.Context, id int64, paymentStatus string) error {
	return r.db.WithContext(ctx).Model(&model.Order{}).Where("id = ?", id).Update("payment_status", paymentStatus).Error
}

// List 获取订单列表

func (r *orderRepository) List(ctx context.Context, page, pageSize int, status, paymentStatus string) ([]*model.Order, int64, error) {
	var orders []*model.Order
	query := r.db.WithContext(ctx)

	if status != "" {
		query = query.Where("status = ?", status)
	}
	if paymentStatus != "" {
		query = query.Where("payment_status = ?", paymentStatus)
	}

	var total int64
	err := query.Model(&model.Order{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&orders).Error
	return orders, total, err
}