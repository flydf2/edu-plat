package channel

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs"
	"go.uber.org/zap"
)

// FFmpegProvider FFmpeg推流提供者实现
type FFmpegProvider struct {
	streamKey   string
	ossrsConfig ossrs.OSSRSConfig
	config      FFmpegConfig
	mutex       sync.RWMutex
	logger      *zap.Logger

	// 进程管理
	cmd       *exec.Cmd
	process   *os.Process
	isRunning bool
	stopChan  chan bool

	// 实时推流管理
	isRealTime   bool
	realTimeStop chan bool
	dataChan     chan []byte
	pipePath     string

	// 状态管理
	status ossrs.StreamingStatus
	stats  map[string]interface{}

	// 输出缓冲
	stdout *bytes.Buffer
	stderr *bytes.Buffer

	// 协程同步管理
	wg sync.WaitGroup
	// 数据通道管理
	dataChanMutex  sync.RWMutex
	dataChanClosed bool
}

// FFmpegConfig FFmpeg推流配置
type FFmpegConfig struct {
	InputSource      string `json:"input_source"`      // 输入源 (testsrc, file, realtime)
	InputFile        string `json:"input_file"`        // 文件输入路径 (仅当input_source为file时有效)
	VideoCodec       string `json:"video_codec"`       // 视频编码器 (libx264, h264_nvenc, libx265, vp8, vp9)
	AudioCodec       string `json:"audio_codec"`       // 音频编码器 (aac, mp3, opus)
	Resolution       string `json:"resolution"`        // 视频分辨率 (如 1280x720)
	Bitrate          string `json:"bitrate"`           // 视频码率 (如 2000k)
	FrameRate        string `json:"frame_rate"`        // 帧率 (如 30)
	Duration         int    `json:"duration"`          // 推流时长 (秒)，0表示无限
	Preset           string `json:"preset"`            // 视频编码预设 (ultrafast, superfast, veryfast, faster, fast, medium, slow, slower, veryslow, placebo)
	Tune             string `json:"tune"`              // 视频编码调优 (zerolatency, film, animation, grain, stillimage, fastdecode, zerolatency, fastencode)
	AudioBitrate     string `json:"audio_bitrate"`     // 音频码率 (如 128k)
	KeyframeInterval string `json:"keyframe_interval"` // 关键帧间隔 (如 60)
	TempDir          string `json:"temp_dir"`          // 临时文件目录
}

// NewFFmpegProvider 创建新的FFmpeg推流提供者
func NewFFmpegProvider(streamKey string, ossrsConfig ossrs.OSSRSConfig, config FFmpegConfig, logger *zap.Logger) *FFmpegProvider {
	return &FFmpegProvider{
		streamKey:   streamKey,
		ossrsConfig: ossrsConfig,
		config:      config,
		logger:      logger,
		status: ossrs.StreamingStatus{
			ProviderName: "ffmpeg",
			StreamKey:    streamKey,
			Status:       ossrs.StatusStopped,
			StartTime:    time.Time{},
			Stats:        make(map[string]interface{}),
			LastUpdate:   time.Now(),
		},
		stats:          make(map[string]interface{}),
		stopChan:       make(chan bool, 1),
		stdout:         &bytes.Buffer{},
		stderr:         &bytes.Buffer{},
		dataChan:       make(chan []byte, 1000), // 数据缓冲区大小
		realTimeStop:   make(chan bool, 1),
		wg:             sync.WaitGroup{},
		dataChanMutex:  sync.RWMutex{},
		dataChanClosed: false,
	}
}

// GetProviderName 获取提供者名称
func (p *FFmpegProvider) GetProviderName() string {
	return "ffmpeg"
}

// GetStreamKey 获取流密钥
func (p *FFmpegProvider) GetStreamKey() string {
	return p.streamKey
}

// GetStatus 获取推流状态
func (p *FFmpegProvider) GetStatus() ossrs.StreamingStatus {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return p.status
}

// GetStats 获取推流统计信息
func (p *FFmpegProvider) GetStats() map[string]interface{} {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	stats := make(map[string]interface{})
	for k, v := range p.stats {
		stats[k] = v
	}

	// 添加实时状态信息
	stats["is_running"] = p.isRunning
	stats["process_id"] = 0
	if p.process != nil {
		stats["process_id"] = p.process.Pid
	}
	stats["uptime"] = time.Since(p.status.StartTime).String()

	return stats
}

