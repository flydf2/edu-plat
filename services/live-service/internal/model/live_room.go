package model

import (
	"time"

	"gorm.io/gorm"
)

// LiveRoomStatus 直播间状态常量
const (
	LiveRoomStatusIdle   = "created"
	LiveRoomStatusLive   = "live"
	LiveRoomStatusPaused = "paused"
	LiveRoomStatusEnded  = "ended"
)

// LiveRoom 直播间模型
type LiveRoom struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	RoomID      string         `json:"room_id" gorm:"uniqueIndex;size:64;not null;comment:直播间唯一标识"`
	UserID      uint           `json:"user_id" gorm:"index;not null;comment:主播用户ID"`
	Title       string         `json:"title" gorm:"size:255;not null;comment:直播间标题"`
	Description string         `json:"description" gorm:"type:text;comment:直播间描述"`
	CoverImage  string         `json:"cover_image" gorm:"size:500;comment:封面图片URL"`
	Category    string         `json:"category" gorm:"size:50;comment:直播分类"`
	Tags        string         `json:"tags" gorm:"size:500;comment:标签，逗号分隔"`
	Status      string         `json:"status" gorm:"size:20;default:created;comment:状态:created,live,paused,ended"`
	StreamKey   string         `json:"stream_key" gorm:"size:64;comment:推流密钥"`
	StreamURL   string         `json:"stream_url" gorm:"size:500;comment:推流地址"`
	PlayURL     string         `json:"play_url" gorm:"size:500;comment:播放地址"`
	HLSPlayURL  string         `json:"hls_play_url" gorm:"size:500;comment:HLS播放地址"`
	RecordURL   string         `json:"record_url" gorm:"size:500;comment:录制文件地址"`
	ViewerCount int            `json:"viewer_count" gorm:"default:0;comment:观看人数"`
	LikeCount   int            `json:"like_count" gorm:"default:0;comment:点赞数"`
	ShareCount  int            `json:"share_count" gorm:"default:0;comment:分享数"`
	Duration    int            `json:"duration" gorm:"default:0;comment:直播时长（秒）"`
	MaxViewers  int            `json:"max_viewers" gorm:"default:0;comment:最大同时观看人数"`
	IsRecording bool           `json:"is_recording" gorm:"default:false;comment:是否录制"`
	IsPublic    bool           `json:"is_public" gorm:"default:true;comment:是否公开"`
	StartedAt   *time.Time     `json:"started_at" gorm:"comment:开始时间"`
	EndedAt     *time.Time     `json:"ended_at" gorm:"comment:结束时间"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	User *User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// TableName 设置表名
func (LiveRoom) TableName() string {
	return "live_service_rooms"
}

// IsLive 检查是否正在直播
func (lr *LiveRoom) IsLive() bool {
	return lr.Status == "live"
}

// CanStart 检查是否可以开始直播
func (lr *LiveRoom) CanStart() bool {
	return lr.Status == "created" || lr.Status == "paused"
}

// CanEnd 检查是否可以结束直播
func (lr *LiveRoom) CanEnd() bool {
	return lr.Status == "live" || lr.Status == "paused"
}

// Start 开始直播
func (lr *LiveRoom) Start() {
	lr.Status = "live"
	now := time.Now()
	lr.StartedAt = &now
}

// Pause 暂停直播
func (lr *LiveRoom) Pause() {
	lr.Status = "paused"
}

// End 结束直播
func (lr *LiveRoom) End() {
	lr.Status = "ended"
	now := time.Now()
	lr.EndedAt = &now
	if lr.StartedAt != nil {
		lr.Duration = int(now.Sub(*lr.StartedAt).Seconds())
	}
}

// AddViewer 增加观看人数
func (lr *LiveRoom) AddViewer() {
	lr.ViewerCount++
	if lr.ViewerCount > lr.MaxViewers {
		lr.MaxViewers = lr.ViewerCount
	}
}

// RemoveViewer 减少观看人数
func (lr *LiveRoom) RemoveViewer() {
	if lr.ViewerCount > 0 {
		lr.ViewerCount--
	}
}

// AddLike 增加点赞数
func (lr *LiveRoom) AddLike() {
	lr.LikeCount++
}

// AddShare 增加分享数
func (lr *LiveRoom) AddShare() {
	lr.ShareCount++
}
