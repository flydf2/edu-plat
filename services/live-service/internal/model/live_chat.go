package model

import (
	"time"

	"gorm.io/gorm"
)

// LiveChat 直播聊天消息模型
type LiveChat struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	RoomID      string         `json:"room_id" gorm:"index;size:64;not null;comment:直播间ID"`
	UserID      uint           `json:"user_id" gorm:"index;not null;comment:发送用户ID"`
	Username    string         `json:"username" gorm:"size:100;not null;comment:用户名"`
	Avatar      string         `json:"avatar" gorm:"size:500;comment:用户头像"`
	Message     string         `json:"message" gorm:"type:text;not null;comment:消息内容"`
	MessageType string         `json:"message_type" gorm:"size:20;default:text;comment:消息类型:text,emoji,gift,system"`
	GiftID      uint           `json:"gift_id" gorm:"default:0;comment:礼物ID"`
	GiftCount   int            `json:"gift_count" gorm:"default:0;comment:礼物数量"`
	IsDeleted   bool           `json:"is_deleted" gorm:"default:false;comment:是否删除"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	Room *LiveRoom `json:"room,omitempty" gorm:"foreignKey:RoomID;references:RoomID"`
	User *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// TableName 设置表名
func (LiveChat) TableName() string {
	return "live_service_chats"
}

// IsGift 检查是否为礼物消息
func (lc *LiveChat) IsGift() bool {
	return lc.MessageType == "gift"
}

// IsSystem 检查是否为系统消息
func (lc *LiveChat) IsSystem() bool {
	return lc.MessageType == "system"
}

// Delete 软删除消息
func (lc *LiveChat) Delete() {
	lc.IsDeleted = true
}
