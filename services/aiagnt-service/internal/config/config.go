package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config 服务配置结构
type Config struct {
	// OpenAI API配置
	OpenAIAPIKey string

	// Ollama API配置
	UseOllama     bool
	OllamaBaseURL string
	OllamaModel   string

	// 课程服务配置
	CourseServiceURL string

	// 服务配置
	ServerPort int
	Env        string

	// 日志配置
	LogLevel string
}

// LoadConfig 加载配置
func LoadConfig() *Config {
	// 加载.env文件
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	// 读取配置
	config := &Config{
		OpenAIAPIKey:     getEnv("OPENAI_API_KEY", ""),
		UseOllama:        getEnvAsBool("USE_OLLAMA", true),
		OllamaBaseURL:    getEnv("OLLAMA_BASE_URL", "http://192.168.1.11:11434/api"),
		OllamaModel:      getEnv("OLLAMA_MODEL", "translategemma:latest"),
		CourseServiceURL: getEnv("COURSE_SERVICE_URL", "http://localhost:8084"),
		ServerPort:       getEnvAsInt("SERVER_PORT", 9100),
		Env:              getEnv("ENV", "development"),
		LogLevel:         getEnv("LOG_LEVEL", "info"),
	}

	// 验证必要的配置
	if config.OpenAIAPIKey == "" {
		log.Println("Warning: OPENAI_API_KEY not set")
	}

	return config
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvAsInt 获取环境变量并转换为整数，如果不存在或转换失败则返回默认值
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Printf("Warning: Failed to parse %s as int, using default value %d\n", key, defaultValue)
		return defaultValue
	}

	return value
}

// getEnvAsBool 获取环境变量并转换为布尔值，如果不存在或转换失败则返回默认值
func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		log.Printf("Warning: Failed to parse %s as bool, using default value %v\n", key, defaultValue)
		return defaultValue
	}

	return value
}
