//go:build goav

package channel

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs"
	"go.uber.org/zap"
)

// FFmpegGoavConfig FFmpeg goav推流配置
type FFmpegGoavConfig struct {
	InputSource      string `json:"input_source"`      // 输入源 (testsrc, file)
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
}

// FFmpegGoavProvider 使用goav库的FFmpeg推流提供者实现
// 由于goav库有编译问题，这里提供一个兼容实现
type FFmpegGoavProvider struct {
	streamKey   string
	ossrsConfig ossrs.OSSRSConfig
	config      FFmpegGoavConfig
	mutex       sync.RWMutex
	logger      *zap.Logger

	// 进程管理（兼容FFmpegProvider）
	cmd       *exec.Cmd
	process   *os.Process
	isRunning bool
	stopChan  chan bool

	// 状态管理
	status ossrs.StreamingStatus
	stats  map[string]interface{}

	// 输出缓冲
	stdout *bytes.Buffer
	stderr *bytes.Buffer

	// goav特定统计
	videoFrameCount int64
	audioFrameCount int64
	startTime       time.Time
}

// NewFFmpegGoavProvider 创建新的FFmpeg推流提供者
func NewFFmpegGoavProvider(streamKey string, ossrsConfig ossrs.OSSRSConfig, config FFmpegGoavConfig, logger *zap.Logger) *FFmpegGoavProvider {
	return &FFmpegGoavProvider{
		streamKey:   streamKey,
		ossrsConfig: ossrsConfig,
		config:      config,
		logger:      logger,
		status: ossrs.StreamingStatus{
			ProviderName: "ffmpeg_goav",
			StreamKey:    streamKey,
			Status:       ossrs.StatusStopped,
			StartTime:    time.Time{},
			Stats:        make(map[string]interface{}),
			LastUpdate:   time.Now(),
		},
		stats:           make(map[string]interface{}),
		stopChan:        make(chan bool, 1),
		stdout:          &bytes.Buffer{},
		stderr:          &bytes.Buffer{},
		videoFrameCount: 0,
		audioFrameCount: 0,
	}
}

// GetProviderName 获取提供者名称
func (p *FFmpegGoavProvider) GetProviderName() string {
	return "ffmpeg_goav"
}

// GetStreamKey 获取流密钥
func (p *FFmpegGoavProvider) GetStreamKey() string {
	return p.streamKey
}

// GetStatus 获取推流状态
func (p *FFmpegGoavProvider) GetStatus() ossrs.StreamingStatus {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return p.status
}

// GetStats 获取推流统计信息
func (p *FFmpegGoavProvider) GetStats() map[string]interface{} {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	stats := make(map[string]interface{})
	for k, v := range p.stats {
		stats[k] = v
	}

	// 基础统计
	stats["is_running"] = p.isRunning
	stats["uptime"] = time.Since(p.startTime).String()
	stats["video_frame_count"] = p.videoFrameCount
	stats["audio_frame_count"] = p.audioFrameCount

	// 输出缓冲统计
	if p.stdout != nil {
		stats["stdout_size"] = p.stdout.Len()
	}
	if p.stderr != nil {
		stats["stderr_size"] = p.stderr.Len()
	}

	return stats
}

// Config 获取FFmpeg配置
func (p *FFmpegGoavProvider) Config() FFmpegGoavConfig {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return p.config
}