// Initialize 初始化推流
func (p *FFmpegProvider) Initialize(config map[string]interface{}) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	// 更新FFmpeg配置
	if inputSource, exists := config["input_source"]; exists {
		p.config.InputSource = inputSource.(string)
	}
	if videoCodec, exists := config["video_codec"]; exists {
		p.config.VideoCodec = videoCodec.(string)
	}
	if audioCodec, exists := config["audio_codec"]; exists {
		p.config.AudioCodec = audioCodec.(string)
	}
	if resolution, exists := config["resolution"]; exists {
		p.config.Resolution = resolution.(string)
	}
	if bitrate, exists := config["bitrate"]; exists {
		p.config.Bitrate = bitrate.(string)
	}
	if frameRate, exists := config["frame_rate"]; exists {
		p.config.FrameRate = frameRate.(string)
	}
	if duration, exists := config["duration"]; exists {
		if d, ok := duration.(float64); ok {
			p.config.Duration = int(d)
		}
	}
	if preset, exists := config["preset"]; exists {
		p.config.Preset = preset.(string)
	}
	if tune, exists := config["tune"]; exists {
		p.config.Tune = tune.(string)
	}
	if tempDir, exists := config["temp_dir"]; exists {
		p.config.TempDir = tempDir.(string)
	}

	// 初始化统计信息
	p.stats["bytes_sent"] = int64(0)
	p.stats["frames_sent"] = int64(0)
	p.stats["process_restarts"] = 0
	p.stats["last_error"] = ""

	p.status.Status = ossrs.StatusStopped
	p.status.LastUpdate = time.Now()

	p.logger.Info("FFmpeg推流提供者初始化完成",
		zap.String("streamKey", p.streamKey),
		zap.String("inputSource", p.config.InputSource),
		zap.String("videoCodec", p.config.VideoCodec))

	return nil
}

// PushData 推送数据（支持实时数据推流）
func (p *FFmpegProvider) PushData(data []byte) error {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	if !p.isRunning {
		return fmt.Errorf("FFmpeg推流未启动，请先调用Start()方法")
	}

	if !p.isRealTime {
		return fmt.Errorf("当前模式不支持实时数据推送，请设置input_source为realtime")
	}

	// 检查通道是否已关闭
	p.dataChanMutex.RLock()
	if p.dataChanClosed {
		p.dataChanMutex.RUnlock()
		return fmt.Errorf("数据通道已关闭，无法推送数据")
	}
	p.dataChanMutex.RUnlock()

	// 发送数据到管道
	select {
	case p.dataChan <- data:
		p.mutex.Lock()
		if bytesSent, ok := p.stats["bytes_sent"].(int64); ok {
			p.stats["bytes_sent"] = bytesSent + int64(len(data))
		}
		if framesSent, ok := p.stats["frames_sent"].(int64); ok {
			p.stats["frames_sent"] = framesSent + 1
		}
		p.mutex.Unlock()
		return nil
	default:
		return fmt.Errorf("数据缓冲区已满，丢弃数据包")
	}
}

// PushFrame 推送帧数据（支持实时帧推送）
func (p *FFmpegProvider) PushFrame(frame *ossrs.StreamFrame) error {
	if frame == nil {
		return fmt.Errorf("帧数据不能为空")
	}
	return p.PushData(frame.Data)
}

// Start 开始推流
func (p *FFmpegProvider) Start() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if p.isRunning {
		return fmt.Errorf("FFmpeg推流已在运行中")
	}

	p.status.Status = ossrs.StatusStarting
	p.status.StartTime = time.Now()
	p.status.LastUpdate = time.Now()

	// 根据输入源类型选择启动方式
	if p.config.InputSource == "realtime" {
		// 启动实时推流
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			p.startRealTimeStream()
		}()
	} else {
		// 启动传统推流
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			p.startFFmpegProcess()
		}()
	}

	p.logger.Info("FFmpeg推流开始",
		zap.String("streamKey", p.streamKey),
		zap.String("inputSource", p.config.InputSource))
	return nil
}

// Stop 停止推流
func (p *FFmpegProvider) Stop() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if !p.isRunning {
		return nil
	}

	p.status.Status = ossrs.StatusStopping
	p.status.StopTime = time.Now()
	p.status.LastUpdate = time.Now()

	// 发送停止信号
	if p.isRealTime {
		select {
		case p.realTimeStop <- true:
		default:
		}
	} else {
		select {
		case p.stopChan <- true:
		default:
		}
	}

	// 停止FFmpeg进程
	if p.cmd != nil && p.cmd.Process != nil {
		p.cmd.Process.Signal(os.Interrupt)
	}

	// 等待所有协程结束
	p.wg.Wait()

	// 安全关闭数据通道
	p.dataChanMutex.Lock()
	if !p.dataChanClosed && p.dataChan != nil {
		close(p.dataChan)
		p.dataChanClosed = true
	}
	p.dataChanMutex.Unlock()

	p.isRunning = false
	p.isRealTime = false
	p.status.Status = ossrs.StatusStopped

	p.logger.Info("FFmpeg推流已停止", zap.String("streamKey", p.streamKey))
	return nil
}

