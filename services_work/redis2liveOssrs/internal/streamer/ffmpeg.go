package streamer

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"time"

	"redis2liveOssrs/internal/config"
	"redis2liveOssrs/internal/models"

	"go.uber.org/zap"
)

// FFmpegStreamer FFmpeg推流器
type FFmpegStreamer struct {
	config  *config.Config
	logger  *zap.Logger
	rtmpURL string
	roomID  string

	// FFmpeg进程
	cmd   *exec.Cmd
	stdin io.WriteCloser

	// 状态管理
	ctx    context.Context
	cancel context.CancelFunc
	mutex  sync.RWMutex
	status string

	// 统计信息
	stats *models.PushStreamStatus

	// 缓冲区
	frameBuffer chan *models.VideoFrame
	bufferSize  int
}

// NewFFmpegStreamer 创建新的FFmpeg推流器
func NewFFmpegStreamer(cfg *config.Config, logger *zap.Logger, roomID string) *FFmpegStreamer {
	ctx, cancel := context.WithCancel(context.Background())

	rtmpURL := fmt.Sprintf("%s/%s", cfg.OSSRS.RTMPURL, roomID)

	return &FFmpegStreamer{
		config:  cfg,
		logger:  logger,
		rtmpURL: rtmpURL,
		roomID:  roomID,
		ctx:     ctx,
		cancel:  cancel,
		status:  "disconnected",
		stats: &models.PushStreamStatus{
			RoomID:     roomID,
			RTMPURL:    rtmpURL,
			Status:     "disconnected",
			StartTime:  time.Now(),
			LastUpdate: time.Now(),
		},
		frameBuffer: make(chan *models.VideoFrame, cfg.Video.BufferSize/1024), // 缓冲区大小
		bufferSize:  cfg.Video.BufferSize,
	}
}

// Start 开始推流
func (s *FFmpegStreamer) Start() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.status == "connected" {
		return fmt.Errorf("streamer already connected")
	}

	s.logger.Info("Starting FFmpeg streamer",
		zap.String("room_id", s.roomID),
		zap.String("rtmp_url", s.rtmpURL),
	)

	// 启动FFmpeg进程
	if err := s.startFFmpegProcess(); err != nil {
		s.updateStatus("error", fmt.Sprintf("启动FFmpeg进程失败: %v", err))
		return fmt.Errorf("failed to start FFmpeg process: %w", err)
	}

	s.updateStatus("connected", "")

	// 启动推流协程
	go s.streamingLoop()

	s.logger.Info("FFmpeg streamer started successfully")
	return nil
}

// Stop 停止推流
func (s *FFmpegStreamer) Stop() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.status == "disconnected" {
		return nil
	}

	s.logger.Info("Stopping FFmpeg streamer",
		zap.String("room_id", s.roomID),
	)

	s.cancel()
	s.updateStatus("disconnected", "")

	// 清理资源
	s.cleanup()

	s.logger.Info("FFmpeg streamer stopped successfully")
	return nil
}

// PushFrame 推送视频帧
func (s *FFmpegStreamer) PushFrame(frame *models.VideoFrame) error {
	s.mutex.RLock()
	status := s.status
	s.mutex.RUnlock()

	if status != "connected" {
		return fmt.Errorf("streamer not connected")
	}

	select {
	case s.frameBuffer <- frame:
		return nil
	case <-time.After(5 * time.Second):
		return fmt.Errorf("frame buffer full, dropping frame")
	default:
		return fmt.Errorf("frame buffer full")
	}
}

// GetStatus 获取状态
func (s *FFmpegStreamer) GetStatus() string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.status
}

// GetStats 获取统计信息
func (s *FFmpegStreamer) GetStats() *models.PushStreamStatus {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	stats := *s.stats
	stats.LastUpdate = time.Now()
	return &stats
}

// IsConnected 检查连接状态
func (s *FFmpegStreamer) IsConnected() bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.status == "connected"
}

// Close 关闭推流器
func (s *FFmpegStreamer) Close() error {
	s.logger.Info("Closing FFmpeg streamer",
		zap.String("room_id", s.roomID),
	)

	if err := s.Stop(); err != nil {
		s.logger.Error("Error stopping streamer", zap.Error(err))
	}

	// 关闭缓冲区
	close(s.frameBuffer)

	s.logger.Info("FFmpeg streamer closed successfully")
	return nil
}

