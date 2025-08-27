package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/nareix/joy4/format/rtmp"
	"github.com/pion/webrtc/v3"
	"go.uber.org/zap"
)

// WebSocketV2Handler 处理WebSocket v2版本的连接
type WebSocketV2Handler struct {
	roomService   service.LiveRoomService
	streamService service.StreamServerService
	config        *config.Config
	logger        *zap.Logger

	upgrader websocket.Upgrader
	clients  map[string]*websocket.Conn // streamKey -> conn
	mutex    sync.RWMutex

	// RTMP推流相关
	rtmpConnections map[string]*rtmp.Conn
	rtmpMutex       sync.RWMutex

	// WebRTC推流相关
	webrtcConnections map[string]*webrtc.PeerConnection
	webrtcMutex       sync.RWMutex

	// 观看者连接管理
	viewerConnections map[string]map[string]*websocket.Conn // roomId -> connectionId -> conn
	viewerMutex       sync.RWMutex
}

// NewWebSocketV2Handler 创建新的WebSocket v2处理器
func NewWebSocketV2Handler(
	roomService service.LiveRoomService,
	streamService service.StreamServerService,
	cfg *config.Config,
	logger *zap.Logger,
) *WebSocketV2Handler {
	return &WebSocketV2Handler{
		roomService:   roomService,
		streamService: streamService,
		config:        cfg,
		logger:        logger,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // 允许所有来源，生产环境应该限制
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
		clients:           make(map[string]*websocket.Conn),
		rtmpConnections:   make(map[string]*rtmp.Conn),
		webrtcConnections: make(map[string]*webrtc.PeerConnection),
		viewerConnections: make(map[string]map[string]*websocket.Conn),
	}
}

// RegisterRoutes 注册WebSocket v2相关路由
func (h *WebSocketV2Handler) RegisterRoutes(router *gin.RouterGroup) {
	// WebSocket v2通用端点
	router.GET("/ws", h.HandleWebSocket)

	// WebSocket推流端点
	router.GET("/ws/publish/:streamKey", h.HandlePublishWebSocket)

	// WebSocket观看端点
	router.GET("/ws/watch/:roomId", h.HandleWatchWebSocket)
}

// HandleWebSocket 处理WebSocket连接（通用端点）
func (h *WebSocketV2Handler) HandleWebSocket(c *gin.Context) {
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Error("WebSocket升级失败", zap.Error(err))
		return
	}

	// 生成连接ID
	connectionId := fmt.Sprintf("general_%d", time.Now().UnixNano())

	h.mutex.Lock()
	h.clients[connectionId] = conn
	h.mutex.Unlock()

	h.logger.Info("新的WebSocket连接建立", zap.String("connectionId", connectionId), zap.String("remoteAddr", conn.RemoteAddr().String()))

	// 启动goroutine处理连接
	go h.handleGeneralConnection(conn, connectionId)
}

// HandlePublishWebSocket 处理WebSocket推流连接
func (h *WebSocketV2Handler) HandlePublishWebSocket(c *gin.Context) {
	streamKey := c.Param("streamKey")
	if streamKey == "" {
		response.BadRequest(c, "Stream key cannot be empty")
		return
	}

	// 升级HTTP连接到WebSocket
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Error("Failed to upgrade WebSocket connection", zap.Error(err))
		return
	}
	defer conn.Close()

	// 添加连接到连接池
	h.addConnection(streamKey, conn)
	defer h.removeConnection(streamKey)

	// 发送连接成功消息
	successMsg := WebSocketV2Message{
		Type:      "connected",
		Payload:   "WebSocket v2 streaming connection established",
		Timestamp: time.Now().Unix(),
	}
	conn.WriteJSON(successMsg)

	// 处理WebSocket连接
	h.handlePublishConnection(conn, streamKey)
}

