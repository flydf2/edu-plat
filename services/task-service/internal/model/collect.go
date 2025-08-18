package model

import (
	"time"

	"gorm.io/gorm"
)

// Collect 收藏模型
type Collect struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	UserID      uint           `gorm:"index:idx_user_content" json:"user_id"`              // 用户ID
	ContentID   uint           `gorm:"index:idx_user_content" json:"content_id"`           // 内容ID
	ContentType string         `gorm:"size:50;index:idx_user_content" json:"content_type"` // 内容类型: course, article, video
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 设置表名
func (c *Collect) TableName() string {
	return "task_service_collects"
}
