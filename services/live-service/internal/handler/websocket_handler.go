package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// WebSocketHandler WebSocket处理器
type WebSocketHandler struct {
	roomService   service.LiveRoomService
	streamService service.StreamServerService
	config        *config.Config
	logger        *zap.Logger
	fileLogger    *zap.Logger
	upgrader      websocket.Upgrader
	connections   map[string]*websocket.Conn
	connMutex     sync.RWMutex
	// 为观看者存储房间连接
	viewerConnections map[string]map[string]*websocket.Conn // roomId -> connectionId -> conn
	viewerMutex       sync.RWMutex
	// 为每个房间存储录制文件
	recordingFiles map[string]*os.File
	recordingMutex sync.RWMutex
	// 为每个房间存储RTMP连接
	rtmpConnections map[string]*RtmpConnection
	rtmpMutex       sync.RWMutex
}

// RtmpConnection RTMP连接结构
type RtmpConnection struct {
	cmd    *exec.Cmd      // FFmpeg命令
	stdin  io.WriteCloser // FFmpeg输入管道
	stream string         // 流名称
}

// WebSocketMessage WebSocket消息结构
type WebSocketMessage struct {
	Type      string      `json:"type"`
	Payload   interface{} `json:"payload,omitempty"`
	Timestamp int64       `json:"timestamp,omitempty"`
}

// NewWebSocketHandler 创建WebSocket处理器实例
func NewWebSocketHandler(
	roomService service.LiveRoomService,
	streamService service.StreamServerService,
	cfg *config.Config,
	logger *zap.Logger,
) *WebSocketHandler {
	// 创建文件日志记录器
	fileLogger := createFileLogger()
	// 获取fileLogger文件路径
	fileLogger.Info("测试文件日志记录器创建成功", zap.String("fileLogger", "asdadasd"))
	logger.Info("测试文件日志记录器创建成功", zap.String("fileLogger", "asdadasd"))
	return &WebSocketHandler{
		roomService:   roomService,
		streamService: streamService,
		config:        cfg,
		logger:        logger,
		fileLogger:    fileLogger,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				// 允许跨域请求
				return true
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
		connections:       make(map[string]*websocket.Conn),
		viewerConnections: make(map[string]map[string]*websocket.Conn),
		recordingFiles:    make(map[string]*os.File),
		rtmpConnections:   make(map[string]*RtmpConnection),
	}
}

// createFileLogger 创建文件日志记录器
func createFileLogger() *zap.Logger {
	// 确保日志目录存在
	logDir := "/var/log/live-service"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		fmt.Printf("Failed to create log directory: %v\n", err)
		// 如果无法创建目录，使用当前目录
		logDir = "./logs"
		os.MkdirAll(logDir, 0755)
	}

	// 配置日志轮转
	lumberjackLogger := &lumberjack.Logger{
		Filename:   filepath.Join(logDir, "websocket.log"),
		MaxSize:    1, // MB
		MaxAge:     1, // days
		MaxBackups: 1,
		Compress:   true,
	}

	// 创建zap编码器配置
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// 创建核心
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(lumberjackLogger),
		zapcore.InfoLevel,
	)

	// 创建logger
	logger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
	return logger
}

// RegisterRoutes 注册WebSocket相关路由
func (h *WebSocketHandler) RegisterRoutes(router *gin.RouterGroup) {
	// WebSocket推流端点
	router.GET("/ws/publish/:streamKey", h.HandlePublishWebSocket)

	// WebSocket观看端点
	router.GET("/ws/watch/:roomId", h.HandleWatchWebSocket)
}

// HandlePublishWebSocket 处理WebSocket推流连接
func (h *WebSocketHandler) HandlePublishWebSocket(c *gin.Context) {
	h.fileLogger.Info("init api write", zap.String("status", "start api write"))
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
	successMsg := WebSocketMessage{
		Type:      "connected",
		Payload:   "WebSocket streaming connection established",
		Timestamp: time.Now().Unix(),
	}
	conn.WriteJSON(successMsg)

	// 处理WebSocket连接
	h.handlePublishConnection(conn, streamKey)
}

