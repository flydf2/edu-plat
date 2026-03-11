package streamer

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"redis2liveOssrs/internal/config"
	"redis2liveOssrs/internal/models"

	"go.uber.org/zap"
)

// 测试配置
var testConfig = &config.Config{
	OSSRS: config.OSSRSConfig{
		RTMPURL:       "rtmp://localhost:1935/live",
		Timeout:       30 * time.Second,
		RetryCount:    3,
		RetryInterval: 5 * time.Second,
		Record: config.RecordConfig{
			Enabled:      true,
			RecordPath:   "./objs/nginx/html/record",
			RecordSuffix: ".flv",
			MaxSize:      2000,
			MaxDuration:  10,
		},
	},
	Video: config.VideoConfig{
		Codec:      "h264",
		Width:      1280,
		Height:     720,
		FPS:        30,
		Bitrate:    2000000,
		BufferSize: 1048576, // 1MB
	},
}

// 创建测试日志器
func createTestLogger() *zap.Logger {
	logger, _ := zap.NewDevelopment()
	return logger
}

// 检查OSSRS服务是否可用
func checkOSSRSAvailable() bool {
	cmd := exec.Command("curl", "-s", "http://localhost:1985/api/v1/summaries")
	output, err := cmd.Output()
	return err == nil && len(output) > 0
}

// TestFFmpegStreamerWithDemoFLV 测试1: 使用demo.flv文件循环读取并推流
func TestFFmpegStreamerWithDemoFLV(t *testing.T) {
	// 检查OSSRS服务是否可用
	if !checkOSSRSAvailable() {
		t.Skip("OSSRS服务不可用，跳过测试")
	}

	// 检查demo.flv文件是否存在
	demoPath := filepath.Join("..", "..", "demo.flv")
	if _, err := os.Stat(demoPath); os.IsNotExist(err) {
		t.Skip("demo.flv文件不存在，跳过测试")
	}

	logger := createTestLogger()
	roomID := "test_demo_flv_" + fmt.Sprintf("%d", time.Now().Unix())

	// 创建FFmpeg推流器
	streamer := NewFFmpegStreamer(testConfig, logger, roomID)
	defer streamer.Close()

	// 启动推流器
	if err := streamer.Start(); err != nil {
		t.Fatalf("启动推流器失败: %v", err)
	}

	// 等待推流器连接
	time.Sleep(2 * time.Second)

	// 验证推流器状态
	if !streamer.IsConnected() {
		t.Fatal("推流器未连接")
	}

	// 启动文件读取和推流协程
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	go func() {
		if err := streamFLVFile(ctx, demoPath, streamer, logger); err != nil {
			t.Errorf("推流FLV文件失败: %v", err)
		}
	}()

	// 监控推流状态
	startTime := time.Now()
	frameCount := 0
	for time.Since(startTime) < 25*time.Second {
		time.Sleep(1 * time.Second)

		stats := streamer.GetStats()
		if stats.FrameCount > int64(frameCount) {
			frameCount = int(stats.FrameCount)
			t.Logf("已推送 %d 帧，状态: %s", frameCount, stats.Status)
		}

		if stats.ErrorCount > 0 {
			t.Logf("推流错误: %s", stats.LastError)
		}
	}

	// 停止推流器
	if err := streamer.Stop(); err != nil {
		t.Errorf("停止推流器失败: %v", err)
	}

	// 验证最终状态
	finalStats := streamer.GetStats()
	t.Logf("测试完成 - 总帧数: %d, 错误数: %d", finalStats.FrameCount, finalStats.ErrorCount)

	if finalStats.FrameCount == 0 {
		t.Error("没有推送任何帧")
	}
}

// TestFFmpegStreamerWithGeneratedH264 测试2: 生成H.264视频流并推流
func TestFFmpegStreamerWithGeneratedH264(t *testing.T) {
	// 检查OSSRS服务是否可用
	if !checkOSSRSAvailable() {
		t.Skip("OSSRS服务不可用，跳过测试")
	}

	logger := createTestLogger()
	roomID := "test_generated_h264_" + fmt.Sprintf("%d", time.Now().Unix())

	// 创建FFmpeg推流器
	streamer := NewFFmpegStreamer(testConfig, logger, roomID)
	defer streamer.Close()

	// 启动推流器
	if err := streamer.Start(); err != nil {
		t.Fatalf("启动推流器失败: %v", err)
	}

	// 等待推流器连接
	time.Sleep(2 * time.Second)

	// 验证推流器状态
	if !streamer.IsConnected() {
		t.Fatal("推流器未连接")
	}

	// 启动H.264流生成和推流协程
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	go func() {
		if err := generateAndStreamH264(ctx, streamer, logger); err != nil {
			t.Errorf("生成并推流H.264失败: %v", err)
		}
	}()

	// 监控推流状态
	startTime := time.Now()
	frameCount := 0
	for time.Since(startTime) < 25*time.Second {
		time.Sleep(1 * time.Second)

		stats := streamer.GetStats()
		if stats.FrameCount > int64(frameCount) {
			frameCount = int(stats.FrameCount)
			t.Logf("已推送 %d 帧，状态: %s", frameCount, stats.Status)
		}

		if stats.ErrorCount > 0 {
			t.Logf("推流错误: %s", stats.LastError)
		}
	}

	// 停止推流器
	if err := streamer.Stop(); err != nil {
		t.Errorf("停止推流器失败: %v", err)
	}

	// 验证最终状态
	finalStats := streamer.GetStats()
	t.Logf("测试完成 - 总帧数: %d, 错误数: %d", finalStats.FrameCount, finalStats.ErrorCount)

	if finalStats.FrameCount == 0 {
		t.Error("没有推送任何帧")
	}
}

