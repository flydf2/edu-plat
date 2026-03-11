package config

import (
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

// Log 日志配置
type Log struct {
	Level  string `yaml:"level" mapstructure:"level"`
	Output string `yaml:"output" mapstructure:"output"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string `yaml:"host" mapstructure:"host"`
	Port     int    `yaml:"port" mapstructure:"port"`
	Password string `yaml:"password" mapstructure:"password"`
	DB       int    `yaml:"db" mapstructure:"db"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port string `yaml:"port" mapstructure:"port"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret    string   `yaml:"secret" mapstructure:"secret"`
	Expire    int      `yaml:"expire" mapstructure:"expire"`
	SkipPaths []string `yaml:"skip_paths" mapstructure:"skip_paths"`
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

// Config 总配置
type Config struct {
	Database DatabaseConfig `yaml:"database" mapstructure:"database"`
	Log      Log            `yaml:"log" mapstructure:"log"`
	Redis    RedisConfig    `yaml:"redis" mapstructure:"redis"`
	Server   ServerConfig   `yaml:"server" mapstructure:"server"`
	JWT      JWTConfig      `yaml:"jwt" mapstructure:"jwt"`
	Tracing  TracingConfig  `yaml:"tracing" mapstructure:"tracing"`
}

// LoadConfig 加载配置
func LoadConfig(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
