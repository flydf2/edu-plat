package model

import (
	"time"
)

// LiveRoomStreamInfo 房间推流信息表
type LiveRoomStreamInfo struct {
	ID         uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	RoomID     string     `gorm:"type:varchar(64);not null;uniqueIndex:uk_room_stream,priority:1" json:"room_id"`
	StreamKey  string     `gorm:"type:varchar(64);not null;uniqueIndex:uk_room_stream,priority:2" json:"stream_key"`
	Codec      string     `gorm:"type:varchar(20)" json:"codec"`                   // 视频编解码器
	Width      int        `gorm:"type:int" json:"width"`                           // 视频宽度
	Height     int        `gorm:"type:int" json:"height"`                          // 视频高度
	FPS        float64    `gorm:"type:decimal(5,2)" json:"fps"`                    // 帧率
	Bitrate    int        `gorm:"type:int" json:"bitrate"`                         // 码率
	StartTime  *time.Time `gorm:"type:datetime(3)" json:"start_time"`              // 推流开始时间
	LastUpdate *time.Time `gorm:"type:datetime(3)" json:"last_update"`             // 最后更新时间
	FrameCount int64      `gorm:"type:bigint;default:0" json:"frame_count"`        // 帧数统计
	Status     string     `gorm:"type:varchar(20);default:'active'" json:"status"` // 推流状态
	CreatedAt  time.Time  `gorm:"type:datetime(3);not null;default:CURRENT_TIMESTAMP(3)" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"type:datetime(3);not null;default:CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)" json:"updated_at"`
	DeletedAt  *time.Time `gorm:"type:datetime(3);index" json:"deleted_at,omitempty"`
}

// TableName 返回表名
func (LiveRoomStreamInfo) TableName() string {
	return "live_service_room_stream_info"
}

// LiveRoomStreamFormat 房间推流格式扩展表
type LiveRoomStreamFormat struct {
	ID           uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	RoomID       string     `gorm:"type:varchar(64);not null;uniqueIndex:uk_room_stream_format,priority:1" json:"room_id"`
	StreamKey    string     `gorm:"type:varchar(64);not null;uniqueIndex:uk_room_stream_format,priority:2" json:"stream_key"`
	VideoCodec   string     `gorm:"type:varchar(20)" json:"video_codec"` // 视频编解码器
	AudioCodec   string     `gorm:"type:varchar(20)" json:"audio_codec"` // 音频编解码器
	VideoBitrate int        `gorm:"type:int" json:"video_bitrate"`       // 视频码率
	AudioBitrate int        `gorm:"type:int" json:"audio_bitrate"`       // 音频码率
	VideoWidth   int        `gorm:"type:int" json:"video_width"`         // 视频宽度
	VideoHeight  int        `gorm:"type:int" json:"video_height"`        // 视频高度
	FrameRate    float64    `gorm:"type:decimal(5,2)" json:"frame_rate"` // 帧率
	SampleRate   int        `gorm:"type:int" json:"sample_rate"`         // 音频采样率
	Channels     int        `gorm:"type:int" json:"channels"`            // 音频声道数
	Container    string     `gorm:"type:varchar(20)" json:"container"`   // 容器格式
	ReportedAt   int64      `gorm:"type:bigint" json:"reported_at"`      // 报告时间戳
	CreatedAt    time.Time  `gorm:"type:datetime(3);not null;default:CURRENT_TIMESTAMP(3)" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"type:datetime(3);not null;default:CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)" json:"updated_at"`
	DeletedAt    *time.Time `gorm:"type:datetime(3);index" json:"deleted_at,omitempty"`
}

// TableName 返回表名
func (LiveRoomStreamFormat) TableName() string {
	return "live_service_room_stream_format"
}

// StreamFormat 推流格式信息（用于WebSocket消息）
type StreamFormat struct {
	StreamKey    string  `json:"stream_key"`
	VideoCodec   string  `json:"video_codec"`
	AudioCodec   string  `json:"audio_codec"`
	VideoBitrate int     `json:"video_bitrate"`
	AudioBitrate int     `json:"audio_bitrate"`
	VideoWidth   int     `json:"video_width"`
	VideoHeight  int     `json:"video_height"`
	FrameRate    float64 `json:"frame_rate"`
	SampleRate   int     `json:"sample_rate"`
	Channels     int     `json:"channels"`
	Container    string  `json:"container"`
	ReportedAt   int64   `json:"reported_at"`
}

// ToLiveRoomStreamInfo 转换为LiveRoomStreamInfo
func (sf *StreamFormat) ToLiveRoomStreamInfo(roomID string) *LiveRoomStreamInfo {
	now := time.Now()
	return &LiveRoomStreamInfo{
		RoomID:     roomID,
		StreamKey:  sf.StreamKey,
		Codec:      sf.VideoCodec,
		Width:      sf.VideoWidth,
		Height:     sf.VideoHeight,
		FPS:        sf.FrameRate,
		Bitrate:    sf.VideoBitrate,
		StartTime:  &now,
		LastUpdate: &now,
		FrameCount: 0,
		Status:     "active",
	}
}

// ToLiveRoomStreamFormat 转换为LiveRoomStreamFormat
func (sf *StreamFormat) ToLiveRoomStreamFormat(roomID string) *LiveRoomStreamFormat {
	return &LiveRoomStreamFormat{
		RoomID:       roomID,
		StreamKey:    sf.StreamKey,
		VideoCodec:   sf.VideoCodec,
		AudioCodec:   sf.AudioCodec,
		VideoBitrate: sf.VideoBitrate,
		AudioBitrate: sf.AudioBitrate,
		VideoWidth:   sf.VideoWidth,
		VideoHeight:  sf.VideoHeight,
		FrameRate:    sf.FrameRate,
		SampleRate:   sf.SampleRate,
		Channels:     sf.Channels,
		Container:    sf.Container,
		ReportedAt:   sf.ReportedAt,
	}
}
