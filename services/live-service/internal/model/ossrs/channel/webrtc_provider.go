package channel

import (
	"fmt"
	"sync"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs"
	"github.com/pion/webrtc/v3"
	"go.uber.org/zap"
)

// WebRTCProvider WebRTC推流提供者实现
type WebRTCProvider struct {
	streamKey   string
	ossrsConfig ossrs.OSSRSConfig
	config      WebRTCConfig
	mutex       sync.RWMutex
	logger      *zap.Logger

	// WebRTC相关组件
	peerConnection *webrtc.PeerConnection
	dataChannel    *webrtc.DataChannel
	iceConnection  *webrtc.ICEGatherer

	// 状态管理
	status ossrs.StreamingStatus
	stats  map[string]interface{}

	// 连接管理
	isConnected bool
	lastPing    time.Time
	reconnectCh chan bool

	// 推流控制
	isRunning bool
	stopChan  chan bool

	// 数据缓冲
	dataBuffer chan []byte
}

// WebRTCConfig WebRTC推流配置
type WebRTCConfig struct {
	ICEServers     []string `json:"ice_servers"`     // ICE服务器列表
	DataChannelID  uint16   `json:"data_channel_id"` // 数据通道ID
	MaxDataSize    int      `json:"max_data_size"`   // 最大数据包大小
	EnableReliable bool     `json:"enable_reliable"` // 是否启用可靠传输
	EnableOrdered  bool     `json:"enable_ordered"`  // 是否启用有序传输
	MaxRetransmits uint16   `json:"max_retransmits"` // 最大重传次数
	Priority       string   `json:"priority"`        // 数据通道优先级
}

// NewWebRTCProvider 创建新的WebRTC推流提供者
func NewWebRTCProvider(streamKey string, ossrsConfig ossrs.OSSRSConfig, config WebRTCConfig, logger *zap.Logger) *WebRTCProvider {
	// 设置默认配置
	if len(config.ICEServers) == 0 {
		config.ICEServers = []string{
			"stun:localhost:3475", // 本地STUN服务器（首选）
		}
	}
	if config.DataChannelID == 0 {
		config.DataChannelID = 1
	}
	if config.MaxDataSize == 0 {
		config.MaxDataSize = 65536 // 64KB
	}

	return &WebRTCProvider{
		streamKey:   streamKey,
		ossrsConfig: ossrsConfig,
		config:      config,
		logger:      logger,
		status: ossrs.StreamingStatus{
			ProviderName: "webrtc",
			StreamKey:    streamKey,
			Status:       ossrs.StatusStopped,
			StartTime:    time.Time{},
			Stats:        make(map[string]interface{}),
			LastUpdate:   time.Now(),
		},
		stats:       make(map[string]interface{}),
		reconnectCh: make(chan bool, 1),
		stopChan:    make(chan bool, 1),
		dataBuffer:  make(chan []byte, 1000),
	}
}

// GetProviderName 获取提供者名称
func (p *WebRTCProvider) GetProviderName() string {
	return "webrtc"
}

// GetStreamKey 获取流密钥
func (p *WebRTCProvider) GetStreamKey() string {
	return p.streamKey
}

// GetStatus 获取推流状态
func (p *WebRTCProvider) GetStatus() ossrs.StreamingStatus {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return p.status
}

// GetStats 获取推流统计信息
func (p *WebRTCProvider) GetStats() map[string]interface{} {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	stats := make(map[string]interface{})
	for k, v := range p.stats {
		stats[k] = v
	}

	// 添加实时状态信息
	stats["is_connected"] = p.isConnected
	stats["is_running"] = p.isRunning
	stats["last_ping"] = p.lastPing
	stats["uptime"] = time.Since(p.status.StartTime).String()
	stats["data_buffer_size"] = len(p.dataBuffer)

	// 添加WebRTC特定统计
	if p.peerConnection != nil {
		stats["connection_state"] = p.peerConnection.ConnectionState().String()
		stats["ice_connection_state"] = p.peerConnection.ICEConnectionState().String()
		stats["ice_gathering_state"] = p.peerConnection.ICEGatheringState().String()
	}

	if p.dataChannel != nil {
		stats["data_channel_state"] = p.dataChannel.ReadyState().String()
		stats["data_channel_id"] = p.dataChannel.ID()
	}

	return stats
}

