package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
	Server ServerConfig `mapstructure:"server"`
	Redis  RedisConfig  `mapstructure:"redis"`
	OSSRS  OSSRSConfig  `mapstructure:"ossrs"`
	Stream StreamConfig `mapstructure:"stream"`
	Log    LogConfig    `mapstructure:"log"`
	Video  VideoConfig  `mapstructure:"video"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Name string `mapstructure:"name"`
	Port int    `mapstructure:"port"`
	Host string `mapstructure:"host"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	Password     string        `mapstructure:"password"`
	DB           int           `mapstructure:"db"`
	PoolSize     int           `mapstructure:"pool_size"`
	MinIdleConns int           `mapstructure:"min_idle_conns"`
	MaxRetries   int           `mapstructure:"max_retries"`
	DialTimeout  time.Duration `mapstructure:"dial_timeout"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

// OSSRSConfig OSSRS推流配置
type OSSRSConfig struct {
	RTMPURL       string        `mapstructure:"rtmp_url"`
	Timeout       time.Duration `mapstructure:"timeout"`
	RetryCount    int           `mapstructure:"retry_count"`
	RetryInterval time.Duration `mapstructure:"retry_interval"`
	Record        RecordConfig  `mapstructure:"record"`
}

// RecordConfig 录制配置
type RecordConfig struct {
	Enabled      bool   `mapstructure:"enabled"`
	RecordPath   string `mapstructure:"record_path"`
	RecordSuffix string `mapstructure:"record_suffix"`
	MaxSize      int    `mapstructure:"max_size"`
	MaxDuration  int    `mapstructure:"max_duration"`
}

// StreamConfig Redis Stream配置
type StreamConfig struct {
	GroupName    string            `mapstructure:"group_name"`
	ConsumerName string            `mapstructure:"consumer_name"`
	BatchSize    int64             `mapstructure:"batch_size"`
	BlockTime    time.Duration     `mapstructure:"block_time"`
	MaxLen       int64             `mapstructure:"max_len"`
	TestPublish  TestPublishConfig `mapstructure:"test_publish"`
}

// TestPublishConfig Redis测试推送配置
type TestPublishConfig struct {
	Enabled   bool   `mapstructure:"enabled"`
	KeySuffix string `mapstructure:"key_suffix"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	Output     string `mapstructure:"output"`
	FilePath   string `mapstructure:"file_path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
}

// VideoConfig 视频处理配置
type VideoConfig struct {
	Codec      string `mapstructure:"codec"`
	Width      int    `mapstructure:"width"`
	Height     int    `mapstructure:"height"`
	FPS        int    `mapstructure:"fps"`
	Bitrate    int    `mapstructure:"bitrate"`
	BufferSize int    `mapstructure:"buffer_size"`
}

// LoadConfig 加载配置文件
func LoadConfig(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	// 设置默认值
	setDefaults()

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return &config, nil
}

// setDefaults 设置默认配置值
func setDefaults() {
	// 服务器默认配置
	viper.SetDefault("server.name", "redis2liveOssrs")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.host", "0.0.0.0")

	// Redis默认配置
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("redis.pool_size", 10)
	viper.SetDefault("redis.min_idle_conns", 5)
	viper.SetDefault("redis.max_retries", 3)
	viper.SetDefault("redis.dial_timeout", "5s")
	viper.SetDefault("redis.read_timeout", "3s")
	viper.SetDefault("redis.write_timeout", "3s")

	// OSSRS默认配置
	viper.SetDefault("ossrs.rtmp_url", "rtmp://localhost:1935/live")
	viper.SetDefault("ossrs.timeout", "30s")
	viper.SetDefault("ossrs.retry_count", 3)
	viper.SetDefault("ossrs.retry_interval", "5s")

	// 录制默认配置
	viper.SetDefault("ossrs.record.enabled", true)
	viper.SetDefault("ossrs.record.record_path", "./objs/nginx/html/record")
	viper.SetDefault("ossrs.record.record_suffix", ".flv")
	viper.SetDefault("ossrs.record.max_size", 2000)
	viper.SetDefault("ossrs.record.max_duration", 30)

	// Stream默认配置
	viper.SetDefault("stream.group_name", "video_consumers")
	viper.SetDefault("stream.consumer_name", "consumer_1")
	viper.SetDefault("stream.batch_size", 10)
	viper.SetDefault("stream.block_time", "100ms")
	viper.SetDefault("stream.max_len", 10000)

	// 测试推送默认配置
	viper.SetDefault("stream.test_publish.enabled", false)
	viper.SetDefault("stream.test_publish.key_suffix", "_test")

	// 日志默认配置
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "json")
	viper.SetDefault("log.output", "stdout")
	viper.SetDefault("log.file_path", "logs/redis2liveOssrs.log")
	viper.SetDefault("log.max_size", 100)
	viper.SetDefault("log.max_backups", 3)
	viper.SetDefault("log.max_age", 28)

	// 视频默认配置
	viper.SetDefault("video.codec", "h264")
	viper.SetDefault("video.width", 1920)
	viper.SetDefault("video.height", 1080)
	viper.SetDefault("video.fps", 30)
	viper.SetDefault("video.bitrate", 2000000)
	viper.SetDefault("video.buffer_size", 1048576) // 1MB
}
