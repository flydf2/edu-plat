package model

import (
	"time"
)

// Transaction 交易模型
type Transaction struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	TaskID            uint      `gorm:"not null;index" json:"task_id"`
	TeacherID         uint      `gorm:"not null;index" json:"teacher_id"`
	StudentID         uint      `gorm:"not null;index" json:"student_id"`
	Status            string    `gorm:"type:varchar(20);not null;default:'confirmed'" json:"status"`
	InterviewRequired bool      `gorm:"not null;default:false" json:"interview_required"`
	InterviewID       *uint     `gorm:"index" json:"interview_id,omitempty"`
	ScheduleStart     time.Time `gorm:"not null" json:"schedule_start"`
	ScheduleEnd       time.Time `gorm:"not null" json:"schedule_end"`
	LocationAddress   string    `gorm:"type:varchar(255)" json:"location_address"`
	LocationLatitude  float64   `gorm:"type:decimal(10,8)" json:"location_latitude"`
	LocationLongitude float64   `gorm:"type:decimal(11,8)" json:"location_longitude"`
	PriceAmount       float64   `gorm:"type:decimal(10,2);not null" json:"price_amount"`
	PaymentStatus     string    `gorm:"type:varchar(20);not null;default:'pending'" json:"payment_status"`
	VerificationCode  string    `gorm:"type:varchar(10);unique" json:"verification_code"`
	Notes             string    `gorm:"type:text" json:"notes"`
	CancellationNote  string    `gorm:"type:text" json:"cancellation_note"`
	CancellationFee   float64   `gorm:"type:decimal(10,2);default:0" json:"cancellation_fee"`
	CreatedAt         time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt         *time.Time `gorm:"index" json:"deleted_at,omitempty"`

	// 关联
	Task      Task       `gorm:"foreignKey:TaskID" json:"task,omitempty"`
	Teacher   User       `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
	Student   User       `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Interview *Interview `gorm:"foreignKey:InterviewID" json:"interview,omitempty"`
	Payments  []Payment  `gorm:"foreignKey:TransactionID" json:"payments,omitempty"`
	Reviews   []Review   `gorm:"foreignKey:TransactionID" json:"reviews,omitempty"`
}

// TableName 设置表名
func (Transaction) TableName() string {
	return "task_service_transactions"
}