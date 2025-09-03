package model

import (
	"time"
)

// Order 订单模型
type Order struct {
	ID            int64     `gorm:"primaryKey;column:id" json:"id"`
	UserID        int64     `gorm:"column:user_id;not null" json:"user_id"`
	OrderNumber   string    `gorm:"column:order_number;uniqueIndex;not null" json:"order_number"`
	Status        string    `gorm:"column:status;default:'pending'" json:"status"`
	PaymentStatus string    `gorm:"column:payment_status;default:'unpaid'" json:"payment_status"`
	TotalAmount   float64   `gorm:"column:total_amount;not null" json:"total_amount"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// TableName 返回订单表名
func (Order) TableName() string {
	return "orders"
}

// OrderItem 订单项模型
type OrderItem struct {
	ID        int64     `gorm:"primaryKey;column:id" json:"id"`
	OrderID   int64     `gorm:"column:order_id;not null" json:"order_id"`
	CourseID  int64     `gorm:"column:course_id;not null" json:"course_id"`
	TeacherID int64     `gorm:"column:teacher_id;not null" json:"teacher_id"`
	Price     float64   `gorm:"column:price;not null" json:"price"`
	Quantity  int       `gorm:"column:quantity;default:1" json:"quantity"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// TableName 返回订单项表名
func (OrderItem) TableName() string {
	return "order_items"
}

// OrderRepository 订单仓库接口
type OrderRepository interface {
	// 获取订单项表名
	GetOrderItemsTableName() string
	// 获取订单表名
	GetOrdersTableName() string
	// 获取完整表名（包含数据库名）
	GetFullTableName(tableName string) string
}

// orderRepository 订单仓库实现
type orderRepository struct {
	databaseName string
}

// NewOrderRepository 创建订单仓库实例
func NewOrderRepository(databaseName string) OrderRepository {
	return &orderRepository{
		databaseName: databaseName,
	}
}

// GetOrderItemsTableName 获取订单项表名
func (r *orderRepository) GetOrderItemsTableName() string {
	return "order_service_order_items"
}

// GetOrdersTableName 获取订单表名
func (r *orderRepository) GetOrdersTableName() string {
	return "order_service_orders"
}

// GetFullTableName 获取完整表名（包含数据库名）
func (r *orderRepository) GetFullTableName(tableName string) string {
	if r.databaseName != "" {
		return r.databaseName + "." + tableName
	}
	return tableName
}
