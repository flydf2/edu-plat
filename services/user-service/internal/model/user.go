package model

import (
	"time"
)

// User 用户模型

type User struct {
	ID           int64     `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:50;unique;not null" json:"username"`
	Email        string    `gorm:"size:100;unique;not null" json:"email"`
	Phone        string    `gorm:"size:20;unique" json:"phone"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"` // 不输出到JSON
	RealName     string    `gorm:"size:50" json:"real_name"`
	AvatarURL    string    `gorm:"size:255" json:"avatar_url"`
	Gender       int       `gorm:"comment:'性别：1男，2女'" json:"gender"`
	BirthDate    *time.Time `gorm:"default:null" json:"birth_date,omitempty"`
	Role         string    `gorm:"size:20;not null;default:'student'" json:"role"`
	Status       string    `gorm:"size:20;not null;default:'active'" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName 设置表名
func (User) TableName() string {
	return "user_service_users"
}