package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Level 日志级别
type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
	FATAL
)

// 日志级别映射
var levelMap = map[Level]string{
	DEBUG: "DEBUG",
	INFO:  "INFO",
	WARN:  "WARN",
	ERROR: "ERROR",
	FATAL: "FATAL",
}

// 日志配置
var (
	logLevel  Level
	logFormat string
	logOutput string
	mutex     sync.Mutex
	logFile   *os.File
)

// InitLogger 初始化日志
func InitLogger(level, format, output string) {
	mutex.Lock()
	defer mutex.Unlock()

	// 设置日志级别
	switch strings.ToUpper(level) {
	case "DEBUG":
		logLevel = DEBUG
	case "INFO":
		logLevel = INFO
	case "WARN":
		logLevel = WARN
	case "ERROR":
		logLevel = ERROR
	case "FATAL":
		logLevel = FATAL
	default:
		logLevel = INFO
	}

	// 设置日志格式
	logFormat = format

	// 设置日志输出
	logOutput = output

	// 如果输出到文件，打开文件
	if logOutput != "stdout" && logOutput != "" {
		// 确保目录存在
		dir := filepath.Dir(logOutput)
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to create log directory: %v\n", err)
			return
		}

		// 打开文件
		var err error
		logFile, err = os.OpenFile(logOutput, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to open log file: %v\n", err)
			return
		}
	}
}

// 通用日志函数
func log(level Level, format string, args ...interface{}) {
	// 检查日志级别
	if level < logLevel {
		return
	}

	// 获取调用位置
	_, file, line, ok := runtime.Caller(2)
	if !ok {
		file = "unknown"
		line = 0
	}

	// 格式化消息
	message := fmt.Sprintf(format, args...)

	// 构建日志条目
	now := time.Now().Format("2006-01-02 15:04:05.000")
	levelStr := levelMap[level]
	location := fmt.Sprintf("%s:%d", filepath.Base(file), line)

	// 构建输出内容
	var output string
	if logFormat == "json" {
		logEntry := map[string]interface{}{
			"time":     now,
			"level":    levelStr,
			"message":  message,
			"location": location,
		}
		jsonBytes, _ := json.Marshal(logEntry)
		output = string(jsonBytes)
	} else {
		output = fmt.Sprintf("[%s] [%s] %s %s", now, levelStr, location, message)
	}

	// 输出日志
	mutex.Lock()
	defer mutex.Unlock()

	if logFile != nil {
		fmt.Fprintln(logFile, output)
	} else {
		fmt.Println(output)
	}

	// 如果是FATAL级别，退出程序
	if level == FATAL {
		os.Exit(1)
	}
}

// Debug 调试日志
func Debug(format string, args ...interface{}) {
	log(DEBUG, format, args...)
}

// Info 信息日志
func Info(format string, args ...interface{}) {
	log(INFO, format, args...)
}

// Warn 警告日志
func Warn(format string, args ...interface{}) {
	log(WARN, format, args...)
}

// Error 错误日志
func Error(format string, args ...interface{}) {
	log(ERROR, format, args...)
}

// Fatal 致命错误日志
func Fatal(format string, args ...interface{}) {
	log(FATAL, format, args...)
}

// Close 关闭日志文件
func Close() {
	mutex.Lock()
	defer mutex.Unlock()

	if logFile != nil {
		logFile.Close()
		logFile = nil
	}
}
