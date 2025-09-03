package model

import (
	"time"

	"gorm.io/gorm"
)

// LiveInteractionType 互动类型
type LiveInteractionType string

const (
	InteractionTypeLike    LiveInteractionType = "like"    // 点赞
	InteractionTypeComment LiveInteractionType = "comment" // 评论
	InteractionTypeGift    LiveInteractionType = "gift"    // 礼物
	InteractionTypeShare   LiveInteractionType = "share"   // 分享
	InteractionTypeFollow  LiveInteractionType = "follow"  // 关注
)

// LiveInteraction 直播互动模型
type LiveInteraction struct {
	ID          uint64              `gorm:"primarykey" json:"id"`
	RoomID      string              `gorm:"not null;index" json:"room_id"`     // 直播间ID
	UserID      uint64              `gorm:"not null;index" json:"user_id"`     // 用户ID
	Type        LiveInteractionType `gorm:"not null;size:20" json:"type"`      // 互动类型
	Content     string              `gorm:"type:text" json:"content"`          // 内容(评论内容、礼物信息等)
	Value       int64               `gorm:"default:0" json:"value"`            // 数值(礼物价值、点赞数等)
	TargetID    string              `gorm:"size:64" json:"target_id"`          // 目标ID(回复的评论ID等)
	Metadata    string              `gorm:"type:json" json:"metadata"`         // 元数据(JSON格式)
	IsVisible   bool                `gorm:"default:true" json:"is_visible"`    // 是否可见
	IsProcessed bool                `gorm:"default:false" json:"is_processed"` // 是否已处理
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
	DeletedAt   gorm.DeletedAt      `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 设置表名
func (LiveInteraction) TableName() string {
	return "live_service_live_interactions"
}
