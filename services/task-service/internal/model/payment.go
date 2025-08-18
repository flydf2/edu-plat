package model

import (
	"time"
)

// Payment 支付记录模型
type Payment struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	TransactionID uint      `gorm:"not null;index" json:"transaction_id"`
	UserID        uint      `gorm:"not null;index" json:"user_id"`
	Amount        float64   `gorm:"type:decimal(10,2);not null" json:"amount"`
	Type          string    `gorm:"type:varchar(20);not null" json:"type"` // payment, refund
	Status        string    `gorm:"type:varchar(20);not null;default:'pending'" json:"status"`
	PaymentMethod string    `gorm:"type:varchar(50)" json:"payment_method"`
	PaymentID     string    `gorm:"type:varchar(100)" json:"payment_id"`
	Notes         string    `gorm:"type:text" json:"notes"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt     *time.Time `gorm:"index" json:"deleted_at,omitempty"`

	// 关联
	Transaction Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
	User        User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName 设置表名
func (Payment) TableName() string {
	return "task_service_payments"
}