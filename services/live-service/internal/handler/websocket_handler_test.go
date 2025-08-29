package handler

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// MockLiveRoomService 模拟直播间服务
type MockLiveRoomService struct {
	mock.Mock
}

func (m *MockLiveRoomService) CreateRoom(userID uint64, title, description, category string) (*model.LiveRoom, error) {
	args := m.Called(userID, title, description, category)
	return args.Get(0).(*model.LiveRoom), args.Error(1)
}

func (m *MockLiveRoomService) GetRoom(roomID string) (*model.LiveRoom, error) {
	args := m.Called(roomID)
	return args.Get(0).(*model.LiveRoom), args.Error(1)
}

func (m *MockLiveRoomService) GetRoomByStreamKey(streamKey string) (*model.LiveRoom, error) {
	args := m.Called(streamKey)
	return args.Get(0).(*model.LiveRoom), args.Error(1)
}

func (m *MockLiveRoomService) UpdateRoom(roomID string, userID uint64, title, description, category string) error {
	args := m.Called(roomID, userID, title, description, category)
	return args.Error(0)
}

func (m *MockLiveRoomService) StartLive(roomID string, userID uint64) error {
	args := m.Called(roomID, userID)
	return args.Error(0)
}

func (m *MockLiveRoomService) StopLive(roomID string, userID uint64) error {
	args := m.Called(roomID, userID)
	return args.Error(0)
}

func (m *MockLiveRoomService) PauseLive(roomID string, userID uint64) error {
	args := m.Called(roomID, userID)
	return args.Error(0)
}

func (m *MockLiveRoomService) ResumeLive(roomID string, userID uint64) error {
	args := m.Called(roomID, userID)
	return args.Error(0)
}

func (m *MockLiveRoomService) GetUserRooms(userID uint64) ([]model.LiveRoom, error) {
	args := m.Called(userID)
	return args.Get(0).([]model.LiveRoom), args.Error(1)
}

func (m *MockLiveRoomService) GetLiveRooms(page, pageSize int) ([]model.LiveRoom, int64, error) {
	args := m.Called(page, pageSize)
	return args.Get(0).([]model.LiveRoom), args.Get(1).(int64), args.Error(2)
}

func (m *MockLiveRoomService) GetRoomsByCategory(category string, page, pageSize int) ([]model.LiveRoom, int64, error) {
	args := m.Called(category, page, pageSize)
	return args.Get(0).([]model.LiveRoom), args.Get(1).(int64), args.Error(2)
}

func (m *MockLiveRoomService) SearchRooms(keyword string, page, pageSize int) ([]model.LiveRoom, int64, error) {
	args := m.Called(keyword, page, pageSize)
	return args.Get(0).([]model.LiveRoom), args.Get(1).(int64), args.Error(2)
}

func (m *MockLiveRoomService) DeleteRoom(roomID string, userID uint64) error {
	args := m.Called(roomID, userID)
	return args.Error(0)
}

func (m *MockLiveRoomService) GenerateStreamURL(roomID string, userID uint64) (string, error) {
	args := m.Called(roomID, userID)
	return args.String(0), args.Error(1)
}

func (m *MockLiveRoomService) GeneratePlayURL(roomID string) (string, error) {
	args := m.Called(roomID)
	return args.String(0), args.Error(1)
}

func (m *MockLiveRoomService) UpdateViewerCount(roomID string) error {
	args := m.Called(roomID)
	return args.Error(0)
}

func (m *MockLiveRoomService) LikeRoom(roomID string) error {
	args := m.Called(roomID)
	return args.Error(0)
}

func (m *MockLiveRoomService) ShareRoom(roomID string) error {
	args := m.Called(roomID)
	return args.Error(0)
}

func (m *MockLiveRoomService) GetRoomStats(roomID string) (*model.LiveStats, error) {
	args := m.Called(roomID)
	return args.Get(0).(*model.LiveStats), args.Error(1)
}

func (m *MockLiveRoomService) GetAllRooms() ([]model.LiveRoom, error) {
	args := m.Called()
	return args.Get(0).([]model.LiveRoom), args.Error(1)
}

// MockStreamService 模拟流媒体服务器服务
type MockStreamService struct {
	mock.Mock
}

func (m *MockStreamService) GenerateStreamURL(roomID string, userID uint64, streamKey string) (string, error) {
	args := m.Called(roomID, userID, streamKey)
	return args.String(0), args.Error(1)
}

func (m *MockStreamService) GeneratePlayURL(roomID string, format string) error {
	args := m.Called(roomID, format)
	return args.Error(0)
}

