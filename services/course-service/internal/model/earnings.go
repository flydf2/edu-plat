package model

import (
	"time"
)

// EarningsStatus 收入状态枚举
type EarningsStatus string

const (
	EarningsStatusConfirmed EarningsStatus = "confirmed" // 已确认
	EarningsStatusPending   EarningsStatus = "pending"   // 待确认
)

// WithdrawalStatus 提现状态枚举
type WithdrawalStatus string

const (
	WithdrawalStatusPending    WithdrawalStatus = "pending"    // 待处理
	WithdrawalStatusProcessing WithdrawalStatus = "processing" // 处理中
	WithdrawalStatusCompleted  WithdrawalStatus = "completed"  // 已完成
	WithdrawalStatusFailed     WithdrawalStatus = "failed"     // 失败
	WithdrawalStatusCancelled  WithdrawalStatus = "cancelled"  // 已取消
)

// WithdrawalMethod 提现方式枚举
type WithdrawalMethod string

const (
	WithdrawalMethodBank   WithdrawalMethod = "bank"   // 银行转账
	WithdrawalMethodAlipay WithdrawalMethod = "alipay" // 支付宝
	WithdrawalMethodWechat WithdrawalMethod = "wechat" // 微信
)

// EarningsOverview 收入概览数据模型
type EarningsOverview struct {
	TotalRevenue       float64 `json:"total_revenue"`       // 总收入
	AvailableBalance   float64 `json:"available_balance"`   // 可用余额
	TotalWithdrawals   float64 `json:"total_withdrawals"`   // 累计提现
	PendingWithdrawals float64 `json:"pending_withdrawals"` // 待处理提现
}

// CourseRanking 课程收入排行数据模型
type CourseRanking struct {
	CourseID     int64   `json:"course_id"`
	CourseName   string  `json:"course_name"`
	Revenue      float64 `json:"revenue"`
	StudentCount int     `json:"student_count"`
	Rank         int     `json:"rank"`
}

// EarningsDetail 收入明细数据模型
type EarningsDetail struct {
	ID         int64          `json:"id"`
	CourseID   int64          `json:"course_id"`
	CourseName string         `json:"course_name"`
	OrderID    int64          `json:"order_id"`
	Amount     float64        `json:"amount"`
	Status     EarningsStatus `json:"status"`
	SourceType string         `json:"source_type"`
	CreatedAt  time.Time      `json:"created_at"`
}

// EarningsTrend 收入趋势数据模型
type EarningsTrend struct {
	Date       string  `json:"date"`
	Revenue    float64 `json:"revenue"`
	Withdrawal float64 `json:"withdrawal"`
	Balance    float64 `json:"balance"`
}

// WithdrawalRequest 提现请求模型
type WithdrawalRequest struct {
	Amount      float64          `json:"amount" binding:"required,gt=0"`
	Method      WithdrawalMethod `json:"method" binding:"required"`
	AccountInfo string           `json:"account_info" binding:"required"`
	Remark      string           `json:"remark"`
}

// WithdrawalHistory 提现历史记录模型
type WithdrawalHistory struct {
	ID            int64            `json:"id"`
	Amount        float64          `json:"amount"`
	Method        WithdrawalMethod `json:"method"`
	Status        WithdrawalStatus `json:"status"`
	AccountInfo   string           `json:"account_info"`
	Remark        string           `json:"remark"`
	FailureReason string           `json:"failure_reason"`
	CreatedAt     time.Time        `json:"created_at"`
	ProcessedAt   *time.Time       `json:"processed_at"`
}

// EarningsReport 收入报告模型
type EarningsReport struct {
	ReportID         string              `json:"report_id"`
	TeacherID        int64               `json:"teacher_id"`
	PeriodStart      time.Time           `json:"period_start"`
	PeriodEnd        time.Time           `json:"period_end"`
	TotalRevenue     float64             `json:"total_revenue"`
	TotalWithdrawals float64             `json:"total_withdrawals"`
	FinalBalance     float64             `json:"final_balance"`
	Details          []EarningsDetail    `json:"details"`
	Withdrawals      []WithdrawalHistory `json:"withdrawals"`
	GeneratedAt      time.Time           `json:"generated_at"`
}

// TeacherEarnings 教师收入记录表

type TeacherEarnings struct {
	ID          int64          `gorm:"column:id;primaryKey;autoIncrement"`
	TeacherID   int64          `gorm:"column:teacher_id;not null;index:idx_teacher_id"`
	CourseID    int64          `gorm:"column:course_id;index:idx_course_id"`
	OrderID     int64          `gorm:"column:order_id;index:idx_order_id"`
	Amount      float64        `gorm:"column:amount;not null;type:decimal(10,2)"`
	Status      EarningsStatus `gorm:"column:status;not null;index:idx_status"`
	SourceType  string         `gorm:"column:source_type"` // course, live, consultation, etc.
	ConfirmedAt *time.Time     `gorm:"column:confirmed_at"`
	CreatedAt   time.Time      `gorm:"column:created_at;index:idx_created_at"`
	UpdatedAt   time.Time      `gorm:"column:updated_at"`
}

// TeacherWithdrawals 教师提现记录表
type TeacherWithdrawals struct {
	ID            int64            `gorm:"column:id;primaryKey;autoIncrement"`
	TeacherID     int64            `gorm:"column:teacher_id;not null;index:idx_teacher_id"`
	Amount        float64          `gorm:"column:amount;not null;type:decimal(10,2)"`
	Method        WithdrawalMethod `gorm:"column:method;not null"`                         // bank, alipay, wechat
	Status        WithdrawalStatus `gorm:"column:status;default:pending;index:idx_status"` // pending, processing, completed, failed, cancelled
	AccountInfo   string           `gorm:"column:account_info;type:text"`
	Remark        string           `gorm:"column:remark;type:text"`
	ProcessedAt   *time.Time       `gorm:"column:processed_at"`
	FailureReason string           `gorm:"column:failure_reason;type:text"`
	CreatedAt     time.Time        `gorm:"column:created_at;index:idx_created_at"`
	UpdatedAt     time.Time        `gorm:"column:updated_at"`
}

// TeacherEarningsStats 教师收入统计表
type TeacherEarningsStats struct {
	ID              int64     `gorm:"column:id;primaryKey;autoIncrement"`
	TeacherID       int64     `gorm:"column:teacher_id;not null;index:idx_teacher_id"`
	StatDate        time.Time `gorm:"column:stat_date;not null;index:idx_stat_date"`
	DailyRevenue    float64   `gorm:"column:daily_revenue;default:0;type:decimal(10,2)"`
	DailyOrders     int       `gorm:"column:daily_orders;default:0"`
	DailyStudents   int       `gorm:"column:daily_students;default:0"`
	MonthlyRevenue  float64   `gorm:"column:monthly_revenue;default:0;type:decimal(10,2)"`
	MonthlyOrders   int       `gorm:"column:monthly_orders;default:0"`
	MonthlyStudents int       `gorm:"column:monthly_students;default:0"`
	CreatedAt       time.Time `gorm:"column:created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at"`
}

// TableName 设置表名
func (e *TeacherEarnings) TableName() string {
	return "teacher_earnings"
}

func (w *TeacherWithdrawals) TableName() string {
	return "teacher_withdrawals"
}

func (s *TeacherEarningsStats) TableName() string {
	return "teacher_earnings_stats"
}
