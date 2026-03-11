package models

import (
	"time"
)

// RedisStreamFrame Redis Stream中的帧数据结构（只存储视频二进制流）
type RedisStreamFrame struct {
	FrameID   string    `json:"frame_id"`
	Timestamp time.Time `json:"timestamp"`
	Data      []byte    `json:"data"`
	Type      string    `json:"type"` // video, audio, metadata
}

// LiveRoomStreamFormat 直播间流格式信息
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

// VideoFrame 视频帧数据结构
type VideoFrame struct {
	FrameID   string    `json:"frame_id"`
	Timestamp time.Time `json:"timestamp"`
	Data      []byte    `json:"data"`
	Type      string    `json:"type"` // video, audio, metadata
	Codec     string    `json:"codec,omitempty"`
	Width     int       `json:"width,omitempty"`
	Height    int       `json:"height,omitempty"`
	Bitrate   int       `json:"bitrate,omitempty"`
}

// StreamInfo 视频流信息
type StreamInfo struct {
	StreamKey  string    `json:"stream_key"`
	RoomID     string    `json:"room_id"`
	Codec      string    `json:"codec"`
	Width      int       `json:"width,omitempty"`
	Height     int       `json:"height,omitempty"`
	FPS        float64   `json:"fps,omitempty"`
	Bitrate    int       `json:"bitrate,omitempty"`
	StartTime  time.Time `json:"start_time"`
	LastUpdate time.Time `json:"last_update"`
	FrameCount int64     `json:"frame_count"`
	Status     string    `json:"status"` // active, inactive, error
}

// PushStreamStatus 推流状态
type PushStreamStatus struct {
	RoomID     string    `json:"room_id"`
	RTMPURL    string    `json:"rtmp_url"`
	Status     string    `json:"status"` // connecting, connected, disconnected, error
	StartTime  time.Time `json:"start_time"`
	LastUpdate time.Time `json:"last_update"`
	FrameCount int64     `json:"frame_count"`
	ErrorCount int64     `json:"error_count"`
	LastError  string    `json:"last_error,omitempty"`
}

// ConsumerStats 消费者统计信息
type ConsumerStats struct {
	MessagesProcessed int64     `json:"messages_processed"`
	FramesProcessed   int64     `json:"frames_processed"`
	ErrorsCount       int64     `json:"errors_count"`
	LastProcessTime   time.Time `json:"last_process_time"`
	StartTime         time.Time `json:"start_time"`
	Uptime            string    `json:"uptime"`
}
