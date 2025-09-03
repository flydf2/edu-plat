package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// WebSocketV2Handler 处理WebSocket v2版本的连接
type WebSocketV2Handler struct {
	roomService   service.LiveRoomService
	streamService service.StreamService
	config        *config.Config
	logger        *zap.Logger

	// 数据库访问层
	streamRepo *repository.LiveRoomStreamRepository

	upgrader websocket.Upgrader
	clients  map[string]*websocket.Conn // streamKey -> conn
	mutex    sync.RWMutex

	// 观看者连接管理
	viewerConnections map[string]map[string]*websocket.Conn // roomId -> connectionId -> conn
	viewerMutex       sync.RWMutex

	// 推流格式信息管理
	streamFormats map[string]*StreamFormat // streamKey -> StreamFormat
	formatMutex   sync.RWMutex
}

// StreamFormat 推流格式信息
type StreamFormat struct {
	StreamKey    string `json:"stream_key"`
	VideoCodec   string `json:"video_codec"`   // 视频编码格式 (H.264, H.265, VP8, VP9等)
	AudioCodec   string `json:"audio_codec"`   // 音频编码格式 (AAC, MP3, Opus等)
	VideoBitrate int    `json:"video_bitrate"` // 视频码率 (kbps)
	AudioBitrate int    `json:"audio_bitrate"` // 音频码率 (kbps)
	VideoWidth   int    `json:"video_width"`   // 视频宽度
	VideoHeight  int    `json:"video_height"`  // 视频高度
	FrameRate    int    `json:"frame_rate"`    // 帧率 (fps)
	SampleRate   int    `json:"sample_rate"`   // 音频采样率 (Hz)
	Channels     int    `json:"channels"`      // 音频声道数
	Container    string `json:"container"`     // 容器格式 (MP4, WebM, FLV等)
	ReportedAt   int64  `json:"reported_at"`   // 上报时间戳
}

// WebSocketV2Message WebSocket v2消息结构
type WebSocketV2Message struct {
	Type       string      `json:"type" validate:"required,oneof=rtmp webrtc ffmpeg ffmpeg_goav"` // 类型为 处理器的类型：rtmp,webrtc,ffmpeg,ffmpeg_goav
	StreamKey  string      `json:"stream_key,omitempty"`
	Action     string      `json:"action,omitempty" validate:"required,oneof=start offer stop ping pong stream_format join ready leave init"`
	Role       string      `json:"role,omitempty" validate:"required,oneof=publisher viewer"`
	Payload    interface{} `json:"payload,omitempty"`
	Timestamp  int64       `json:"timestamp,omitempty"`
	Sdp        string      `json:"sdp,omitempty"`
	RtmpURL    string      `json:"rtmp_url,omitempty"`
	WebrtcPort string      `json:"webrtc_port,omitempty"`
	RoomID     string      `json:"room_id,omitempty"` // 房间ID
	// 推流格式相关字段
	VideoCodec   string `json:"video_codec,omitempty"`   // 视频编码格式 (H.264, H.265, VP8, VP9等)
	AudioCodec   string `json:"audio_codec,omitempty"`   // 音频编码格式 (AAC, MP3, Opus等)
	VideoBitrate int    `json:"video_bitrate,omitempty"` // 视频码率 (kbps)
	AudioBitrate int    `json:"audio_bitrate,omitempty"` // 音频码率 (kbps)
	VideoWidth   int    `json:"video_width,omitempty"`   // 视频宽度
	VideoHeight  int    `json:"video_height,omitempty"`  // 视频高度
	FrameRate    int    `json:"frame_rate,omitempty"`    // 帧率 (fps)
	SampleRate   int    `json:"sample_rate,omitempty"`   // 音频采样率 (Hz)
	Channels     int    `json:"channels,omitempty"`      // 音频声道数
	Container    string `json:"container,omitempty"`     // 容器格式 (MP4, WebM, FLV等)
}

