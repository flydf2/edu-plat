package model

import (
	"time"

	"gorm.io/gorm"
)

// StreamRecord 推流记录模型
type StreamRecord struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	RoomID    string         `json:"room_id" gorm:"size:64;not null;comment:直播间ID"`
	UserID    uint64         `json:"user_id" gorm:"not null;comment:用户ID"`
	Action    string         `json:"action" gorm:"size:20;not null;comment:操作类型:start,stop,pause,resume"`
	Timestamp time.Time      `json:"timestamp" gorm:"not null;comment:操作时间"`
	Details   string         `json:"details" gorm:"type:text;comment:操作详情"`
	IPAddress string         `json:"ip_address" gorm:"size:45;comment:IP地址"`
	UserAgent string         `json:"user_agent" gorm:"size:500;comment:用户代理"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	Room *LiveRoom `json:"room,omitempty" gorm:"foreignKey:RoomID;references:RoomID"`
}

// TableName 设置表名
func (StreamRecord) TableName() string {
	return "live_service_stream_records"
}
