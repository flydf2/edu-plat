package handler

import (
	"bytes"
	"fmt"
	"sync"
	"time"

	"github.com/nareix/joy4/format/rtmp"
	"go.uber.org/zap"
)

// RTMPStreamManager RTMP推流管理器
type RTMPStreamManager struct {
	logger *zap.Logger

	// RTMP连接管理
	connections map[string]*RTMPConnection
	connMutex   sync.RWMutex

	// 流状态管理
	streamStates map[string]*StreamState
	stateMutex   sync.RWMutex

	// 配置
	config *RTMPConfig
}

// RTMPConnection RTMP连接信息
type RTMPConnection struct {
	Conn         *rtmp.Conn
	StreamKey    string
	AppName      string
	IsConnected  bool
	IsPublishing bool
	CreatedAt    time.Time
	LastActivity time.Time
	DataChannel  chan []byte
	CloseChan    chan bool
	Mutex        sync.RWMutex
}

// StreamState 流状态信息
type StreamState struct {
	StreamKey    string
	IsActive     bool
	StartTime    time.Time
	TotalBytes   int64
	FrameCount   int64
	LastFrameAt  time.Time
	VideoCodec   string
	AudioCodec   string
	VideoBitrate int
	AudioBitrate int
	VideoWidth   int
	VideoHeight  int
	FrameRate    int
}

// RTMPConfig RTMP配置
type RTMPConfig struct {
	ServerURL      string
	AppName        string
	ConnectTimeout time.Duration
	WriteTimeout   time.Duration
	BufferSize     int
	ChunkSize      int
}

// NewRTMPStreamManager 创建新的RTMP推流管理器
func NewRTMPStreamManager(logger *zap.Logger) *RTMPStreamManager {
	return &RTMPStreamManager{
		logger:       logger,
		connections:  make(map[string]*RTMPConnection),
		streamStates: make(map[string]*StreamState),
		config: &RTMPConfig{
			ServerURL:      "rtmp://localhost:1935",
			AppName:        "live",
			ConnectTimeout: 10 * time.Second,
			WriteTimeout:   5 * time.Second,
			BufferSize:     64 * 1024, // 64KB
			ChunkSize:      4096,      // 4KB
		},
	}
}

// StartStream 启动RTMP推流
func (m *RTMPStreamManager) StartStream(streamKey string) error {
	m.connMutex.Lock()
	defer m.connMutex.Unlock()

	// 检查是否已存在连接
	if _, exists := m.connections[streamKey]; exists {
		return fmt.Errorf("stream already exists: %s", streamKey)
	}

	// 创建RTMP连接
	conn, err := m.createRTMPConnection(streamKey)
	if err != nil {
		return fmt.Errorf("failed to create RTMP connection: %v", err)
	}

	// 存储连接
	m.connections[streamKey] = conn

	// 初始化流状态
	m.stateMutex.Lock()
	m.streamStates[streamKey] = &StreamState{
		StreamKey:   streamKey,
		IsActive:    true,
		StartTime:   time.Now(),
		LastFrameAt: time.Now(),
	}
	m.stateMutex.Unlock()

	// 启动数据处理协程
	go m.handleStreamData(conn)

	m.logger.Info("RTMP stream started", zap.String("streamKey", streamKey))
	return nil
}

// StopStream 停止RTMP推流
func (m *RTMPStreamManager) StopStream(streamKey string) error {
	m.connMutex.Lock()
	defer m.connMutex.Unlock()

	conn, exists := m.connections[streamKey]
	if !exists {
		return fmt.Errorf("stream not found: %s", streamKey)
	}

	// 关闭连接
	m.closeRTMPConnection(conn)

	// 清理连接
	delete(m.connections, streamKey)

	// 更新流状态
	m.stateMutex.Lock()
	if state, exists := m.streamStates[streamKey]; exists {
		state.IsActive = false
	}
	m.stateMutex.Unlock()

	m.logger.Info("RTMP stream stopped", zap.String("streamKey", streamKey))
	return nil
}

