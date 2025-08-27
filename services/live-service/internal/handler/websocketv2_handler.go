package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/nareix/joy4/format/rtmp"
	"github.com/pion/webrtc/v3"
)

// WebSocketV2Handler 处理WebSocket v2版本的连接
type WebSocketV2Handler struct {
	upgrader websocket.Upgrader
	clients  map[*websocket.Conn]bool
	mutex    sync.RWMutex

	// RTMP推流相关
	rtmpConnections map[string]*rtmp.Conn
	rtmpMutex       sync.RWMutex

	// WebRTC推流相关
	webrtcConnections map[string]*webrtc.PeerConnection
	webrtcMutex       sync.RWMutex
}

// NewWebSocketV2Handler 创建新的WebSocket v2处理器
func NewWebSocketV2Handler() *WebSocketV2Handler {
	return &WebSocketV2Handler{
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // 允许所有来源，生产环境应该限制
			},
		},
		clients:           make(map[*websocket.Conn]bool),
		rtmpConnections:   make(map[string]*rtmp.Conn),
		webrtcConnections: make(map[string]*webrtc.PeerConnection),
	}
}

// HandleWebSocket 处理WebSocket连接
func (h *WebSocketV2Handler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket升级失败: %v", err)
		return
	}

	h.mutex.Lock()
	h.clients[conn] = true
	h.mutex.Unlock()

	log.Printf("新的WebSocket连接建立: %s", conn.RemoteAddr())

	// 启动goroutine处理连接
	go h.handleConnection(conn)
}

// handleConnection 处理单个WebSocket连接
func (h *WebSocketV2Handler) handleConnection(conn *websocket.Conn) {
	defer func() {
		h.mutex.Lock()
		delete(h.clients, conn)
		h.mutex.Unlock()
		conn.Close()
		log.Printf("WebSocket连接关闭: %s", conn.RemoteAddr())
	}()

	for {
		// 读取消息
		_, message, err := conn.ReadMessage()
		if err != nil {
			log.Printf("读取WebSocket消息失败: %v", err)
			break
		}

		// 解析消息
		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("解析消息失败: %v", err)
			continue
		}

		// 处理消息
		h.handleMessage(conn, msg)
	}
}

// Message WebSocket消息结构
type Message struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	StreamKey string      `json:"stream_key,omitempty"`
}

// RTMP推流消息
type RTMPPushMessage struct {
	StreamKey string `json:"stream_key"`
	Action    string `json:"action"` // start, stop
}

// WebRTC推流消息
type WebRTCPushMessage struct {
	StreamKey string `json:"stream_key"`
	Action    string `json:"action"` // start, stop
	SDP       string `json:"sdp,omitempty"`
}

// handleMessage 处理不同类型的消息
func (h *WebSocketV2Handler) handleMessage(conn *websocket.Conn, msg Message) {
	switch msg.Type {
	case "rtmp_push":
		h.handleRTMPPush(conn, msg)
	case "webrtc_push":
		h.handleWebRTCPush(conn, msg)
	case "ping":
		h.sendMessage(conn, Message{Type: "pong"})
	default:
		log.Printf("未知消息类型: %s", msg.Type)
	}
}

// handleRTMPPush 处理RTMP推流
func (h *WebSocketV2Handler) handleRTMPPush(conn *websocket.Conn, msg Message) {
	var rtmpMsg RTMPPushMessage
	dataBytes, _ := json.Marshal(msg.Data)
	json.Unmarshal(dataBytes, &rtmpMsg)

	switch rtmpMsg.Action {
	case "start":
		h.startRTMPPush(conn, rtmpMsg.StreamKey)
	case "stop":
		h.stopRTMPPush(rtmpMsg.StreamKey)
	default:
		h.sendMessage(conn, Message{Type: "error", Data: "无效的RTMP推流操作"})
	}
}