// NewWebSocketV2Handler 创建新的WebSocket v2处理器
func NewWebSocketV2Handler(
	roomService service.LiveRoomService,
	streamService service.StreamService,
	streamRepo *repository.LiveRoomStreamRepository,
	cfg *config.Config,
	logger *zap.Logger,
) *WebSocketV2Handler {
	return &WebSocketV2Handler{
		roomService:   roomService,
		streamService: streamService,
		streamRepo:    streamRepo,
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
		viewerConnections: make(map[string]map[string]*websocket.Conn),
		streamFormats:     make(map[string]*StreamFormat),
	}
}

// RegisterRoutes 注册WebSocket v2相关路由
func (h *WebSocketV2Handler) RegisterRoutes(router *gin.RouterGroup) {
	// WebSocket推流端点
	router.GET("/ws/publish/:streamKey", h.HandlePublishWebSocket)

	// WebSocket观看端点
	router.GET("/ws/watch/:roomId", h.HandleWatchWebSocket)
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

	// 获取房间信息
	room, err := h.roomService.GetRoomByStreamKey(streamKey)
	if err != nil {
		errorMsg := WebSocketV2Message{
			Type:      "error",
			Payload:   "Invalid stream key",
			Timestamp: time.Now().Unix(),
		}
		conn.WriteJSON(errorMsg)
		conn.Close()
		return
	}

	// 发送连接成功消息
	successMsg := WebSocketV2Message{
		Type:      "connected",
		Payload:   "WebSocket v2 streaming connection established",
		Timestamp: time.Now().Unix(),
	}
	conn.WriteJSON(successMsg)

	// 发送房间信息
	roomInfoMsg := WebSocketV2Message{
		Type:      "room_info",
		Payload:   room,
		Timestamp: time.Now().Unix(),
	}
	conn.WriteJSON(roomInfoMsg)

	// 发送推流格式信息（如果存在）
	h.formatMutex.RLock()
	if streamFormat, exists := h.streamFormats[streamKey]; exists {
		formatInfoMsg := WebSocketV2Message{
			Type:      "stream_format_info",
			StreamKey: streamKey,
			Payload:   streamFormat,
			Timestamp: time.Now().Unix(),
		}
		conn.WriteJSON(formatInfoMsg)
		h.logger.Info("Sent existing stream format info", zap.String("streamKey", streamKey))
	}
	h.formatMutex.RUnlock()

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

		// 获取房间对应的推流格式信息（如果存在）
		h.formatMutex.RLock()
		for streamKey, streamFormat := range h.streamFormats {
			// 检查这个流是否属于当前房间（通过房间ID匹配）
			if streamFormat != nil {
				// 这里可以根据业务逻辑判断流是否属于当前房间
				// 暂时发送所有可用的流格式信息
				formatInfoMsg := WebSocketV2Message{
					Type:      "stream_format_info",
					StreamKey: streamKey,
					Payload:   streamFormat,
					Timestamp: time.Now().Unix(),
				}
				conn.WriteJSON(formatInfoMsg)
				h.logger.Info("Sent stream format info to viewer", zap.String("streamKey", streamKey), zap.String("roomId", roomId))
			}
		}
		h.formatMutex.RUnlock()
	}

	// 处理WebSocket连接
	h.handleWatchConnection(conn, roomId, connectionId)
}

