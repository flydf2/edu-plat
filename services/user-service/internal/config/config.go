package config

import (
	"github.com/spf13/viper"
	"time"
)

// Config 应用配置
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	GRPC     GRPCConfig     `mapstructure:"grpc"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Log      LogConfig      `mapstructure:"log"`
	Tracing  TracingConfig  `mapstructure:"tracing"`
}

// ServerConfig HTTP服务器配置
type ServerConfig struct {
	HTTPPort int    `mapstructure:"http_port"`
	GRPCPort int    `mapstructure:"grpc_port"`
	Mode     string `mapstructure:"mode"`
}

// GRPCConfig gRPC配置
type GRPCConfig struct {
	Port              int           `mapstructure:"port"`
	MaxRecvMsgSize    int           `mapstructure:"max_recv_msg_size"`
	MaxSendMsgSize    int           `mapstructure:"max_send_msg_size"`
	ConnectionTimeout time.Duration `mapstructure:"connection_timeout"`
	Keepalive         struct {
		Time    time.Duration `mapstructure:"time"`
		Timeout time.Duration `mapstructure:"timeout"`
	} `mapstructure:"keepalive"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	MySQL struct {
		Host         string `mapstructure:"host"`
		Port         int    `mapstructure:"port"`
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
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret    string `mapstructure:"secret"`
	ExpiresIn string `mapstructure:"expires_in"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	Output string `mapstructure:"output"`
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

// LoadConfig 加载配置
func LoadConfig(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}