// startFFmpegProcess 启动FFmpeg进程
func (s *FFmpegStreamer) startFFmpegProcess() error {
	// 构建FFmpeg命令
	// 根据视频流格式信息调整参数：H.264 + MP4容器
	args := []string{
		"-f", "h264", // 输入格式：H.264
		"-i", "pipe:0", // 从stdin读取
		"-c:v", "copy", // 视频编码器（直接复制，不重新编码）
		"-c:a", "aac", // 音频编码器（AAC）
		"-f", "flv", // 输出格式：FLV
		"-fflags", "+genpts", // 生成PTS时间戳
		"-avoid_negative_ts", "make_zero", // 避免负时间戳
		"-r", "30", // 帧率：30fps
		"-y",      // 覆盖输出文件
		s.rtmpURL, // 输出URL
	}

	// 创建FFmpeg命令
	s.cmd = exec.CommandContext(s.ctx, "ffmpeg", args...)

	// 获取stdin管道
	var err error
	s.stdin, err = s.cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	// 启动进程
	if err := s.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start FFmpeg process: %w", err)
	}

	// 监控进程状态
	go s.monitorProcess()

	return nil
}

// monitorProcess 监控FFmpeg进程
func (s *FFmpegStreamer) monitorProcess() {
	err := s.cmd.Wait()
	if err != nil {
		s.logger.Error("FFmpeg process exited with error",
			zap.String("room_id", s.roomID),
			zap.Error(err))
		s.updateErrorStats(err.Error())
	} else {
		s.logger.Info("FFmpeg process exited normally",
			zap.String("room_id", s.roomID))
	}
}

// streamingLoop 推流主循环
func (s *FFmpegStreamer) streamingLoop() {
	s.logger.Info("Starting streaming loop",
		zap.String("room_id", s.roomID),
	)

	for {
		select {
		case <-s.ctx.Done():
			s.logger.Info("Streaming loop stopped")
			return
		case frame := <-s.frameBuffer:
			if err := s.processFrame(frame); err != nil {
				s.logger.Error("Error processing frame",
					zap.String("room_id", s.roomID),
					zap.Error(err))
				s.updateErrorStats(err.Error())
			} else {
				s.updateFrameStats()
			}
		}
	}
}

// processFrame 处理视频帧
func (s *FFmpegStreamer) processFrame(frame *models.VideoFrame) error {
	if s.stdin == nil {
		return fmt.Errorf("stdin pipe not available")
	}

	// 检查FFmpeg进程是否还在运行
	if s.cmd != nil && s.cmd.Process != nil {
		if s.cmd.ProcessState != nil && s.cmd.ProcessState.Exited() {
			s.logger.Warn("FFmpeg process has exited, attempting to reconnect",
				zap.String("room_id", s.roomID))

			if err := s.reconnect(); err != nil {
				return fmt.Errorf("failed to reconnect after process exit: %w", err)
			}
		}
	}

	// 处理H.264数据格式
	processedData, err := s.processH264Data(frame.Data)
	if err != nil {
		return fmt.Errorf("failed to process H.264 data: %w", err)
	}

	// 将处理后的帧数据写入FFmpeg的stdin
	_, err = s.stdin.Write(processedData)
	if err != nil {
		s.logger.Error("Failed to write frame data to FFmpeg stdin",
			zap.String("room_id", s.roomID),
			zap.String("frame_id", frame.FrameID),
			zap.Int("data_size", len(processedData)),
			zap.Error(err))

		// 检查是否是管道关闭错误
		if err.Error() == "write |1: file already closed" ||
			err.Error() == "broken pipe" ||
			err.Error() == "write: broken pipe" {
			s.logger.Warn("FFmpeg stdin pipe closed, attempting to reconnect",
				zap.String("room_id", s.roomID))

			// 尝试重连
			if reconnectErr := s.reconnect(); reconnectErr != nil {
				return fmt.Errorf("failed to reconnect after pipe error: %w", reconnectErr)
			}

			// 重连后重试写入
			_, retryErr := s.stdin.Write(processedData)
			if retryErr != nil {
				return fmt.Errorf("failed to write frame data after reconnect: %w", retryErr)
			}

			s.logger.Info("Successfully reconnected and wrote frame data",
				zap.String("room_id", s.roomID),
				zap.String("frame_id", frame.FrameID))
		} else {
			return fmt.Errorf("failed to write frame data: %w", err)
		}
	}

	return nil
}

