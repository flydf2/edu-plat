//go:build example

package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/live-service/pkg/logger"
	"go.uber.org/zap"
)

// Mock model for testing
type LiveRoom struct {
	RoomID    string
	StreamKey string
	UserID    uint64
	Title     string
}

// Mock services for testing
type mockRoomService struct{}

func (m *mockRoomService) GetRoomByStreamKey(streamKey string) (*LiveRoom, error) {
	return &LiveRoom{
		RoomID:    "test-room-123",
		StreamKey: streamKey,
		UserID:    1,
		Title:     "Test Room",
	}, nil
}

func (m *mockRoomService) GetRoom(roomId string) (*LiveRoom, error) {
	return &LiveRoom{
		RoomID:    roomId,
		StreamKey: "test-stream-key",
		UserID:    1,
		Title:     "Test Room",
	}, nil
}

func (m *mockRoomService) UpdateRoom(roomId string, userId uint64, title, description, category string) error {
	return nil
}

type mockStreamService struct{}

func (m *mockStreamService) StartStream(roomId string, userId uint64) error {
	return nil
}

func (m *mockStreamService) StopStream(roomId string, userId uint64) error {
	return nil
}

func main() {
	// 加载配置
	conf, err := config.LoadConfig("./configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化日志
	zapLogger := logger.NewLogger(conf.Log.Level, conf.Log.Output)

	// 获取底层的zap.Logger实例
	var underlyingLogger *zap.Logger
	if zapLoggerImpl, ok := zapLogger.(logger.ZapLogger); ok {
		underlyingLogger = zapLoggerImpl.GetUnderlyingLogger()
	} else {
		// 如果无法获取，创建一个新的zap.Logger
		underlyingLogger, _ = zap.NewDevelopment()
	}

	// 创建WebSocket处理器
	mockRoomSvc := &mockRoomService{}
	mockStreamSvc := &mockStreamService{}

	wsHandler := handler.NewWebSocketHandler(
		mockRoomSvc,
		mockStreamSvc,
		conf,
		underlyingLogger,
	)

	fmt.Println("WebSocket handler created, checking log file...")

	// 检查日志目录
	logDir := "/var/log/live-service"
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		logDir = "./logs"
	}

	logFile := filepath.Join(logDir, "websocket.log")
	fmt.Printf("Checking log file: %s\n", logFile)

	// 写入测试日志
	wsHandler.GetFileLogger().Info("Test log entry from WebSocket handler",
		zap.String("test", "value"),
		zap.Int("timestamp", int(time.Now().Unix())))

	fmt.Println("Test log written, checking file...")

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

	// 清理
	wsHandler.Close()
}