// HandleWatchWebSocket 处理WebSocket观看连接
func (h *WebSocketHandler) HandleWatchWebSocket(c *gin.Context) {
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
	successMsg := WebSocketMessage{
		Type:      "connected",
		Payload:   "WebSocket watching connection established",
		Timestamp: time.Now().Unix(),
	}
	conn.WriteJSON(successMsg)

	// 发送房间信息
	room, err := h.roomService.GetRoom(roomId)
	if err == nil {
		roomInfoMsg := WebSocketMessage{
			Type:      "room_info",
			Payload:   room,
			Timestamp: time.Now().Unix(),
		}
		conn.WriteJSON(roomInfoMsg)
	}

	// 处理WebSocket连接
	h.handleWatchConnection(conn, roomId, connectionId)
}

// handlePublishConnection 处理推流连接
func (h *WebSocketHandler) handlePublishConnection(conn *websocket.Conn, streamKey string) {
	// 获取房间信息
	room, err := h.roomService.GetRoomByStreamKey(streamKey)
	if err != nil {
		errorMsg := WebSocketMessage{
			Type:      "error",
			Payload:   "Invalid stream key",
			Timestamp: time.Now().Unix(),
		}
		conn.WriteJSON(errorMsg)
		return
	}

	// 更新房间状态为直播中
	if err := h.streamService.StartStream(room.RoomID, uint64(room.UserID)); err != nil {
		errorMsg := WebSocketMessage{
			Type:      "error",
			Payload:   fmt.Sprintf("Failed to start streaming: %v", err),
			Timestamp: time.Now().Unix(),
		}
		conn.WriteJSON(errorMsg)
		return
	}

	// 注意：RTMP连接现在只在收到"start"消息时创建
	// 如果启用了录制功能，创建录制文件
	if h.config.LiveConfig.EnableRecording {
		if err := h.createRecordingFile(room); err != nil {
			h.logger.Error("Failed to create recording file", zap.Error(err), zap.String("roomId", room.RoomID))
		} else {
			h.logger.Info("Created recording file", zap.String("roomId", room.RoomID))
		}
	}

	// 通知所有观看者直播已开始
	h.broadcastToViewers(room.RoomID, WebSocketMessage{
		Type:      "stream_started",
		Payload:   "Live streaming started",
		Timestamp: time.Now().Unix(),
	})

	// 添加标志位，表示RTMP连接是否已创建
	rtmpCreated := false

	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			h.fileLogger.Error("Failed to read message", zap.Error(err))
			h.logger.Error("Failed to read message", zap.Error(err))
			break
		}

		h.logger.Info("messageType", zap.String("messageType:", string(messageType)))
		h.fileLogger.Info("messageType", zap.String("messageType:", string(messageType)))
		switch messageType {
		case websocket.TextMessage:
			h.logger.Info("TextMessage message", zap.String("message", string(message)))
			h.fileLogger.Info("Received message", zap.String("message", string(message)))
			// 处理文本消息（控制命令）
			wsMessage := &WebSocketMessage{}
			if json.Unmarshal(message, wsMessage) == nil && wsMessage.Type == "start" {
				// 收到开始消息时创建RTMP连接
				if !rtmpCreated {
					if err := h.createRtmpConnection(room); err != nil {
						h.logger.Error("Failed to create RTMP connection", zap.Error(err), zap.String("roomId", room.RoomID))
					} else {
						rtmpCreated = true
					}
				}
			}
			h.handlePublishTextMessage(conn, message, room)
		case websocket.BinaryMessage:
			h.logger.Info("BinaryMessage message", zap.String("message", string(message)))
			// 处理二进制消息（音视频数据）并广播给所有观看者
			h.handlePublishBinaryMessage(conn, message, room)
		}
	}

	// 连接断开时停止推流
	if err := h.streamService.StopStream(room.RoomID, uint64(room.UserID)); err != nil {
		h.logger.Error("Failed to stop streaming", zap.Error(err))
	}

	// 移除RTMP连接
	h.removeRtmpConnection(room.RoomID)

	// 关闭录制文件
	if h.config.LiveConfig.EnableRecording {
		h.closeRecordingFile(room.RoomID)
	}

	// 通知所有观看者直播已结束
	h.broadcastToViewers(room.RoomID, WebSocketMessage{
		Type:      "stream_stopped",
		Payload:   "Live streaming ended",
		Timestamp: time.Now().Unix(),
	})
}