// Config 获取WebRTC配置
func (p *WebRTCProvider) Config() WebRTCConfig {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return p.config
}

// Initialize 初始化推流
func (p *WebRTCProvider) Initialize(config map[string]interface{}) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	// 更新WebRTC配置
	if iceServers, exists := config["ice_servers"]; exists {
		if servers, ok := iceServers.([]string); ok {
			p.config.ICEServers = servers
		}
	}
	if dataChannelID, exists := config["data_channel_id"]; exists {
		if id, ok := dataChannelID.(float64); ok {
			p.config.DataChannelID = uint16(id)
		}
	}
	if maxDataSize, exists := config["max_data_size"]; exists {
		if size, ok := maxDataSize.(float64); ok {
			p.config.MaxDataSize = int(size)
		}
	}
	if enableReliable, exists := config["enable_reliable"]; exists {
		if reliable, ok := enableReliable.(bool); ok {
			p.config.EnableReliable = reliable
		}
	}
	if enableOrdered, exists := config["enable_ordered"]; exists {
		if ordered, ok := enableOrdered.(bool); ok {
			p.config.EnableOrdered = ordered
		}
	}

	// 初始化统计信息
	p.stats["bytes_sent"] = int64(0)
	p.stats["packets_sent"] = int64(0)
	p.stats["connection_attempts"] = 0
	p.stats["last_error"] = ""
	p.stats["ice_servers"] = p.config.ICEServers
	p.stats["data_channel_id"] = p.config.DataChannelID

	p.status.Status = ossrs.StatusStopped
	p.status.LastUpdate = time.Now()

	p.logger.Info("WebRTC推流提供者初始化完成",
		zap.String("streamKey", p.streamKey),
		zap.Strings("iceServers", p.config.ICEServers),
		zap.Uint16("dataChannelID", p.config.DataChannelID))

	return nil
}

// Start 开始推流
func (p *WebRTCProvider) Start() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if p.isRunning {
		return fmt.Errorf("WebRTC推流已在运行中")
	}

	p.status.Status = ossrs.StatusStarting
	p.status.StartTime = time.Now()
	p.status.LastUpdate = time.Now()

	// 启动WebRTC连接
	go p.startWebRTCConnection()

	p.logger.Info("WebRTC推流开始", zap.String("streamKey", p.streamKey))
	return nil
}

// Stop 停止推流
func (p *WebRTCProvider) Stop() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if !p.isRunning {
		return nil
	}

	p.status.Status = ossrs.StatusStopping
	p.status.StopTime = time.Now()
	p.status.LastUpdate = time.Now()

	// 发送停止信号
	select {
	case p.stopChan <- true:
	default:
	}

	// 清理WebRTC资源
	p.cleanupWebRTC()

	p.isRunning = false
	p.status.Status = ossrs.StatusStopped

	p.logger.Info("WebRTC推流已停止", zap.String("streamKey", p.streamKey))
	return nil
}

// Restart 重启推流
func (p *WebRTCProvider) Restart() error {
	if err := p.Stop(); err != nil {
		return err
	}

	time.Sleep(100 * time.Millisecond) // 短暂延迟

	return p.Start()
}

// PushData 推送数据
func (p *WebRTCProvider) PushData(data []byte) error {
	if !p.isRunning {
		return fmt.Errorf("推流未启动")
	}

	if !p.isConnected || p.dataChannel == nil {
		return fmt.Errorf("WebRTC连接未建立")
	}

	if p.dataChannel.ReadyState() != webrtc.DataChannelStateOpen {
		return fmt.Errorf("WebRTC数据通道未就绪")
	}

	// 检查数据大小
	if len(data) > p.config.MaxDataSize {
		return fmt.Errorf("数据包过大: %d > %d", len(data), p.config.MaxDataSize)
	}

	// 发送数据
	err := p.dataChannel.Send(data)
	if err != nil {
		p.updateErrorStatus(fmt.Sprintf("WebRTC数据发送失败: %v", err))
		return fmt.Errorf("WebRTC数据发送失败: %v", err)
	}

	// 更新统计信息
	p.mutex.Lock()
	if currentBytes, ok := p.stats["bytes_sent"].(int64); ok {
		p.stats["bytes_sent"] = currentBytes + int64(len(data))
	} else {
		p.stats["bytes_sent"] = int64(len(data))
	}
	if currentPackets, ok := p.stats["packets_sent"].(int64); ok {
		p.stats["packets_sent"] = currentPackets + 1
	} else {
		p.stats["packets_sent"] = int64(1)
	}
	p.mutex.Unlock()

	p.logger.Debug("WebRTC数据推送成功",
		zap.String("streamKey", p.streamKey),
		zap.Int("dataSize", len(data)))

	return nil
}

