package service

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// ViewerConnectionService 观看者连接管理服务接口
type ViewerConnectionService interface {
	// 添加观看者连接
	AddViewerConnection(roomId, connectionId string, conn *websocket.Conn) error
	// 移除观看者连接
	RemoveViewerConnection(roomId, connectionId string) error
	// 获取房间观看者连接
	GetRoomViewerConnections(roomId string) map[string]*websocket.Conn
	// 获取所有房间观看者连接
	GetAllViewerConnections() map[string]map[string]*websocket.Conn
	// 获取房间观看者数量
	GetRoomViewerCount(roomId string) int
	// 获取总观看者数量
	GetTotalViewerCount() int
	// 广播消息到指定房间
	BroadcastToRoom(roomId string, message interface{}) error
	// 广播消息到所有房间
	BroadcastToAllRooms(message interface{}) error
	// 关闭所有连接
	CloseAllConnections()
	// 获取房间数量
	GetRoomCount() int
}

// viewerConnectionService 观看者连接管理服务实现
type viewerConnectionService struct {
	viewerConnections map[string]map[string]*websocket.Conn // roomId -> connectionId -> conn
	mutex             sync.RWMutex
	logger            *zap.Logger
}

// NewViewerConnectionService 创建观看者连接管理服务实例
func NewViewerConnectionService(logger *zap.Logger) ViewerConnectionService {
	return &viewerConnectionService{
		viewerConnections: make(map[string]map[string]*websocket.Conn),
		logger:            logger,
	}
}

// AddViewerConnection 添加观看者连接
func (s *viewerConnectionService) AddViewerConnection(roomId, connectionId string, conn *websocket.Conn) error {
	if roomId == "" {
		return fmt.Errorf("room ID cannot be empty")
	}

	if connectionId == "" {
		return fmt.Errorf("connection ID cannot be empty")
	}

	if conn == nil {
		return fmt.Errorf("connection cannot be nil")
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	// 如果房间不存在，创建房间映射
	if s.viewerConnections[roomId] == nil {
		s.viewerConnections[roomId] = make(map[string]*websocket.Conn)
	}

	// 添加观看者连接
	s.viewerConnections[roomId][connectionId] = conn

	s.logger.Info("观看者WebSocket连接已添加",
		zap.String("roomId", roomId),
		zap.String("connectionId", connectionId))

	return nil
}

// RemoveViewerConnection 移除观看者连接
func (s *viewerConnectionService) RemoveViewerConnection(roomId, connectionId string) error {
	if roomId == "" {
		return fmt.Errorf("room ID cannot be empty")
	}

	if connectionId == "" {
		return fmt.Errorf("connection ID cannot be empty")
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.viewerConnections[roomId] != nil {
		delete(s.viewerConnections[roomId], connectionId)
		
		// 如果该房间没有其他观看者，删除房间映射
		if len(s.viewerConnections[roomId]) == 0 {
			delete(s.viewerConnections, roomId)
		}

		s.logger.Info("观看者WebSocket连接已移除",
			zap.String("roomId", roomId),
			zap.String("connectionId", connectionId))
	}

	return nil
}

// GetRoomViewerConnections 获取房间观看者连接
func (s *viewerConnectionService) GetRoomViewerConnections(roomId string) map[string]*websocket.Conn {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	connections, exists := s.viewerConnections[roomId]
	if !exists {
		return nil
	}

	// 创建副本避免外部修改
	roomConnections := make(map[string]*websocket.Conn)
	for key, conn := range connections {
		roomConnections[key] = conn
	}

	return roomConnections
}

// GetAllViewerConnections 获取所有房间观看者连接
func (s *viewerConnectionService) GetAllViewerConnections() map[string]map[string]*websocket.Conn {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// 创建副本避免外部修改
	allConnections := make(map[string]map[string]*websocket.Conn)
	for roomId, roomConnections := range s.viewerConnections {
		roomCopy := make(map[string]*websocket.Conn)
		for connectionId, conn := range roomConnections {
			roomCopy[connectionId] = conn
		}
		allConnections[roomId] = roomCopy
	}

	return allConnections
}

// GetRoomViewerCount 获取房间观看者数量
func (s *viewerConnectionService) GetRoomViewerCount(roomId string) int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	connections, exists := s.viewerConnections[roomId]
	if !exists {
		return 0
	}

	return len(connections)
}

// GetTotalViewerCount 获取总观看者数量
func (s *viewerConnectionService) GetTotalViewerCount() int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	totalCount := 0
	for _, roomConnections := range s.viewerConnections {
		totalCount += len(roomConnections)
	}

	return totalCount
}