// handleWatchConnection 处理观看连接
func (h *WebSocketHandler) handleWatchConnection(conn *websocket.Conn, roomId, connectionId string) {
	// 发送心跳消息保持连接
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			heartbeatMsg := WebSocketMessage{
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
func (h *WebSocketHandler) handlePublishTextMessage(conn *websocket.Conn, message []byte, room *model.LiveRoom) {
	var wsMessage WebSocketMessage
	if err := json.Unmarshal(message, &wsMessage); err != nil {
		h.logger.Error("Failed to parse WebSocket message", zap.Error(err))
		return
	}

	switch wsMessage.Type {
	case "init":
		// 初始化推流
		h.handleInitPublish(conn, room)
	case "start":
		// 开始推流
		h.handleStartPublish(conn, room)
	case "stop":
		// 停止推流
		h.handleStopPublish(conn, room)
	case "pause":
		// 暂停推流
		h.handlePausePublish(conn, room)
	case "resume":
		// 恢复推流
		h.handleResumePublish(conn, room)
	default:
		// 未知消息类型
		unknownMsg := WebSocketMessage{
			Type:      "error",
			Payload:   fmt.Sprintf("Unknown message type: %s", wsMessage.Type),
			Timestamp: time.Now().Unix(),
		}
		conn.WriteJSON(unknownMsg)
	}
}

// handlePublishBinaryMessage 处理推流二进制消息
func (h *WebSocketHandler) handlePublishBinaryMessage(conn *websocket.Conn, message []byte, room *model.LiveRoom) {
	// 记录接收到的二进制数据大小
	h.logger.Info("Received binary data", zap.Int("size", len(message)), zap.String("roomId", room.RoomID))

	// 同时写入文件日志
	h.logger.Info("WebSocket binary data received",
		zap.String("roomId", room.RoomID),
		zap.String("streamKey", room.StreamKey),
		zap.Int("dataSize", len(message)),
		zap.String("timestamp", time.Now().Format(time.RFC3339)))

	// 将音视频数据广播给所有观看者
	h.broadcastToViewers(room.RoomID, message)

	// 如果启用了录制功能，将数据写入录制文件
	if h.config.LiveConfig.EnableRecording {
		h.writeToRecordingFile(room.RoomID, message)
	}

	// 将数据转发到RTMP服务器
	h.logger.Info("将数据转发到RTMP服务器", zap.Int("size", len(message)), zap.String("roomId", room.RoomID))
	if err := h.writeToRtmpConnection(room.RoomID, message); err != nil {
		h.logger.Error("Failed to forward data to RTMP server", zap.Error(err), zap.String("roomId", room.RoomID))
		// 同时写入文件日志
		h.fileLogger.Error("Failed to forward data to RTMP server",
			zap.Error(err),
			zap.String("roomId", room.RoomID),
			zap.String("streamKey", room.StreamKey))
	}

	// 添加确认日志
	if len(message) > 0 {
		h.logger.Info("Broadcasted binary data to viewers",
			zap.Int("size", len(message)),
			zap.String("roomId", room.RoomID))
		// 同时写入文件日志
		h.fileLogger.Info("Broadcasted binary data to viewers",
			zap.Int("size", len(message)),
			zap.String("roomId", room.RoomID),
			zap.String("streamKey", room.StreamKey))
	}
}

// handleInitPublish 处理初始化推流
func (h *WebSocketHandler) handleInitPublish(conn *websocket.Conn, room *model.LiveRoom) {
	// 准备推流
	responseMsg := WebSocketMessage{
		Type:      "stream-ready",
		Payload:   "Streaming service is ready",
		Timestamp: time.Now().Unix(),
	}
	conn.WriteJSON(responseMsg)
}

// handleStartPublish 处理开始推流
func (h *WebSocketHandler) handleStartPublish(conn *websocket.Conn, room *model.LiveRoom) {
	// 开始推流逻辑
	err := h.streamService.StartStream(room.RoomID, uint64(room.UserID))
	if err != nil {
		errorMsg := WebSocketMessage{
			Type:      "error",
			Payload:   fmt.Sprintf("Failed to start streaming: %v", err),
			Timestamp: time.Now().Unix(),
		}
		conn.WriteJSON(errorMsg)
		return
	}

	// 创建RTMP连接（如果尚未创建）
	_, rtmpExists := h.getRtmpConnection(room.RoomID)
	if !rtmpExists {
		if err := h.createRtmpConnection(room); err != nil {
			h.logger.Error("Failed to create RTMP connection", zap.Error(err), zap.String("roomId", room.RoomID))
		}
	}

	// 如果启用了录制功能，创建录制文件
	if h.config.LiveConfig.EnableRecording {
		if err := h.createRecordingFile(room); err != nil {
			h.logger.Error("Failed to create recording file", zap.Error(err), zap.String("roomId", room.RoomID))
		}
	}

	responseMsg := WebSocketMessage{
		Type:      "stream-started",
		Payload:   "Streaming started",
		Timestamp: time.Now().Unix(),
	}
	conn.WriteJSON(responseMsg)

	// 通知所有观看者
	h.broadcastToViewers(room.RoomID, WebSocketMessage{
		Type:      "stream_started",
		Payload:   "Live streaming started",
		Timestamp: time.Now().Unix(),
	})
}

// handleStopPublish 处理停止推流
func (h *WebSocketHandler) handleStopPublish(conn *websocket.Conn, room *model.LiveRoom) {
	// 停止推流逻辑
	err := h.streamService.StopStream(room.RoomID, uint64(room.UserID))
	if err != nil {
		errorMsg := WebSocketMessage{
			Type:      "error",
			Payload:   fmt.Sprintf("Failed to stop streaming: %v", err),
			Timestamp: time.Now().Unix(),
		}
		conn.WriteJSON(errorMsg)
		return
	}

	// 关闭录制文件
	if h.config.LiveConfig.EnableRecording {
		h.closeRecordingFile(room.RoomID)
	}

	responseMsg := WebSocketMessage{
		Type:      "stream-stopped",
		Payload:   "Streaming stopped",
		Timestamp: time.Now().Unix(),
	}
	conn.WriteJSON(responseMsg)

	// 通知所有观看者
	h.broadcastToViewers(room.RoomID, WebSocketMessage{
		Type:      "stream_stopped",
		Payload:   "Live streaming ended",
		Timestamp: time.Now().Unix(),
	})
}

// handlePausePublish 处理暂停推流
func (h *WebSocketHandler) handlePausePublish(conn *websocket.Conn, room *model.LiveRoom) {
	// 暂停推流逻辑（如果需要实现）
	responseMsg := WebSocketMessage{
		Type:      "stream-paused",
		Payload:   "Streaming paused",
		Timestamp: time.Now().Unix(),
	}
	conn.WriteJSON(responseMsg)
}

// handleResumePublish 处理恢复推流
func (h *WebSocketHandler) handleResumePublish(conn *websocket.Conn, room *model.LiveRoom) {
	// 恢复推流逻辑（如果需要实现）
	responseMsg := WebSocketMessage{
		Type:      "stream-resumed",
		Payload:   "Streaming resumed",
		Timestamp: time.Now().Unix(),
	}
	conn.WriteJSON(responseMsg)
}

// createRecordingFile 创建录制文件
func (h *WebSocketHandler) createRecordingFile(room *model.LiveRoom) error {
	// 确保录制目录存在
	recordPath := h.config.LiveStream.RecordPath
	if recordPath == "" {
		recordPath = "/data/records"
	}

	if err := os.MkdirAll(recordPath, 0755); err != nil {
		return fmt.Errorf("Failed to create recording directory: %v", err)
	}

	// 生成文件名（使用房间ID和时间戳）
	filename := fmt.Sprintf("%s_%d.webm", room.RoomID, time.Now().Unix())
	filePath := filepath.Join(recordPath, filename)

	// 创建文件
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("Failed to create recording file: %v", err)
	}

	// 保存文件句柄
	h.recordingMutex.Lock()
	h.recordingFiles[room.RoomID] = file
	h.recordingMutex.Unlock()

	// 更新房间的录制URL
	room.RecordURL = fmt.Sprintf("/records/%s", filename)
	// 使用正确的参数调用UpdateRoom方法
	if err := h.roomService.UpdateRoom(room.RoomID, uint64(room.UserID), room.Title, room.Description, room.Category); err != nil {
		h.logger.Error("Failed to update room recording URL", zap.Error(err))
	}

	h.logger.Info("Recording file created", zap.String("filePath", filePath), zap.String("roomId", room.RoomID))
	return nil
}

// writeToRecordingFile 将数据写入录制文件
func (h *WebSocketHandler) writeToRecordingFile(roomId string, data []byte) {
	h.recordingMutex.RLock()
	file, exists := h.recordingFiles[roomId]
	h.recordingMutex.RUnlock()

	if !exists || file == nil {
		return
	}

	// 写入数据
	if _, err := file.Write(data); err != nil {
		h.logger.Error("Failed to write to recording file", zap.Error(err), zap.String("roomId", roomId))
	}
}

// closeRecordingFile 关闭录制文件
func (h *WebSocketHandler) closeRecordingFile(roomId string) {
	h.recordingMutex.Lock()
	defer h.recordingMutex.Unlock()

	if file, exists := h.recordingFiles[roomId]; exists && file != nil {
		if err := file.Close(); err != nil {
			h.logger.Error("Failed to close recording file", zap.Error(err), zap.String("roomId", roomId))
		}
		delete(h.recordingFiles, roomId)
		h.logger.Info("Recording file closed", zap.String("roomId", roomId))
	}
}

// addConnection 添加连接到连接池
func (h *WebSocketHandler) addConnection(key string, conn *websocket.Conn) {
	h.connMutex.Lock()
	defer h.connMutex.Unlock()
	h.connections[key] = conn
	h.logger.Info("Added WebSocket connection", zap.String("key", key))
}

// removeConnection 从连接池移除连接
func (h *WebSocketHandler) removeConnection(key string) {
	h.connMutex.Lock()
	defer h.connMutex.Unlock()
	delete(h.connections, key)
	h.logger.Info("Removed WebSocket connection", zap.String("key", key))
}

// GetConnection 获取连接
func (h *WebSocketHandler) GetConnection(key string) (*websocket.Conn, bool) {
	h.connMutex.RLock()
	defer h.connMutex.RUnlock()
	conn, exists := h.connections[key]
	return conn, exists
}

// addViewerConnection 添加观看者连接
func (h *WebSocketHandler) addViewerConnection(roomId, connectionId string, conn *websocket.Conn) {
	h.viewerMutex.Lock()
	defer h.viewerMutex.Unlock()

	if h.viewerConnections[roomId] == nil {
		h.viewerConnections[roomId] = make(map[string]*websocket.Conn)
	}
	h.viewerConnections[roomId][connectionId] = conn
	h.logger.Info("Added viewer WebSocket connection", zap.String("roomId", roomId), zap.String("connectionId", connectionId))
}

// removeViewerConnection 移除观看者连接
func (h *WebSocketHandler) removeViewerConnection(roomId, connectionId string) {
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
func (h *WebSocketHandler) broadcastToViewers(roomId string, message interface{}) {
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
	case WebSocketMessage:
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
			// 连接可能已断开，需要移除
			// 注意：这里不能直接删除，因为我们在读锁中，需要在其他地方处理
		} else {
			sentCount++
		}
	}

	h.logger.Info("Broadcast completed",
		zap.String("roomId", roomId),
		zap.Int("totalConnections", len(connections)),
		zap.Int("sentCount", sentCount))
}