// PushFrame 推送帧数据
func (p *WebRTCProvider) PushFrame(frame *ossrs.StreamFrame) error {
	return p.PushData(frame.Data)
}

// IsConnected 检查是否已连接
func (p *WebRTCProvider) IsConnected() bool {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return p.isConnected
}

// Reconnect 重新连接
func (p *WebRTCProvider) Reconnect() error {
	p.mutex.Lock()
	p.status.Status = ossrs.StatusConnecting
	p.status.LastUpdate = time.Now()
	p.mutex.Unlock()

	// 关闭现有连接
	p.cleanupWebRTC()

	// 启动新连接
	go p.startWebRTCConnection()

	return nil
}

// Close 关闭并清理资源
func (p *WebRTCProvider) Close() error {
	return p.Stop()
}

// updateErrorStatus 更新错误状态
func (p *WebRTCProvider) updateErrorStatus(errorMsg string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	p.status.Status = ossrs.StatusError
	p.status.Error = errorMsg
	p.status.LastUpdate = time.Now()
	p.stats["last_error"] = errorMsg
}

// startWebRTCConnection 启动WebRTC连接
func (p *WebRTCProvider) startWebRTCConnection() {
	p.mutex.Lock()
	p.status.Status = ossrs.StatusConnecting
	p.status.LastUpdate = time.Now()

	// 确保统计信息字段已初始化
	if p.stats["connection_attempts"] == nil {
		p.stats["connection_attempts"] = 0
	}
	p.stats["connection_attempts"] = p.stats["connection_attempts"].(int) + 1
	p.mutex.Unlock()

	// 创建WebRTC配置
	config := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{},
	}

	// 添加ICE服务器（如果有配置）
	if len(p.config.ICEServers) > 0 {
		for _, server := range p.config.ICEServers {
			config.ICEServers = append(config.ICEServers, webrtc.ICEServer{
				URLs: []string{server},
			})
		}
		p.logger.Info("使用配置的ICE服务器",
			zap.String("streamKey", p.streamKey),
			zap.Strings("iceServers", p.config.ICEServers))
	} else {
		p.logger.Info("不使用外部ICE服务器，依赖SRS内置STUN服务",
			zap.String("streamKey", p.streamKey))
	}

	p.logger.Info("正在建立WebRTC连接",
		zap.String("streamKey", p.streamKey),
		zap.Int("iceServerCount", len(config.ICEServers)))

	// 创建PeerConnection
	peerConnection, err := webrtc.NewPeerConnection(config)
	if err != nil {
		p.updateErrorStatus(fmt.Sprintf("创建WebRTC连接失败: %v", err))
		p.logger.Error("创建WebRTC连接失败",
			zap.Error(err),
			zap.String("streamKey", p.streamKey))
		return
	}

	// 创建数据通道
	dataChannelInit := &webrtc.DataChannelInit{
		ID:             &p.config.DataChannelID,
		Ordered:        &p.config.EnableOrdered,
		MaxRetransmits: &p.config.MaxRetransmits,
	}

	dataChannel, err := peerConnection.CreateDataChannel("streaming", dataChannelInit)
	if err != nil {
		p.updateErrorStatus(fmt.Sprintf("创建数据通道失败: %v", err))
		peerConnection.Close()
		p.logger.Error("创建数据通道失败",
			zap.Error(err),
			zap.String("streamKey", p.streamKey))
		return
	}

	// 设置数据通道事件处理
	dataChannel.OnOpen(func() {
		p.logger.Info("WebRTC数据通道已打开", zap.String("streamKey", p.streamKey))
		p.mutex.Lock()
		p.isConnected = true
		p.status.Status = ossrs.StatusRunning
		p.status.Error = ""
		p.status.LastUpdate = time.Now()
		p.mutex.Unlock()

		// 发送测试数据确认连接
		testData := []byte("WebRTC连接测试")
		if err := dataChannel.Send(testData); err != nil {
			p.logger.Warn("WebRTC测试数据发送失败",
				zap.Error(err),
				zap.String("streamKey", p.streamKey))
		} else {
			p.logger.Info("WebRTC测试数据发送成功", zap.String("streamKey", p.streamKey))
		}
	})

	dataChannel.OnClose(func() {
		p.logger.Info("WebRTC数据通道已关闭", zap.String("streamKey", p.streamKey))
		p.mutex.Lock()
		p.isConnected = false
		p.status.Status = ossrs.StatusStopped
		p.status.LastUpdate = time.Now()
		p.mutex.Unlock()
	})

	dataChannel.OnError(func(err error) {
		p.updateErrorStatus(fmt.Sprintf("WebRTC数据通道错误: %v", err))
		p.logger.Error("WebRTC数据通道错误",
			zap.Error(err),
			zap.String("streamKey", p.streamKey))
	})

	// 设置连接状态变化处理
	peerConnection.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		p.logger.Info("WebRTC连接状态变化",
			zap.String("streamKey", p.streamKey),
			zap.String("state", s.String()))

		switch s {
		case webrtc.PeerConnectionStateConnected:
			p.mutex.Lock()
			p.isConnected = true
			p.status.Status = ossrs.StatusRunning
			p.status.Error = ""
			p.status.LastUpdate = time.Now()
			p.mutex.Unlock()
			p.logger.Info("WebRTC连接已建立", zap.String("streamKey", p.streamKey))
		case webrtc.PeerConnectionStateDisconnected:
			p.mutex.Lock()
			p.isConnected = false
			p.status.Status = ossrs.StatusStopped
			p.status.LastUpdate = time.Now()
			p.mutex.Unlock()
			p.logger.Warn("WebRTC连接已断开", zap.String("streamKey", p.streamKey))
		case webrtc.PeerConnectionStateFailed:
			p.updateErrorStatus("WebRTC连接失败")
			p.logger.Error("WebRTC连接失败", zap.String("streamKey", p.streamKey))
		case webrtc.PeerConnectionStateNew:
			p.logger.Info("WebRTC连接状态: 新建", zap.String("streamKey", p.streamKey))
		case webrtc.PeerConnectionStateConnecting:
			p.logger.Info("WebRTC连接状态: 连接中", zap.String("streamKey", p.streamKey))
		case webrtc.PeerConnectionStateClosed:
			p.logger.Info("WebRTC连接状态: 已关闭", zap.String("streamKey", p.streamKey))
		}
	})

	// 设置ICE连接状态变化处理
	peerConnection.OnICEConnectionStateChange(func(s webrtc.ICEConnectionState) {
		p.logger.Info("WebRTC ICE连接状态变化",
			zap.String("streamKey", p.streamKey),
			zap.String("state", s.String()))

		switch s {
		case webrtc.ICEConnectionStateNew:
			p.logger.Info("ICE连接状态: 新建", zap.String("streamKey", p.streamKey))
		case webrtc.ICEConnectionStateChecking:
			p.logger.Info("ICE连接状态: 检查中", zap.String("streamKey", p.streamKey))
		case webrtc.ICEConnectionStateConnected:
			p.logger.Info("ICE连接状态: 已连接", zap.String("streamKey", p.streamKey))
		case webrtc.ICEConnectionStateCompleted:
			p.logger.Info("ICE连接状态: 已完成", zap.String("streamKey", p.streamKey))
		case webrtc.ICEConnectionStateFailed:
			p.logger.Error("ICE连接状态: 失败", zap.String("streamKey", p.streamKey))
		case webrtc.ICEConnectionStateDisconnected:
			p.logger.Warn("ICE连接状态: 已断开", zap.String("streamKey", p.streamKey))
		case webrtc.ICEConnectionStateClosed:
			p.logger.Info("ICE连接状态: 已关闭", zap.String("streamKey", p.streamKey))
		}
	})

	// 设置ICE候选处理
	peerConnection.OnICECandidate(func(candidate *webrtc.ICECandidate) {
		if candidate == nil {
			p.logger.Info("ICE候选收集完成", zap.String("streamKey", p.streamKey))
		} else {
			p.logger.Debug("收到ICE候选",
				zap.String("streamKey", p.streamKey),
				zap.String("candidate", candidate.String()))
		}
	})

	// 存储连接组件
	p.mutex.Lock()
	p.peerConnection = peerConnection
	p.dataChannel = dataChannel
	p.isRunning = true
	p.mutex.Unlock()

	p.logger.Info("WebRTC连接建立成功",
		zap.String("streamKey", p.streamKey),
		zap.Bool("useExternalICE", len(config.ICEServers) > 0))

	// 启动心跳检测
	go p.heartbeat()

	// 启动重连监听
	go p.listenReconnect()
}

