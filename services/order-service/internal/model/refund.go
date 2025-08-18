package model

import (
	"time"
)

// RefundStatus 退款状态枚举
type RefundStatus string

const (
	RefundStatusPending   RefundStatus = "pending"
	RefundStatusProcessing RefundStatus = "processing"
	RefundStatusCompleted RefundStatus = "completed"
	RefundStatusFailed    RefundStatus = "failed"
)

// Refund 退款模型

type Refund struct {
	ID          int64        `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderID     int64        `gorm:"not null;index:idx_refunds_order_id" json:"order_id"`
	UserID      int64        `gorm:"not null;index:idx_refunds_user_id" json:"user_id"`
	Amount      float64      `gorm:"not null;type:decimal(10,2)" json:"amount"`
	Reason      string       `gorm:"not null;size:500" json:"reason"`
	Status      RefundStatus `gorm:"not null;default:'pending';index:idx_refunds_status" json:"status"`
	PaymentMethod string     `gorm:"not null;size:50" json:"payment_method"`
	TransactionID string     `gorm:"size:100;index:idx_refunds_transaction_id" json:"transaction_id"`
	CreatedAt   time.Time    `gorm:"not null" json:"created_at"`
	UpdatedAt   time.Time    `gorm:"not null" json:"updated_at"`
	CompletedAt *time.Time   `json:"completed_at"`
}

// TableName 设置表名
func (Refund) TableName() string {
	return "order_service_refunds"
}