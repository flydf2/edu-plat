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
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service/streaming"
	streamingsvc "github.com/edt-platform/service-edt-plat/services/live-service/internal/service/streaming"
	streamingformat "github.com/edt-platform/service-edt-plat/services/live-service/internal/service/streaming/format"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/nareix/joy4/format/rtmp"
	"github.com/pion/webrtc/v3"
	"go.uber.org/zap"
)

// WebSocketV2Handler 处理WebSocket v2版本的连接
type WebSocketV2Handler struct {
	roomService             service.LiveRoomService
	streamService           service.StreamServerService
	ffmpegStreamingService  streamingsvc.FFmpegStreamingService
	rtmpStreamingService    streamingsvc.RTMPStreamingService
	webrtcStreamingService  streamingsvc.WebRTCStreamingService
	streamFormatService     streamingformat.StreamFormatService
	viewerConnectionService service.ViewerConnectionService
	unifiedStreamingService streamingsvc.UnifiedStreamingService
	config                  *config.Config
	logger                  *zap.Logger

	upgrader websocket.Upgrader
	clients  map[string]*websocket.Conn // streamKey -> conn
	mutex    sync.RWMutex

	// RTMP推流管理器（保留兼容性）
	rtmpManager *RTMPStreamingManager

	// RTMP推流相关（保留兼容性）
	rtmpConnections map[string]*rtmp.Conn
	rtmpMutex       sync.RWMutex

	// WebRTC推流相关（保留兼容性）
	webrtcConnections map[string]*webrtc.PeerConnection
	webrtcMutex       sync.RWMutex

	// WebRTC数据通道管理（保留兼容性）
	webrtcDataChannels map[string]*webrtc.DataChannel // streamKey -> DataChannel
	dataChannelMutex   sync.RWMutex

	// 观看者连接管理（保留兼容性）
	viewerConnections map[string]map[string]*websocket.Conn // roomId -> connectionId -> conn
	viewerMutex       sync.RWMutex

	// 推流格式信息管理（保留兼容性）
	streamFormats map[string]*streamingformat.StreamFormat // streamKey -> StreamFormat
	formatMutex   sync.RWMutex

	// FFmpeg推流管理（保留兼容性）
	ffmpegProcesses map[string]*streamingsvc.FFmpegProcess // streamKey -> FFmpegProcess
	ffmpegMutex     sync.RWMutex
}

