//go:build example

package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"time"
)

// RTMP推流配置
type RTMPConfig struct {
	ServerURL string
	AppName   string
	StreamKey string
	Duration  int // 推流时长（秒）
	Quality   string
}

// 视频质量配置
type VideoQuality struct {
	Resolution string
	Bitrate    string
	FrameRate  string
	Codec      string
}

func main() {
	fmt.Println("🚀 RTMP推流测试脚本")
	fmt.Println("==================")

	// 配置RTMP推流参数
	config := RTMPConfig{
		ServerURL: "rtmp://localhost:1935",
		AppName:   "live",
		StreamKey: "test_stream_001",
		Duration:  30, // 30秒测试
		Quality:   "720p",
	}

	// 视频质量配置
	quality := getVideoQuality(config.Quality)

	fmt.Printf("📡 推流地址: %s/%s/%s\n", config.ServerURL, config.AppName, config.StreamKey)
	fmt.Printf("🎬 视频质量: %s (%s, %s fps, %s kbps)\n",
		quality.Resolution, quality.Codec, quality.FrameRate, quality.Bitrate)
	fmt.Printf("⏱️  推流时长: %d 秒\n", config.Duration)
	fmt.Println()

	// 检查FFmpeg是否安装
	if !checkFFmpeg() {
		fmt.Println("❌ FFmpeg未安装，请先安装FFmpeg")
		fmt.Println("   macOS: brew install ffmpeg")
		fmt.Println("   Ubuntu: sudo apt install ffmpeg")
		fmt.Println("   Windows: 下载FFmpeg并添加到PATH")
		os.Exit(1)
	}

	// 开始推流
	if err := startRTMPPush(config, quality); err != nil {
		log.Fatalf("❌ 推流失败: %v", err)
	}

	fmt.Println("✅ 推流测试完成！")
}

// 获取视频质量配置
func getVideoQuality(quality string) VideoQuality {
	switch quality {
	case "1080p":
		return VideoQuality{
			Resolution: "1920x1080",
			Bitrate:    "4000",
			FrameRate:  "30",
			Codec:      "libx264",
		}
	case "720p":
		return VideoQuality{
			Resolution: "1280x720",
			Bitrate:    "2000",
			FrameRate:  "30",
			Codec:      "libx264",
		}
	case "480p":
		return VideoQuality{
			Resolution: "854x480",
			Bitrate:    "1000",
			FrameRate:  "25",
			Codec:      "libx264",
		}
	default:
		return VideoQuality{
			Resolution: "1280x720",
			Bitrate:    "2000",
			FrameRate:  "30",
			Codec:      "libx264",
		}
	}
}

// 检查FFmpeg是否安装
func checkFFmpeg() bool {
	_, err := exec.LookPath("ffmpeg")
	return err == nil
}

// 开始RTMP推流
func startRTMPPush(config RTMPConfig, quality VideoQuality) error {
	// 构建RTMP URL
	rtmpURL := fmt.Sprintf("%s/%s/%s", config.ServerURL, config.AppName, config.StreamKey)

	fmt.Printf("🎬 开始推流到: %s\n", rtmpURL)
	fmt.Printf("📊 视频参数: %s, %s fps, %s kbps\n",
		quality.Resolution, quality.FrameRate, quality.Bitrate)
	fmt.Println()

	// 构建FFmpeg命令
	// 使用testsrc生成测试视频，包含移动的彩色条和计时器
	args := []string{
		"-f", "lavfi", // 使用lavfi输入格式
		"-i", fmt.Sprintf("testsrc=size=%s:rate=%s:duration=%d",
			quality.Resolution, quality.FrameRate, config.Duration),
		"-f", "lavfi", // 添加测试音频
		"-i", fmt.Sprintf("sine=frequency=1000:duration=%d", config.Duration),
		"-c:v", quality.Codec, // 视频编码器
		"-preset", "ultrafast", // 编码预设（快速编码）
		"-tune", "zerolatency", // 零延迟调优
		"-b:v", quality.Bitrate + "k", // 视频码率
		"-c:a", "aac", // 音频编码器
		"-b:a", "128k", // 音频码率
		"-ar", "44100", // 音频采样率
		"-f", "flv", // 输出格式为FLV
		"-t", strconv.Itoa(config.Duration), // 推流时长
		rtmpURL, // RTMP推流地址
	}

	fmt.Println("🔧 FFmpeg命令:")
	fmt.Printf("ffmpeg %s\n", joinArgs(args))
	fmt.Println()

	// 创建FFmpeg进程
	cmd := exec.Command("ffmpeg", args...)

	// 设置输出
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// 显示推流进度
	go showProgress(config.Duration)

	fmt.Println("📹 开始推流...")
	fmt.Println("⏳ 请等待推流完成...")
	fmt.Println()

	// 启动FFmpeg进程
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动FFmpeg失败: %v", err)
	}

	// 等待进程完成
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("FFmpeg进程异常退出: %v", err)
	}

	return nil
}

// 显示推流进度
func showProgress(duration int) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for i := 0; i < duration; i++ {
		<-ticker.C
		progress := float64(i+1) / float64(duration) * 100
		fmt.Printf("\r📊 推流进度: %.1f%% (%d/%d秒)", progress, i+1, duration)
	}
	fmt.Println()
}

// 连接参数数组
func joinArgs(args []string) string {
	result := ""
	for i, arg := range args {
		if i > 0 {
			result += " "
		}
		// 如果参数包含空格，用引号包围
		if contains(arg, " ") {
			result += fmt.Sprintf(`"%s"`, arg)
		} else {
			result += arg
		}
	}
	return result
}

// 检查字符串是否包含子字符串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		(len(s) > len(substr) && (s[:len(substr)] == substr ||
			s[len(s)-len(substr):] == substr ||
			func() bool {
				for i := 1; i <= len(s)-len(substr); i++ {
					if s[i:i+len(substr)] == substr {
						return true
					}
				}
				return false
			}())))
}
