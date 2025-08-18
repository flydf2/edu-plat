package model

import (
	"time"
)

// PaymentStatus 支付状态枚举
type PaymentStatus string

const (
	PaymentStatusUnpaid    PaymentStatus = "unpaid"
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusRefunding PaymentStatus = "refunding"
	PaymentStatusRefunded  PaymentStatus = "refunded"
	PaymentStatusFailed    PaymentStatus = "failed"
)

// PaymentChannel 支付渠道枚举
type PaymentChannel string

const (
	PaymentChannelWechat  PaymentChannel = "wechat"
	PaymentChannelAlipay  PaymentChannel = "alipay"
	PaymentChannelCard    PaymentChannel = "card"
	PaymentChannelOffline PaymentChannel = "offline"
)

// Payment 支付模型
type Payment struct {
	ID             int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderID        int64          `gorm:"not null;index:idx_payments_order_id" json:"order_id"`
	UserID         int64          `gorm:"not null;index:idx_payments_user_id" json:"user_id"`
	Amount         float64        `gorm:"not null;type:decimal(10,2)" json:"amount"`
	Status         PaymentStatus  `gorm:"not null;default:'unpaid';index:idx_payments_status" json:"status"`
	Channel        PaymentChannel `gorm:"not null;index:idx_payments_channel" json:"channel"`
	TransactionID  string         `gorm:"size:100;uniqueIndex:idx_payments_transaction_id" json:"transaction_id"`
	ChannelTradeNo string         `gorm:"size:100" json:"channel_trade_no"`
	PaymentTime    *time.Time     `json:"payment_time"`
	RefundAmount   float64        `gorm:"type:decimal(10,2);default:0" json:"refund_amount"`
	CreatedAt      time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"not null" json:"updated_at"`
}

// TableName 设置表名
func (Payment) TableName() string {
	return "payment_service_payments"
}
