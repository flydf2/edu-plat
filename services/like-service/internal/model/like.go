package model

import (
	"time"

	"gorm.io/gorm"
)

// Like 点赞模型
type Like struct {
	ID         uint           `gorm:"primarykey" json:"id"`
	UserID     uint           `gorm:"index:idx_user_id" json:"user_id"`                 // 点赞用户ID
	TargetID   uint           `gorm:"index:idx_target_id" json:"target_id"`             // 点赞目标ID
	TargetType string         `gorm:"size:20;index:idx_target_type" json:"target_type"` // 点赞目标类型: comment, article, course
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 设置表名
func (l *Like) TableName() string {
	return "like_service_likes"
}