// startRTMPPush 开始RTMP推流
func (h *WebSocketV2Handler) startRTMPPush(conn *websocket.Conn, streamKey string) {
	h.rtmpMutex.Lock()
	defer h.rtmpMutex.Unlock()

	// 检查是否已经存在连接
	if _, exists := h.rtmpConnections[streamKey]; exists {
		h.sendMessage(conn, Message{Type: "error", Data: "推流已在进行中"})
		return
	}

	// 连接到SRS服务器
	rtmpURL := fmt.Sprintf("rtmp://localhost:1935/live/%s", streamKey)
	rtmpConn, err := rtmp.Dial(rtmpURL)
	if err != nil {
		log.Printf("RTMP连接失败: %v", err)
		h.sendMessage(conn, Message{Type: "error", Data: "RTMP连接失败"})
		return
	}

	h.rtmpConnections[streamKey] = rtmpConn

	// 发送成功消息
	h.sendMessage(conn, Message{
		Type: "rtmp_push_started",
		Data: map[string]string{
			"stream_key": streamKey,
			"rtmp_url":   rtmpURL,
		},
	})

	log.Printf("RTMP推流开始: %s", streamKey)
}

// stopRTMPPush 停止RTMP推流
func (h *WebSocketV2Handler) stopRTMPPush(streamKey string) {
	h.rtmpMutex.Lock()
	defer h.rtmpMutex.Unlock()

	if rtmpConn, exists := h.rtmpConnections[streamKey]; exists {
		rtmpConn.Close()
		delete(h.rtmpConnections, streamKey)
		log.Printf("RTMP推流停止: %s", streamKey)
	}
}

// handleWebRTCPush 处理WebRTC推流
func (h *WebSocketV2Handler) handleWebRTCPush(conn *websocket.Conn, msg Message) {
	var webrtcMsg WebRTCPushMessage
	dataBytes, _ := json.Marshal(msg.Data)
	json.Unmarshal(dataBytes, &webrtcMsg)

	switch webrtcMsg.Action {
	case "start":
		h.startWebRTCPush(conn, webrtcMsg.StreamKey)
	case "offer":
		h.handleWebRTCOffer(conn, webrtcMsg.StreamKey, webrtcMsg.SDP)
	case "stop":
		h.stopWebRTCPush(webrtcMsg.StreamKey)
	default:
		h.sendMessage(conn, Message{Type: "error", Data: "无效的WebRTC推流操作"})
	}
}

// startWebRTCPush 开始WebRTC推流
func (h *WebSocketV2Handler) startWebRTCPush(conn *websocket.Conn, streamKey string) {
	h.webrtcMutex.Lock()
	defer h.webrtcMutex.Unlock()

	// 检查是否已经存在连接
	if _, exists := h.webrtcConnections[streamKey]; exists {
		h.sendMessage(conn, Message{Type: "error", Data: "WebRTC推流已在进行中"})
		return
	}

	// 创建WebRTC配置
	config := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{
				URLs: []string{"stun:stun.l.google.com:19302"},
			},
		},
	}

	// 创建PeerConnection
	peerConnection, err := webrtc.NewPeerConnection(config)
	if err != nil {
		log.Printf("创建WebRTC连接失败: %v", err)
		h.sendMessage(conn, Message{Type: "error", Data: "WebRTC连接创建失败"})
		return
	}

	h.webrtcConnections[streamKey] = peerConnection

	// 设置连接状态变化回调
	peerConnection.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		log.Printf("WebRTC连接状态变化 [%s]: %s", streamKey, s.String())

		if s == webrtc.PeerConnectionStateConnected {
			h.sendMessage(conn, Message{
				Type: "webrtc_connected",
				Data: map[string]string{"stream_key": streamKey},
			})
		}
	})

	// 发送成功消息
	h.sendMessage(conn, Message{
		Type: "webrtc_push_started",
		Data: map[string]string{
			"stream_key":  streamKey,
			"webrtc_port": "8000",
		},
	})

	log.Printf("WebRTC推流准备就绪: %s", streamKey)
}

