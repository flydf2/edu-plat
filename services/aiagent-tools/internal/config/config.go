package config

import (
	"os"
	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	AI       AIConfig
	Services ServicesConfig
}

type ServerConfig struct {
	Port string
}

type AIConfig struct {
	APIKey  string
	BaseURL string
}

type ServicesConfig struct {
	CourseServiceURL string
	TaskServiceURL  string
}

func Load() (*Config, error) {
	// 加载.env文件
	_ = godotenv.Load()

	return &Config{
		Server: ServerConfig{
			Port: getEnv("PORT", "8085"),
		},
		AI: AIConfig{
			APIKey:  getEnv("AI_API_KEY", ""),
			BaseURL: getEnv("AI_BASE_URL", "https://api.openai.com/v1"),
		},
		Services: ServicesConfig{
			CourseServiceURL: getEnv("COURSE_SERVICE_URL", "http://localhost:8081/api/v1"),
			TaskServiceURL:  getEnv("TASK_SERVICE_URL", "http://localhost:8080/api/v1"),
		},
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