// cleanupWebRTC 清理WebRTC资源
func (p *WebRTCProvider) cleanupWebRTC() {
	// 关闭数据通道
	if p.dataChannel != nil {
		if p.dataChannel.ReadyState() == webrtc.DataChannelStateOpen {
			p.dataChannel.Close()
		}
		p.dataChannel = nil
	}

	// 关闭PeerConnection
	if p.peerConnection != nil {
		p.peerConnection.Close()
		p.peerConnection = nil
	}

	p.isConnected = false
}

// heartbeat 心跳检测
func (p *WebRTCProvider) heartbeat() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-p.stopChan:
			return
		case <-ticker.C:
			p.mutex.RLock()
			if !p.isConnected || p.dataChannel == nil {
				p.mutex.RUnlock()
				return
			}
			p.mutex.RUnlock()

			// 发送心跳包
			heartbeatData := []byte("ping")
			if err := p.dataChannel.Send(heartbeatData); err != nil {
				p.logger.Warn("WebRTC心跳发送失败",
					zap.Error(err),
					zap.String("streamKey", p.streamKey))
			} else {
				// 更新心跳时间
				p.mutex.Lock()
				p.lastPing = time.Now()
				p.mutex.Unlock()

				p.logger.Debug("WebRTC心跳检测", zap.String("streamKey", p.streamKey))
			}
		}
	}
}