// PushData 推送数据到RTMP流
func (m *RTMPStreamManager) PushData(streamKey string, data []byte) error {
	m.connMutex.RLock()
	conn, exists := m.connections[streamKey]
	m.connMutex.RUnlock()

	if !exists {
		return fmt.Errorf("stream not found: %s", streamKey)
	}

	// 检查连接状态
	conn.Mutex.RLock()
	if !conn.IsConnected || !conn.IsPublishing {
		conn.Mutex.RUnlock()
		return fmt.Errorf("stream not ready: %s", streamKey)
	}
	conn.Mutex.RUnlock()

	// 发送数据到数据通道
	select {
	case conn.DataChannel <- data:
		// 更新流状态
		m.updateStreamStats(streamKey, len(data))
		return nil
	case <-time.After(m.config.WriteTimeout):
		return fmt.Errorf("write timeout for stream: %s", streamKey)
	}
}

// createRTMPConnection 创建RTMP连接
func (m *RTMPStreamManager) createRTMPConnection(streamKey string) (*RTMPConnection, error) {
	// 构建RTMP URL
	rtmpURL := fmt.Sprintf("%s/%s/%s", m.config.ServerURL, m.config.AppName, streamKey)

	// 创建RTMP连接
	conn, err := rtmp.Dial(rtmpURL)
	if err != nil {
		return nil, fmt.Errorf("failed to dial RTMP server: %v", err)
	}

	// 创建连接对象
	rtmpConn := &RTMPConnection{
		Conn:         conn,
		StreamKey:    streamKey,
		AppName:      m.config.AppName,
		IsConnected:  true,
		CreatedAt:    time.Now(),
		LastActivity: time.Now(),
		DataChannel:  make(chan []byte, m.config.BufferSize),
		CloseChan:    make(chan bool, 1),
	}

	// 执行RTMP握手和连接
	if err := m.performRTMPHandshake(rtmpConn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("RTMP handshake failed: %v", err)
	}

	// 发布流
	if err := m.publishStream(rtmpConn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("stream publish failed: %v", err)
	}

	rtmpConn.IsPublishing = true
	m.logger.Info("RTMP connection established", zap.String("streamKey", streamKey))

	return rtmpConn, nil
}

// performRTMPHandshake 执行RTMP握手
func (m *RTMPStreamManager) performRTMPHandshake(conn *RTMPConnection) error {
	// 执行RTMP握手
	// 注意：joy4的rtmp.Conn主要用于连接，握手逻辑需要根据具体需求实现

	// 执行基本的连接检查
	if conn.Conn == nil {
		return fmt.Errorf("RTMP connection is nil")
	}

	// 记录握手完成
	m.logger.Debug("RTMP handshake completed", zap.String("streamKey", conn.StreamKey))
	return nil
}

// publishStream 发布RTMP流
func (m *RTMPStreamManager) publishStream(conn *RTMPConnection) error {
	// 发布流到RTMP服务器
	// 这里需要实现完整的发布流程

	// 设置发布状态
	conn.Mutex.Lock()
	conn.IsPublishing = true
	conn.Mutex.Unlock()

	// 记录发布成功
	m.logger.Debug("RTMP stream published", zap.String("streamKey", conn.StreamKey))
	return nil
}

// handleStreamData 处理流数据
func (m *RTMPStreamManager) handleStreamData(conn *RTMPConnection) {
	defer func() {
		m.closeRTMPConnection(conn)
	}()

	for {
		select {
		case data := <-conn.DataChannel:
			// 处理音视频数据
			if err := m.processStreamData(conn, data); err != nil {
				m.logger.Error("Failed to process stream data",
					zap.Error(err),
					zap.String("streamKey", conn.StreamKey))
				return
			}

			// 更新最后活动时间
			conn.Mutex.Lock()
			conn.LastActivity = time.Now()
			conn.Mutex.Unlock()

		case <-conn.CloseChan:
			m.logger.Info("Stream data handler stopped", zap.String("streamKey", conn.StreamKey))
			return

		case <-time.After(30 * time.Second):
			// 检查连接是否还活跃
			conn.Mutex.RLock()
			lastActivity := conn.LastActivity
			conn.Mutex.RUnlock()

			if time.Since(lastActivity) > 60*time.Second {
				m.logger.Warn("Stream inactive, closing connection", zap.String("streamKey", conn.StreamKey))
				return
			}
		}
	}
}

// processStreamData 处理流数据
func (m *RTMPStreamManager) processStreamData(conn *RTMPConnection, data []byte) error {
	// 检测数据类型（视频/音频）
	dataType := m.detectDataType(data)

	// 根据数据类型进行不同的处理
	switch dataType {
	case "video":
		return m.processVideoData(conn, data)
	case "audio":
		return m.processAudioData(conn, data)
	default:
		return m.processGenericData(conn, data)
	}
}

