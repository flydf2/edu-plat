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

// PaymentConfig 支付配置
type PaymentConfig struct {
	Wechat struct {
		AppID     string `mapstructure:"app_id"`
		MchID     string `mapstructure:"mch_id"`
		APIKey    string `mapstructure:"api_key"`
		NotifyURL string `mapstructure:"notify_url"`
	} `mapstructure:"wechat"`
	Alipay struct {
		AppID      string `mapstructure:"app_id"`
		PrivateKey string `mapstructure:"private_key"`
		PublicKey  string `mapstructure:"public_key"`
		NotifyURL  string `mapstructure:"notify_url"`
	} `mapstructure:"alipay"`
	Refund struct {
		NotifyURL string `mapstructure:"notify_url"`
	} `mapstructure:"refund"`
}

// FileStorageConfig 文件存储配置
type FileStorageConfig struct {
	Directory     string `yaml:"directory" mapstructure:"directory"`
	MaxFileSize   int64  `yaml:"max_file_size" mapstructure:"max_file_size"`
}

// Config 总配置
type Config struct {
	Database     DatabaseConfig     `yaml:"database" mapstructure:"database"`
	Server       ServerConfig       `yaml:"server" mapstructure:"server"`
	Upstream     UpstreamConfig     `yaml:"upstream" mapstructure:"upstream"`
	LoadBalancer LoadBalancerConfig `yaml:"load_balancer" mapstructure:"load_balancer"`
	RateLimit    RateLimitConfig    `yaml:"rate_limit" mapstructure:"rate_limit"`
	JWT          JWTConfig          `yaml:"jwt" mapstructure:"jwt"`
	Redis        RedisConfig        `yaml:"redis" mapstructure:"redis"`
	Log          LogConfig          `yaml:"log" mapstructure:"log"`
	CORS         CORSConfig         `yaml:"cors" mapstructure:"cors"`
	HealthCheck  HealthCheckConfig  `yaml:"health_check" mapstructure:"health_check"`
	Monitoring   MonitoringConfig   `yaml:"monitoring" mapstructure:"monitoring"`
	Payment      PaymentConfig      `yaml:"payment" mapstructure:"payment"`
		FileStorage  FileStorageConfig  `yaml:"file_storage" mapstructure:"file_storage"`
	Tracing      TracingConfig      `yaml:"tracing" mapstructure:"tracing"`
}

type ServerConfig struct {
	HTTPPort string `yaml:"http_port"`
	Port     string `yaml:"port"`
	Mode     string `yaml:"mode"`
	Domain   string `yaml:"domain"` // 服务器域名，用于生成可访问的URL
}

type UpstreamConfig struct {
	Services map[string]ServiceConfig `yaml:"services"`
}

type ServiceConfig struct {
	URL         string        `yaml:"url"`
	Prefix      string        `yaml:"prefix"`
	HealthCheck string        `yaml:"health_check"`
	Timeout     time.Duration `yaml:"timeout"`
	RetryCount  int           `yaml:"retry_count"`
}

type LoadBalancerConfig struct {
	Algorithm string `yaml:"algorithm"`
}

type RateLimitConfig struct {
	Enabled           bool `yaml:"enabled"`
	RequestsPerMinute int  `yaml:"requests_per_minute"`
	Burst             int  `yaml:"burst"`
}

type JWTConfig struct {
	Secret    string        `yaml:"secret" mapstructure:"secret"`
	ExpiresIn time.Duration `yaml:"expires_in" mapstructure:"expires_in"`
	SkipPaths []string      `yaml:"skip_paths" mapstructure:"skip_paths"`
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
	PoolSize int    `yaml:"pool_size"`
}

type LogConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
	Output string `yaml:"output"`
}

type CORSConfig struct {
	Enabled      bool     `yaml:"enabled"`
	AllowOrigins []string `yaml:"allow_origins"`
	AllowMethods []string `yaml:"allow_methods"`
	AllowHeaders []string `yaml:"allow_headers"`
}

type HealthCheckConfig struct {
	Interval           time.Duration `yaml:"interval"`
	Timeout            time.Duration `yaml:"timeout"`
	UnhealthyThreshold int           `yaml:"unhealthy_threshold"`
	HealthyThreshold   int           `yaml:"healthy_threshold"`
}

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

// Load 加载配置，使用默认配置路径
func Load() *Config {
	config, err := LoadConfig("configs/config.yaml")
	if err != nil {
		// 使用默认配置
		return &Config{
			Server: ServerConfig{
				HTTPPort: "8080",
				Port:     "8080",
				Mode:     "debug",
			},
			Database: DatabaseConfig{
				MySQL: struct {
					Host         string `mapstructure:"host"`
					Port         string `mapstructure:"port"`
					Username     string `mapstructure:"username"`
					Password     string `mapstructure:"password"`
					Database     string `mapstructure:"database"`
					Charset      string `mapstructure:"charset"`
					MaxIdleConns int    `mapstructure:"max_idle_conns"`
					MaxOpenConns int    `mapstructure:"max_open_conns"`
				}{
					Host:         "localhost",
					Port:         "3306",
					Username:     "root",
					Password:     "",
					Database:     "task_service",
					Charset:      "utf8mb4",
					MaxIdleConns: 10,
					MaxOpenConns: 100,
				},
			},
		}
	}
	return config
}

// DSN 生成数据库连接字符串
func (c *DatabaseConfig) DSN() string {
	return c.MySQL.Username + ":" + c.MySQL.Password + "@tcp(" + c.MySQL.Host + ":" + c.MySQL.Port + ")/" + c.MySQL.Database + "?charset=" + c.MySQL.Charset + "&parseTime=True&loc=Local"
}