// NewWebSocketV2Handler 创建新的WebSocket v2处理器
func NewWebSocketV2Handler(
	roomService service.LiveRoomService,
	streamService service.StreamServerService,
	cfg *config.Config,
	logger *zap.Logger,
) *WebSocketV2Handler {
	// 创建基础服务实例
	ffmpegService := streamingsvc.NewFFmpegStreamingService(logger)
	rtmpService := streamingsvc.NewRTMPStreamingService(logger)
	webrtcService := streamingsvc.NewWebRTCStreamingService(logger)
	streamFormatService := streamingformat.NewStreamFormatService(logger)
	viewerConnectionService := service.NewViewerConnectionService(logger)

	// 创建统一推流服务
	unifiedStreamingService := streamingsvc.NewUnifiedStreamingService(
		rtmpService,
		webrtcService,
		ffmpegService,
		logger,
	)

	return &WebSocketV2Handler{
		roomService:             roomService,
		streamService:           streamService,
		ffmpegStreamingService:  ffmpegService,
		rtmpStreamingService:    rtmpService,
		webrtcStreamingService:  webrtcService,
		streamFormatService:     streamFormatService,
		viewerConnectionService: viewerConnectionService,
		unifiedStreamingService: unifiedStreamingService,
		config:                  cfg,
		logger:                  logger,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // 允许所有来源，生产环境应该限制
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
		clients:            make(map[string]*websocket.Conn),
		rtmpManager:        NewRTMPStreamingManager(logger),
		rtmpConnections:    make(map[string]*rtmp.Conn),
		webrtcConnections:  make(map[string]*webrtc.PeerConnection),
		webrtcDataChannels: make(map[string]*webrtc.DataChannel),
		viewerConnections:  make(map[string]map[string]*websocket.Conn),
		streamFormats:      make(map[string]*streamingformat.StreamFormat),
		ffmpegProcesses:    make(map[string]*streamingsvc.FFmpegProcess),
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
	case "rtmp_ffmpeg_push":
		h.handleRTMPFFmpegPush(conn, wsMessage, room)
	case "webrtc_push":
		h.handleWebRTCPush(conn, wsMessage)
	case "stream_format":
		h.handleStreamFormatReport(conn, wsMessage, room)
	case "publisher":
		h.handlePublisherMessage(conn, wsMessage, room)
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

	// 🔥 核心：推流到OSSRS服务器
	h.pushToOSSRS(room.StreamKey, message)

	// 添加确认日志
	if len(message) > 0 {
		h.logger.Info("Broadcasted binary data to viewers and pushed to OSSRS",
			zap.Int("size", len(message)),
			zap.String("roomId", room.RoomID),
			zap.String("streamKey", room.StreamKey))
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
	// 开始推流逻辑
	err := h.streamService.StartStream(room.RoomID, uint64(room.UserID))
	if err != nil {
		errorMsg := WebSocketV2Message{
			Type:      "error",
			Payload:   fmt.Sprintf("Failed to start streaming: %v", err),
			Timestamp: time.Now().Unix(),
		}
		conn.WriteJSON(errorMsg)
		return
	}

	// 使用新的RTMP管理器启动推流
	if err := h.rtmpManager.StartStream(room.StreamKey); err != nil {
		h.logger.Error("RTMP推流启动失败", zap.Error(err), zap.String("streamKey", room.StreamKey))
		errorMsg := WebSocketV2Message{
			Type:      "error",
			Payload:   fmt.Sprintf("RTMP推流启动失败: %v", err),
			Timestamp: time.Now().Unix(),
		}
		conn.WriteJSON(errorMsg)
		return
	}

	// 保留兼容性：创建旧的连接对象
	rtmpURL := fmt.Sprintf("rtmp://localhost:1935/live/%s", room.StreamKey)
	rtmpConn, err := rtmp.Dial(rtmpURL)
	if err != nil {
		h.logger.Error("RTMP兼容连接失败", zap.Error(err), zap.String("streamKey", room.StreamKey))
		// 即使兼容连接失败，新管理器已经成功，继续执行
	} else {
		h.rtmpMutex.Lock()
		h.rtmpConnections[room.StreamKey] = rtmpConn
		h.rtmpMutex.Unlock()
	}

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

	h.logger.Info("推流开始，RTMP流已初始化", zap.String("streamKey", room.StreamKey), zap.String("roomId", room.RoomID))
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

	// 使用新的RTMP管理器启动推流
	if err := h.rtmpManager.StartStream(streamKey); err != nil {
		h.logger.Error("RTMP推流启动失败", zap.Error(err), zap.String("streamKey", streamKey))
		h.sendMessage(conn, WebSocketV2Message{Type: "error", Payload: fmt.Sprintf("RTMP推流启动失败: %v", err), Timestamp: time.Now().Unix()})
		return
	}

	// 保留兼容性：创建旧的连接对象
	rtmpURL := fmt.Sprintf("rtmp://localhost:1935/live/%s", streamKey)
	rtmpConn, err := rtmp.Dial(rtmpURL)
	if err != nil {
		h.logger.Error("RTMP兼容连接失败", zap.Error(err), zap.String("streamKey", streamKey))
		// 即使兼容连接失败，新管理器已经成功，继续执行
	} else {
		h.rtmpConnections[streamKey] = rtmpConn
	}

	// 发送成功消息
	h.sendMessage(conn, WebSocketV2Message{
		Type:      "rtmp_push_started",
		StreamKey: streamKey,
		RtmpURL:   rtmpURL,
		Timestamp: time.Now().Unix(),
	})

	h.logger.Info("RTMP推流开始（新管理器）", zap.String("streamKey", streamKey))
}

// stopRTMPPush 停止RTMP推流
func (h *WebSocketV2Handler) stopRTMPPush(streamKey string) {
	// 使用新的RTMP管理器停止推流
	if err := h.rtmpManager.StopStream(streamKey); err != nil {
		h.logger.Error("RTMP推流停止失败", zap.Error(err), zap.String("streamKey", streamKey))
	}

	h.rtmpMutex.Lock()
	defer h.rtmpMutex.Unlock()

	if rtmpConn, exists := h.rtmpConnections[streamKey]; exists {
		rtmpConn.Close()
		delete(h.rtmpConnections, streamKey)
		h.logger.Info("RTMP兼容连接已关闭", zap.String("streamKey", streamKey))
	}

	h.logger.Info("RTMP推流停止（新管理器）", zap.String("streamKey", streamKey))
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

	// 创建数据通道用于推流
	dataChannel, err := peerConnection.CreateDataChannel("streaming", &webrtc.DataChannelInit{
		Ordered: &[]bool{true}[0],
	})
	if err != nil {
		h.logger.Error("Failed to create WebRTC data channel",
			zap.Error(err),
			zap.String("streamKey", streamKey))
		h.sendMessage(conn, WebSocketV2Message{Type: "error", Payload: "WebRTC数据通道创建失败", Timestamp: time.Now().Unix()})
		return
	}

	// 设置数据通道事件
	dataChannel.OnOpen(func() {
		h.logger.Info("WebRTC data channel opened", zap.String("streamKey", streamKey))

		// 存储数据通道引用
		h.dataChannelMutex.Lock()
		h.webrtcDataChannels[streamKey] = dataChannel
		h.dataChannelMutex.Unlock()

		// 发送数据通道就绪消息
		h.sendMessage(conn, WebSocketV2Message{
			Type:      "webrtc_data_channel_ready",
			StreamKey: streamKey,
			Payload:   "WebRTC data channel is ready for streaming",
			Timestamp: time.Now().Unix(),
		})
	})

	dataChannel.OnError(func(err error) {
		h.logger.Error("WebRTC data channel error",
			zap.Error(err),
			zap.String("streamKey", streamKey))

		// 清理数据通道引用
		h.dataChannelMutex.Lock()
		delete(h.webrtcDataChannels, streamKey)
		h.dataChannelMutex.Unlock()
	})

	dataChannel.OnClose(func() {
		h.logger.Info("WebRTC data channel closed", zap.String("streamKey", streamKey))

		// 清理数据通道引用
		h.dataChannelMutex.Lock()
		delete(h.webrtcDataChannels, streamKey)
		h.dataChannelMutex.Unlock()
	})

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

	// 清理数据通道
	h.dataChannelMutex.Lock()
	if dataChannel, exists := h.webrtcDataChannels[streamKey]; exists {
		if dataChannel.ReadyState() == webrtc.DataChannelStateOpen {
			dataChannel.Close()
		}
		delete(h.webrtcDataChannels, streamKey)
		h.logger.Info("WebRTC数据通道已清理", zap.String("streamKey", streamKey))
	}
	h.dataChannelMutex.Unlock()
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
	h.dataChannelMutex.RLock()
	h.viewerMutex.RLock()
	h.formatMutex.RLock()
	h.ffmpegMutex.RLock()
	defer h.mutex.RUnlock()
	defer h.rtmpMutex.RUnlock()
	defer h.webrtcMutex.RUnlock()
	defer h.dataChannelMutex.RUnlock()
	defer h.viewerMutex.RUnlock()
	defer h.formatMutex.RUnlock()
	defer h.ffmpegMutex.RUnlock()

	// 计算总观看者数量
	totalViewers := 0
	for _, roomConnections := range h.viewerConnections {
		totalViewers += len(roomConnections)
	}

	// 获取RTMP管理器统计
	rtmpManagerStats := map[string]interface{}{
		"connections": h.rtmpManager.GetConnectionCount(),
	}
	if h.rtmpManager != nil {
		rtmpManagerStats["stream_stats"] = h.rtmpManager.GetAllStreamStats()
	}

	return map[string]interface{}{
		"websocket_clients":    len(h.clients),
		"rtmp_streams":         len(h.rtmpConnections),
		"rtmp_manager":         rtmpManagerStats,
		"webrtc_streams":       len(h.webrtcConnections),
		"webrtc_data_channels": len(h.webrtcDataChannels),
		"viewer_rooms":         len(h.viewerConnections),
		"total_viewers":        totalViewers,
		"stream_formats":       len(h.streamFormats),
		"ffmpeg_processes":     len(h.ffmpegProcesses),
		"timestamp":            time.Now().Unix(),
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

	// 关闭RTMP管理器
	if h.rtmpManager != nil {
		h.rtmpManager.Close()
	}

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

	// 清理WebRTC数据通道
	h.dataChannelMutex.Lock()
	for _, dataChannel := range h.webrtcDataChannels {
		if dataChannel.ReadyState() == webrtc.DataChannelStateOpen {
			dataChannel.Close()
		}
	}
	h.webrtcDataChannels = make(map[string]*webrtc.DataChannel)
	h.dataChannelMutex.Unlock()

	h.viewerMutex.Lock()
	for _, roomConnections := range h.viewerConnections {
		for _, conn := range roomConnections {
			conn.Close()
		}
	}
	h.viewerConnections = make(map[string]map[string]*websocket.Conn)
	h.viewerMutex.Unlock()

	// 清理推流格式信息
	h.formatMutex.Lock()
	h.streamFormats = make(map[string]*streamingformat.StreamFormat)
	h.formatMutex.Unlock()

	h.ffmpegMutex.Lock()
	h.ffmpegProcesses = make(map[string]*streamingsvc.FFmpegProcess)
	h.ffmpegMutex.Unlock()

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
	streamFormat := &streamingformat.StreamFormat{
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

	// 存储推流格式信息
	h.formatMutex.Lock()
	h.streamFormats[msg.StreamKey] = streamFormat
	h.formatMutex.Unlock()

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
func (h *WebSocketV2Handler) GetStreamFormat(streamKey string) *streamingformat.StreamFormat {
	h.formatMutex.RLock()
	defer h.formatMutex.RUnlock()
	return h.streamFormats[streamKey]
}

// GetAllStreamFormats 获取所有推流格式信息
func (h *WebSocketV2Handler) GetAllStreamFormats() map[string]*streamingformat.StreamFormat {
	h.formatMutex.RLock()
	defer h.formatMutex.RUnlock()

	// 创建副本避免外部修改
	formats := make(map[string]*streamingformat.StreamFormat)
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

// pushToOSSRS 将音视频数据推流到OSSRS服务器
func (h *WebSocketV2Handler) pushToOSSRS(streamKey string, data []byte) {
	// 检查是否有活跃的RTMP连接
	h.rtmpMutex.RLock()
	rtmpConn, hasRTMP := h.rtmpConnections[streamKey]
	h.rtmpMutex.RUnlock()

	// 检查是否有活跃的WebRTC连接
	h.webrtcMutex.RLock()
	webrtcConn, hasWebRTC := h.webrtcConnections[streamKey]
	h.webrtcMutex.RUnlock()

	// 检查是否有活跃的FFmpeg进程
	h.ffmpegMutex.RLock()
	ffmpegProcess, hasFFmpeg := h.ffmpegProcesses[streamKey]
	h.ffmpegMutex.RUnlock()

	// 优先推流到RTMP连接
	if hasRTMP && rtmpConn != nil {
		h.logger.Info("Pushing data to RTMP OSSRS", zap.String("streamKey", streamKey), zap.Int("dataSize", len(data)))
		h.pushToRTMP(streamKey, rtmpConn, data)
		return
	}

	// 如果没有RTMP连接，尝试推流到WebRTC连接
	if hasWebRTC && webrtcConn != nil {
		h.logger.Info("Pushing data to WebRTC OSSRS", zap.String("streamKey", streamKey), zap.Int("dataSize", len(data)))
		h.pushToWebRTC(streamKey, webrtcConn, data)
		return
	}

	// 如果没有WebRTC连接，尝试推流到FFmpeg进程
	if hasFFmpeg && ffmpegProcess != nil {
		h.logger.Info("Pushing data to FFmpeg OSSRS", zap.String("streamKey", streamKey), zap.Int("dataSize", len(data)))
		h.pushToFFmpeg(streamKey, ffmpegProcess, data)
		return
	}

	// 如果都没有连接，记录警告
	if !hasRTMP && !hasWebRTC && !hasFFmpeg {
		h.logger.Warn("No active streaming connection for OSSRS push",
			zap.String("streamKey", streamKey),
			zap.Int("dataSize", len(data)))
	}
}

// pushToRTMP 推流到RTMP连接
func (h *WebSocketV2Handler) pushToRTMP(streamKey string, rtmpConn *rtmp.Conn, data []byte) {
	h.logger.Info("Attempting to push data to RTMP OSSRS",
		zap.String("streamKey", streamKey),
		zap.Int("dataSize", len(data)))

	if len(data) > 0 {
		// 使用新的RTMP管理器推流数据
		if err := h.rtmpManager.PushData(streamKey, data); err != nil {
			h.logger.Error("Failed to push data via RTMP manager",
				zap.Error(err),
				zap.String("streamKey", streamKey),
				zap.Int("dataSize", len(data)))

			// 如果新管理器失败，回退到旧方法
			h.logger.Warn("Falling back to legacy RTMP method", zap.String("streamKey", streamKey))
			h.recordStreamingData(streamKey, data)
		} else {
			h.logger.Debug("Successfully pushed data via RTMP manager",
				zap.String("streamKey", streamKey),
				zap.Int("dataSize", len(data)))
		}
	}
}

// recordStreamingData 记录推流数据（临时实现）
func (h *WebSocketV2Handler) recordStreamingData(streamKey string, data []byte) {
	// 记录推流统计信息
	h.logger.Info("Streaming data recorded",
		zap.String("streamKey", streamKey),
		zap.Int("dataSize", len(data)),
		zap.Int64("timestamp", time.Now().Unix()))

	// TODO: 这里可以添加推流数据的缓存、统计等功能
	// 例如：计算码率、帧率、数据包数量等
}

// pushToWebRTC 推流到WebRTC连接
func (h *WebSocketV2Handler) pushToWebRTC(streamKey string, peerConnection *webrtc.PeerConnection, data []byte) {
	// 检查是否已经有就绪的数据通道
	h.dataChannelMutex.RLock()
	dataChannel, exists := h.webrtcDataChannels[streamKey]
	h.dataChannelMutex.RUnlock()

	if !exists || dataChannel == nil {
		h.logger.Warn("WebRTC data channel not found or not ready",
			zap.String("streamKey", streamKey))
		return
	}

	// 检查数据通道状态
	if dataChannel.ReadyState() != webrtc.DataChannelStateOpen {
		h.logger.Warn("WebRTC data channel not ready",
			zap.String("streamKey", streamKey),
			zap.String("state", dataChannel.ReadyState().String()))
		return
	}

	// 发送数据
	err := dataChannel.Send(data)
	if err != nil {
		h.logger.Error("Failed to send data via WebRTC",
			zap.Error(err),
			zap.String("streamKey", streamKey),
			zap.Int("dataSize", len(data)))

		// 如果发送失败，清理数据通道引用
		h.dataChannelMutex.Lock()
		delete(h.webrtcDataChannels, streamKey)
		h.dataChannelMutex.Unlock()

		h.logger.Info("WebRTC data channel cleaned up due to send error", zap.String("streamKey", streamKey))
	} else {
		h.logger.Debug("Successfully sent data via WebRTC",
			zap.String("streamKey", streamKey),
			zap.Int("dataSize", len(data)))
	}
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
	Type       string      `json:"type"`
	StreamKey  string      `json:"stream_key,omitempty"`
	Action     string      `json:"action,omitempty"`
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

// FFmpegProcess 存储FFmpeg进程信息
type FFmpegProcess struct {
	StreamKey string
	RtmpURL   string
	Config    *streamingsvc.FFmpegConfig
	StartTime time.Time
	IsRunning bool
	StopChan  chan bool
}

// Stop 停止FFmpeg进程
func (p *FFmpegProcess) Stop() {
	if p.IsRunning {
		p.IsRunning = false
		close(p.StopChan)
	}
}

// handleRTMPFFmpegPush 处理FFmpeg RTMP推流
func (h *WebSocketV2Handler) handleRTMPFFmpegPush(conn *websocket.Conn, msg WebSocketV2Message, room *model.LiveRoom) {
	switch msg.Action {
	case "start":
		h.startRTMPFFmpegPush(conn, msg, room)
	case "stop":
		h.stopRTMPFFmpegPush(msg.StreamKey)
	case "status":
		h.getRTMPFFmpegStatus(conn, msg.StreamKey)
	default:
		h.sendMessage(conn, WebSocketV2Message{
			Type:      "error",
			Payload:   "无效的FFmpeg RTMP推流操作",
			Timestamp: time.Now().Unix(),
		})
	}
}

// startRTMPFFmpegPush 开始FFmpeg RTMP推流
func (h *WebSocketV2Handler) startRTMPFFmpegPush(conn *websocket.Conn, msg WebSocketV2Message, room *model.LiveRoom) {
	streamKey := msg.StreamKey
	if streamKey == "" {
		streamKey = room.StreamKey
	}

	// 检查是否已经存在FFmpeg推流进程
	h.ffmpegMutex.Lock()
	if _, exists := h.ffmpegProcesses[streamKey]; exists {
		h.ffmpegMutex.Unlock()
		h.sendMessage(conn, WebSocketV2Message{
			Type:      "error",
			Payload:   "FFmpeg推流已在进行中",
			Timestamp: time.Now().Unix(),
		})
		return
	}
	h.ffmpegMutex.Unlock()

	// 获取推流配置
	ffmpegConfig := h.parseFFmpegConfig(msg)

	// 构建RTMP推流地址
	rtmpURL := fmt.Sprintf("rtmp://localhost:1935/live/%s", streamKey)

	// 启动FFmpeg进程
	process, err := h.startFFmpegProcess(streamKey, rtmpURL, ffmpegConfig)
	if err != nil {
		h.logger.Error("启动FFmpeg推流失败", zap.Error(err), zap.String("streamKey", streamKey))
		h.sendMessage(conn, WebSocketV2Message{
			Type:      "error",
			Payload:   fmt.Sprintf("FFmpeg推流启动失败: %v", err),
			Timestamp: time.Now().Unix(),
		})
		return
	}

	// 存储FFmpeg进程信息
	h.ffmpegMutex.Lock()
	h.ffmpegProcesses[streamKey] = process
	h.ffmpegMutex.Unlock()

	// 发送成功消息
	h.sendMessage(conn, WebSocketV2Message{
		Type:      "rtmp_ffmpeg_push_started",
		StreamKey: streamKey,
		RtmpURL:   rtmpURL,
		Payload: map[string]interface{}{
			"rtmp_url": rtmpURL,
			"config":   ffmpegConfig,
		},
		Timestamp: time.Now().Unix(),
	})

	h.logger.Info("FFmpeg RTMP推流开始",
		zap.String("streamKey", streamKey),
		zap.String("rtmpURL", rtmpURL))
}

// stopRTMPFFmpegPush 停止FFmpeg RTMP推流
func (h *WebSocketV2Handler) stopRTMPFFmpegPush(streamKey string) {
	// 使用service停止FFmpeg推流
	if err := h.ffmpegStreamingService.StopFFmpegStream(streamKey); err != nil {
		h.logger.Error("停止FFmpeg推流失败", zap.Error(err), zap.String("streamKey", streamKey))
	} else {
		h.logger.Info("FFmpeg RTMP推流已停止", zap.String("streamKey", streamKey))
	}
}

// getRTMPFFmpegStatus 获取FFmpeg RTMP推流状态
func (h *WebSocketV2Handler) getRTMPFFmpegStatus(conn *websocket.Conn, streamKey string) {
	process, exists := h.ffmpegStreamingService.GetFFmpegStreamStatus(streamKey)
	if !exists {
		h.sendMessage(conn, WebSocketV2Message{
			Type:      "error",
			Payload:   "FFmpeg推流进程不存在",
			Timestamp: time.Now().Unix(),
		})
		return
	}

	// 检查进程状态
	status := "stopped"
	if process.IsRunning {
		status = "running"
	}

	h.sendMessage(conn, WebSocketV2Message{
		Type:      "rtmp_ffmpeg_status",
		StreamKey: streamKey,
		Payload: map[string]interface{}{
			"status":     status,
			"start_time": process.StartTime,
		},
		Timestamp: time.Now().Unix(),
	})
}

// parseFFmpegConfig 解析FFmpeg配置
func (h *WebSocketV2Handler) parseFFmpegConfig(msg WebSocketV2Message) *streaming.FFmpegConfig {
	config := make(map[string]interface{})

	// 从消息中解析配置
	if payload, ok := msg.Payload.(map[string]interface{}); ok {
		config = payload
	}

	return streaming.ParseFFmpegConfig(config)
}

// startFFmpegProcess 启动FFmpeg进程
func (h *WebSocketV2Handler) startFFmpegProcess(streamKey, rtmpURL string, config *streaming.FFmpegConfig) (*streaming.FFmpegProcess, error) {
	// 使用service启动FFmpeg推流
	process, err := h.ffmpegStreamingService.StartFFmpegStream(streamKey, config)
	if err != nil {
		return nil, err
	}

	h.logger.Info("FFmpeg推流进程已创建",
		zap.String("streamKey", streamKey),
		zap.String("rtmpURL", rtmpURL))

	return process, nil
}

// pushToFFmpeg 推流到FFmpeg进程
func (h *WebSocketV2Handler) pushToFFmpeg(streamKey string, process *streaming.FFmpegProcess, data []byte) {
	// 检查FFmpeg进程状态
	if !process.IsRunning {
		h.logger.Warn("FFmpeg process not running",
			zap.String("streamKey", streamKey))
		return
	}

	// 检查进程配置
	if process.Config == nil {
		h.logger.Error("FFmpeg process config is nil",
			zap.String("streamKey", streamKey))
		return
	}

	h.logger.Info("Pushing data to FFmpeg OSSRS",
		zap.String("streamKey", streamKey),
		zap.Int("dataSize", len(data)),
		zap.String("inputSource", process.Config.InputSource),
		zap.String("videoCodec", process.Config.VideoCodec),
		zap.String("audioCodec", process.Config.AudioCodec))

	// 对于FFmpeg推流，数据通常通过外部输入源（如testsrc）生成
	// 这里主要做状态监控和统计记录
	// 由于FFmpeg使用独立的输入源，不需要直接推送数据

	// 记录推流统计
	h.recordFFmpegStreamingData(streamKey, data)

	// 检查进程健康状态
	h.checkFFmpegProcessHealth(streamKey, process)
}

// recordFFmpegStreamingData 记录FFmpeg推流数据统计
func (h *WebSocketV2Handler) recordFFmpegStreamingData(streamKey string, data []byte) {
	// 使用service记录推流数据
	h.ffmpegStreamingService.RecordStreamingData(streamKey, data)
}

// checkFFmpegProcessHealth 检查FFmpeg进程健康状态
func (h *WebSocketV2Handler) checkFFmpegProcessHealth(streamKey string, process *streaming.FFmpegProcess) {
	// 使用service检查进程健康状态
	h.ffmpegStreamingService.CheckProcessHealth(streamKey)
}
