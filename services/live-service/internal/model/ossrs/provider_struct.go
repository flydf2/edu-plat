package ossrs

import (
	"time"
)

// StreamingStatus 推流状态
type StreamingStatus struct {
	ProviderName string                 `json:"provider_name"`
	StreamKey    string                 `json:"stream_key"`
	Status       string                 `json:"status"` // running, stopped, error, connecting
	StartTime    time.Time              `json:"start_time"`
	StopTime     time.Time              `json:"stop_time,omitempty"`
	Error        string                 `json:"error,omitempty"`
	Stats        map[string]interface{} `json:"stats"`
	LastUpdate   time.Time              `json:"last_update"`
}

// StreamFrame 流帧数据
type StreamFrame struct {
	Type      string    `json:"type"` // video, audio, metadata
	Timestamp time.Time `json:"timestamp"`
	Data      []byte    `json:"data"`
	Size      int       `json:"size"`
	Codec     string    `json:"codec,omitempty"`
	Width     int       `json:"width,omitempty"`
	Height    int       `json:"height,omitempty"`
	Bitrate   int       `json:"bitrate,omitempty"`
	FrameRate int       `json:"frame_rate,omitempty"`
}

// StreamingConfig 推流配置
type StreamingConfig struct {
	StreamKey      string                 `json:"stream_key"`
	ProviderType   string                 `json:"provider_type"` // rtmp, webrtc, ffmpeg
	OSSRSConfig    OSSRSConfig            `json:"ossrs_config"`
	ProviderConfig map[string]interface{} `json:"provider_config"`
}

// OSSRSConfig OSSRS服务器配置
type OSSRSConfig struct {
	ServerURL string `json:"server_url"` // rtmp://localhost:1935
	AppName   string `json:"app_name"`   // live
	StreamKey string `json:"stream_key"` // 流密钥
	Username  string `json:"username,omitempty"`
	Password  string `json:"password,omitempty"`
	Timeout   int    `json:"timeout"` // 连接超时时间（秒）
}

// StreamingError 推流错误
type StreamingError struct {
	ProviderName string    `json:"provider_name"`
	StreamKey    string    `json:"stream_key"`
	Error        string    `json:"error"`
	Timestamp    time.Time `json:"timestamp"`
	Code         int       `json:"code"`
}

// Error codes
const (
	ErrorCodeSuccess          = 0
	ErrorCodeNotInitialized   = 1001
	ErrorCodeAlreadyRunning   = 1002
	ErrorCodeNotRunning       = 1003
	ErrorCodeConnectionFailed = 1004
	ErrorCodeDataPushFailed   = 1005
	ErrorCodeInvalidConfig    = 1006
	ErrorCodeProviderNotFound = 1007
	ErrorCodeTimeout          = 1008
	ErrorCodeInternalError    = 9999
)

// Status constants
const (
	StatusStopped    = "stopped"
	StatusStarting   = "starting"
	StatusRunning    = "running"
	StatusStopping   = "stopping"
	StatusError      = "error"
	StatusConnecting = "connecting"
)

// WebRTCConfig WebRTC推流配置
type WebRTCConfig struct {
	ICEServers     []string `json:"ice_servers"`     // ICE服务器列表
	DataChannelID  uint16   `json:"data_channel_id"` // 数据通道ID
	MaxDataSize    int      `json:"max_data_size"`   // 最大数据包大小
	EnableReliable bool     `json:"enable_reliable"` // 是否启用可靠传输
	EnableOrdered  bool     `json:"enable_ordered"`  // 是否启用有序传输
	MaxRetransmits uint16   `json:"max_retransmits"` // 最大重传次数
	Priority       string   `json:"priority"`        // 数据通道优先级
}

// NewWebRTCProvider 创建新的WebRTC推流提供者
func NewWebRTCProvider(streamKey string, ossrsConfig OSSRSConfig, config WebRTCConfig, logger interface{}) interface{} {
	// 这个函数需要在channel包中实现
	// 这里只是接口声明
	return nil
}