// streamFLVFile 循环读取FLV文件并推流
func streamFLVFile(ctx context.Context, filePath string, streamer *FFmpegStreamer, logger *zap.Logger) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	// 使用FFmpeg将FLV转换为H.264流
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-i", filePath, // 输入文件
		"-c:v", "libx264", // 视频编码器
		"-preset", "ultrafast", // 编码预设
		"-tune", "zerolatency", // 零延迟调优
		"-f", "h264", // 输出格式
		"-an",    // 无音频
		"pipe:1", // 输出到stdout
	)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("创建stdout管道失败: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动FFmpeg失败: %w", err)
	}

	// 读取H.264数据并推流
	buffer := make([]byte, 4096)
	frameID := 0

	for {
		select {
		case <-ctx.Done():
			cmd.Process.Kill()
			return ctx.Err()
		default:
			n, err := stdout.Read(buffer)
			if err != nil {
				if err == io.EOF {
					// 文件读取完毕，重新开始
					logger.Info("FLV文件读取完毕，重新开始")
					cmd.Process.Kill()
					return streamFLVFile(ctx, filePath, streamer, logger)
				}
				return fmt.Errorf("读取H.264数据失败: %w", err)
			}

			if n > 0 {
				// 创建视频帧
				frame := &models.VideoFrame{
					FrameID:   fmt.Sprintf("frame_%d", frameID),
					Timestamp: time.Now(),
					Data:      make([]byte, n),
					Type:      "video",
					Codec:     "h264",
					Width:     testConfig.Video.Width,
					Height:    testConfig.Video.Height,
					Bitrate:   testConfig.Video.Bitrate,
				}
				copy(frame.Data, buffer[:n])

				// 推送帧
				if err := streamer.PushFrame(frame); err != nil {
					logger.Error("推送帧失败", zap.Error(err))
				} else {
					frameID++
				}

				// 控制帧率
				time.Sleep(time.Duration(1000/testConfig.Video.FPS) * time.Millisecond)
			}
		}
	}
}

// generateAndStreamH264 生成H.264视频流并推流
func generateAndStreamH264(ctx context.Context, streamer *FFmpegStreamer, logger *zap.Logger) error {
	// 使用FFmpeg生成测试视频流
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-f", "lavfi", // 使用libavfilter
		"-i", fmt.Sprintf("testsrc=size=%dx%d:rate=%d", // 测试视频源
			testConfig.Video.Width, testConfig.Video.Height, testConfig.Video.FPS),
		"-c:v", "libx264", // 视频编码器
		"-preset", "ultrafast", // 编码预设
		"-tune", "zerolatency", // 零延迟调优
		"-f", "h264", // 输出格式
		"-an",    // 无音频
		"pipe:1", // 输出到stdout
	)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("创建stdout管道失败: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动FFmpeg失败: %w", err)
	}

	// 读取H.264数据并推流
	buffer := make([]byte, 4096)
	frameID := 0

	for {
		select {
		case <-ctx.Done():
			cmd.Process.Kill()
			return ctx.Err()
		default:
			n, err := stdout.Read(buffer)
			if err != nil {
				if err == io.EOF {
					logger.Info("H.264流生成完毕")
					cmd.Process.Kill()
					return nil
				}
				return fmt.Errorf("读取H.264数据失败: %w", err)
			}

			if n > 0 {
				// 创建视频帧
				frame := &models.VideoFrame{
					FrameID:   fmt.Sprintf("generated_frame_%d", frameID),
					Timestamp: time.Now(),
					Data:      make([]byte, n),
					Type:      "video",
					Codec:     "h264",
					Width:     testConfig.Video.Width,
					Height:    testConfig.Video.Height,
					Bitrate:   testConfig.Video.Bitrate,
				}
				copy(frame.Data, buffer[:n])

				// 推送帧
				if err := streamer.PushFrame(frame); err != nil {
					logger.Error("推送帧失败", zap.Error(err))
				} else {
					frameID++
				}

				// 控制帧率
				time.Sleep(time.Duration(1000/testConfig.Video.FPS) * time.Millisecond)
			}
		}
	}
}

// BenchmarkFFmpegStreamer 性能测试
func BenchmarkFFmpegStreamer(b *testing.B) {
	if !checkOSSRSAvailable() {
		b.Skip("OSSRS服务不可用，跳过性能测试")
	}

	logger := createTestLogger()
	roomID := "benchmark_test"

	streamer := NewFFmpegStreamer(testConfig, logger, roomID)
	defer streamer.Close()

	if err := streamer.Start(); err != nil {
		b.Fatalf("启动推流器失败: %v", err)
	}

	// 准备测试数据
	frameData := make([]byte, 1024) // 1KB测试帧
	for i := range frameData {
		frameData[i] = byte(i % 256)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		frameID := 0
		for pb.Next() {
			frame := &models.VideoFrame{
				FrameID:   fmt.Sprintf("bench_frame_%d", frameID),
				Timestamp: time.Now(),
				Data:      frameData,
				Type:      "video",
				Codec:     "h264",
				Width:     testConfig.Video.Width,
				Height:    testConfig.Video.Height,
				Bitrate:   testConfig.Video.Bitrate,
			}

			if err := streamer.PushFrame(frame); err != nil {
				b.Errorf("推送帧失败: %v", err)
			}
			frameID++
		}
	})

	streamer.Stop()
}