// BroadcastToRoom 广播消息到指定房间
func (s *viewerConnectionService) BroadcastToRoom(roomId string, message interface{}) error {
	connections := s.GetRoomViewerConnections(roomId)
	if len(connections) == 0 {
		s.logger.Info("房间没有观看者连接，无需广播", zap.String("roomId", roomId))
		return nil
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
			return fmt.Errorf("序列化广播消息失败: %v", err)
		}
	default:
		// 其他类型也尝试序列化为JSON
		data, err = json.Marshal(message)
		if err != nil {
			return fmt.Errorf("序列化广播消息失败: %v", err)
		}
	}

	// 向房间内所有观看者发送消息
	sentCount := 0
	for connectionId, conn := range connections {
		var sendErr error
		switch message.(type) {
		case []byte:
			// 发送二进制消息
			sendErr = conn.WriteMessage(websocket.BinaryMessage, data)
		default:
			// 发送文本消息
			sendErr = conn.WriteMessage(websocket.TextMessage, data)
		}

		if sendErr != nil {
			s.logger.Error("广播消息发送失败",
				zap.String("roomId", roomId),
				zap.String("connectionId", connectionId),
				zap.Error(sendErr))
		} else {
			sentCount++
		}
	}

	s.logger.Info("房间广播完成",
		zap.String("roomId", roomId),
		zap.Int("totalConnections", len(connections)),
		zap.Int("sentCount", sentCount))

	return nil
}

// BroadcastToAllRooms 广播消息到所有房间
func (s *viewerConnectionService) BroadcastToAllRooms(message interface{}) error {
	allConnections := s.GetAllViewerConnections()
	if len(allConnections) == 0 {
		s.logger.Info("没有观看者连接，无需广播")
		return nil
	}

	totalSent := 0
	totalConnections := 0

	for roomId := range allConnections {
		if err := s.BroadcastToRoom(roomId, message); err != nil {
			s.logger.Error("房间广播失败", zap.String("roomId", roomId), zap.Error(err))
			continue
		}

		roomCount := s.GetRoomViewerCount(roomId)
		totalConnections += roomCount
		totalSent += roomCount
	}

	s.logger.Info("全房间广播完成",
		zap.Int("totalRooms", len(allConnections)),
		zap.Int("totalConnections", totalConnections),
		zap.Int("totalSent", totalSent))

	return nil
}

// CloseAllConnections 关闭所有连接
func (s *viewerConnectionService) CloseAllConnections() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for roomId, roomConnections := range s.viewerConnections {
		for connectionId, conn := range roomConnections {
			s.logger.Info("关闭观看者WebSocket连接",
				zap.String("roomId", roomId),
				zap.String("connectionId", connectionId))

			conn.Close()
		}
	}

	// 清空连接映射
	s.viewerConnections = make(map[string]map[string]*websocket.Conn)
	s.logger.Info("所有观看者WebSocket连接已关闭")
}

// GetRoomCount 获取房间数量
func (s *viewerConnectionService) GetRoomCount() int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return len(s.viewerConnections)
}

// WebSocketV2Message WebSocket v2消息结构（用于广播）
type WebSocketV2Message struct {
	Type       string      `json:"type"`
	StreamKey  string      `json:"stream_key,omitempty"`
	Action     string      `json:"action,omitempty"`
	Payload    interface{} `json:"payload,omitempty"`
	Timestamp  int64       `json:"timestamp,omitempty"`
	Sdp        string      `json:"sdp,omitempty"`
	RtmpURL    string      `json:"rtmp_url,omitempty"`
	WebrtcPort string      `json:"webrtc_port,omitempty"`
	RoomID     string      `json:"room_id,omitempty"`
}
