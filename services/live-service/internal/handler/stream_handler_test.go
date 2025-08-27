package handler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestStreamHandler_GetStreamStatus(t *testing.T) {
	// 设置测试配置
	cfg := &config.Config{
		LiveStream: config.LiveStreamConfig{
			HLSPath: "/tmp/hls",
		},
	}

	// 创建模拟依赖
	mockStreamRepo := repository.NewMockStreamRepository()
	mockRoomRepo := repository.NewMockLiveRoomRepository()
	streamService := service.NewStreamServerService(mockRoomRepo, mockStreamRepo)

	// 创建处理器
	handler := NewStreamHandler(streamService, cfg)

	// 设置Gin为测试模式
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// 注册路由
	apiV1 := router.Group("/api/v1/live")
	handler.RegisterRoutes(apiV1)

	// 创建测试请求
	req, _ := http.NewRequest("GET", "/api/v1/live/stream/test-room/status", nil)
	w := httptest.NewRecorder()

	// 执行请求
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestStreamHandler_GetPlayURLs(t *testing.T) {
	// 设置测试配置
	cfg := &config.Config{
		LiveStream: config.LiveStreamConfig{
			HLSPath: "/tmp/hls",
		},
	}

	// 创建模拟依赖
	mockStreamRepo := repository.NewMockStreamRepository()
	mockRoomRepo := repository.NewMockLiveRoomRepository()
	streamService := service.NewStreamServerService(mockRoomRepo, mockStreamRepo)

	// 创建处理器
	handler := NewStreamHandler(streamService, cfg)

	// 设置Gin为测试模式
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// 注册路由
	apiV1 := router.Group("/api/v1/live")
	handler.RegisterRoutes(apiV1)

	// 创建测试请求
	req, _ := http.NewRequest("GET", "/api/v1/live/stream/test-room/urls", nil)
	w := httptest.NewRecorder()

	// 执行请求
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// MockLiveRoomRepository 模拟直播间仓库
type MockLiveRoomRepository struct{}

func (m *MockLiveRoomRepository) GetByRoomID(roomID string) (*model.LiveRoom, error) {
	return nil, fmt.Errorf("房间不存在")
}

func (m *MockLiveRoomRepository) GetByStreamKey(streamKey string) (*model.LiveRoom, error) {
	return nil, fmt.Errorf("流密钥无效")
}

func (m *MockLiveRoomRepository) Update(room *model.LiveRoom) error {
	return nil
}

// 实现其他必需的方法...
func (m *MockLiveRoomRepository) Create(room *model.LiveRoom) error                  { return nil }
func (m *MockLiveRoomRepository) Delete(id uint) error                               { return nil }
func (m *MockLiveRoomRepository) GetByID(id uint) (*model.LiveRoom, error)           { return nil, nil }
func (m *MockLiveRoomRepository) GetByUserID(userID uint) ([]*model.LiveRoom, error) { return nil, nil }
func (m *MockLiveRoomRepository) List(page, pageSize int, keyword string) ([]*model.LiveRoom, int64, error) {
	return nil, 0, nil
}
func (m *MockLiveRoomRepository) UpdateViewerCount(roomID string, count int) error { return nil }
func (m *MockLiveRoomRepository) IncrementLikeCount(roomID string) error           { return nil }
func (m *MockLiveRoomRepository) IncrementShareCount(roomID string) error          { return nil }
func (m *MockLiveRoomRepository) GetActiveByUserID(userID uint64) (*model.LiveRoom, error) {
	return nil, nil
}
