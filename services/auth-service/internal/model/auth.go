package model

import (
	"time"

	"gorm.io/gorm"
)

// AuthToken 认证令牌模型
type AuthToken struct {
	ID        int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64          `gorm:"index:idx_user_id" json:"user_id"`
	TokenHash string         `gorm:"size:255;index:idx_token_hash" json:"token_hash"`
	TokenType string         `gorm:"type:enum('access','refresh')" json:"token_type"`
	ExpiresAt time.Time      `gorm:"index:idx_expires_at" json:"expires_at"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// LoginLog 登录日志模型
type LoginLog struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      int64     `gorm:"index:idx_user_id" json:"user_id"`
	Username    string    `gorm:"size:100" json:"username"`
	IPAddress   string    `gorm:"size:50" json:"ip_address"`
	UserAgent   string    `gorm:"size:255" json:"user_agent"`
	LoginTime   time.Time `json:"login_time"`
	LoginStatus bool      `json:"login_status"`
	Message     string    `gorm:"size:255" json:"message"`
}

// TableName 设置表名
func (AuthToken) TableName() string {
	return "auth_service_auth_tokens"
}

// TableName 设置表名
func (LoginLog) TableName() string {
	return "auth_service_login_logs"
}