// BroadcastMessage 广播消息给所有连接
func (h *WebSocketHandler) BroadcastMessage(message WebSocketMessage) {
	h.connMutex.RLock()
	defer h.connMutex.RUnlock()

	data, err := json.Marshal(message)
	if err != nil {
		h.logger.Error("Failed to serialize broadcast message", zap.Error(err))
		return
	}

	for key, conn := range h.connections {
		err := conn.WriteMessage(websocket.TextMessage, data)
		if err != nil {
			h.logger.Error("Failed to broadcast message", zap.String("key", key), zap.Error(err))
		}
	}
}

// Close 关闭所有连接
func (h *WebSocketHandler) Close() {
	h.connMutex.Lock()
	defer h.connMutex.Unlock()

	for key, conn := range h.connections {
		conn.Close()
		delete(h.connections, key)
	}

	// 关闭所有观看者连接
	h.viewerMutex.Lock()
	for _, roomConnections := range h.viewerConnections {
		for _, conn := range roomConnections {
			conn.Close()
		}
	}
	h.viewerConnections = make(map[string]map[string]*websocket.Conn)
	h.viewerMutex.Unlock()

	// 关闭所有录制文件
	h.recordingMutex.Lock()
	for roomId, file := range h.recordingFiles {
		if file != nil {
			file.Close()
			h.logger.Info("Closed recording file", zap.String("roomId", roomId))
		}
	}
	h.recordingFiles = make(map[string]*os.File)
	h.recordingMutex.Unlock()

	// 关闭所有RTMP连接
	h.rtmpMutex.Lock()
	for roomId := range h.rtmpConnections {
		h.removeRtmpConnection(roomId)
	}
	h.rtmpConnections = make(map[string]*RtmpConnection)
	h.rtmpMutex.Unlock()

	h.logger.Info("All WebSocket connections closed")
}

