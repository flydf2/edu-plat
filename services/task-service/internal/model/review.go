package model

import (
	"time"
)

// Review 评价模型
type Review struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	TransactionID uint      `gorm:"not null;index" json:"transaction_id"`
	ReviewerID    uint      `gorm:"not null;index" json:"reviewer_id"`
	RevieweeID    uint      `gorm:"not null;index" json:"reviewee_id"`
	Rating        int       `gorm:"not null;check:rating >= 1 AND rating <= 5" json:"rating"`
	Comment       string    `gorm:"type:text" json:"comment"`
	Anonymous     bool      `gorm:"not null;default:false" json:"anonymous"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt     *time.Time `gorm:"index" json:"deleted_at,omitempty"`

	// 关联
	Transaction Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
	Reviewer    User      `gorm:"foreignKey:ReviewerID" json:"reviewer,omitempty"`
	Reviewee    User      `gorm:"foreignKey:RevieweeID" json:"reviewee,omitempty"`
}

// TableName 设置表名
func (Review) TableName() string {
	return "task_service_reviews"
}