// Restart 重启推流
func (p *FFmpegProvider) Restart() error {
	if err := p.Stop(); err != nil {
		return err
	}

	time.Sleep(100 * time.Millisecond) // 短暂延迟

	return p.Start()
}

// IsConnected 检查是否已连接（FFmpeg提供者总是返回运行状态）
func (p *FFmpegProvider) IsConnected() bool {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return p.isRunning
}

// Reconnect 重新连接（重启FFmpeg进程）
func (p *FFmpegProvider) Reconnect() error {
	return p.Restart()
}

// Close 关闭并清理资源
func (p *FFmpegProvider) Close() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	// 安全关闭数据通道
	p.dataChanMutex.Lock()
	if !p.dataChanClosed && p.dataChan != nil {
		close(p.dataChan)
		p.dataChanClosed = true
	}
	p.dataChanMutex.Unlock()

	return p.Stop()
}

// startFFmpegProcess 启动FFmpeg进程
func (p *FFmpegProvider) startFFmpegProcess() {
	// 构建RTMP推流地址
	rtmpURL := fmt.Sprintf("%s/%s/%s",
		p.ossrsConfig.ServerURL,
		p.ossrsConfig.AppName,
		p.ossrsConfig.StreamKey)

	// 构建FFmpeg命令参数
	args := p.buildFFmpegArgs(rtmpURL)

	p.logger.Info("启动FFmpeg进程",
		zap.String("streamKey", p.streamKey),
		zap.String("rtmpURL", rtmpURL),
		zap.Strings("args", args))

	// 创建命令
	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = p.stdout
	cmd.Stderr = p.stderr

	// 启动进程
	if err := cmd.Start(); err != nil {
		p.mutex.Lock()
		p.status.Status = ossrs.StatusError
		p.status.Error = fmt.Sprintf("启动FFmpeg进程失败: %v", err)
		p.status.LastUpdate = time.Now()
		p.stats["last_error"] = p.status.Error
		p.mutex.Unlock()

		p.logger.Error("启动FFmpeg进程失败",
			zap.Error(err),
			zap.String("streamKey", p.streamKey))
		return
	}

	p.mutex.Lock()
	p.cmd = cmd
	p.process = cmd.Process
	p.isRunning = true
	p.status.Status = ossrs.StatusRunning
	p.status.Error = ""
	p.status.LastUpdate = time.Now()
	p.stats["process_restarts"] = p.stats["process_restarts"].(int) + 1
	p.mutex.Unlock()

	p.logger.Info("FFmpeg进程启动成功",
		zap.String("streamKey", p.streamKey),
		zap.Int("pid", cmd.Process.Pid))

	// 监控进程
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		p.monitorProcess()
	}()
}

// buildFFmpegArgs 构建FFmpeg命令参数
func (p *FFmpegProvider) buildFFmpegArgs(rtmpURL string) []string {
	var args []string

	// 输入源配置
	switch p.config.InputSource {
	case "testsrc":
		// 测试视频源
		args = append(args,
			"-f", "lavfi",
			"-i", fmt.Sprintf("testsrc=size=%s:rate=%s", p.config.Resolution, p.config.FrameRate),
			"-f", "lavfi",
			"-i", "sine=frequency=1000",
		)
	case "file":
		// 文件输入
		if p.config.InputFile != "" {
			args = append(args, "-i", p.config.InputFile)
		} else {
			// 默认使用测试源
			args = append(args,
				"-f", "lavfi",
				"-i", fmt.Sprintf("testsrc=size=%s:rate=%s", p.config.Resolution, p.config.FrameRate),
				"-f", "lavfi",
				"-i", "sine=frequency=1000",
			)
		}
	default:
		// 默认测试源
		args = append(args,
			"-f", "lavfi",
			"-i", fmt.Sprintf("testsrc=size=%s:rate=%s", p.config.Resolution, p.config.FrameRate),
			"-f", "lavfi",
			"-i", "sine=frequency=1000",
		)
	}

	// 视频编码配置
	args = append(args,
		"-c:v", p.config.VideoCodec,
		"-preset", p.config.Preset,
		"-tune", p.config.Tune,
		"-b:v", p.config.Bitrate,
		"-r", p.config.FrameRate,
	)

	// 音频编码配置
	args = append(args,
		"-c:a", p.config.AudioCodec,
		"-b:a", "128k",
		"-ar", "44100",
	)

	// 输出配置
	args = append(args,
		"-f", "flv",
		"-flvflags", "no_duration_filesize",
	)

	// 推流时长限制
	if p.config.Duration > 0 {
		args = append(args, "-t", strconv.Itoa(p.config.Duration))
	}

	// RTMP输出地址
	args = append(args, rtmpURL)

	return args
}