// GetFileLogger 获取文件日志记录器
func (h *WebSocketHandler) GetFileLogger() *zap.Logger {
	return h.fileLogger
}

// addRtmpConnection 添加RTMP连接
func (h *WebSocketHandler) addRtmpConnection(roomId string, conn *RtmpConnection) {
	h.rtmpMutex.Lock()
	defer h.rtmpMutex.Unlock()
	h.rtmpConnections[roomId] = conn
	h.logger.Info("Added RTMP connection", zap.String("roomId", roomId))
}

// removeRtmpConnection 移除RTMP连接
func (h *WebSocketHandler) removeRtmpConnection(roomId string) {
	h.rtmpMutex.Lock()
	defer h.rtmpMutex.Unlock()

	if conn, exists := h.rtmpConnections[roomId]; exists {
		if conn.stdin != nil {
			// 关闭stdin管道
			conn.stdin.Close()
		}

		// 等待FFmpeg进程结束
		if conn.cmd != nil && conn.cmd.Process != nil {
			// 发送SIGTERM信号优雅关闭
			conn.cmd.Process.Signal(syscall.SIGTERM)

			// 等待进程结束，最多等待5秒
			done := make(chan error, 1)
			go func() {
				done <- conn.cmd.Wait()
			}()

			select {
			case <-time.After(5 * time.Second):
				// 超时，强制杀死进程
				if conn.cmd.Process != nil {
					conn.cmd.Process.Kill()
				}
			case <-done:
				// 正常结束
			}
		}

		delete(h.rtmpConnections, roomId)
		h.logger.Info("Removed RTMP connection", zap.String("roomId", roomId))
	}
}