// processH264Data 处理H.264数据格式
func (s *FFmpegStreamer) processH264Data(data []byte) ([]byte, error) {
	// 检查数据是否已经包含NAL单元起始码
	if s.hasNALStartCode(data) {
		// 数据已经是Annex B格式，直接返回
		return data, nil
	}

	// 数据可能是AVCC格式，需要转换为Annex B格式
	return s.convertAVCCToAnnexB(data)
}

// hasNALStartCode 检查数据是否包含NAL单元起始码
func (s *FFmpegStreamer) hasNALStartCode(data []byte) bool {
	if len(data) < 4 {
		return false
	}

	// 检查长起始码 (0x00000001)
	if len(data) >= 4 && data[0] == 0x00 && data[1] == 0x00 && data[2] == 0x00 && data[3] == 0x01 {
		return true
	}

	// 检查短起始码 (0x000001)
	if len(data) >= 3 && data[0] == 0x00 && data[1] == 0x00 && data[2] == 0x01 {
		return true
	}

	return false
}

// convertAVCCToAnnexB 将AVCC格式转换为Annex B格式
func (s *FFmpegStreamer) convertAVCCToAnnexB(data []byte) ([]byte, error) {
	if len(data) < 4 {
		return data, nil
	}

	// 检查是否是AVCC格式（长度前缀格式）
	// AVCC格式：前4字节是长度，后面是NAL单元数据
	length := int(data[0])<<24 | int(data[1])<<16 | int(data[2])<<8 | int(data[3])

	// 验证长度是否合理
	if length > 0 && length <= len(data)-4 {
		// 这是AVCC格式，转换为Annex B格式
		nalUnit := data[4 : 4+length]

		// 添加NAL单元起始码
		startCode := []byte{0x00, 0x00, 0x00, 0x01}
		result := make([]byte, 0, len(startCode)+len(nalUnit))
		result = append(result, startCode...)
		result = append(result, nalUnit...)

		s.logger.Debug("Converted AVCC to Annex B",
			zap.Int("original_length", len(data)),
			zap.Int("nal_length", length),
			zap.Int("result_length", len(result)))

		return result, nil
	}

	// 如果不是AVCC格式，尝试其他转换方法
	// 直接添加起始码
	startCode := []byte{0x00, 0x00, 0x00, 0x01}
	result := make([]byte, 0, len(startCode)+len(data))
	result = append(result, startCode...)
	result = append(result, data...)

	s.logger.Debug("Added NAL start code to data",
		zap.Int("original_length", len(data)),
		zap.Int("result_length", len(result)))

	return result, nil
}

// reconnect 重连
func (s *FFmpegStreamer) reconnect() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.logger.Info("Attempting to reconnect",
		zap.String("room_id", s.roomID),
		zap.String("rtmp_url", s.rtmpURL),
	)

	// 清理当前连接
	s.cleanup()

	// 等待一小段时间再重连
	time.Sleep(1 * time.Second)

	// 重新启动FFmpeg进程
	if err := s.startFFmpegProcess(); err != nil {
		s.updateStatus("error", fmt.Sprintf("重连失败: %v", err))
		return fmt.Errorf("failed to restart FFmpeg process: %w", err)
	}

	s.updateStatus("connected", "")

	s.logger.Info("Reconnected successfully")
	return nil
}

// cleanup 清理资源
func (s *FFmpegStreamer) cleanup() {
	if s.stdin != nil {
		s.stdin.Close()
		s.stdin = nil
	}

	if s.cmd != nil {
		// 进程会在context取消时自动终止
		s.cmd = nil
	}
}

// updateStatus 更新状态
func (s *FFmpegStreamer) updateStatus(status, errorMsg string) {
	s.status = status
	s.stats.Status = status
	s.stats.LastUpdate = time.Now()
	if errorMsg != "" {
		s.stats.LastError = errorMsg
	}
}

// updateFrameStats 更新帧统计
func (s *FFmpegStreamer) updateFrameStats() {
	s.stats.FrameCount++
	s.stats.LastUpdate = time.Now()
}

// updateErrorStats 更新错误统计
func (s *FFmpegStreamer) updateErrorStats(errorMsg string) {
	s.stats.ErrorCount++
	s.stats.LastError = errorMsg
	s.stats.LastUpdate = time.Now()
}