// handleWebRTCOffer 处理WebRTC Offer
func (h *WebSocketV2Handler) handleWebRTCOffer(conn *websocket.Conn, streamKey, sdp string) {
	h.webrtcMutex.RLock()
	peerConnection, exists := h.webrtcConnections[streamKey]
	h.webrtcMutex.RUnlock()

	if !exists {
		h.sendMessage(conn, Message{Type: "error", Data: "WebRTC连接不存在"})
		return
	}

	// 设置远程描述
	offer := webrtc.SessionDescription{
		Type: webrtc.SDPTypeOffer,
		SDP:  sdp,
	}

	if err := peerConnection.SetRemoteDescription(offer); err != nil {
		log.Printf("设置远程描述失败: %v", err)
		h.sendMessage(conn, Message{Type: "error", Data: "设置远程描述失败"})
		return
	}

	// 创建应答
	answer, err := peerConnection.CreateAnswer(nil)
	if err != nil {
		log.Printf("创建应答失败: %v", err)
		h.sendMessage(conn, Message{Type: "error", Data: "创建应答失败"})
		return
	}

	// 设置本地描述
	if err := peerConnection.SetLocalDescription(answer); err != nil {
		log.Printf("设置本地描述失败: %v", err)
		h.sendMessage(conn, Message{Type: "error", Data: "设置本地描述失败"})
		return
	}

	// 发送应答
	h.sendMessage(conn, Message{
		Type: "webrtc_answer",
		Data: map[string]string{
			"stream_key": streamKey,
			"sdp":        answer.SDP,
		},
	})

	log.Printf("WebRTC Offer处理完成: %s", streamKey)
}

// stopWebRTCPush 停止WebRTC推流
func (h *WebSocketV2Handler) stopWebRTCPush(streamKey string) {
	h.webrtcMutex.Lock()
	defer h.webrtcMutex.Unlock()

	if peerConnection, exists := h.webrtcConnections[streamKey]; exists {
		peerConnection.Close()
		delete(h.webrtcConnections, streamKey)
		log.Printf("WebRTC推流停止: %s", streamKey)
	}
}

// sendMessage 发送消息到WebSocket客户端
func (h *WebSocketV2Handler) sendMessage(conn *websocket.Conn, msg Message) {
	messageBytes, err := json.Marshal(msg)
	if err != nil {
		log.Printf("序列化消息失败: %v", err)
		return
	}

	if err := conn.WriteMessage(websocket.TextMessage, messageBytes); err != nil {
		log.Printf("发送消息失败: %v", err)
	}
}

// BroadcastMessage 广播消息到所有连接的客户端
func (h *WebSocketV2Handler) BroadcastMessage(msg Message) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	messageBytes, err := json.Marshal(msg)
	if err != nil {
		log.Printf("序列化广播消息失败: %v", err)
		return
	}

	for client := range h.clients {
		if err := client.WriteMessage(websocket.TextMessage, messageBytes); err != nil {
			log.Printf("广播消息失败: %v", err)
			// 移除失败的客户端
			delete(h.clients, client)
			client.Close()
		}
	}
}

// GetStats 获取连接统计信息
func (h *WebSocketV2Handler) GetStats() map[string]interface{} {
	h.mutex.RLock()
	h.rtmpMutex.RLock()
	h.webrtcMutex.RLock()
	defer h.mutex.RUnlock()
	defer h.rtmpMutex.RUnlock()
	defer h.webrtcMutex.RUnlock()

	return map[string]interface{}{
		"websocket_clients": len(h.clients),
		"rtmp_streams":      len(h.rtmpConnections),
		"webrtc_streams":    len(h.webrtcConnections),
		"timestamp":         time.Now().Unix(),
	}
}

// Close 关闭所有连接
func (h *WebSocketV2Handler) Close() {
	h.mutex.Lock()
	for client := range h.clients {
		client.Close()
	}
	h.clients = make(map[*websocket.Conn]bool)
	h.mutex.Unlock()

	h.rtmpMutex.Lock()
	for _, conn := range h.rtmpConnections {
		conn.Close()
	}
	h.rtmpConnections = make(map[string]*rtmp.Conn)
	h.rtmpMutex.Unlock()

	h.webrtcMutex.Lock()
	for _, conn := range h.webrtcConnections {
		conn.Close()
	}
	h.webrtcConnections = make(map[string]*webrtc.PeerConnection)
	h.webrtcMutex.Unlock()

	log.Println("WebSocketV2Handler已关闭")
}