// getRtmpConnection 获取RTMP连接
func (h *WebSocketHandler) getRtmpConnection(roomId string) (*RtmpConnection, bool) {
	h.rtmpMutex.RLock()
	defer h.rtmpMutex.RUnlock()
	conn, exists := h.rtmpConnections[roomId]
	return conn, exists
}

// writeToRtmpConnection 将数据写入RTMP连接
func (h *WebSocketHandler) writeToRtmpConnection(roomId string, data []byte) error {
	conn, exists := h.getRtmpConnection(roomId)
	if !exists || conn.stdin == nil {
		h.logger.Error("RTMP连接不存在", zap.String("roomId", roomId))
		// 如果没有RTMP连接，直接返回，不视为错误
		return nil
	}

	// 写入数据到FFmpeg进程
	_, err := conn.stdin.Write(data)
	if err != nil {
		// 检查是否是broken pipe错误
		if err.Error() == "write |1: broken pipe" {
			h.logger.Warn("RTMP connection broken, will attempt to recreate", zap.String("roomId", roomId), zap.Error(err))
			// 记录到文件日志
			h.fileLogger.Warn("RTMP connection broken, will attempt to recreate",
				zap.String("roomId", roomId),
				zap.Error(err))

			// 从连接映射中移除已损坏的连接
			h.rtmpMutex.Lock()
			delete(h.rtmpConnections, roomId)
			h.rtmpMutex.Unlock()

			// 尝试重新创建RTMP连接
			room, roomErr := h.roomService.GetRoom(roomId)
			if roomErr == nil {
				if createErr := h.createRtmpConnection(room); createErr != nil {
					h.logger.Error("Failed to recreate RTMP connection", zap.Error(createErr), zap.String("roomId", roomId))
					h.fileLogger.Error("Failed to recreate RTMP connection",
						zap.Error(createErr),
						zap.String("roomId", roomId))
					return createErr
				}
				h.logger.Info("RTMP connection recreated successfully", zap.String("roomId", roomId))
				h.fileLogger.Info("RTMP connection recreated successfully", zap.String("roomId", roomId))
				// 重新获取连接并再次尝试写入
				if newConn, newExists := h.getRtmpConnection(roomId); newExists {
					_, retryErr := newConn.stdin.Write(data)
					return retryErr
				}
			} else {
				h.logger.Error("Failed to get room info for RTMP connection recreation", zap.Error(roomErr), zap.String("roomId", roomId))
				h.fileLogger.Error("Failed to get room info for RTMP connection recreation",
					zap.Error(roomErr),
					zap.String("roomId", roomId))
			}
		}
		h.logger.Error("Failed to write to RTMP connection", zap.Error(err), zap.String("roomId", roomId))
		// 记录到文件日志
		h.fileLogger.Error("Failed to write to RTMP connection",
			zap.Error(err),
			zap.String("roomId", roomId))
		return err
	}

	return nil
}