// HandleWatchWebSocket 处理WebSocket观看连接
func (h *WebSocketV2Handler) HandleWatchWebSocket(c *gin.Context) {
	roomId := c.Param("roomId")
	if roomId == "" {
		response.BadRequest(c, "Room ID cannot be empty")
		return
	}

	// 升级HTTP连接到WebSocket
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Error("Failed to upgrade WebSocket connection", zap.Error(err))
		return
	}
	defer conn.Close()

	// 生成观看者连接ID
	connectionId := fmt.Sprintf("%s_%d", roomId, time.Now().UnixNano())

	// 添加观看者连接
	h.addViewerConnection(roomId, connectionId, conn)
	defer h.removeViewerConnection(roomId, connectionId)

	// 发送连接成功消息
	successMsg := WebSocketV2Message{
		Type:      "connected",
		Payload:   "WebSocket v2 watching connection established",
		Timestamp: time.Now().Unix(),
	}
	conn.WriteJSON(successMsg)

	// 发送房间信息
	room, err := h.roomService.GetRoom(roomId)
	if err == nil {
		roomInfoMsg := WebSocketV2Message{
			Type:      "room_info",
			Payload:   room,
			Timestamp: time.Now().Unix(),
		}
		conn.WriteJSON(roomInfoMsg)
	}

	// 处理WebSocket连接
	h.handleWatchConnection(conn, roomId, connectionId)
}

// handleGeneralConnection 处理通用WebSocket连接
func (h *WebSocketV2Handler) handleGeneralConnection(conn *websocket.Conn, connectionId string) {
	defer func() {
		h.mutex.Lock()
		delete(h.clients, connectionId)
		h.mutex.Unlock()
		conn.Close()
		h.logger.Info("WebSocket连接关闭", zap.String("connectionId", connectionId))
	}()

	for {
		// 读取消息
		_, message, err := conn.ReadMessage()
		if err != nil {
			h.logger.Error("读取WebSocket消息失败", zap.Error(err), zap.String("connectionId", connectionId))
			break
		}

		// 解析消息
		var msg WebSocketV2Message
		if err := json.Unmarshal(message, &msg); err != nil {
			h.logger.Error("解析消息失败", zap.Error(err), zap.String("connectionId", connectionId))
			continue
		}

		// 处理消息
		h.handleMessage(conn, msg, connectionId)
	}
}

// handlePublishConnection 处理推流连接
func (h *WebSocketV2Handler) handlePublishConnection(conn *websocket.Conn, streamKey string) {
	// 获取房间信息
	room, err := h.roomService.GetRoomByStreamKey(streamKey)
	if err != nil {
		errorMsg := WebSocketV2Message{
			Type:      "error",
			Payload:   "Invalid stream key",
			Timestamp: time.Now().Unix(),
		}
		conn.WriteJSON(errorMsg)
		return
	}

	// 更新房间状态为直播中
	if err := h.streamService.StartStream(room.RoomID, uint64(room.UserID)); err != nil {
		errorMsg := WebSocketV2Message{
			Type:      "error",
			Payload:   fmt.Sprintf("Failed to start streaming: %v", err),
			Timestamp: time.Now().Unix(),
		}
		conn.WriteJSON(errorMsg)
		return
	}

	// 通知所有观看者直播已开始
	h.broadcastToViewers(room.RoomID, WebSocketV2Message{
		Type:      "stream_started",
		Payload:   "Live streaming started",
		Timestamp: time.Now().Unix(),
	})

	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			h.logger.Error("Failed to read message", zap.Error(err), zap.String("streamKey", streamKey))
			break
		}

		switch messageType {
		case websocket.TextMessage:
			h.logger.Info("Received text message", zap.String("message", string(message)), zap.String("streamKey", streamKey))
			h.handlePublishTextMessage(conn, message, room)
		case websocket.BinaryMessage:
			h.logger.Info("Received binary message", zap.Int("size", len(message)), zap.String("streamKey", streamKey))
			h.handlePublishBinaryMessage(conn, message, room)
		}
	}

	// 连接断开时停止推流
	if err := h.streamService.StopStream(room.RoomID, uint64(room.UserID)); err != nil {
		h.logger.Error("Failed to stop streaming", zap.Error(err))
	}

	// 通知所有观看者直播已结束
	h.broadcastToViewers(room.RoomID, WebSocketV2Message{
		Type:      "stream_stopped",
		Payload:   "Live streaming ended",
		Timestamp: time.Now().Unix(),
	})
}

// handleWatchConnection 处理观看连接
func (h *WebSocketV2Handler) handleWatchConnection(conn *websocket.Conn, roomId, connectionId string) {
	// 发送心跳消息保持连接
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			heartbeatMsg := WebSocketV2Message{
				Type:      "heartbeat",
				Payload:   time.Now().Unix(),
				Timestamp: time.Now().Unix(),
			}

			err := conn.WriteJSON(heartbeatMsg)
			if err != nil {
				h.logger.Error("Failed to send heartbeat message", zap.Error(err))
				return
			}
		}
	}
}

