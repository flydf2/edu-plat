package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型（简化版，用于关联）
type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Username  string         `json:"username" gorm:"uniqueIndex;size:50;not null"`
	Nickname  string         `json:"nickname" gorm:"size:100"`
	Avatar    string         `json:"avatar" gorm:"size:500"`
	UserType  string         `json:"user_type" gorm:"size:20;default:student;comment:用户类型:student,teacher,admin"`
	Status    string         `json:"status" gorm:"size:20;default:active;comment:状态:active,inactive,banned"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName 设置表名
func (User) TableName() string {
	return "live_service_users"
}

// IsActive 检查用户是否激活
func (u *User) IsActive() bool {
	return u.Status == "active"
}

// IsBanned 检查用户是否被禁用
func (u *User) IsBanned() bool {
	return u.Status == "banned"
}

// CanLive 检查用户是否可以开播
func (u *User) CanLive() bool {
	return u.IsActive() && (u.UserType == "teacher" || u.UserType == "admin")
}