// Initialize 初始化推流
func (p *FFmpegGoavProvider) Initialize(config map[string]interface{}) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	// 更新配置
	if inputSource, exists := config["input_source"]; exists {
		if inputSourceStr, ok := inputSource.(string); ok {
			p.config.InputSource = inputSourceStr
		}
	}
	if inputFile, exists := config["input_file"]; exists {
		if inputFileStr, ok := inputFile.(string); ok {
			p.config.InputFile = inputFileStr
		}
	}
	if videoCodec, exists := config["video_codec"]; exists {
		if videoCodecStr, ok := videoCodec.(string); ok {
			p.config.VideoCodec = videoCodecStr
		}
	}
	if audioCodec, exists := config["audio_codec"]; exists {
		if audioCodecStr, ok := audioCodec.(string); ok {
			p.config.AudioCodec = audioCodecStr
		}
	}
	if resolution, exists := config["resolution"]; exists {
		if resolutionStr, ok := resolution.(string); ok {
			p.config.Resolution = resolutionStr
		}
	}
	if bitrate, exists := config["bitrate"]; exists {
		if bitrateStr, ok := bitrate.(string); ok {
			p.config.Bitrate = bitrateStr
		}
	}
	if frameRate, exists := config["frame_rate"]; exists {
		if frameRateStr, ok := frameRate.(string); ok {
			p.config.FrameRate = frameRateStr
		}
	}

	p.logger.Info("FFmpeg goav provider initialized",
		zap.String("streamKey", p.streamKey),
		zap.String("inputSource", p.config.InputSource),
		zap.String("videoCodec", p.config.VideoCodec),
		zap.String("audioCodec", p.config.AudioCodec))

	return nil
}

// Start 启动推流
func (p *FFmpegGoavProvider) Start() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if p.isRunning {
		return fmt.Errorf("streaming already running")
	}

	// 构建FFmpeg命令
	args := p.buildFFmpegArgs()

	// 创建命令
	p.cmd = exec.Command("ffmpeg", args...)
	p.cmd.Stdout = p.stdout
	p.cmd.Stderr = p.stderr

	// 启动命令
	if err := p.cmd.Start(); err != nil {
		p.logger.Error("Failed to start FFmpeg command",
			zap.Error(err),
			zap.String("streamKey", p.streamKey))
		return fmt.Errorf("failed to start FFmpeg: %v", err)
	}

	p.isRunning = true
	p.startTime = time.Now()
	p.status.Status = ossrs.StatusRunning
	p.status.StartTime = p.startTime
	p.status.LastUpdate = time.Now()

	p.logger.Info("FFmpeg goav streaming started",
		zap.String("streamKey", p.streamKey),
		zap.String("command", p.cmd.String()))

	// 启动监控协程
	go p.monitorProcess()

	return nil
}

// Stop 停止推流
func (p *FFmpegGoavProvider) Stop() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if !p.isRunning {
		return nil
	}

	p.isRunning = false
	p.status.Status = ossrs.StatusStopped
	p.status.StopTime = time.Now()
	p.status.LastUpdate = time.Now()

	// 发送停止信号
	select {
	case p.stopChan <- true:
	default:
	}

	// 停止FFmpeg进程
	if p.cmd != nil && p.cmd.Process != nil {
		if err := p.cmd.Process.Signal(os.Interrupt); err != nil {
			p.logger.Error("Failed to send interrupt signal",
				zap.Error(err),
				zap.String("streamKey", p.streamKey))
		}

		// 等待进程结束
		done := make(chan error, 1)
		go func() {
			done <- p.cmd.Wait()
		}()

		select {
		case <-done:
			// 进程正常结束
		case <-time.After(5 * time.Second):
			// 强制终止
			if err := p.cmd.Process.Kill(); err != nil {
				p.logger.Error("Failed to kill FFmpeg process",
					zap.Error(err),
					zap.String("streamKey", p.streamKey))
			}
		}
	}

	p.logger.Info("FFmpeg goav streaming stopped",
		zap.String("streamKey", p.streamKey))

	return nil
}

// Restart 重启推流
func (p *FFmpegGoavProvider) Restart() error {
	if err := p.Stop(); err != nil {
		return err
	}

	time.Sleep(1 * time.Second)
	return p.Start()
}

// Close 关闭并清理资源
func (p *FFmpegGoavProvider) Close() error {
	return p.Stop()
}

// PushData 推送数据（goav特定实现）
func (p *FFmpegGoavProvider) PushData(data []byte) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if !p.isRunning {
		return fmt.Errorf("streaming not running")
	}

	// 这里可以实现goav特定的数据处理逻辑
	// 由于goav库有编译问题，暂时使用简单的数据统计
	p.videoFrameCount++
	p.stats["last_data_push"] = time.Now().Unix()
	p.stats["total_data_size"] = len(data)

	return nil
}