// handlePublishTextMessage 处理推流文本消息
func (h *WebSocketV2Handler) handlePublishTextMessage(conn *websocket.Conn, message []byte, room *model.LiveRoom) {
	var wsMessage WebSocketV2Message
	if err := json.Unmarshal(message, &wsMessage); err != nil {
		h.logger.Error("Failed to parse WebSocket message", zap.Error(err))
		return
	}

	switch wsMessage.Type {
	case "rtmp_push":
		h.handleRTMPPush(conn, wsMessage)
	case "webrtc_push":
		h.handleWebRTCPush(conn, wsMessage)
	case "init":
		h.handleInitPublish(conn, room)
	case "start":
		h.handleStartPublish(conn, room)
	case "stop":
		h.handleStopPublish(conn, room)
	case "ping":
		h.sendMessage(conn, WebSocketV2Message{Type: "pong", Timestamp: time.Now().Unix()})
	default:
		unknownMsg := WebSocketV2Message{
			Type:      "error",
			Payload:   fmt.Sprintf("Unknown message type: %s", wsMessage.Type),
			Timestamp: time.Now().Unix(),
		}
		conn.WriteJSON(unknownMsg)
	}
}

// handlePublishBinaryMessage 处理推流二进制消息
func (h *WebSocketV2Handler) handlePublishBinaryMessage(conn *websocket.Conn, message []byte, room *model.LiveRoom) {
	// 记录接收到的二进制数据大小
	h.logger.Info("Received binary data", zap.Int("size", len(message)), zap.String("roomId", room.RoomID))

	// 将音视频数据广播给所有观看者
	h.broadcastToViewers(room.RoomID, message)

	// 添加确认日志
	if len(message) > 0 {
		h.logger.Info("Broadcasted binary data to viewers",
			zap.Int("size", len(message)),
			zap.String("roomId", room.RoomID))
	}
}

// handleInitPublish 处理初始化推流
func (h *WebSocketV2Handler) handleInitPublish(conn *websocket.Conn, room *model.LiveRoom) {
	responseMsg := WebSocketV2Message{
		Type:      "stream-ready",
		Payload:   "Streaming service is ready",
		Timestamp: time.Now().Unix(),
	}
	conn.WriteJSON(responseMsg)
}

// handleStartPublish 处理开始推流
func (h *WebSocketV2Handler) handleStartPublish(conn *websocket.Conn, room *model.LiveRoom) {
	responseMsg := WebSocketV2Message{
		Type:      "stream-started",
		Payload:   "Streaming started",
		Timestamp: time.Now().Unix(),
	}
	conn.WriteJSON(responseMsg)

	// 通知所有观看者
	h.broadcastToViewers(room.RoomID, WebSocketV2Message{
		Type:      "stream_started",
		Payload:   "Live streaming started",
		Timestamp: time.Now().Unix(),
	})
}

// handleStopPublish 处理停止推流
func (h *WebSocketV2Handler) handleStopPublish(conn *websocket.Conn, room *model.LiveRoom) {
	responseMsg := WebSocketV2Message{
		Type:      "stream-stopped",
		Payload:   "Streaming stopped",
		Timestamp: time.Now().Unix(),
	}
	conn.WriteJSON(responseMsg)

	// 通知所有观看者
	h.broadcastToViewers(room.RoomID, WebSocketV2Message{
		Type:      "stream_stopped",
		Payload:   "Live streaming ended",
		Timestamp: time.Now().Unix(),
	})
}

// handleMessage 处理不同类型的消息
func (h *WebSocketV2Handler) handleMessage(conn *websocket.Conn, msg WebSocketV2Message, connectionId string) {
	switch msg.Type {
	case "rtmp_push":
		h.handleRTMPPush(conn, msg)
	case "webrtc_push":
		h.handleWebRTCPush(conn, msg)
	case "ping":
		h.sendMessage(conn, WebSocketV2Message{Type: "pong", Timestamp: time.Now().Unix()})
	default:
		h.logger.Warn("未知消息类型", zap.String("type", msg.Type), zap.String("connectionId", connectionId))
	}
}

// handleRTMPPush 处理RTMP推流
func (h *WebSocketV2Handler) handleRTMPPush(conn *websocket.Conn, msg WebSocketV2Message) {
	switch msg.Action {
	case "start":
		h.startRTMPPush(conn, msg.StreamKey)
	case "stop":
		h.stopRTMPPush(msg.StreamKey)
	default:
		h.sendMessage(conn, WebSocketV2Message{Type: "error", Payload: "无效的RTMP推流操作", Timestamp: time.Now().Unix()})
	}
}

