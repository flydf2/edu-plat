package model

import (
	"time"

	"gorm.io/gorm"
)

// Blacklist 黑名单模型
type Blacklist struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	UserID    uint           `gorm:"index:idx_user_block" json:"user_id"`     // 黑名单所有者ID
	BlockedID uint           `gorm:"index:idx_user_block" json:"blocked_id"` // 被拉黑的用户ID
	Reason    string         `gorm:"size:255" json:"reason"`                 // 拉黑原因
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// 关联关系
	User    User `gorm:"foreignKey:UserID" json:"user"`
	BlockedUser User `gorm:"foreignKey:BlockedID" json:"blocked_user"`
}

// TableName 设置表名
func (b *Blacklist) TableName() string {
	return "blacklists"
}