// startRealTimeStream 启动实时数据推流
func (p *FFmpegProvider) startRealTimeStream() {
	defer func() {
		err := recover()
		if err != nil {
			p.logger.Error("实时推流启动失败", zap.String("streamKey", p.streamKey), zap.Any("error", err))
		}
	}()

	// 设置默认临时目录
	if p.config.TempDir == "" {
		p.config.TempDir = "./tmp_streams"
	}

	// 创建临时目录
	if err := os.MkdirAll(p.config.TempDir, 0755); err != nil {
		p.mutex.Lock()
		p.status.Status = ossrs.StatusError
		p.status.Error = fmt.Sprintf("创建临时目录失败: %v", err)
		p.status.LastUpdate = time.Now()
		p.stats["last_error"] = p.status.Error
		p.mutex.Unlock()

		p.logger.Error("创建临时目录失败",
			zap.Error(err),
			zap.String("streamKey", p.streamKey),
			zap.String("tempDir", p.config.TempDir))
		return
	}

	// 创建命名管道（跨平台兼容）
	pipePath := filepath.Join(p.config.TempDir, fmt.Sprintf("%s.fifo", p.streamKey))

	// 检查系统类型，使用不同的管道创建方式
	if runtime.GOOS == "windows" {
		// Windows系统使用临时文件作为替代方案
		pipePath = filepath.Join(p.config.TempDir, fmt.Sprintf("%s.tmp", p.streamKey))

		// 创建临时文件
		file, err := os.Create(pipePath)
		if err != nil {
			p.mutex.Lock()
			p.status.Status = ossrs.StatusError
			p.status.Error = fmt.Sprintf("创建临时文件失败: %v", err)
			p.status.LastUpdate = time.Now()
			p.stats["last_error"] = p.status.Error
			p.mutex.Unlock()

			p.logger.Error("创建临时文件失败",
				zap.Error(err),
				zap.String("streamKey", p.streamKey),
				zap.String("pipePath", pipePath))
			return
		}
		file.Close()

		p.logger.Info("Windows系统使用临时文件替代命名管道",
			zap.String("streamKey", p.streamKey),
			zap.String("filePath", pipePath))
	} else {
		// Unix/Linux/macOS系统使用mkfifo命令
		cmdMkfifo := exec.Command("mkfifo", pipePath)
		if err := cmdMkfifo.Run(); err != nil {
			p.mutex.Lock()
			p.status.Status = ossrs.StatusError
			p.status.Error = fmt.Sprintf("创建命名管道失败: %v", err)
			p.status.LastUpdate = time.Now()
			p.stats["last_error"] = p.status.Error
			p.mutex.Unlock()

			p.logger.Error("创建命名管道失败",
				zap.Error(err),
				zap.String("streamKey", p.streamKey),
				zap.String("pipePath", pipePath),
				zap.Error(err))
			return
		}

		p.logger.Info("Unix系统命名管道创建成功",
			zap.String("streamKey", p.streamKey),
			zap.String("pipePath", pipePath))
	}

	p.pipePath = pipePath
	defer os.Remove(pipePath) // 清理管道文件

	// 启动FFmpeg进程从管道读取数据
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		p.startFFmpegFromPipe(pipePath)
	}()

	// 等待FFmpeg启动
	time.Sleep(2 * time.Second)

	// 启动数据写入协程
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		p.writeDataToPipe(pipePath)
	}()

	p.mutex.Lock()
	p.isRealTime = true
	p.isRunning = true
	p.status.Status = ossrs.StatusRunning
	p.status.Error = ""
	p.status.LastUpdate = time.Now()
	p.mutex.Unlock()

	p.logger.Info("实时推流启动成功",
		zap.String("streamKey", p.streamKey),
		zap.String("pipePath", pipePath))

	// 等待停止信号
	<-p.realTimeStop
}

