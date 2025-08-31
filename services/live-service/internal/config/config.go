package config

import (
	"time"

	"github.com/spf13/viper"
)

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	MySQL struct {
		Host         string `mapstructure:"host"`
		Port         string `mapstructure:"port"`
		Username     string `mapstructure:"username"`
		Password     string `mapstructure:"password"`
		Database     string `mapstructure:"database"`
		Charset      string `mapstructure:"charset"`
		MaxIdleConns int    `mapstructure:"max_idle_conns"`
		MaxOpenConns int    `mapstructure:"max_open_conns"`
	} `mapstructure:"mysql"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
	PoolSize int    `yaml:"pool_size"`

	// Redis Stream 配置
	Stream struct {
		KeyPrefix    string `yaml:"key_prefix"`    // Stream key前缀
		MaxLen       int64  `yaml:"max_len"`       // Stream最大长度
		GroupName    string `yaml:"group_name"`    // 消费者组名称
		ConsumerName string `yaml:"consumer_name"` // 消费者名称
		BatchSize    int64  `yaml:"batch_size"`    // 批处理大小
		BlockTime    int    `yaml:"block_time"`    // 阻塞等待时间(ms)
	} `yaml:"stream"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	HTTPPort string `yaml:"http_port"`
	Port     string `yaml:"port"`
	Mode     string `yaml:"mode"`
	Domain   string `yaml:"domain"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret    string        `yaml:"secret" mapstructure:"secret"`
	ExpiresIn time.Duration `yaml:"expires_in" mapstructure:"expires_in"`
	SkipPaths []string      `yaml:"skip_paths" mapstructure:"skip_paths"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
	Output string `yaml:"output"`
}

// CORSConfig CORS配置
type CORSConfig struct {
	Enabled      bool     `yaml:"enabled"`
	AllowOrigins []string `yaml:"allow_origins"`
	AllowMethods []string `yaml:"allow_methods"`
	AllowHeaders []string `yaml:"allow_headers"`
}

// HealthCheckConfig 健康检查配置
type HealthCheckConfig struct {
	Interval           time.Duration `yaml:"interval"`
	Timeout            time.Duration `yaml:"timeout"`
	UnhealthyThreshold int           `yaml:"unhealthy_threshold"`
	HealthyThreshold   int           `yaml:"healthy_threshold"`
}

// MonitoringConfig 监控配置
type MonitoringConfig struct {
	Enabled        bool   `yaml:"enabled"`
	MetricsPath    string `yaml:"metrics_path"`
	TracingEnabled bool   `yaml:"tracing_enabled"`
}

// TracingConfig 追踪配置
type TracingConfig struct {
	Enabled      bool    `yaml:"enabled" mapstructure:"enabled"`
	ServiceName  string  `yaml:"service_name" mapstructure:"service_name"`
	TraceService string  `yaml:"trace_service" mapstructure:"trace_service"`
	SamplingRate float64 `yaml:"sampling_rate" mapstructure:"sampling_rate"`
	BatchSize    int     `yaml:"batch_size" mapstructure:"batch_size"`
	BatchTimeout string  `yaml:"batch_timeout" mapstructure:"batch_timeout"`
	EnableRetry  bool    `yaml:"enable_retry" mapstructure:"enable_retry"`
	JWTToken     string  `yaml:"jwt_token" mapstructure:"jwt_token"`
	Debug        bool    `yaml:"debug" mapstructure:"debug"`
}

// LiveStorageConfig 直播存储配置
type LiveStorageConfig struct {
	Directory      string   `yaml:"directory"`
	MaxFileSize    int64    `yaml:"max_file_size"`
	AllowedFormats []string `yaml:"allowed_formats"`
}

// LiveStreamConfig 直播推流配置
type LiveStreamConfig struct {
	RTMPPort        int    `yaml:"rtmp_port"`
	HLSPath         string `yaml:"hls_path"`
	RecordPath      string `yaml:"record_path"`
	MaxDuration     int    `yaml:"max_duration"`
	SegmentDuration int    `yaml:"segment_duration"`
	MaxViewers      int    `yaml:"max_viewers"`
	RTMPServerURL   string `yaml:"rtmp_server_url"`
	HLSServerURL    string `yaml:"hls_server_url"`
	FLVServerURL    string `yaml:"flv_server_url"`
}

// LiveConfig 直播业务配置
type LiveConfig struct {
	MaxLiveRooms      int  `yaml:"max_live_rooms"`
	MaxRoomNameLength int  `yaml:"max_room_name_length"`
	MaxRoomDescLength int  `yaml:"max_room_desc_length"`
	AutoCloseDuration int  `yaml:"auto_close_duration"`
	EnableRecording   bool `yaml:"enable_recording"`
	EnableChat        bool `yaml:"enable_chat"`
	EnableGifts       bool `yaml:"enable_gifts"`
}

// Config 总配置
type Config struct {
	Database    DatabaseConfig    `yaml:"database" mapstructure:"database"`
	Server      ServerConfig      `yaml:"server" mapstructure:"server"`
	JWT         JWTConfig         `yaml:"jwt" mapstructure:"jwt"`
	Redis       RedisConfig       `yaml:"redis" mapstructure:"redis"`
	Log         LogConfig         `yaml:"log" mapstructure:"log"`
	CORS        CORSConfig        `yaml:"cors" mapstructure:"cors"`
	HealthCheck HealthCheckConfig `yaml:"health_check" mapstructure:"health_check"`
	Monitoring  MonitoringConfig  `yaml:"monitoring" mapstructure:"monitoring"`
	Tracing     TracingConfig     `yaml:"tracing" mapstructure:"tracing"`
	LiveStorage LiveStorageConfig `yaml:"live_storage" mapstructure:"live_storage"`
	LiveStream  LiveStreamConfig  `yaml:"live_stream" mapstructure:"live_stream"`
	LiveConfig  LiveConfig        `yaml:"live_config" mapstructure:"live_config"`
}

// LoadConfig 加载配置文件
func LoadConfig(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