// handlePublishConnection 处理推流连接
func (h *WebSocketV2Handler) handlePublishConnection(conn *websocket.Conn, streamKey string) {
	// 获取房间信息（连接时已经获取过，这里再次获取以确保数据最新）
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

	// 通知所有观看者直播已开始
	h.broadcastToViewers(room.RoomID, WebSocketV2Message{
		Type:      "stream_started",
		Payload:   "Live streaming started",
		Timestamp: time.Now().Unix(),
	})

	// 添加连接关闭检测
	conn.SetCloseHandler(func(code int, text string) error {
		h.logger.Info("推流连接关闭",
			zap.String("streamKey", streamKey),
			zap.String("roomId", room.RoomID),
			zap.Int("closeCode", code),
			zap.String("closeReason", text))
		return nil
	})

	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			// 检查是否是正常的连接关闭
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				h.logger.Info("WebSocket连接正常关闭",
					zap.String("streamKey", streamKey),
					zap.String("closeReason", err.Error()))
			} else {
				h.logger.Error("Failed to read message",
					zap.Error(err),
					zap.String("streamKey", streamKey))
			}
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
	if err := h.streamService.StopStream(room.RoomID); err != nil {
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

	// 添加连接关闭检测
	conn.SetCloseHandler(func(code int, text string) error {
		h.logger.Info("观看连接关闭",
			zap.String("roomId", roomId),
			zap.String("connectionId", connectionId),
			zap.Int("closeCode", code),
			zap.String("closeReason", text))
		return nil
	})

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
				// 检查是否是连接关闭错误
				if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					h.logger.Info("观看连接关闭，停止心跳",
						zap.String("roomId", roomId),
						zap.String("connectionId", connectionId),
						zap.String("closeReason", err.Error()))
				} else {
					h.logger.Error("Failed to send heartbeat message",
						zap.Error(err),
						zap.String("roomId", roomId),
						zap.String("connectionId", connectionId))
				}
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
	switch wsMessage.Action {
	case "join":
		if wsMessage.Role == "publisher" {
			h.handlePublisherMessage(conn, wsMessage, room)
		} else {
			unknownMsg := WebSocketV2Message{
				Type:      "error",
				Payload:   fmt.Sprintf("Unknown message type: %s", wsMessage.Type),
				Timestamp: time.Now().Unix(),
			}
			conn.WriteJSON(unknownMsg)
			return
		}
	case "ready":
		h.handlePublisherReady(conn, wsMessage, room)
	case "stream_format":
		h.handleStreamFormatReport(conn, wsMessage, room)
	case "leave":
		h.handlePublisherLeave(conn, wsMessage, room)
	case "init":
		h.handleInitPublish(conn, wsMessage, room)
	case "start":
		h.handleStartPublish(conn, wsMessage, room)
	case "offer":
		h.logger.Info("WebRTC Offer处理完成", zap.String("streamKey", wsMessage.StreamKey))
		return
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

	// 🔥 核心：推流到OSSRS服务器
	h.streamService.PushData(room.StreamKey, message)

	// 添加确认日志
	if len(message) > 0 {
		h.logger.Info("Broadcasted binary data to viewers and pushed to OSSRS",
			zap.Int("size", len(message)),
			zap.String("roomId", room.RoomID),
			zap.String("streamKey", room.StreamKey))
	}
}

// handleInitPublish 处理初始化推流
func (h *WebSocketV2Handler) handleInitPublish(conn *websocket.Conn, wsMessage WebSocketV2Message, room *model.LiveRoom) {
	// 初始化推流
	streamKey := wsMessage.StreamKey
	h.streamService.StartStream(streamKey, wsMessage.Type)

	responseMsg := WebSocketV2Message{
		Type:      "stream-ready",
		Payload:   "Streaming service is ready",
		Timestamp: time.Now().Unix(),
	}
	conn.WriteJSON(responseMsg)
}

