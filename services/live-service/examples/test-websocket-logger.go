//go:build example

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

func main() {
	fmt.Println("测试WebSocketHandler日志功能...")

	// 测试文件日志记录器创建
	fileLogger := createFileLogger()

	if fileLogger == nil {
		fmt.Println("❌ 文件日志记录器创建失败")
		return
	}

	fmt.Println("✅ 文件日志记录器创建成功")

	// 测试写入日志
	fileLogger.Info("测试日志消息",
		zap.String("testKey", "testValue"),
		zap.Int("number", 42),
		zap.String("timestamp", time.Now().Format(time.RFC3339)))

	fileLogger.Error("测试错误日志",
		zap.String("error", "This is a test error"),
		zap.String("function", "main"))

	fmt.Println("✅ 日志写入完成")

	// 检查日志文件是否存在
	logDir := "./logs"
	logFile := filepath.Join(logDir, "websocket.log")

	if _, err := os.Stat(logFile); err == nil {
		fmt.Printf("✅ 日志文件存在: %s\n", logFile)

		// 读取文件大小
		if fileInfo, err := os.Stat(logFile); err == nil {
			fmt.Printf("📄 日志文件大小: %d bytes\n", fileInfo.Size())
		}
	} else {
		fmt.Printf("❌ 日志文件不存在: %s\n", logFile)
	}
}

// createFileLogger 创建文件日志记录器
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