// PushFrame 推送帧数据（goav特定实现）
func (p *FFmpegGoavProvider) PushFrame(frame *ossrs.StreamFrame) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if !p.isRunning {
		return fmt.Errorf("streaming not running")
	}

	// 根据帧类型更新计数
	switch frame.Type {
	case "video":
		p.videoFrameCount++
	case "audio":
		p.audioFrameCount++
	}

	p.stats["last_frame_push"] = time.Now().Unix()
	p.stats["frame_type"] = frame.Type
	p.stats["frame_size"] = frame.Size

	return nil
}

// IsConnected 检查是否已连接
func (p *FFmpegGoavProvider) IsConnected() bool {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return p.isRunning
}

// buildFFmpegArgs 构建FFmpeg命令行参数
func (p *FFmpegGoavProvider) buildFFmpegArgs() []string {
	args := []string{}

	// 输入源
	if p.config.InputSource == "testsrc" {
		args = append(args, "-f", "lavfi", "-i", "testsrc=duration=0:size="+p.config.Resolution+":rate="+p.config.FrameRate)
	} else if p.config.InputSource == "file" && p.config.InputFile != "" {
		args = append(args, "-i", p.config.InputFile)
	} else {
		// 默认使用testsrc
		args = append(args, "-f", "lavfi", "-i", "testsrc=duration=0:size=1280x720:rate=30")
	}

	// 视频编码器
	if p.config.VideoCodec != "" {
		args = append(args, "-c:v", p.config.VideoCodec)
	}

	// 音频编码器
	if p.config.AudioCodec != "" {
		args = append(args, "-c:a", p.config.AudioCodec)
	}

	// 视频码率
	if p.config.Bitrate != "" {
		args = append(args, "-b:v", p.config.Bitrate)
	}

	// 音频码率
	if p.config.AudioBitrate != "" {
		args = append(args, "-b:a", p.config.AudioBitrate)
	}

	// 帧率
	if p.config.FrameRate != "" {
		args = append(args, "-r", p.config.FrameRate)
	}

	// 关键帧间隔
	if p.config.KeyframeInterval != "" {
		args = append(args, "-g", p.config.KeyframeInterval)
	}

	// 编码预设
	if p.config.Preset != "" {
		args = append(args, "-preset", p.config.Preset)
	}

	// 调优参数
	if p.config.Tune != "" {
		args = append(args, "-tune", p.config.Tune)
	}

	// 输出格式和地址
	rtmpURL := fmt.Sprintf("%s/%s/%s", p.ossrsConfig.ServerURL, p.ossrsConfig.AppName, p.streamKey)
	args = append(args, "-f", "flv", rtmpURL)

	return args
}

// monitorProcess 监控FFmpeg进程
func (p *FFmpegGoavProvider) monitorProcess() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-p.stopChan:
			return
		case <-ticker.C:
			if p.cmd != nil && p.cmd.Process != nil {
				// 检查进程是否还在运行
				if p.cmd.ProcessState != nil && p.cmd.ProcessState.Exited() {
					p.logger.Warn("FFmpeg process exited unexpectedly",
						zap.String("streamKey", p.streamKey))

					p.mutex.Lock()
					p.isRunning = false
					p.status.Status = ossrs.StatusStopped
					p.status.StopTime = time.Now()
					p.status.LastUpdate = time.Now()
					p.mutex.Unlock()

					return
				}
			}
		}
	}
}

// ConvertFFmpegConfigToGoav 将 FFmpegConfig 转换为 FFmpegGoavConfig
func ConvertFFmpegConfigToGoav(config FFmpegConfig) FFmpegGoavConfig {
	return FFmpegGoavConfig{
		InputSource:      config.InputSource,
		InputFile:        config.InputFile,
		VideoCodec:       config.VideoCodec,
		AudioCodec:       config.AudioCodec,
		Resolution:       config.Resolution,
		Bitrate:          config.Bitrate,
		FrameRate:        config.FrameRate,
		Duration:         config.Duration,
		Preset:           config.Preset,
		Tune:             config.Tune,
		AudioBitrate:     config.AudioBitrate,
		KeyframeInterval: config.KeyframeInterval,
	}
}
