package config

import (
	"time"

	"github.com/spf13/viper"
)

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	MySQL struct {
		Host           string `mapstructure:"host"`
		Port           string `mapstructure:"port"`
		Username       string `mapstructure:"username"`
		Password       string `mapstructure:"password"`
		Database       string `mapstructure:"database"`
		OrderServiceDB string `mapstructure:"order_service_db"`
		UserServiceDB  string `mapstructure:"user_service_db"`
		Charset        string `mapstructure:"charset"`
		MaxIdleConns   int    `mapstructure:"max_idle_conns"`
		MaxOpenConns   int    `mapstructure:"max_open_conns"`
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

// GRPCConfig GRPC服务配置
type GRPCConfig struct {
	UserService struct {
		Host    string `yaml:"host" mapstructure:"host"`
		Port    int    `yaml:"port" mapstructure:"port"`
		Timeout string `yaml:"timeout" mapstructure:"timeout"`
	} `yaml:"user_service" mapstructure:"user_service"`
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
	GRPC         GRPCConfig         `yaml:"grpc" mapstructure:"grpc"`
	Tracing      TracingConfig      `yaml:"tracing" mapstructure:"tracing"`
}

type ServerConfig struct {
	HTTPPort string `yaml:"http_port"`
	Port     string `yaml:"port"`
	Mode     string `yaml:"mode"`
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
