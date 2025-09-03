package model

import (
	"time"
)

// Comment 评论模型
type Comment struct {
	ID        int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	CourseID  int64      `gorm:"index:idx_course_id" json:"course_id"`
	UserID    int64      `gorm:"index:idx_user_id" json:"user_id"`
	Content   string     `gorm:"type:text" json:"content"`
	Rating    float64    `gorm:"type:decimal(3,2);not null" json:"rating"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt *time.Time `gorm:"index:idx_deleted_at" json:"deleted_at,omitempty"`
}

// TableName 设置表名
func (Comment) TableName() string {
	return "course_service_comments"
}