func (m *MockStreamService) StartStreamSimple(roomID string, userID uint64) error {
	args := m.Called(roomID, userID)
	return args.Error(0)
}

func (m *MockStreamService) StopStreamSimple(roomID string, userID uint64) error {
	args := m.Called(roomID, userID)
	return args.Error(0)
}

func (m *MockStreamService) GetStreamStatus(roomID string) (ossrs.StreamingStatus, bool) {
	args := m.Called(roomID)
	return args.Get(0).(ossrs.StreamingStatus), args.Bool(1)
}

func (m *MockStreamService) GetAllStreamStatus() map[string]ossrs.StreamingStatus {
	args := m.Called()
	return args.Get(0).(map[string]ossrs.StreamingStatus)
}

func (m *MockStreamService) OnStreamPublish(roomID string, streamKey string) error {
	args := m.Called(roomID, streamKey)
	return args.Error(0)
}

func (m *MockStreamService) OnStreamUnpublish(roomID string, streamKey string) error {
	args := m.Called(roomID, streamKey)
	return args.Error(0)
}

func (m *MockStreamService) AddProvider(provider ossrs.ProviderInterface) error {
	args := m.Called(provider)
	return args.Error(0)
}

func (m *MockStreamService) GetProvider(streamKey string) (ossrs.ProviderInterface, bool) {
	args := m.Called(streamKey)
	return args.Get(0).(ossrs.ProviderInterface), args.Bool(1)
}

func (m *MockStreamService) GetAllProviders() map[string]ossrs.ProviderInterface {
	args := m.Called()
	return args.Get(0).(map[string]ossrs.ProviderInterface)
}

func (m *MockStreamService) Close() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockStreamService) RemoveProvider(streamKey string) error {
	args := m.Called(streamKey)
	return args.Error(0)
}

func (m *MockStreamService) StartStreamWithConfig(streamKey string, providerType string, config map[string]interface{}) error {
	args := m.Called(streamKey, providerType, config)
	return args.Error(0)
}

func (m *MockStreamService) StartStream(streamKey string) error {
	args := m.Called(streamKey)
	return args.Error(0)
}

func (m *MockStreamService) StopStream(streamKey string) error {
	args := m.Called(streamKey)
	return args.Error(0)
}

func (m *MockStreamService) RestartStream(streamKey string) error {
	args := m.Called(streamKey)
	return args.Error(0)
}

func (m *MockStreamService) PushData(streamKey string, data []byte) error {
	args := m.Called(streamKey, data)
	return args.Error(0)
}

func (m *MockStreamService) PushFrame(streamKey string, frame *ossrs.StreamFrame) error {
	args := m.Called(streamKey, frame)
	return args.Error(0)
}

func (m *MockStreamService) GetProviderInfo(streamKey string) (map[string]interface{}, bool) {
	args := m.Called(streamKey)
	return args.Get(0).(map[string]interface{}), args.Bool(1)
}

func (m *MockStreamService) GetStats() map[string]interface{} {
	args := m.Called()
	return args.Get(0).(map[string]interface{})
}

func (m *MockStreamService) GetProviderStats(streamKey string) (map[string]interface{}, bool) {
	args := m.Called(streamKey)
	return args.Get(0).(map[string]interface{}), args.Bool(1)
}

// TestCreateRecordingFile 测试创建录制文件功能
func TestCreateRecordingFile(t *testing.T) {
	// 创建临时目录用于测试
	tempDir := filepath.Join(os.TempDir(), fmt.Sprintf("live_test_%d", time.Now().Unix()))
	err := os.MkdirAll(tempDir, 0755)
	assert.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// 创建模拟服务
	mockRoomService := new(MockLiveRoomService)
	mockStreamService := new(MockStreamService)

	// 创建配置
	cfg := &config.Config{
		LiveStream: config.LiveStreamConfig{
			RecordPath: tempDir,
		},
		LiveConfig: config.LiveConfig{
			EnableRecording: true,
		},
	}

	// 创建logger
	logger, _ := zap.NewDevelopment()

	// 创建WebSocket处理器
	handler := NewWebSocketHandler(mockRoomService, mockStreamService, cfg, logger)

	// 创建测试房间
	room := &model.LiveRoom{
		RoomID:      "test_room_123",
		UserID:      1,
		Title:       "Test Room",
		Description: "Test Description",
		Category:    "Test",
	}

	// 设置模拟服务期望
	mockRoomService.On("UpdateRoom", room.RoomID, uint64(room.UserID), room.Title, room.Description, room.Category).Return(nil)

	// 测试创建录制文件
	err = handler.createRecordingFile(room)
	assert.NoError(t, err)

	// 验证文件是否创建
	recordPath := filepath.Join(tempDir, "test_room_123_*.webm")
	matches, err := filepath.Glob(recordPath)
	assert.NoError(t, err)
	assert.NotEmpty(t, matches)

	// 验证文件句柄是否保存
	handler.recordingMutex.RLock()
	_, exists := handler.recordingFiles[room.RoomID]
	handler.recordingMutex.RUnlock()
	assert.True(t, exists)

	// 清理
	handler.closeRecordingFile(room.RoomID)
}

