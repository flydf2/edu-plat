package model

import (
	"time"
)

// Order 订单模型

type Order struct {
	ID               int64     `gorm:"primaryKey" json:"id"`
	UserID           int64     `gorm:"index;not null" json:"user_id"`
	CourseID         int64     `gorm:"index;not null" json:"course_id"`
	TotalAmount      float64   `gorm:"not null" json:"total_amount"`
	Status           string    `gorm:"size:20;not null;default:'pending'" json:"status"` // pending, paid, cancelled, completed, refunded
	PaymentMethod    string    `gorm:"size:50" json:"payment_method"`
	PaymentStatus    string    `gorm:"size:20;default:'unpaid'" json:"payment_status"` // unpaid, paid, refunding, refunded
	TransactionID    string    `gorm:"size:100" json:"transaction_id"`
	StartTime        time.Time `json:"start_time"`
	EndTime          time.Time `json:"end_time"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// TableName 设置表名
func (Order) TableName() string {
	return "order_service_orders"
}