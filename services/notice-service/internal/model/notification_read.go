package model

import (
	"time"

	"gorm.io/gorm"
)

// NotificationRead 通知读取状态模型
type NotificationRead struct {
	ID             uint           `gorm:"primarykey" json:"id"`
	UserID         uint           `gorm:"index:idx_user_id;not null" json:"user_id"`                 // 用户ID
	NotificationID uint           `gorm:"index:idx_notification_id;not null" json:"notification_id"` // 通知ID
	IsRead         bool           `gorm:"index:idx_is_read;default:false" json:"is_read"`            // 是否已读：false-未读，true-已读
	ReadAt         *time.Time     `gorm:"index:idx_read_at" json:"read_at,omitempty"`                // 读取时间
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 设置表名
func (nr *NotificationRead) TableName() string {
	return "notice_service_notification_reads"
}

// BeforeUpdate GORM钩子：更新已读状态时自动设置读取时间
func (nr *NotificationRead) BeforeUpdate(tx *gorm.DB) error {
	if nr.IsRead && nr.ReadAt == nil {
		now := time.Now()
		nr.ReadAt = &now
	}
	return nil
}
