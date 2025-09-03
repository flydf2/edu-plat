package model

import (
	"time"

	"gorm.io/gorm"
)

// LiveViewer 直播观看记录模型
type LiveViewer struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	RoomID    string         `json:"room_id" gorm:"index;size:64;not null;comment:直播间ID"`
	UserID    uint           `json:"user_id" gorm:"index;not null;comment:观看用户ID"`
	JoinedAt  time.Time      `json:"joined_at" gorm:"not null;comment:加入时间"`
	LeftAt    *time.Time     `json:"left_at" gorm:"comment:离开时间"`
	Duration  int            `json:"duration" gorm:"default:0;comment:观看时长（秒）"`
	IsActive  bool           `json:"is_active" gorm:"default:true;comment:是否在线"`
	UserAgent string         `json:"user_agent" gorm:"size:500;comment:用户代理"`
	IP        string         `json:"ip" gorm:"size:45;comment:IP地址"`
	Platform  string         `json:"platform" gorm:"size:50;comment:平台：web,mobile,app"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	Room *LiveRoom `json:"room,omitempty" gorm:"foreignKey:RoomID;references:RoomID"`
	User *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// TableName 设置表名
func (LiveViewer) TableName() string {
	return "live_service_viewers"
}

// Leave 离开直播间
func (lv *LiveViewer) Leave() {
	now := time.Now()
	lv.LeftAt = &now
	lv.IsActive = false
	lv.Duration = int(now.Sub(lv.JoinedAt).Seconds())
}

// UpdateDuration 更新观看时长
func (lv *LiveViewer) UpdateDuration() {
	if lv.IsActive {
		lv.Duration = int(time.Since(lv.JoinedAt).Seconds())
	}
}