// startRTMPPush 开始RTMP推流
func (h *WebSocketV2Handler) startRTMPPush(conn *websocket.Conn, streamKey string) {
	h.rtmpMutex.Lock()
	defer h.rtmpMutex.Unlock()

	// 检查是否已经存在连接
	if _, exists := h.rtmpConnections[streamKey]; exists {
		h.sendMessage(conn, WebSocketV2Message{Type: "error", Payload: "推流已在进行中", Timestamp: time.Now().Unix()})
		return
	}

	// 连接到SRS服务器
	rtmpURL := fmt.Sprintf("rtmp://localhost:1935/live/%s", streamKey)
	rtmpConn, err := rtmp.Dial(rtmpURL)
	if err != nil {
		h.logger.Error("RTMP连接失败", zap.Error(err), zap.String("streamKey", streamKey))
		h.sendMessage(conn, WebSocketV2Message{Type: "error", Payload: "RTMP连接失败", Timestamp: time.Now().Unix()})
		return
	}

	h.rtmpConnections[streamKey] = rtmpConn

	// 发送成功消息
	h.sendMessage(conn, WebSocketV2Message{
		Type:      "rtmp_push_started",
		StreamKey: streamKey,
		RtmpURL:   rtmpURL,
		Timestamp: time.Now().Unix(),
	})

	h.logger.Info("RTMP推流开始", zap.String("streamKey", streamKey))
}

// stopRTMPPush 停止RTMP推流
func (h *WebSocketV2Handler) stopRTMPPush(streamKey string) {
	h.rtmpMutex.Lock()
	defer h.rtmpMutex.Unlock()

	if rtmpConn, exists := h.rtmpConnections[streamKey]; exists {
		rtmpConn.Close()
		delete(h.rtmpConnections, streamKey)
		h.logger.Info("RTMP推流停止", zap.String("streamKey", streamKey))
	}
}

// handleWebRTCPush 处理WebRTC推流
func (h *WebSocketV2Handler) handleWebRTCPush(conn *websocket.Conn, msg WebSocketV2Message) {
	switch msg.Action {
	case "start":
		h.startWebRTCPush(conn, msg.StreamKey)
	case "offer":
		h.handleWebRTCOffer(conn, msg.StreamKey, msg.Payload.(string))
	case "stop":
		h.stopWebRTCPush(msg.StreamKey)
	default:
		h.sendMessage(conn, WebSocketV2Message{Type: "error", Payload: "无效的WebRTC推流操作", Timestamp: time.Now().Unix()})
	}
}

// startWebRTCPush 开始WebRTC推流
func (h *WebSocketV2Handler) startWebRTCPush(conn *websocket.Conn, streamKey string) {
	h.webrtcMutex.Lock()
	defer h.webrtcMutex.Unlock()

	// 检查是否已经存在连接
	if _, exists := h.webrtcConnections[streamKey]; exists {
		h.sendMessage(conn, WebSocketV2Message{Type: "error", Payload: "WebRTC推流已在进行中", Timestamp: time.Now().Unix()})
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
		h.logger.Error("创建WebRTC连接失败", zap.Error(err), zap.String("streamKey", streamKey))
		h.sendMessage(conn, WebSocketV2Message{Type: "error", Payload: "WebRTC连接创建失败", Timestamp: time.Now().Unix()})
		return
	}

	h.webrtcConnections[streamKey] = peerConnection

	// 设置连接状态变化回调
	peerConnection.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		h.logger.Info("WebRTC连接状态变化", zap.String("streamKey", streamKey), zap.String("state", s.String()))

		if s == webrtc.PeerConnectionStateConnected {
			h.sendMessage(conn, WebSocketV2Message{
				Type:      "webrtc_connected",
				Payload:   map[string]string{"stream_key": streamKey},
				Timestamp: time.Now().Unix(),
			})
		}
	})

	// 发送成功消息
	h.sendMessage(conn, WebSocketV2Message{
		Type:       "webrtc_push_started",
		StreamKey:  streamKey,
		WebrtcPort: "8000",
		Timestamp:  time.Now().Unix(),
	})

	h.logger.Info("WebRTC推流准备就绪", zap.String("streamKey", streamKey))
}

