package dto

import (
	"time"
)

// 交易类型枚举
type TransactionType string

const (
	TransactionTypePayment    TransactionType = "payment"    // 支付
	TransactionTypeRefund     TransactionType = "refund"     // 退款
	TransactionTypeDeposit    TransactionType = "deposit"    // 充值
	TransactionTypeWithdrawal TransactionType = "withdrawal" // 提现
)

// 交易状态枚举
type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"   // 待处理
	TransactionStatusCompleted TransactionStatus = "completed" // 已完成
	TransactionStatusFailed    TransactionStatus = "failed"    // 失败
	TransactionStatusCancelled TransactionStatus = "cancelled" // 已取消
)

// 支付方式枚举
type PaymentMethod string

const (
	PaymentMethodAlipay   PaymentMethod = "alipay"   // 支付宝
	PaymentMethodWechat   PaymentMethod = "wechat"   // 微信支付
	PaymentMethodBankCard PaymentMethod = "bank_card" // 银行卡
	PaymentMethodBalance  PaymentMethod = "balance"  // 余额支付
)

// CreateTransactionRequest 创建交易请求
type CreateTransactionRequest struct {
	TaskID      uint             `json:"task_id" binding:"required_if=Type payment"`
	Type        TransactionType  `json:"type" binding:"required,oneof=payment refund deposit withdrawal"`
	Amount      float64          `json:"amount" binding:"required,gt=0"`
	Description string           `json:"description" binding:"max=200"`
	Currency    string           `json:"currency" binding:"required,len=3"`
}

// TransactionQueryParams 交易查询参数
type TransactionQueryParams struct {
	Type        string              `form:"type"`
	Status      string              `form:"status"`
	TaskID      *uint               `form:"task_id"`
	StartDate   *time.Time          `form:"start_date"`
	EndDate     *time.Time          `form:"end_date"`
	Page        int                 `form:"page" default:"1"`
	PageSize    int                 `form:"page_size" default:"10"`
}

// TransactionResponse 交易响应
type TransactionResponse struct {
	ID          uint              `json:"id"`
	UserID      uint              `json:"user_id"`
	TaskID      *uint             `json:"task_id,omitempty"`
	Type        TransactionType   `json:"type"`
	Status      TransactionStatus `json:"status"`
	Amount      float64           `json:"amount"`
	Description string            `json:"description"`
	Currency    string            `json:"currency"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// TransactionListResponse 交易列表响应
type TransactionListResponse struct {
	List     []TransactionResponse `json:"list"`
	Total    int64                 `json:"total"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"page_size"`
}

// CreatePaymentRequest 创建支付请求
type CreatePaymentRequest struct {
	TransactionID uint          `json:"transaction_id" binding:"required"`
	Method        PaymentMethod `json:"method" binding:"required,oneof=alipay wechat bank_card balance"`
	ReturnURL     string        `json:"return_url"`
	CallbackURL   string        `json:"callback_url"`
}

// PaymentResponse 支付响应
type PaymentResponse struct {
	ID             uint            `json:"id"`
	TransactionID  uint            `json:"transaction_id"`
	UserID         uint            `json:"user_id"`
	Method         PaymentMethod   `json:"method"`
	Amount         float64         `json:"amount"`
	Status         TransactionStatus `json:"status"`
	PaymentURL     string          `json:"payment_url,omitempty"`
	PaymentReference string        `json:"payment_reference,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// RefundRequest 退款请求
type RefundRequest struct {
	TransactionID uint    `json:"transaction_id" binding:"required"`
	Amount        float64 `json:"amount" binding:"required,gt=0"`
	Reason        string  `json:"reason" binding:"required,min=5,max=200"`
}

// RefundResponse 退款响应
type RefundResponse struct {
	ID              uint            `json:"id"`
	OriginalPaymentID uint          `json:"original_payment_id"`
	TransactionID   uint            `json:"transaction_id"`
	UserID          uint            `json:"user_id"`
	Amount          float64         `json:"amount"`
	Status          TransactionStatus `json:"status"`
	Reason          string          `json:"reason"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// TransactionStatistics 交易统计数据
type TransactionStatistics struct {
	TotalAmount      float64 `json:"total_amount"`
	CompletedAmount  float64 `json:"completed_amount"`
	PendingAmount    float64 `json:"pending_amount"`
	FailedAmount     float64 `json:"failed_amount"`
	TotalCount       int64   `json:"total_count"`
	CompletedCount   int64   `json:"completed_count"`
	PendingCount     int64   `json:"pending_count"`
	FailedCount      int64   `json:"failed_count"`
}

// BalanceResponse 余额响应
type BalanceResponse struct {
	Balance     float64 `json:"balance"`
	Frozen      float64 `json:"frozen"`
	Available   float64 `json:"available"`
	LastUpdated time.Time `json:"last_updated"`
}