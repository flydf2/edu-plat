package model

import (
	"time"

	"gorm.io/gorm"
)

// NotificationType 通知类型
type NotificationType string

const (
	NotificationTypeSystem   NotificationType = "system"
	NotificationTypeActivity NotificationType = "activity"
	NotificationTypeCourse   NotificationType = "course"
	NotificationTypeComment  NotificationType = "comment"
	NotificationTypeLike     NotificationType = "like"
	NotificationTypenotice   NotificationType = "notice"
)

// Notification 通知模型
type Notification struct {
	ID           uint             `gorm:"primarykey" json:"id"`
	UserID       uint             `gorm:"index:idx_user_id" json:"user_id"`                         // 发送消息的用户ID
	TargetUserID uint             `gorm:"index:idx_target_user_id;default:0" json:"target_user_id"` // 接收人ID，0表示所有人可见
	Title        string           `gorm:"size:255;not null" json:"title"`                           // 通知标题
	Content      string           `gorm:"type:text;not null" json:"content"`                        // 通知内容
	Type         NotificationType `gorm:"size:20;not null" json:"type"`                             // 通知类型
	TargetID     uint             `gorm:"index:idx_target" json:"target_id"`                        // 相关目标ID
	TargetType   string           `gorm:"size:50;index:idx_target" json:"target_type"`              // 目标类型
	IsRead       bool             `gorm:"default:false;index:idx_is_read" json:"is_read"`           // 是否已读（仅对用户专属通知有效）
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
	DeletedAt    gorm.DeletedAt   `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 设置表名
func (n *Notification) TableName() string {
	return "notice_service_notifications"
}

// IsGlobalNotification 判断是否为全局通知
func (n *Notification) IsGlobalNotification() bool {
	return n.TargetUserID == 0
}

// IsUserSpecificNotification 判断是否为用户专属通知
func (n *Notification) IsUserSpecificNotification() bool {
	return n.TargetUserID != 0
}