// handleWebRTCOffer 处理WebRTC Offer
func (h *WebSocketV2Handler) handleWebRTCOffer(conn *websocket.Conn, streamKey, sdp string) {
	h.webrtcMutex.RLock()
	peerConnection, exists := h.webrtcConnections[streamKey]
	h.webrtcMutex.RUnlock()

	if !exists {
		h.sendMessage(conn, WebSocketV2Message{Type: "error", Payload: "WebRTC连接不存在", Timestamp: time.Now().Unix()})
		return
	}

	// 设置远程描述
	offer := webrtc.SessionDescription{
		Type: webrtc.SDPTypeOffer,
		SDP:  sdp,
	}

	if err := peerConnection.SetRemoteDescription(offer); err != nil {
		h.logger.Error("设置远程描述失败", zap.Error(err), zap.String("streamKey", streamKey))
		h.sendMessage(conn, WebSocketV2Message{Type: "error", Payload: "设置远程描述失败", Timestamp: time.Now().Unix()})
		return
	}

	// 创建应答
	answer, err := peerConnection.CreateAnswer(nil)
	if err != nil {
		h.logger.Error("创建应答失败", zap.Error(err), zap.String("streamKey", streamKey))
		h.sendMessage(conn, WebSocketV2Message{Type: "error", Payload: "创建应答失败", Timestamp: time.Now().Unix()})
		return
	}

	// 设置本地描述
	if err := peerConnection.SetLocalDescription(answer); err != nil {
		h.logger.Error("设置本地描述失败", zap.Error(err), zap.String("streamKey", streamKey))
		h.sendMessage(conn, WebSocketV2Message{Type: "error", Payload: "设置本地描述失败", Timestamp: time.Now().Unix()})
		return
	}

	// 发送应答
	h.sendMessage(conn, WebSocketV2Message{
		Type:      "webrtc_answer",
		StreamKey: streamKey,
		Sdp:       answer.SDP,
		Timestamp: time.Now().Unix(),
	})

	h.logger.Info("WebRTC Offer处理完成", zap.String("streamKey", streamKey))
}

// stopWebRTCPush 停止WebRTC推流
func (h *WebSocketV2Handler) stopWebRTCPush(streamKey string) {
	h.webrtcMutex.Lock()
	defer h.webrtcMutex.Unlock()

	if peerConnection, exists := h.webrtcConnections[streamKey]; exists {
		peerConnection.Close()
		delete(h.webrtcConnections, streamKey)
		h.logger.Info("WebRTC推流停止", zap.String("streamKey", streamKey))
	}
}

// sendMessage 发送消息到WebSocket客户端
func (h *WebSocketV2Handler) sendMessage(conn *websocket.Conn, msg WebSocketV2Message) {
	if err := conn.WriteJSON(msg); err != nil {
		h.logger.Error("发送消息失败", zap.Error(err))
	}
}

// addConnection 添加连接到连接池
func (h *WebSocketV2Handler) addConnection(key string, conn *websocket.Conn) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.clients[key] = conn
	h.logger.Info("Added WebSocket connection", zap.String("key", key))
}

// removeConnection 从连接池移除连接
func (h *WebSocketV2Handler) removeConnection(key string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	delete(h.clients, key)
	h.logger.Info("Removed WebSocket connection", zap.String("key", key))
}

// addViewerConnection 添加观看者连接
func (h *WebSocketV2Handler) addViewerConnection(roomId, connectionId string, conn *websocket.Conn) {
	h.viewerMutex.Lock()
	defer h.viewerMutex.Unlock()

	if h.viewerConnections[roomId] == nil {
		h.viewerConnections[roomId] = make(map[string]*websocket.Conn)
	}
	h.viewerConnections[roomId][connectionId] = conn
	h.logger.Info("Added viewer WebSocket connection", zap.String("roomId", roomId), zap.String("connectionId", connectionId))
}

// removeViewerConnection 移除观看者连接
func (h *WebSocketV2Handler) removeViewerConnection(roomId, connectionId string) {
	h.viewerMutex.Lock()
	defer h.viewerMutex.Unlock()

	if h.viewerConnections[roomId] != nil {
		delete(h.viewerConnections[roomId], connectionId)
		// 如果该房间没有其他观看者，删除房间映射
		if len(h.viewerConnections[roomId]) == 0 {
			delete(h.viewerConnections, roomId)
		}
	}
	h.logger.Info("Removed viewer WebSocket connection", zap.String("roomId", roomId), zap.String("connectionId", connectionId))
}

