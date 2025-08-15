package model

import (
	"time"

	"gorm.io/gorm"
)

// Follow 关注关系模型
type Follow struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	UserID    uint           `gorm:"index:idx_user_follow" json:"user_id"`     // 关注者ID
	FollowID  uint           `gorm:"index:idx_user_follow" json:"follow_id"`   // 被关注者ID
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// 关联关系
	User    User `gorm:"foreignKey:UserID" json:"user"`
	Followee User `gorm:"foreignKey:FollowID" json:"followee"`
}

// TableName 设置表名
func (f *Follow) TableName() string {
	return "follows"
}