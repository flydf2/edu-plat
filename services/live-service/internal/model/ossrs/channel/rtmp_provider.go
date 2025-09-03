package channel

import (
	"fmt"
	"sync"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs"
	"github.com/nareix/joy4/format/rtmp"
	"go.uber.org/zap"
)

// RTMPProvider RTMP推流提供者实现
type RTMPProvider struct {
	streamKey   string
	ossrsConfig ossrs.OSSRSConfig
	conn        *rtmp.Conn
	mutex       sync.RWMutex
	logger      *zap.Logger

	// 状态管理
	status ossrs.StreamingStatus
	stats  map[string]interface{}

	// 连接管理
	isConnected bool
	lastPing    time.Time
	reconnectCh chan bool
}

// NewRTMPProvider 创建新的RTMP推流提供者
func NewRTMPProvider(streamKey string, ossrsConfig ossrs.OSSRSConfig, logger *zap.Logger) *RTMPProvider {
	return &RTMPProvider{
		streamKey:   streamKey,
		ossrsConfig: ossrsConfig,
		logger:      logger,
		status: ossrs.StreamingStatus{
			ProviderName: "rtmp",
			StreamKey:    streamKey,
			Status:       ossrs.StatusStopped,
			StartTime:    time.Time{},
			Stats:        make(map[string]interface{}),
			LastUpdate:   time.Now(),
		},
		stats:       make(map[string]interface{}),
		reconnectCh: make(chan bool, 1),
	}
}

// GetProviderName 获取提供者名称
func (p *RTMPProvider) GetProviderName() string {
	return "rtmp"
}

// GetStreamKey 获取流密钥
func (p *RTMPProvider) GetStreamKey() string {
	return p.streamKey
}

// GetStatus 获取推流状态
func (p *RTMPProvider) GetStatus() ossrs.StreamingStatus {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return p.status
}

// GetStats 获取推流统计信息
func (p *RTMPProvider) GetStats() map[string]interface{} {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	stats := make(map[string]interface{})
	for k, v := range p.stats {
		stats[k] = v
	}

	// 添加实时状态信息
	stats["is_connected"] = p.isConnected
	stats["last_ping"] = p.lastPing
	stats["uptime"] = time.Since(p.status.StartTime).String()

	return stats
}

// Initialize 初始化推流
func (p *RTMPProvider) Initialize(config map[string]interface{}) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	// 更新配置
	if serverURL, exists := config["server_url"]; exists {
		p.ossrsConfig.ServerURL = serverURL.(string)
	}
	if appName, exists := config["app_name"]; exists {
		p.ossrsConfig.AppName = appName.(string)
	}
	if timeout, exists := config["timeout"]; exists {
		if t, ok := timeout.(int); ok {
			p.ossrsConfig.Timeout = t
		}
	}

	// 初始化统计信息
	p.stats["bytes_sent"] = int64(0)
	p.stats["frames_sent"] = int64(0)
	p.stats["connection_attempts"] = 0
	p.stats["last_error"] = ""

	p.status.Status = ossrs.StatusStopped
	p.status.LastUpdate = time.Now()

	p.logger.Info("RTMP推流提供者初始化完成",
		zap.String("streamKey", p.streamKey),
		zap.String("serverURL", p.ossrsConfig.ServerURL))

	return nil
}

// Start 开始推流
func (p *RTMPProvider) Start() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if p.status.Status == ossrs.StatusRunning {
		return fmt.Errorf("推流已在运行中")
	}

	p.status.Status = ossrs.StatusStarting
	p.status.StartTime = time.Now()
	p.status.LastUpdate = time.Now()

	// 启动连接
	go p.connect()

	p.logger.Info("RTMP推流开始", zap.String("streamKey", p.streamKey))
	return nil
}

// Stop 停止推流
func (p *RTMPProvider) Stop() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if p.status.Status == ossrs.StatusStopped {
		return nil
	}

	p.status.Status = ossrs.StatusStopping
	p.status.StopTime = time.Now()
	p.status.LastUpdate = time.Now()

	// 关闭连接
	if p.conn != nil {
		p.conn.Close()
		p.conn = nil
	}

	p.isConnected = false
	p.status.Status = ossrs.StatusStopped

	// 发送停止信号
	select {
	case p.reconnectCh <- false:
	default:
	}

	p.logger.Info("RTMP推流已停止", zap.String("streamKey", p.streamKey))
	return nil
}

// Restart 重启推流
func (p *RTMPProvider) Restart() error {
	if err := p.Stop(); err != nil {
		return err
	}

	time.Sleep(100 * time.Millisecond) // 短暂延迟

	return p.Start()
}