// broadcastToViewers 广播消息给指定房间的所有观看者
func (h *WebSocketV2Handler) broadcastToViewers(roomId string, message interface{}) {
	h.viewerMutex.RLock()
	defer h.viewerMutex.RUnlock()

	connections, exists := h.viewerConnections[roomId]
	if !exists {
		h.logger.Info("No viewer connections, no need to broadcast", zap.String("roomId", roomId))
		return
	}

	var data []byte
	var err error

	// 根据消息类型进行序列化
	switch msg := message.(type) {
	case []byte:
		// 二进制消息直接发送
		data = msg
	case WebSocketV2Message:
		// JSON消息需要序列化
		data, err = json.Marshal(msg)
		if err != nil {
			h.logger.Error("Failed to serialize broadcast message", zap.Error(err))
			return
		}
	default:
		// 其他类型也尝试序列化为JSON
		data, err = json.Marshal(message)
		if err != nil {
			h.logger.Error("Failed to serialize broadcast message", zap.Error(err))
			return
		}
	}

	// 向所有观看者发送消息
	sentCount := 0
	for connectionId, conn := range connections {
		var err error
		switch message.(type) {
		case []byte:
			// 发送二进制消息
			err = conn.WriteMessage(websocket.BinaryMessage, data)
		default:
			// 发送文本消息
			err = conn.WriteMessage(websocket.TextMessage, data)
		}

		if err != nil {
			h.logger.Error("Failed to broadcast message",
				zap.String("roomId", roomId),
				zap.String("connectionId", connectionId),
				zap.Error(err))
		} else {
			sentCount++
		}
	}

	h.logger.Info("Broadcast completed",
		zap.String("roomId", roomId),
		zap.Int("totalConnections", len(connections)),
		zap.Int("sentCount", sentCount))
}

// BroadcastMessage 广播消息到所有连接
func (h *WebSocketV2Handler) BroadcastMessage(message WebSocketV2Message) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	data, err := json.Marshal(message)
	if err != nil {
		h.logger.Error("Failed to serialize broadcast message", zap.Error(err))
		return
	}

	for key, conn := range h.clients {
		err := conn.WriteMessage(websocket.TextMessage, data)
		if err != nil {
			h.logger.Error("Failed to broadcast message", zap.String("key", key), zap.Error(err))
		}
	}
}

// GetStats 获取连接统计信息
func (h *WebSocketV2Handler) GetStats() map[string]interface{} {
	h.mutex.RLock()
	h.rtmpMutex.RLock()
	h.webrtcMutex.RLock()
	h.viewerMutex.RLock()
	defer h.mutex.RUnlock()
	defer h.rtmpMutex.RUnlock()
	defer h.webrtcMutex.RUnlock()
	defer h.viewerMutex.RUnlock()

	// 计算总观看者数量
	totalViewers := 0
	for _, roomConnections := range h.viewerConnections {
		totalViewers += len(roomConnections)
	}

	return map[string]interface{}{
		"websocket_clients": len(h.clients),
		"rtmp_streams":      len(h.rtmpConnections),
		"webrtc_streams":    len(h.webrtcConnections),
		"viewer_rooms":      len(h.viewerConnections),
		"total_viewers":     totalViewers,
		"timestamp":         time.Now().Unix(),
	}
}

// Close 关闭所有连接
func (h *WebSocketV2Handler) Close() {
	h.mutex.Lock()
	for key, conn := range h.clients {
		conn.Close()
		delete(h.clients, key)
	}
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
	h.webrtcMutex.Unlock()

	h.viewerMutex.Lock()
	for _, roomConnections := range h.viewerConnections {
		for _, conn := range roomConnections {
			conn.Close()
		}
	}
	h.viewerConnections = make(map[string]map[string]*websocket.Conn)
	h.viewerMutex.Unlock()

	h.logger.Info("WebSocketV2Handler已关闭")
}

// WebSocketV2Message WebSocket v2消息结构
type WebSocketV2Message struct {
	Type       string      `json:"type"`
	StreamKey  string      `json:"stream_key,omitempty"`
	Action     string      `json:"action,omitempty"`
	Payload    interface{} `json:"payload,omitempty"`
	Timestamp  int64       `json:"timestamp,omitempty"`
	Sdp        string      `json:"sdp,omitempty"`
	RtmpURL    string      `json:"rtmp_url,omitempty"`
	WebrtcPort string      `json:"webrtc_port,omitempty"`
}