// createRtmpConnection 创建RTMP连接
func (h *WebSocketHandler) createRtmpConnection(room *model.LiveRoom) error {
	// 获取RTMP服务器URL - 确保指向OSSRS服务器
	rtmpServerUrl := "rtmp://localhost:1935/live" // 默认值

	// 如果配置中有RTMP服务器URL，则使用配置中的值
	if h.config != nil && h.config.LiveStream.RTMPServerURL != "" {
		rtmpServerUrl = h.config.LiveStream.RTMPServerURL
	}

	// 构建RTMP推流地址 - 使用房间ID作为流名称，确保HLS文件能正确生成
	rtmpUrl := fmt.Sprintf("%s/%s", rtmpServerUrl, room.RoomID)
	h.logger.Info("Creating RTMP connection", zap.String("rtmpUrl", rtmpUrl), zap.String("roomId", room.RoomID))

	// 记录到文件日志
	h.fileLogger.Info("Creating RTMP connection",
		zap.String("rtmpUrl", rtmpUrl),
		zap.String("roomId", room.RoomID),
		zap.String("streamKey", room.StreamKey))

	// 使用FFmpeg进行RTMP推流
	// 修改FFmpeg命令，使其能够处理从stdin传入的原始音视频数据
	// 我们需要指定输入格式为mpegts，这是WebRTC和浏览器通常使用的格式
	cmd := exec.Command("ffmpeg",
		"-f", "mpegts", // 输入格式为MPEG-TS
		"-i", "pipe:0", // 从stdin读取输入
		"-c", "copy", // 直接复制音视频流，不重新编码
		"-f", "flv", // 输出格式为FLV
		"-flvflags", "no_duration_filesize", // 禁用FLV元数据写入
		"-tune", "zerolatency", // 优化低延迟
		"-preset", "ultrafast", // 使用最快的编码预设
		rtmpUrl) // RTMP推流地址

	// 创建管道
	stdin, err := cmd.StdinPipe()
	if err != nil {
		h.logger.Error("Failed to create stdin pipe for FFmpeg", zap.Error(err))
		h.fileLogger.Error("Failed to create stdin pipe for FFmpeg", zap.Error(err))
		return err
	}

	// 设置标准错误输出，用于调试FFmpeg错误
	// 创建一个缓冲区来捕获FFmpeg的错误输出
	var ffmpegErrBuf bytes.Buffer
	cmd.Stderr = &ffmpegErrBuf

	// 启动FFmpeg进程
	if err := cmd.Start(); err != nil {
		h.logger.Error("Failed to start FFmpeg process", zap.Error(err))
		h.fileLogger.Error("Failed to start FFmpeg process", zap.Error(err))
		return err
	}

	// 在单独的goroutine中等待进程结束，以便记录退出状态
	go func() {
		err := cmd.Wait()
		if err != nil {
			h.logger.Error("FFmpeg process exited with error", zap.Error(err), zap.String("roomId", room.RoomID))
			h.fileLogger.Error("FFmpeg process exited with error", zap.Error(err), zap.String("roomId", room.RoomID))
			// 记录FFmpeg的详细错误信息
			h.logger.Error("FFmpeg error output", zap.String("errorOutput", ffmpegErrBuf.String()), zap.String("roomId", room.RoomID))
			h.fileLogger.Error("FFmpeg error output", zap.String("errorOutput", ffmpegErrBuf.String()), zap.String("roomId", room.RoomID))
		} else {
			h.logger.Info("FFmpeg process exited normally", zap.String("roomId", room.RoomID))
			h.fileLogger.Info("FFmpeg process exited normally", zap.String("roomId", room.RoomID))
		}

		// 从连接映射中移除已退出的连接
		h.rtmpMutex.Lock()
		delete(h.rtmpConnections, room.RoomID)
		h.rtmpMutex.Unlock()
	}()

	// 创建RTMP连接对象
	rtmpConn := &RtmpConnection{
		cmd:    cmd,
		stdin:  stdin,
		stream: room.RoomID, // 使用房间ID作为流名称
	}

	h.addRtmpConnection(room.RoomID, rtmpConn)
	h.logger.Info("RTMP connection created successfully", zap.String("roomId", room.RoomID))
	h.fileLogger.Info("RTMP connection created successfully", zap.String("roomId", room.RoomID))
	return nil
}