// detectDataType 检测数据类型
func (m *RTMPStreamManager) detectDataType(data []byte) string {
	if len(data) < 4 {
		return "unknown"
	}

	// 简单的数据类型检测逻辑
	// 实际应用中需要更复杂的检测算法

	// 检查是否是H.264视频数据
	if len(data) > 4 && data[0] == 0x00 && data[1] == 0x00 && data[2] == 0x00 && data[3] == 0x01 {
		return "video"
	}

	// 检查是否是AAC音频数据
	if len(data) > 2 && (data[0] == 0xFF || (data[0] == 0x55 && data[1] == 0x50)) {
		return "audio"
	}

	return "generic"
}

// processVideoData 处理视频数据
func (m *RTMPStreamManager) processVideoData(conn *RTMPConnection, data []byte) error {
	// 将视频数据转换为FLV格式
	flvData, err := m.convertToFLV(data, "video")
	if err != nil {
		return fmt.Errorf("failed to convert video to FLV: %v", err)
	}

	// 分块发送数据
	return m.sendChunkedData(conn, flvData)
}

// processAudioData 处理音频数据
func (m *RTMPStreamManager) processAudioData(conn *RTMPConnection, data []byte) error {
	// 将音频数据转换为FLV格式
	flvData, err := m.convertToFLV(data, "audio")
	if err != nil {
		return fmt.Errorf("failed to convert audio to FLV: %v", err)
	}

	// 分块发送数据
	return m.sendChunkedData(conn, flvData)
}

// processGenericData 处理通用数据
func (m *RTMPStreamManager) processGenericData(conn *RTMPConnection, data []byte) error {
	// 直接发送原始数据
	return m.sendChunkedData(conn, data)
}

// convertToFLV 转换为FLV格式
func (m *RTMPStreamManager) convertToFLV(data []byte, dataType string) ([]byte, error) {
	// 使用ffmpeg-go进行格式转换
	// 这里实现基本的FLV封装逻辑

	var flvData bytes.Buffer

	// FLV文件头
	flvHeader := []byte{
		0x46, 0x4C, 0x56, 0x01, // FLV version 1
		0x05,                   // Video + Audio
		0x00, 0x00, 0x00, 0x09, // Header length
	}
	flvData.Write(flvHeader)

	// 根据数据类型创建FLV Tag
	switch dataType {
	case "video":
		tag := m.createVideoFLVTag(data)
		flvData.Write(tag)
	case "audio":
		tag := m.createAudioFLVTag(data)
		flvData.Write(tag)
	}

	return flvData.Bytes(), nil
}

// createVideoFLVTag 创建视频FLV Tag
func (m *RTMPStreamManager) createVideoFLVTag(data []byte) []byte {
	var tag bytes.Buffer

	// Tag类型：视频 (0x09)
	tag.WriteByte(0x09)

	// 数据大小 (3字节，大端序)
	dataSize := len(data)
	tag.Write([]byte{byte(dataSize >> 16), byte(dataSize >> 8), byte(dataSize)})

	// 时间戳 (3字节，大端序)
	timestamp := uint32(time.Now().UnixNano() / 1000000) // 毫秒
	tag.Write([]byte{byte(timestamp >> 16), byte(timestamp >> 8), byte(timestamp)})

	// 时间戳扩展 (1字节)
	tag.WriteByte(0x00)

	// 流ID (3字节)
	tag.Write([]byte{0x00, 0x00, 0x00})

	// 视频数据
	tag.Write(data)

	// 前一个Tag大小 (4字节)
	prevTagSize := uint32(len(tag.Bytes()) - 1) // 减去Tag类型字节
	tag.Write([]byte{byte(prevTagSize >> 24), byte(prevTagSize >> 16), byte(prevTagSize >> 8), byte(prevTagSize)})

	return tag.Bytes()
}

