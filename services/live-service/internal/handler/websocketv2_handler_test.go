package handler

import (
	"encoding/json"
	"testing"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service/streaming"
	"go.uber.org/zap"
)

// 创建模拟的服务和配置
func createMockServices() (service.LiveRoomService, streaming.StreamService, *config.Config, *zap.Logger) {
	// 创建模拟的配置
	cfg := &config.Config{}

	// 创建模拟的日志记录器
	logger, _ := zap.NewDevelopment()

	// 返回nil服务（测试时不需要真实的服务）
	return nil, nil, cfg, logger
}

func TestNewWebSocketV2Handler(t *testing.T) {
	roomService, streamService, cfg, logger := createMockServices()
	handler := NewWebSocketV2Handler(roomService, streamService, cfg, logger)

	if handler == nil {
		t.Fatal("NewWebSocketV2Handler返回nil")
	}

	if handler.clients == nil {
		t.Error("clients map未初始化")
	}

	if handler.rtmpConnections == nil {
		t.Error("rtmpConnections map未初始化")
	}

	if handler.webrtcConnections == nil {
		t.Error("webrtcConnections map未初始化")
	}
}

func TestWebSocketV2Handler_GetStats(t *testing.T) {
	roomService, streamService, cfg, logger := createMockServices()
	handler := NewWebSocketV2Handler(roomService, streamService, cfg, logger)

	stats := handler.GetStats()

	if stats == nil {
		t.Fatal("GetStats返回nil")
	}

	// 检查必要的字段
	requiredFields := []string{"websocket_clients", "rtmp_streams", "webrtc_streams", "timestamp"}
	for _, field := range requiredFields {
		if _, exists := stats[field]; !exists {
			t.Errorf("缺少字段: %s", field)
		}
	}

	// 检查初始值
	if stats["websocket_clients"] != 0 {
		t.Errorf("期望websocket_clients为0，实际为%d", stats["websocket_clients"])
	}

	if stats["rtmp_streams"] != 0 {
		t.Errorf("期望rtmp_streams为0，实际为%d", stats["rtmp_streams"])
	}

	if stats["webrtc_streams"] != 0 {
		t.Errorf("期望webrtc_streams为0，实际为%d", stats["webrtc_streams"])
	}
}

func TestWebSocketV2Handler_Close(t *testing.T) {
	roomService, streamService, cfg, logger := createMockServices()
	handler := NewWebSocketV2Handler(roomService, streamService, cfg, logger)

	// 测试关闭空处理器
	handler.Close()

	// 验证所有map都被清空
	if len(handler.clients) != 0 {
		t.Error("关闭后clients map未清空")
	}

	if len(handler.rtmpConnections) != 0 {
		t.Error("关闭后rtmpConnections map未清空")
	}

	if len(handler.webrtcConnections) != 0 {
		t.Error("关闭后webrtcConnections map未清空")
	}
}

func TestMessage_JSON(t *testing.T) {
	msg := WebSocketV2Message{
		Type:      "test",
		Payload:   "test data",
		StreamKey: "test_stream",
	}

	// 测试JSON序列化
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("JSON序列化失败: %v", err)
	}

	// 测试JSON反序列化
	var decodedMsg WebSocketV2Message
	err = json.Unmarshal(data, &decodedMsg)
	if err != nil {
		t.Fatalf("JSON反序列化失败: %v", err)
	}

	if decodedMsg.Type != msg.Type {
		t.Errorf("Type不匹配: 期望%s，实际%s", msg.Type, decodedMsg.Type)
	}

	if decodedMsg.StreamKey != msg.StreamKey {
		t.Errorf("StreamKey不匹配: 期望%s，实际%s", msg.StreamKey, decodedMsg.StreamKey)
	}
}

func TestRTMPPushMessage_JSON(t *testing.T) {
	rtmpMsg := WebSocketV2Message{
		StreamKey: "test_stream",
		Action:    "start",
	}

	// 测试JSON序列化
	data, err := json.Marshal(rtmpMsg)
	if err != nil {
		t.Fatalf("RTMPPushMessage JSON序列化失败: %v", err)
	}

	// 测试JSON反序列化
	var decodedMsg WebSocketV2Message
	err = json.Unmarshal(data, &decodedMsg)
	if err != nil {
		t.Fatalf("RTMPPushMessage JSON反序列化失败: %v", err)
	}

	if decodedMsg.StreamKey != rtmpMsg.StreamKey {
		t.Errorf("StreamKey不匹配: 期望%s，实际%s", rtmpMsg.StreamKey, decodedMsg.StreamKey)
	}

	if decodedMsg.Action != rtmpMsg.Action {
		t.Errorf("Action不匹配: 期望%s，实际%s", rtmpMsg.Action, decodedMsg.Action)
	}
}

func TestWebRTCPushMessage_JSON(t *testing.T) {
	webrtcMsg := WebSocketV2Message{
		StreamKey: "test_stream",
		Action:    "offer",
		Sdp:       "test_sdp",
	}

	// 测试JSON序列化
	data, err := json.Marshal(webrtcMsg)
	if err != nil {
		t.Fatalf("WebRTCPushMessage JSON序列化失败: %v", err)
	}

	// 测试JSON反序列化
	var decodedMsg WebSocketV2Message
	err = json.Unmarshal(data, &decodedMsg)
	if err != nil {
		t.Fatalf("WebRTCPushMessage JSON反序列化失败: %v", err)
	}

	if decodedMsg.StreamKey != webrtcMsg.StreamKey {
		t.Errorf("StreamKey不匹配: 期望%s，实际%s", webrtcMsg.StreamKey, decodedMsg.StreamKey)
	}

	if decodedMsg.Action != webrtcMsg.Action {
		t.Errorf("Action不匹配: 期望%s，实际%s", webrtcMsg.Action, decodedMsg.Action)
	}

	if decodedMsg.Sdp != webrtcMsg.Sdp {
		t.Errorf("SDP不匹配: 期望%s，实际%s", webrtcMsg.Sdp, decodedMsg.Sdp)
	}
}
