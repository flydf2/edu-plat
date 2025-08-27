package handler

import (
	"encoding/json"
	"testing"
)

func TestNewWebSocketV2Handler(t *testing.T) {
	handler := NewWebSocketV2Handler()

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
	handler := NewWebSocketV2Handler()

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
	handler := NewWebSocketV2Handler()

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
	msg := Message{
		Type:      "test",
		Data:      "test data",
		StreamKey: "test_stream",
	}

	// 测试JSON序列化
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("JSON序列化失败: %v", err)
	}

	// 测试JSON反序列化
	var decodedMsg Message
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
	rtmpMsg := RTMPPushMessage{
		StreamKey: "test_stream",
		Action:    "start",
	}

	// 测试JSON序列化
	data, err := json.Marshal(rtmpMsg)
	if err != nil {
		t.Fatalf("RTMPPushMessage JSON序列化失败: %v", err)
	}

	// 测试JSON反序列化
	var decodedMsg RTMPPushMessage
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
	webrtcMsg := WebRTCPushMessage{
		StreamKey: "test_stream",
		Action:    "offer",
		SDP:       "test_sdp",
	}

	// 测试JSON序列化
	data, err := json.Marshal(webrtcMsg)
	if err != nil {
		t.Fatalf("WebRTCPushMessage JSON序列化失败: %v", err)
	}

	// 测试JSON反序列化
	var decodedMsg WebRTCPushMessage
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

	if decodedMsg.SDP != webrtcMsg.SDP {
		t.Errorf("SDP不匹配: 期望%s，实际%s", webrtcMsg.SDP, decodedMsg.SDP)
	}
}
