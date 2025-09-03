//go:build example

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

func createFileLogger() *zap.Logger {
	// 确保日志目录存在
	logDir := "/var/log/live-service"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		fmt.Printf("Failed to create log directory: %v\n", err)
		// 如果无法创建目录，使用当前目录
		logDir = "./logs"
		os.MkdirAll(logDir, 0755)
	}

	// 配置日志轮转
	lumberjackLogger := &lumberjack.Logger{
		Filename:   filepath.Join(logDir, "websocket.log"),
		MaxSize:    100, // MB
		MaxAge:     30,  // days
		MaxBackups: 10,
		Compress:   true,
	}

	// 创建zap编码器配置
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// 创建核心
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(lumberjackLogger),
		zapcore.InfoLevel,
	)

	// 创建logger
	logger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
	return logger
}

func main() {
	fmt.Println("Testing WebSocket log functionality...")

	// 创建文件日志记录器
	fileLogger := createFileLogger()
	defer fileLogger.Sync()

	// 写入测试日志
	fileLogger.Info("Test log entry from simplified test script",
		zap.String("test", "value"),
		zap.String("component", "websocket_handler"))

	fmt.Println("Test log written, checking file...")

	// 检查日志目录
	logDir := "/var/log/live-service"
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		logDir = "./logs"
	}

	logFile := filepath.Join(logDir, "websocket.log")
	fmt.Printf("Checking log file: %s\n", logFile)

	// 检查文件是否存在
	if _, err := os.Stat(logFile); err == nil {
		fmt.Println("Log file exists!")

		// 读取文件内容
		content, err := os.ReadFile(logFile)
		if err != nil {
			fmt.Printf("Error reading log file: %v\n", err)
		} else {
			fmt.Printf("Log file content (%d bytes):\n%s\n", len(content), string(content))
		}
	} else {
		fmt.Printf("Log file does not exist: %v\n", err)
	}
}
