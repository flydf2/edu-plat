package main

import (
	"log"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs/channel"
	"go.uber.org/zap"
)

// 模拟视频数据生成器
type MockVideoGenerator struct {
	frameCount int
}

// 生成模拟视频帧数据
func (g *MockVideoGenerator) GenerateFrame() []byte {
	// 模拟MPEG-TS包数据
	packetSize := 188
	data := make([]byte, packetSize)

	// 设置同步字节 (0x47)
	data[0] = 0x47

	// 传输错误指示器、负载单元开始指示器、传输优先级
	data[1] = 0x40

	// PID (13位，这里设置为0x1000)
	data[1] |= 0x10
	data[2] = 0x00

	// 传输加扰控制、自适应字段控制、连续计数器
	data[3] = 0x10

	// 填充剩余字节为模拟视频数据
	for i := 4; i < packetSize; i++ {
		if i < 20 {
			// 头部信息
			data[i] = 0x00
		} else if i < 50 {
			// 时间戳信息
			data[i] = byte(time.Now().UnixNano() % 256)
		} else {
			// 视频数据
			data[i] = byte((i * g.frameCount) % 256)
		}
	}

	g.frameCount++
	return data
}

func main() {
	// 初始化日志
	logger, err := zap.NewDevelopment()
	if err != nil {
		log.Fatal("初始化日志失败:", err)
	}
	defer logger.Sync()

	// OSSRS配置
	ossrsConfig := ossrs.OSSRSConfig{
		ServerURL: "rtmp://localhost:1935",
		AppName:   "live",
		StreamKey: "test_realtime_stream",
	}

	// FFmpeg配置 - 实时推流模式
	ffmpegConfig := channel.FFmpegConfig{
		InputSource:      "realtime",
		VideoCodec:       "libx264",
		AudioCodec:       "aac",
		Resolution:       "1280x720",
		Bitrate:          "2000k",
		FrameRate:        "30",
		Preset:           "ultrafast",
		Tune:             "zerolatency",
		AudioBitrate:     "128k",
		KeyframeInterval: "60",
		TempDir:          "./tmp_streams",
	}

	// 创建FFmpeg提供者
	provider := channel.NewFFmpegProvider(
		"test_realtime_stream",
		ossrsConfig,
		ffmpegConfig,
		logger,
	)

	// 初始化
	err = provider.Initialize(map[string]interface{}{
		"input_source": "realtime",
		"temp_dir":     "./tmp_streams",
	})
	if err != nil {
		logger.Fatal("初始化失败", zap.Error(err))
	}

	// 启动推流
	err = provider.Start()
	if err != nil {
		logger.Fatal("启动推流失败", zap.Error(err))
	}

	logger.Info("实时推流已启动，开始推送数据...")

	// 等待FFmpeg进程启动
	time.Sleep(3 * time.Second)

	// 检查推流状态
	status := provider.GetStatus()
	logger.Info("推流状态",
		zap.String("status", string(status.Status)),
		zap.String("provider", status.ProviderName),
		zap.String("streamKey", status.StreamKey))

	// 创建模拟视频生成器
	videoGen := &MockVideoGenerator{}

	// 模拟推流30秒
	duration := 30 * time.Second
	startTime := time.Now()
	frameInterval := time.Second / 30 // 30fps

	logger.Info("开始推送视频数据",
		zap.Duration("duration", duration),
		zap.Duration("frameInterval", frameInterval))

	// 推送视频帧
	ticker := time.NewTicker(frameInterval)
	defer ticker.Stop()

	frameCount := 0
	for time.Since(startTime) < duration {
		select {
		case <-ticker.C:
			// 生成模拟视频帧
			frameData := videoGen.GenerateFrame()

			// 推送数据
			err := provider.PushData(frameData)
			if err != nil {
				logger.Error("推送数据失败", zap.Error(err))
			} else {
				frameCount++
				if frameCount%30 == 0 { // 每秒打印一次状态
					logger.Info("推流状态",
						zap.Int("frameCount", frameCount),
						zap.Duration("elapsed", time.Since(startTime)))
				}
			}
		}
	}

	logger.Info("推流完成",
		zap.Int("totalFrames", frameCount),
		zap.Duration("totalTime", time.Since(startTime)))

	// 获取最终统计信息
	stats := provider.GetStats()
	logger.Info("推流统计",
		zap.Any("stats", stats))

	// 停止推流
	err = provider.Stop()
	if err != nil {
		logger.Error("停止推流失败", zap.Error(err))
	} else {
		logger.Info("推流已停止")
	}

	// 等待资源清理
	time.Sleep(1 * time.Second)

	logger.Info("示例程序结束")
}

// 辅助函数：检查推流状态
func checkStreamStatus(provider *channel.FFmpegProvider, logger *zap.Logger) {
	status := provider.GetStatus()
	logger.Info("当前推流状态",
		zap.String("status", string(status.Status)),
		zap.String("error", status.Error),
		zap.Time("startTime", status.StartTime),
		zap.Time("lastUpdate", status.LastUpdate))

	stats := provider.GetStats()
	logger.Info("推流统计信息",
		zap.Any("stats", stats))
}
