package entity

import (
	"time"
)

// Session 会话实体
type Session struct {
	ID        string    `gorm:"type:varchar(36);primaryKey" json:"id"`
	CreatedAt time.Time `gorm:"type:datetime" json:"created_at"`
	UpdatedAt time.Time `gorm:"type:datetime" json:"updated_at"`
}

// TableName 指定表名
func (Session) TableName() string {
	return "sessions"
}

// Message 对话消息实体
type Message struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	SessionID     string    `gorm:"type:varchar(36);index" json:"session_id"`
	Role          string    `gorm:"type:varchar(20)" json:"role"` // user 或 assistant
	Content       string    `gorm:"type:text" json:"content"`
	Prompt        string    `gorm:"type:text" json:"prompt"`                 // 发送给AI的完整提示词
	Model         string    `gorm:"type:varchar(100)" json:"model"`          // 使用的AI模型
	ServerAddress string    `gorm:"type:varchar(255)" json:"server_address"` // AI服务器地址
	ResponseTime  int       `gorm:"type:int" json:"response_time"`           // AI响应时间（毫秒）
	CreatedAt     time.Time `gorm:"type:datetime" json:"created_at"`
}

// TableName 指定表名
func (Message) TableName() string {
	return "messages"
}
