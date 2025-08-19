package model

import (
	"time"
)

// CheckinRecord 签到记录模型
type CheckinRecord struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	TransactionID uint      `gorm:"not null;index" json:"transaction_id"`
	UserID        uint      `gorm:"not null;index" json:"user_id"`
	UserType      string    `gorm:"type:varchar(20);not null" json:"user_type"` // teacher, student
	CheckinTime   time.Time `gorm:"not null" json:"checkin_time"`
	Latitude      float64   `gorm:"type:decimal(10,8);not null" json:"latitude"`
	Longitude     float64   `gorm:"type:decimal(11,8);not null" json:"longitude"`
	Status        string    `gorm:"type:varchar(20);not null;default:'success'" json:"status"`
	Notes         string    `gorm:"type:text" json:"notes"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt     *time.Time `gorm:"index" json:"deleted_at,omitempty"`

	// 关联
	Transaction Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
	User        User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName 设置表名
func (CheckinRecord) TableName() string {
	return "task_service_checkin_records"
}