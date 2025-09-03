package model

import (
	"time"

	"gorm.io/gorm"
)

// LiveStats 直播统计模型
type LiveStats struct {
	ID             uint           `json:"id" gorm:"primaryKey"`
	RoomID         string         `json:"room_id" gorm:"uniqueIndex;size:64;not null;comment:直播间ID"`
	UserID         uint           `json:"user_id" gorm:"index;not null;comment:主播用户ID"`
	Date           time.Time      `json:"date" gorm:"index;not null;comment:统计日期"`
	TotalViewers   int            `json:"total_viewers" gorm:"default:0;comment:总观看人数"`
	MaxViewers     int            `json:"max_viewers" gorm:"default:0;comment:最大同时观看人数"`
	AverageViewers int            `json:"average_viewers" gorm:"default:0;comment:平均观看人数"`
	Duration       int            `json:"duration" gorm:"default:0;comment:直播时长（秒）"`
	LikeCount      int            `json:"like_count" gorm:"default:0;comment:点赞数"`
	ShareCount     int            `json:"share_count" gorm:"default:0;comment:分享数"`
	CommentCount   int            `json:"comment_count" gorm:"default:0;comment:评论数"`
	GiftCount      int            `json:"gift_count" gorm:"default:0;comment:礼物数"`
	GiftValue      float64        `json:"gift_value" gorm:"type:decimal(10,2);default:0;comment:礼物价值"`
	NewFollowers   int            `json:"new_followers" gorm:"default:0;comment:新增关注数"`
	Revenue        float64        `json:"revenue" gorm:"type:decimal(10,2);default:0;comment:收益"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	Room *LiveRoom `json:"room,omitempty" gorm:"foreignKey:RoomID;references:RoomID"`
	User *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// TableName 设置表名
func (LiveStats) TableName() string {
	return "live_service_stats"
}

// AddViewer 增加观看人数统计
func (ls *LiveStats) AddViewer(currentViewers int) {
	ls.TotalViewers++
	if currentViewers > ls.MaxViewers {
		ls.MaxViewers = currentViewers
	}
}

// UpdateAverage 更新平均观看人数
func (ls *LiveStats) UpdateAverage(totalDuration int) {
	if totalDuration > 0 {
		ls.AverageViewers = ls.TotalViewers / (totalDuration / 60) // 每分钟平均观看人数
	}
}

// AddInteraction 增加互动统计
func (ls *LiveStats) AddInteraction(interactionType string, count int, value float64) {
	switch interactionType {
	case "like":
		ls.LikeCount += count
	case "share":
		ls.ShareCount += count
	case "comment":
		ls.CommentCount += count
	case "gift":
		ls.GiftCount += count
		ls.GiftValue += value
	case "follow":
		ls.NewFollowers += count
	}
}
