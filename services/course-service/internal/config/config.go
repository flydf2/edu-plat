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

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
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
	Output string `mapstructure:"output"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	HTTPPort string `mapstructure:"http_port"`
	Mode     string `mapstructure:"mode"`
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

// Config 总配置
type Config struct {
	Server  ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis   RedisConfig    `mapstructure:"redis"`
	JWT     JWTConfig      `mapstructure:"jwt"`
	Log     LogConfig      `mapstructure:"log"`
	Payment PaymentConfig  `mapstructure:"payment"`
}

// LoadConfig 加载配置
func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("../../configs")
	viper.AddConfigPath("configs")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}