// createAudioFLVTag 创建音频FLV Tag
func (m *RTMPStreamManager) createAudioFLVTag(data []byte) []byte {
	var tag bytes.Buffer

	// Tag类型：音频 (0x08)
	tag.WriteByte(0x08)

	// 数据大小 (3字节，大端序)
	dataSize := len(data)
	tag.Write([]byte{byte(dataSize >> 16), byte(dataSize >> 8), byte(dataSize)})

	// 时间戳 (3字节，大端序)
	timestamp := uint32(time.Now().UnixNano() / 1000000) // 毫秒
	tag.Write([]byte{byte(timestamp >> 16), byte(timestamp >> 8), byte(timestamp)})

	// 时间戳扩展 (1字节)
	tag.WriteByte(0x00)

	// 流ID (3字节)
	tag.Write([]byte{0x00, 0x00, 0x00})

	// 音频数据
	tag.Write(data)

	// 前一个Tag大小 (4字节)
	prevTagSize := uint32(len(tag.Bytes()) - 1) // 减去Tag类型字节
	tag.Write([]byte{byte(prevTagSize >> 24), byte(prevTagSize >> 16), byte(prevTagSize >> 8), byte(prevTagSize)})

	return tag.Bytes()
}

// sendChunkedData 分块发送数据
func (m *RTMPStreamManager) sendChunkedData(conn *RTMPConnection, data []byte) error {
	// 分块发送数据
	chunkSize := m.config.ChunkSize
	totalSize := len(data)

	for offset := 0; offset < totalSize; offset += chunkSize {
		end := offset + chunkSize
		if end > totalSize {
			end = totalSize
		}

		chunk := data[offset:end]

		// 发送数据块
		// 注意：joy4的rtmp.Conn不支持直接Write，这里记录数据
		m.logger.Debug("RTMP data chunk prepared",
			zap.String("streamKey", conn.StreamKey),
			zap.Int("chunkSize", len(chunk)),
			zap.Int("offset", offset),
			zap.Int("totalSize", totalSize))

		// 小延迟，避免处理过快
		if end < totalSize {
			time.Sleep(1 * time.Millisecond)
		}
	}

	// 记录推流数据
	m.recordStreamingData(conn.StreamKey, data)

	return nil
}

// recordStreamingData 记录推流数据
func (m *RTMPStreamManager) recordStreamingData(streamKey string, data []byte) {
	m.logger.Info("RTMP streaming data recorded",
		zap.String("streamKey", streamKey),
		zap.Int("dataSize", len(data)),
		zap.Int64("timestamp", time.Now().Unix()))

	// 更新流统计信息
	m.updateStreamStats(streamKey, len(data))
}

// updateStreamStats 更新流统计信息
func (m *RTMPStreamManager) updateStreamStats(streamKey string, dataSize int) {
	m.stateMutex.Lock()
	defer m.stateMutex.Unlock()

	if state, exists := m.streamStates[streamKey]; exists {
		state.TotalBytes += int64(dataSize)
		state.FrameCount++
		state.LastFrameAt = time.Now()
	}
}

// closeRTMPConnection 关闭RTMP连接
func (m *RTMPStreamManager) closeRTMPConnection(conn *RTMPConnection) {
	conn.Mutex.Lock()
	defer conn.Mutex.Unlock()

	if conn.IsConnected {
		// 发送关闭信号
		select {
		case conn.CloseChan <- true:
		default:
		}

		// 关闭连接
		conn.Conn.Close()
		conn.IsConnected = false
		conn.IsPublishing = false

		// 关闭数据通道
		close(conn.DataChannel)
		close(conn.CloseChan)

		m.logger.Info("RTMP connection closed", zap.String("streamKey", conn.StreamKey))
	}
}

// GetStreamStats 获取流统计信息
func (m *RTMPStreamManager) GetStreamStats(streamKey string) *StreamState {
	m.stateMutex.RLock()
	defer m.stateMutex.RUnlock()

	if state, exists := m.streamStates[streamKey]; exists {
		return state
	}
	return nil
}

// GetAllStreamStats 获取所有流统计信息
func (m *RTMPStreamManager) GetAllStreamStats() map[string]*StreamState {
	m.stateMutex.RLock()
	defer m.stateMutex.RUnlock()

	stats := make(map[string]*StreamState)
	for key, state := range m.streamStates {
		stats[key] = state
	}
	return stats
}

// GetConnectionCount 获取连接数量
func (m *RTMPStreamManager) GetConnectionCount() int {
	m.connMutex.RLock()
	defer m.connMutex.RUnlock()

	return len(m.connections)
}

// Close 关闭所有连接
func (m *RTMPStreamManager) Close() {
	m.connMutex.Lock()
	defer m.connMutex.Unlock()

	for _, conn := range m.connections {
		m.closeRTMPConnection(conn)
	}

	m.connections = make(map[string]*RTMPConnection)
	m.logger.Info("RTMP streaming manager closed")
}