// handleStartPublish 处理开始推流
func (h *WebSocketV2Handler) handleStartPublish(conn *websocket.Conn, wsMessage WebSocketV2Message, room *model.LiveRoom) {
	// // 开始推流逻辑
	// err := h.streamService.StartStream(room.RoomID, wsMessage.Type)
	// if err != nil {
	// 	errorMsg := WebSocketV2Message{
	// 		Type:      "error",
	// 		Payload:   fmt.Sprintf("Failed to start streaming: %v", err),
	// 		Timestamp: time.Now().Unix(),
	// 	}
	// 	conn.WriteJSON(errorMsg)
	// 	return
	// }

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

	h.logger.Info("推流开始，"+wsMessage.Type+"流已初始化", zap.String("streamKey", room.StreamKey), zap.String("roomId", room.RoomID))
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
	// h.rtmpMutex.RLock() // This line is removed as per the new_code
	// h.webrtcMutex.RLock() // This line is removed as per the new_code
	// h.dataChannelMutex.RLock() // This line is removed as per the new_code
	h.viewerMutex.RLock()
	h.formatMutex.RLock()
	// h.ffmpegMutex.RLock() // This line is removed as per the new_code
	defer h.mutex.RUnlock()
	// defer h.rtmpMutex.RUnlock() // This line is removed as per the new_code
	// defer h.webrtcMutex.RUnlock() // This line is removed as per the new_code
	// defer h.dataChannelMutex.RUnlock() // This line is removed as per the new_code
	defer h.viewerMutex.RUnlock()
	defer h.formatMutex.RUnlock()
	// defer h.ffmpegMutex.RUnlock() // This line is removed as per the new_code

	// 计算总观看者数量
	totalViewers := 0
	for _, roomConnections := range h.viewerConnections {
		totalViewers += len(roomConnections)
	}

	// 获取RTMP管理器统计 // This line is removed as per the new_code
	// rtmpManagerStats := map[string]interface{}{ // This line is removed as per the new_code
	// 	"connections": h.rtmpManager.GetConnectionCount(), // This line is removed as per the new_code
	// } // This line is removed as per the new_code
	// if h.rtmpManager != nil { // This line is removed as per the new_code
	// 	rtmpManagerStats["stream_stats"] = h.rtmpManager.GetAllStreamStats() // This line is removed as per the new_code
	// } // This line is removed as per the new_code

	return map[string]interface{}{
		"websocket_clients": len(h.clients),
		// "rtmp_streams":         len(h.rtmpConnections), // This line is removed as per the new_code
		// "rtmp_manager":         rtmpManagerStats, // This line is removed as per the new_code
		// "webrtc_streams":       len(h.webrtcConnections), // This line is removed as per the new_code
		// "webrtc_data_channels": len(h.webrtcDataChannels), // This line is removed as per the new_code
		"viewer_rooms":   len(h.viewerConnections),
		"total_viewers":  totalViewers,
		"stream_formats": len(h.streamFormats),
		// "ffmpeg_processes":     len(h.ffmpegProcesses), // This line is removed as per the new_code
		"timestamp": time.Now().Unix(),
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

	// 关闭RTMP管理器 // This line is removed as per the new_code
	// if h.rtmpManager != nil { // This line is removed as per the new_code
	// 	h.rtmpManager.Close() // This line is removed as per the new_code
	// } // This line is removed as per the new_code

	// h.rtmpMutex.Lock() // This line is removed as per the new_code
	// for _, conn := range h.rtmpConnections { // This line is removed as per the new_code
	// 	conn.Close() // This line is removed as per the new_code
	// } // This line is removed as per the new_code
	// h.rtmpConnections = make(map[string]*rtmp.Conn) // This line is removed as per the new_code
	// h.rtmpMutex.Unlock() // This line is removed as per the new_code

	// h.webrtcMutex.Lock() // This line is removed as per the new_code
	// for _, conn := range h.webrtcConnections { // This line is removed as per the new_code
	// 	conn.Close() // This line is removed as per the new_code
	// } // This line is removed as per the new_code
	// h.webrtcMutex.Unlock() // This line is removed as per the new_code

	// 清理WebRTC数据通道 // This line is removed as per the new_code
	// h.dataChannelMutex.Lock() // This line is removed as per the new_code
	// for _, dataChannel := range h.webrtcDataChannels { // This line is removed as per the new_code
	// 	if dataChannel.ReadyState() == webrtc.DataChannelStateOpen { // This line is removed as per the new_code
	// 		dataChannel.Close() // This line is removed as per the new_code
	// 	} // This line is removed as per the new_code
	// } // This line is removed as per the new_code
	// h.webrtcDataChannels = make(map[string]*webrtc.DataChannel) // This line is removed as per the new_code
	// h.dataChannelMutex.Unlock() // This line is removed as per the new_code

	h.viewerMutex.Lock()
	for _, roomConnections := range h.viewerConnections {
		for _, conn := range roomConnections {
			conn.Close()
		}
	}
	h.viewerConnections = make(map[string]map[string]*websocket.Conn)
	h.viewerMutex.Unlock()

	// 清理推流格式信息 // This line is removed as per the new_code
	h.formatMutex.Lock()
	h.streamFormats = make(map[string]*StreamFormat)
	h.formatMutex.Unlock()

	// h.ffmpegMutex.Lock() // This line is removed as per the new_code
	// h.ffmpegProcesses = make(map[string]*streamingsvc.FFmpegProcess) // This line is removed as per the new_code
	// h.ffmpegMutex.Unlock() // This line is removed as per the new_code

	h.logger.Info("WebSocketV2Handler已关闭")
}

// handleStreamFormatReport 处理推流格式上报
func (h *WebSocketV2Handler) handleStreamFormatReport(conn *websocket.Conn, msg WebSocketV2Message, room *model.LiveRoom) {
	// 验证必要字段
	if msg.StreamKey == "" {
		h.sendMessage(conn, WebSocketV2Message{
			Type:      "error",
			Payload:   "Stream key is required for format report",
			Timestamp: time.Now().Unix(),
		})
		return
	}

	// 创建推流格式信息
	streamFormat := &StreamFormat{
		StreamKey:    msg.StreamKey,
		VideoCodec:   msg.VideoCodec,
		AudioCodec:   msg.AudioCodec,
		VideoBitrate: msg.VideoBitrate,
		AudioBitrate: msg.AudioBitrate,
		VideoWidth:   msg.VideoWidth,
		VideoHeight:  msg.VideoHeight,
		FrameRate:    msg.FrameRate,
		SampleRate:   msg.SampleRate,
		Channels:     msg.Channels,
		Container:    msg.Container,
		ReportedAt:   time.Now().Unix(),
	}

	// 存储推流格式信息到内存
	h.formatMutex.Lock()
	h.streamFormats[msg.StreamKey] = streamFormat
	h.formatMutex.Unlock()

	// 保存推流信息到数据库
	h.saveStreamInfoToDatabase(conn, streamFormat)

	// 记录日志
	h.logger.Info("Stream format reported",
		zap.String("streamKey", msg.StreamKey),
		zap.String("videoCodec", msg.VideoCodec),
		zap.String("audioCodec", msg.AudioCodec),
		zap.Int("videoBitrate", msg.VideoBitrate),
		zap.Int("audioBitrate", msg.AudioBitrate),
		zap.Int("videoWidth", msg.VideoWidth),
		zap.Int("videoHeight", msg.VideoHeight),
		zap.Int("frameRate", msg.FrameRate),
		zap.Int("sampleRate", msg.SampleRate),
		zap.Int("channels", msg.Channels),
		zap.String("container", msg.Container))

	// 发送确认消息
	responseMsg := WebSocketV2Message{
		Type:      "stream_format_reported",
		StreamKey: msg.StreamKey,
		Payload:   "Stream format reported successfully",
		Timestamp: time.Now().Unix(),
	}
	h.sendMessage(conn, responseMsg)

	// 通知所有观看者推流格式信息
	h.broadcastToViewers(room.RoomID, WebSocketV2Message{
		Type:      "stream_format_updated",
		StreamKey: msg.StreamKey,
		Payload:   streamFormat,
		Timestamp: time.Now().Unix(),
	})
}

// GetStreamFormat 获取推流格式信息
func (h *WebSocketV2Handler) GetStreamFormat(streamKey string) *StreamFormat {
	h.formatMutex.RLock()
	defer h.formatMutex.RUnlock()
	return h.streamFormats[streamKey]
}

// GetAllStreamFormats 获取所有推流格式信息
func (h *WebSocketV2Handler) GetAllStreamFormats() map[string]*StreamFormat {
	h.formatMutex.RLock()
	defer h.formatMutex.RUnlock()

	// 创建副本避免外部修改
	formats := make(map[string]*StreamFormat)
	for key, format := range h.streamFormats {
		formats[key] = format
	}
	return formats
}

// handlePublisherMessage 处理publisher类型的消息
func (h *WebSocketV2Handler) handlePublisherMessage(conn *websocket.Conn, msg WebSocketV2Message, room *model.LiveRoom) {
	h.logger.Info("Received publisher message",
		zap.String("action", msg.Action),
		zap.String("roomId", msg.RoomID),
		zap.String("streamKey", msg.StreamKey),
		zap.String("roomRoomId", room.RoomID))

	switch msg.Action {
	case "join":
		// 处理推流者加入房间
		h.handlePublisherJoin(conn, msg, room)
	case "leave":
		// 处理推流者离开房间
		h.handlePublisherLeave(conn, msg, room)
	case "ready":
		// 处理推流者准备就绪
		h.handlePublisherReady(conn, msg, room)
	default:
		h.sendMessage(conn, WebSocketV2Message{
			Type:      "error",
			Payload:   fmt.Sprintf("Unknown publisher action: %s", msg.Action),
			Timestamp: time.Now().Unix(),
		})
	}
}

// handlePublisherJoin 处理推流者加入房间
func (h *WebSocketV2Handler) handlePublisherJoin(conn *websocket.Conn, msg WebSocketV2Message, room *model.LiveRoom) {
	// 验证房间ID是否匹配
	if msg.RoomID != "" && msg.RoomID != room.RoomID {
		h.sendMessage(conn, WebSocketV2Message{
			Type:      "error",
			Payload:   fmt.Sprintf("Room ID mismatch: expected %s, got %s", room.RoomID, msg.RoomID),
			Timestamp: time.Now().Unix(),
		})
		return
	}

	// 验证streamKey是否匹配
	if msg.StreamKey != "" && msg.StreamKey != room.StreamKey {
		h.sendMessage(conn, WebSocketV2Message{
			Type:      "error",
			Payload:   fmt.Sprintf("Stream key mismatch: expected %s, got %s", room.StreamKey, msg.StreamKey),
			Timestamp: time.Now().Unix(),
		})
		return
	}

	// 发送加入成功确认
	responseMsg := WebSocketV2Message{
		Type:      "publisher_joined",
		RoomID:    room.RoomID,
		StreamKey: room.StreamKey,
		Payload: map[string]interface{}{
			"room_id":    room.RoomID,
			"stream_key": room.StreamKey,
			"status":     "joined",
			"message":    "Publisher successfully joined the room",
		},
		Timestamp: time.Now().Unix(),
	}
	h.sendMessage(conn, responseMsg)

	// 通知所有观看者推流者已加入
	h.broadcastToViewers(room.RoomID, WebSocketV2Message{
		Type:      "publisher_status",
		RoomID:    room.RoomID,
		StreamKey: room.StreamKey,
		Payload: map[string]interface{}{
			"action":     "join",
			"room_id":    room.RoomID,
			"stream_key": room.StreamKey,
			"status":     "publisher_joined",
		},
		Timestamp: time.Now().Unix(),
	})

	h.logger.Info("Publisher joined room",
		zap.String("roomId", room.RoomID),
		zap.String("streamKey", room.StreamKey))
}

// handlePublisherLeave 处理推流者离开房间
func (h *WebSocketV2Handler) handlePublisherLeave(conn *websocket.Conn, msg WebSocketV2Message, room *model.LiveRoom) {
	// 发送离开成功确认
	responseMsg := WebSocketV2Message{
		Type:      "publisher_left",
		RoomID:    room.RoomID,
		StreamKey: room.StreamKey,
		Payload: map[string]interface{}{
			"room_id":    room.RoomID,
			"stream_key": room.StreamKey,
			"status":     "left",
			"message":    "Publisher successfully left the room",
		},
		Timestamp: time.Now().Unix(),
	}
	h.sendMessage(conn, responseMsg)

	// 通知所有观看者推流者已离开
	h.broadcastToViewers(room.RoomID, WebSocketV2Message{
		Type:      "publisher_status",
		RoomID:    room.RoomID,
		StreamKey: room.StreamKey,
		Payload: map[string]interface{}{
			"action":     "leave",
			"room_id":    room.RoomID,
			"stream_key": room.StreamKey,
			"status":     "publisher_left",
		},
		Timestamp: time.Now().Unix(),
	})

	h.logger.Info("Publisher left room",
		zap.String("roomId", room.RoomID),
		zap.String("streamKey", room.StreamKey))
}

// handlePublisherReady 处理推流者准备就绪
func (h *WebSocketV2Handler) handlePublisherReady(conn *websocket.Conn, msg WebSocketV2Message, room *model.LiveRoom) {
	// 发送准备就绪确认
	responseMsg := WebSocketV2Message{
		Type:      "publisher_ready",
		RoomID:    room.RoomID,
		StreamKey: room.StreamKey,
		Payload: map[string]interface{}{
			"room_id":    room.RoomID,
			"stream_key": room.StreamKey,
			"status":     "ready",
			"message":    "Publisher is ready to stream",
		},
		Timestamp: time.Now().Unix(),
	}
	h.sendMessage(conn, responseMsg)

	// 通知所有观看者推流者已准备就绪
	h.broadcastToViewers(room.RoomID, WebSocketV2Message{
		Type:      "publisher_status",
		RoomID:    room.RoomID,
		StreamKey: room.StreamKey,
		Payload: map[string]interface{}{
			"action":     "ready",
			"room_id":    room.RoomID,
			"stream_key": room.StreamKey,
			"status":     "ready",
			"message":    "Publisher is ready to stream",
		},
		Timestamp: time.Now().Unix(),
	})

	h.logger.Info("Publisher ready in room",
		zap.String("roomId", room.RoomID),
		zap.String("streamKey", room.StreamKey))
}

// saveStreamInfoToDatabase 保存推流信息到数据库
func (h *WebSocketV2Handler) saveStreamInfoToDatabase(conn *websocket.Conn, streamFormat *StreamFormat) {
	// 这里需要根据实际业务逻辑获取roomID
	// 可能需要从WebSocket连接参数或认证信息中获取
	// 暂时使用streamKey作为roomID的替代方案
	roomID := streamFormat.StreamKey

	ctx := context.Background()

	// 保存推流信息
	streamInfo := &model.LiveRoomStreamInfo{
		RoomID:     roomID,
		StreamKey:  streamFormat.StreamKey,
		Codec:      streamFormat.VideoCodec,
		Width:      streamFormat.VideoWidth,
		Height:     streamFormat.VideoHeight,
		FPS:        float64(streamFormat.FrameRate),
		Bitrate:    streamFormat.VideoBitrate,
		StartTime:  &time.Time{},
		LastUpdate: &time.Time{},
		FrameCount: 0,
		Status:     "active",
	}
	now := time.Now()
	streamInfo.StartTime = &now
	streamInfo.LastUpdate = &now

	err := h.streamRepo.CreateOrUpdateStreamInfo(ctx, streamInfo)
	if err != nil {
		h.logger.Error("Failed to save stream info to database",
			zap.String("streamKey", streamFormat.StreamKey),
			zap.Error(err))
		return
	}

	// 保存推流格式信息
	streamFormatInfo := &model.LiveRoomStreamFormat{
		RoomID:       roomID,
		StreamKey:    streamFormat.StreamKey,
		VideoCodec:   streamFormat.VideoCodec,
		AudioCodec:   streamFormat.AudioCodec,
		VideoBitrate: streamFormat.VideoBitrate,
		AudioBitrate: streamFormat.AudioBitrate,
		VideoWidth:   streamFormat.VideoWidth,
		VideoHeight:  streamFormat.VideoHeight,
		FrameRate:    float64(streamFormat.FrameRate),
		SampleRate:   streamFormat.SampleRate,
		Channels:     streamFormat.Channels,
		Container:    streamFormat.Container,
		ReportedAt:   streamFormat.ReportedAt,
	}

	err = h.streamRepo.CreateOrUpdateStreamFormat(ctx, streamFormatInfo)
	if err != nil {
		h.logger.Error("Failed to save stream format to database",
			zap.String("streamKey", streamFormat.StreamKey),
			zap.Error(err))
		return
	}

	h.logger.Info("Stream info saved to database successfully",
		zap.String("streamKey", streamFormat.StreamKey),
		zap.String("roomID", roomID))
}
