package model

import (
	"time"

	"gorm.io/gorm"
)

// Follow 关注模型
type Follow struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	UserID    uint           `gorm:"not null;index:idx_user_follow" json:"user_id"`
	FollowID  uint           `gorm:"not null;index:idx_user_follow" json:"follow_id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 设置表名
func (Follow) TableName() string {
	return "relation_service_follows"
}