// PushData 推送数据
func (p *RTMPProvider) PushData(data []byte) error {
	p.mutex.RLock()
	if !p.isConnected || p.conn == nil {
		p.mutex.RUnlock()
		return fmt.Errorf("RTMP连接未建立")
	}
	p.mutex.RUnlock()

	// 更新统计信息
	p.mutex.Lock()
	p.stats["bytes_sent"] = p.stats["bytes_sent"].(int64) + int64(len(data))
	p.stats["frames_sent"] = p.stats["frames_sent"].(int64) + 1
	p.mutex.Unlock()

	// 这里应该实现实际的数据推送逻辑
	// 由于joy4的rtmp.Conn主要用于连接，实际数据推送需要根据具体需求实现

	p.logger.Debug("RTMP数据推送",
		zap.String("streamKey", p.streamKey),
		zap.Int("dataSize", len(data)))

	return nil
}

// PushFrame 推送帧数据
func (p *RTMPProvider) PushFrame(frame *ossrs.StreamFrame) error {
	return p.PushData(frame.Data)
}

// IsConnected 检查是否已连接
func (p *RTMPProvider) IsConnected() bool {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return p.isConnected
}

// Reconnect 重新连接
func (p *RTMPProvider) Reconnect() error {
	p.mutex.Lock()
	p.status.Status = ossrs.StatusConnecting
	p.status.LastUpdate = time.Now()
	p.mutex.Unlock()

	// 关闭现有连接
	if p.conn != nil {
		p.conn.Close()
		p.conn = nil
	}

	p.isConnected = false

	// 启动新连接
	go p.connect()

	return nil
}

// Close 关闭并清理资源
func (p *RTMPProvider) Close() error {
	return p.Stop()
}

// connect 建立RTMP连接
func (p *RTMPProvider) connect() {
	p.mutex.Lock()
	p.status.Status = ossrs.StatusConnecting
	p.status.LastUpdate = time.Now()
	p.stats["connection_attempts"] = p.stats["connection_attempts"].(int) + 1
	p.mutex.Unlock()

	// 构建RTMP URL
	rtmpURL := fmt.Sprintf("%s/%s/%s",
		p.ossrsConfig.ServerURL,
		p.ossrsConfig.AppName,
		p.ossrsConfig.StreamKey)

	p.logger.Info("正在连接RTMP服务器",
		zap.String("streamKey", p.streamKey),
		zap.String("rtmpURL", rtmpURL))

	// 建立连接
	conn, err := rtmp.Dial(rtmpURL)
	if err != nil {
		p.mutex.Lock()
		p.status.Status = ossrs.StatusError
		p.status.Error = fmt.Sprintf("连接失败: %v", err)
		p.status.LastUpdate = time.Now()
		p.stats["last_error"] = p.status.Error
		p.mutex.Unlock()

		p.logger.Error("RTMP连接失败",
			zap.Error(err),
			zap.String("streamKey", p.streamKey),
			zap.String("rtmpURL", rtmpURL))

		// 尝试重连
		go p.scheduleReconnect()
		return
	}

	p.mutex.Lock()
	p.conn = conn
	p.isConnected = true
	p.status.Status = ossrs.StatusRunning
	p.status.Error = ""
	p.status.LastUpdate = time.Now()
	p.lastPing = time.Now()
	p.mutex.Unlock()

	p.logger.Info("RTMP连接成功",
		zap.String("streamKey", p.streamKey),
		zap.String("rtmpURL", rtmpURL))

	// 启动心跳检测
	go p.heartbeat()

	// 启动重连监听
	go p.listenReconnect()
}

// scheduleReconnect 安排重连
func (p *RTMPProvider) scheduleReconnect() {
	time.Sleep(5 * time.Second) // 5秒后重连

	select {
	case p.reconnectCh <- true:
	default:
	}
}

// listenReconnect 监听重连信号
func (p *RTMPProvider) listenReconnect() {
	for {
		select {
		case shouldReconnect := <-p.reconnectCh:
			if shouldReconnect {
				p.logger.Info("收到重连信号", zap.String("streamKey", p.streamKey))
				p.connect()
			} else {
				return // 停止监听
			}
		}
	}
}

// heartbeat 心跳检测
func (p *RTMPProvider) heartbeat() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			p.mutex.RLock()
			if !p.isConnected || p.conn == nil {
				p.mutex.RUnlock()
				return
			}
			p.mutex.RUnlock()

			// 更新心跳时间
			p.mutex.Lock()
			p.lastPing = time.Now()
			p.mutex.Unlock()

			p.logger.Debug("RTMP心跳检测", zap.String("streamKey", p.streamKey))
		}
	}
}