// listenReconnect 监听重连信号
func (p *WebRTCProvider) listenReconnect() {
	for {
		select {
		case <-p.stopChan:
			return
		case shouldReconnect := <-p.reconnectCh:
			if shouldReconnect {
				p.logger.Info("收到重连信号", zap.String("streamKey", p.streamKey))
				p.startWebRTCConnection()
			} else {
				return // 停止监听
			}
		}
	}
}

// TestConnection 测试WebRTC连接
func (p *WebRTCProvider) TestConnection() error {
	if !p.isRunning {
		return fmt.Errorf("WebRTC推流未启动")
	}

	if p.dataChannel == nil {
		return fmt.Errorf("WebRTC数据通道未创建")
	}

	// 检查数据通道状态
	state := p.dataChannel.ReadyState()
	p.logger.Info("WebRTC数据通道状态",
		zap.String("streamKey", p.streamKey),
		zap.String("state", state.String()))

	if state != webrtc.DataChannelStateOpen {
		return fmt.Errorf("WebRTC数据通道未就绪，当前状态: %s", state.String())
	}

	// 发送测试数据
	testData := []byte("WebRTC连接测试")
	err := p.dataChannel.Send(testData)
	if err != nil {
		p.logger.Error("WebRTC测试数据发送失败",
			zap.Error(err),
			zap.String("streamKey", p.streamKey))
		return fmt.Errorf("测试数据发送失败: %v", err)
	}

	p.logger.Info("WebRTC连接测试成功",
		zap.String("streamKey", p.streamKey),
		zap.Int("dataSize", len(testData)))

	return nil
}

// GetConnectionInfo 获取连接详细信息
func (p *WebRTCProvider) GetConnectionInfo() map[string]interface{} {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	info := make(map[string]interface{})

	// 基本状态
	info["is_running"] = p.isRunning
	info["is_connected"] = p.isConnected
	info["stream_key"] = p.streamKey
	info["status"] = p.status.Status
	info["last_update"] = p.status.LastUpdate

	// WebRTC连接状态
	if p.peerConnection != nil {
		info["connection_state"] = p.peerConnection.ConnectionState().String()
		info["ice_connection_state"] = p.peerConnection.ICEConnectionState().String()
		info["ice_gathering_state"] = p.peerConnection.ICEGatheringState().String()
	}

	// 数据通道状态
	if p.dataChannel != nil {
		info["data_channel_state"] = p.dataChannel.ReadyState().String()
		info["data_channel_id"] = p.dataChannel.ID()
	}

	// 统计信息
	info["stats"] = p.stats
	info["uptime"] = time.Since(p.status.StartTime).String()

	return info
}