// startFFmpegFromPipe 启动FFmpeg从管道读取数据
func (p *FFmpegProvider) startFFmpegFromPipe(pipePath string) {
	// 构建RTMP推流地址
	rtmpURL := fmt.Sprintf("%s/%s/%s",
		p.ossrsConfig.ServerURL,
		p.ossrsConfig.AppName,
		p.ossrsConfig.StreamKey)

	// 构建FFmpeg命令参数（实时模式）
	args := p.buildRealTimeFFmpegArgs(pipePath, rtmpURL)

	p.logger.Info("启动实时FFmpeg进程",
		zap.String("streamKey", p.streamKey),
		zap.String("rtmpURL", rtmpURL),
		zap.Strings("args", args))

	// 创建命令
	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = p.stdout
	cmd.Stderr = p.stderr

	// 启动进程
	if err := cmd.Start(); err != nil {
		p.mutex.Lock()
		p.status.Status = ossrs.StatusError
		p.status.Error = fmt.Sprintf("启动实时FFmpeg进程失败: %v", err)
		p.status.LastUpdate = time.Now()
		p.stats["last_error"] = p.status.Error
		p.mutex.Unlock()

		p.logger.Error("启动实时FFmpeg进程失败",
			zap.Error(err),
			zap.String("streamKey", p.streamKey))
		return
	}

	p.mutex.Lock()
	p.cmd = cmd
	p.process = cmd.Process
	p.mutex.Unlock()

	p.logger.Info("实时FFmpeg进程启动成功",
		zap.String("streamKey", p.streamKey),
		zap.Int("pid", cmd.Process.Pid))

	// 监控进程
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		p.monitorProcess()
	}()
}

// buildRealTimeFFmpegArgs 构建实时推流的FFmpeg命令参数
func (p *FFmpegProvider) buildRealTimeFFmpegArgs(pipePath, rtmpURL string) []string {
	var args []string

	// 输入配置 - 从管道读取原始数据
	args = append(args,
		"-f", "data", // 使用data格式，更灵活
		"-i", pipePath,
	)

	// 视频编码配置
	args = append(args,
		"-c:v", p.config.VideoCodec,
		"-preset", p.config.Preset,
		"-tune", p.config.Tune,
		"-b:v", p.config.Bitrate,
		"-r", p.config.FrameRate,
	)

	// 音频编码配置
	args = append(args,
		"-c:a", p.config.AudioCodec,
		"-b:a", p.config.AudioBitrate,
		"-ar", "44100",
	)

	// 输出配置
	args = append(args,
		"-f", "flv",
		"-flvflags", "no_duration_filesize",
	)

	// 推流时长限制
	if p.config.Duration > 0 {
		args = append(args, "-t", strconv.Itoa(p.config.Duration))
	}

	// RTMP输出地址
	args = append(args, rtmpURL)

	return args
}

// writeDataToPipe 将数据写入管道
func (p *FFmpegProvider) writeDataToPipe(pipePath string) {
	defer func() {
		p.logger.Info("数据写入管道协程结束", zap.String("streamKey", p.streamKey))
	}()

	for {
		select {
		case data := <-p.dataChan:
			if err := p.writeToPipe(pipePath, data); err != nil {
				p.logger.Error("写入管道失败",
					zap.Error(err),
					zap.String("streamKey", p.streamKey),
					zap.Int("dataSize", len(data)))

				p.mutex.Lock()
				p.stats["last_error"] = fmt.Sprintf("写入管道失败: %v", err)
				p.mutex.Unlock()
			}
		case <-p.realTimeStop:
			return
		}
	}
}

// writeToPipe 写入数据到管道
func (p *FFmpegProvider) writeToPipe(pipePath string, data []byte) error {
	file, err := os.OpenFile(pipePath, os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("打开管道失败: %v", err)
	}
	defer file.Close()

	_, err = file.Write(data)
	if err != nil {
		return fmt.Errorf("写入管道失败: %v", err)
	}

	return nil
}

// monitorProcess 监控FFmpeg进程
func (p *FFmpegProvider) monitorProcess() {
	defer func() {
		p.mutex.Lock()
		p.isRunning = false
		p.status.Status = ossrs.StatusStopped
		p.status.LastUpdate = time.Now()
		p.mutex.Unlock()

		p.logger.Info("FFmpeg进程监控结束", zap.String("streamKey", p.streamKey))
	}()

	// 等待进程结束
	err := p.cmd.Wait()

	if err != nil {
		p.mutex.Lock()
		p.status.Status = ossrs.StatusError
		p.status.Error = fmt.Sprintf("FFmpeg进程异常退出: %v", err)
		p.status.LastUpdate = time.Now()
		p.stats["last_error"] = p.status.Error
		p.mutex.Unlock()

		p.logger.Error("FFmpeg进程异常退出",
			zap.Error(err),
			zap.String("streamKey", p.streamKey),
			zap.String("stderr", p.stderr.String()))
	} else {
		p.logger.Info("FFmpeg进程正常退出", zap.String("streamKey", p.streamKey))
	}
}