// TestWriteToRecordingFile 测试写入录制文件功能
func TestWriteToRecordingFile(t *testing.T) {
	// 创建临时目录用于测试
	tempDir := filepath.Join(os.TempDir(), fmt.Sprintf("live_test_%d", time.Now().Unix()))
	err := os.MkdirAll(tempDir, 0755)
	assert.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// 创建模拟服务
	mockRoomService := new(MockLiveRoomService)
	mockStreamService := new(MockStreamService)

	// 创建配置
	cfg := &config.Config{
		LiveStream: config.LiveStreamConfig{
			RecordPath: tempDir,
		},
		LiveConfig: config.LiveConfig{
			EnableRecording: true,
		},
	}

	// 创建logger
	logger, _ := zap.NewDevelopment()

	// 创建WebSocket处理器
	handler := NewWebSocketHandler(mockRoomService, mockStreamService, cfg, logger)

	// 创建测试房间
	room := &model.LiveRoom{
		RoomID:      "test_room_456",
		UserID:      1,
		Title:       "Test Room",
		Description: "Test Description",
		Category:    "Test",
	}

	// 设置模拟服务期望
	mockRoomService.On("UpdateRoom", room.RoomID, uint64(room.UserID), room.Title, room.Description, room.Category).Return(nil)

	// 创建录制文件
	err = handler.createRecordingFile(room)
	assert.NoError(t, err)

	// 测试写入数据
	testData := []byte("test video data")
	handler.writeToRecordingFile(room.RoomID, testData)

	// 验证数据是否写入
	handler.recordingMutex.RLock()
	file, exists := handler.recordingFiles[room.RoomID]
	handler.recordingMutex.RUnlock()
	assert.True(t, exists)
	assert.NotNil(t, file)

	// 关闭文件并验证内容
	handler.closeRecordingFile(room.RoomID)

	// 检查文件内容
	recordPath := filepath.Join(tempDir, fmt.Sprintf("%s_*.webm", room.RoomID))
	matches, err := filepath.Glob(recordPath)
	assert.NoError(t, err)
	assert.NotEmpty(t, matches)

	// 读取文件内容验证
	content, err := os.ReadFile(matches[0])
	assert.NoError(t, err)
	assert.Equal(t, testData, content)
}

// TestCloseRecordingFile 测试关闭录制文件功能
func TestCloseRecordingFile(t *testing.T) {
	// 创建临时目录用于测试
	tempDir := filepath.Join(os.TempDir(), fmt.Sprintf("live_test_%d", time.Now().Unix()))
	err := os.MkdirAll(tempDir, 0755)
	assert.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// 创建模拟服务
	mockRoomService := new(MockLiveRoomService)
	mockStreamService := new(MockStreamService)

	// 创建配置
	cfg := &config.Config{
		LiveStream: config.LiveStreamConfig{
			RecordPath: tempDir,
		},
		LiveConfig: config.LiveConfig{
			EnableRecording: true,
		},
	}

	// 创建logger
	logger, _ := zap.NewDevelopment()

	// 创建WebSocket处理器
	handler := NewWebSocketHandler(mockRoomService, mockStreamService, cfg, logger)

	// 创建测试房间
	room := &model.LiveRoom{
		RoomID:      "test_room_789",
		UserID:      1,
		Title:       "Test Room",
		Description: "Test Description",
		Category:    "Test",
	}

	// 设置模拟服务期望
	mockRoomService.On("UpdateRoom", room.RoomID, uint64(room.UserID), room.Title, room.Description, room.Category).Return(nil)

	// 创建录制文件
	err = handler.createRecordingFile(room)
	assert.NoError(t, err)

	// 验证文件句柄存在
	handler.recordingMutex.RLock()
	_, exists := handler.recordingFiles[room.RoomID]
	handler.recordingMutex.RUnlock()
	assert.True(t, exists)

	// 关闭录制文件
	handler.closeRecordingFile(room.RoomID)

	// 验证文件句柄已被移除
	handler.recordingMutex.RLock()
	_, exists = handler.recordingFiles[room.RoomID]
	handler.recordingMutex.RUnlock()
	assert.False(t, exists)
}
