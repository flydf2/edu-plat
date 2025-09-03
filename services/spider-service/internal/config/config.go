package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Database DatabaseConfig `json:"database"`
	Platform PlatformConfig `json:"platform"`
	Spider   SpiderConfig  `json:"spider"`
}

type DatabaseConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	Database string `json:"database"`
}

type PlatformConfig struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type SpiderConfig struct {
	MaxConcurrency int `json:"max_concurrency"`
	Delay          int `json:"delay"` // 延迟毫秒
	MaxPages       int `json:"max_pages"`
}

func Load() (*Config, error) {
	// 尝试加载.env文件
	_ = godotenv.Load()

	port, _ := strconv.Atoi(getEnv("DB_PORT", "3306"))
	maxConcurrency, _ := strconv.Atoi(getEnv("MAX_CONCURRENCY", "5"))
	delay, _ := strconv.Atoi(getEnv("DELAY", "1000"))
	maxPages, _ := strconv.Atoi(getEnv("MAX_PAGES", "10"))

	return &Config{
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     port,
			Username: getEnv("DB_USERNAME", "root"),
			Password: getEnv("DB_PASSWORD", "12345678"),
			Database: getEnv("DB_DATABASE", "spider_service"),
		},
		Platform: PlatformConfig{
			Name: getEnv("PLATFORM_NAME", "eduease"),
			URL:  getEnv("PLATFORM_URL", "https://www.eduease.com/jiajiao.php?&nowpage=1"),
		},
		Spider: SpiderConfig{
			MaxConcurrency: maxConcurrency,
			Delay:          delay,
			MaxPages:       maxPages,
		},
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
