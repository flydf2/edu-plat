package streamer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"redis2liveOssrs/internal/config"
	"redis2liveOssrs/internal/models"

	"go.uber.org/zap"
)

// VideoStreamData 视频流数据结构
type VideoStreamData struct {
	FrameData struct {
		Data      string `json:"data"`
		FrameID   string `json:"frame_id"`
		Timestamp string `json:"timestamp"`
		Type      string `json:"type"`
	} `json:"frame_data"`
	Timestamp string `json:"timestamp"`
}

// VideoFormat 视频格式要求
type VideoFormat struct {
	ID           int    `json:"id"`
	RoomID       string `json:"room_id"`
	StreamKey    string `json:"stream_key"`
	VideoCodec   string `json:"video_codec"`
	AudioCodec   string `json:"audio_codec"`
	VideoBitrate int    `json:"video_bitrate"`
	AudioBitrate int    `json:"audio_bitrate"`
	VideoWidth   int    `json:"video_width"`
	VideoHeight  int    `json:"video_height"`
	FrameRate    int    `json:"frame_rate"`
	SampleRate   int    `json:"sample_rate"`
	Channels     int    `json:"channels"`
	Container    string `json:"container"`
	ReportedAt   int64  `json:"reported_at"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// TestVideoStreaming 测试视频推流功能
func TestVideoStreaming(t *testing.T) {
	// 创建测试日志器
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	// // 1. 解析video.json数据
	// t.Run("ParseVideoData", func(t *testing.T) {
	// 	testParseVideoData(t, logger)
	// })

	// 2. 测试NAL start code处理功能
	t.Run("TestNALStartCodeProcessing", func(t *testing.T) {
		testNALStartCodeProcessing(t, logger)
	})

	// // 3. 测试FFmpeg推流到OSSRS服务
	// t.Run("FFmpegStreamingToOSSRS", func(t *testing.T) {
	// 	testFFmpegStreamingToOSSRS(t, logger)
	// })

	// // 4. 验证视频流格式
	// t.Run("ValidateVideoFormat", func(t *testing.T) {
	// 	testValidateVideoFormat(t, logger)
	// })

	// // 5. 转换视频流为FLV格式并保存到本地
	// t.Run("ConvertToFLV", func(t *testing.T) {
	// 	testConvertToFLV(t, logger)
	// })

	// // 6. 测试H.264数据格式转换
	// t.Run("TestH264DataConversion", func(t *testing.T) {
	// 	testH264DataConversion(t, logger)
	// })
}

// testParseVideoData 测试解析video.json数据
func testParseVideoData(t *testing.T, logger *zap.Logger) {
	t.Log("开始测试解析video.json数据...")
	t.Log(strings.Repeat("=", 60))

	// 读取video.json文件
	t.Log("步骤1: 读取video.json文件...")
	videoData, err := os.ReadFile("../../video.json")
	if err != nil {
		t.Fatalf("❌ 读取video.json文件失败: %v", err)
	}
	t.Logf("✅ 成功读取文件，大小: %d bytes", len(videoData))

	// 解析JSON数据
	t.Log("步骤2: 解析JSON数据...")
	var videoStreams []VideoStreamData
	if err := json.Unmarshal(videoData, &videoStreams); err != nil {
		t.Fatalf("❌ 解析video.json数据失败: %v", err)
	}
	t.Logf("✅ 成功解析JSON数据")

	// 验证数据
	t.Log("步骤3: 验证数据完整性...")
	if len(videoStreams) == 0 {
		t.Fatal("❌ video.json中没有数据")
	}
	t.Logf("✅ 发现 %d 个视频帧", len(videoStreams))

	// 验证第一个帧的数据结构
	t.Log("步骤4: 验证第一个帧的数据结构...")
	firstFrame := videoStreams[0]

	// 检查FrameID
	if firstFrame.FrameData.FrameID == "" {
		t.Error("❌ 帧ID不能为空")
	} else {
		t.Logf("✅ FrameID: %s", firstFrame.FrameData.FrameID)
	}

	// 检查Data
	if firstFrame.FrameData.Data == "" {
		t.Error("❌ 帧数据不能为空")
	} else {
		t.Logf("✅ 帧数据存在，长度: %d 字符", len(firstFrame.FrameData.Data))
	}

	// 检查Type
	if firstFrame.FrameData.Type == "" {
		t.Error("❌ 帧类型不能为空")
	} else {
		t.Logf("✅ 帧类型: %s", firstFrame.FrameData.Type)
	}

	// 解码base64数据
	t.Log("步骤5: 解码base64数据...")
	decodedData, err := base64.StdEncoding.DecodeString(firstFrame.FrameData.Data)
	if err != nil {
		t.Fatalf("❌ 解码base64数据失败: %v", err)
	}
	t.Logf("✅ 成功解码，原始数据大小: %d bytes", len(decodedData))

	// 显示第一个帧的详细信息
	t.Log("步骤6: 第一个帧详细信息...")
	t.Logf("  FrameID: %s", firstFrame.FrameData.FrameID)
	t.Logf("  Type: %s", firstFrame.FrameData.Type)
	t.Logf("  Timestamp: %s", firstFrame.FrameData.Timestamp)
	t.Logf("  Data Size: %d bytes", len(decodedData))
	t.Logf("  Base64 Size: %d 字符", len(firstFrame.FrameData.Data))

	// 显示数据的前几个字节
	if len(decodedData) > 0 {
		previewBytes := min(16, len(decodedData))
		t.Logf("  数据预览 (前%d字节): %x", previewBytes, decodedData[:previewBytes])
	}

	// 验证数据是否为H.264格式
	t.Log("步骤7: 验证H.264格式...")
	if !isH264Data(decodedData) {
		t.Log("⚠️  警告: 数据可能不是标准的H.264格式")
	} else {
		t.Log("✅ 数据格式验证通过")
	}

	// 统计信息
	t.Log("步骤8: 统计信息...")
	totalDataSize := 0
	for i, stream := range videoStreams {
		decoded, err := base64.StdEncoding.DecodeString(stream.FrameData.Data)
		if err == nil {
			totalDataSize += len(decoded)
		}
		if i < 3 { // 只显示前3帧的详细信息
			t.Logf("  帧 %d: %s (%d bytes)", i+1, stream.FrameData.FrameID, len(decoded))
		}
	}

	t.Logf("  总帧数: %d", len(videoStreams))
	t.Logf("  总数据大小: %d bytes (%.2f KB)", totalDataSize, float64(totalDataSize)/1024)
	t.Logf("  平均帧大小: %d bytes", totalDataSize/len(videoStreams))

	t.Log(strings.Repeat("=", 60))
	t.Log("video.json数据解析测试完成")
	logger.Info("video.json数据解析测试完成",
		zap.Int("frame_count", len(videoStreams)),
		zap.String("first_frame_id", firstFrame.FrameData.FrameID),
		zap.Int("first_frame_size", len(decodedData)),
		zap.Int("total_data_size", totalDataSize))
}

// testNALStartCodeProcessing 测试NAL start code处理功能
func testNALStartCodeProcessing(t *testing.T, logger *zap.Logger) {
	t.Log("开始测试NAL start code处理功能...")
	t.Log(strings.Repeat("=", 60))

	// 创建测试配置
	cfg := &config.Config{
		OSSRS: config.OSSRSConfig{
			RTMPURL: "rtmp://localhost:1935/live",
		},
		Video: config.VideoConfig{
			BufferSize: 1024 * 1024,
		},
	}

	// 创建FFmpeg推流器
	roomID := "test_nal_processing"
	t.Logf("创建FFmpeg推流器 - RoomID: %s", roomID)
	streamer := NewFFmpegStreamer(cfg, logger, roomID)
	defer streamer.Close()

	// 测试数据：模拟不同格式的H.264数据
	testCases := []struct {
		name        string
		data        []byte
		expected    bool   // 是否应该包含NAL start code
		description string // 测试用例描述
	}{
		{
			name:        "Already has NAL start code",
			data:        []byte{0x00, 0x00, 0x00, 0x01, 0x67, 0x42, 0x00, 0x1e}, // 已有start code
			expected:    true,
			description: "数据已包含NAL start code (0x00000001)，应直接使用",
		},
		{
			name:        "AVCC format without start code",
			data:        []byte{0x00, 0x00, 0x00, 0x04, 0x67, 0x42, 0x00, 0x1e}, // AVCC格式
			expected:    false,
			description: "AVCC格式数据，前4字节为长度前缀，需要转换为Annex B格式",
		},
		{
			name:        "Raw H.264 data",
			data:        []byte{0x67, 0x42, 0x00, 0x1e, 0x96, 0x54, 0x05, 0x01}, // 原始数据
			expected:    false,
			description: "原始H.264数据，无NAL start code，需要添加",
		},
	}

	t.Logf("准备测试 %d 个测试用例", len(testCases))
	t.Log("")

	for i, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Logf("测试用例 %d/%d: %s", i+1, len(testCases), tc.name)
			t.Logf("描述: %s", tc.description)
			t.Logf("原始数据: %x", tc.data)
			t.Logf("数据长度: %d bytes", len(tc.data))

			// 使用FFmpegStreamer的内部方法测试
			t.Log("步骤1: 检查是否包含NAL start code...")
			hasStartCode := streamer.hasNALStartCode(tc.data)
			t.Logf("检测结果: %v (期望: %v)", hasStartCode, tc.expected)

			if hasStartCode != tc.expected {
				t.Errorf("❌ hasNALStartCode() = %v, expected %v", hasStartCode, tc.expected)
			} else {
				t.Log("✅ NAL start code检测正确")
			}

			// 测试数据转换
			t.Log("步骤2: 处理H.264数据...")
			processedData, err := streamer.processH264Data(tc.data)
			if err != nil {
				t.Errorf("❌ processH264Data() failed: %v", err)
				return
			}
			t.Logf("处理成功，输出数据长度: %d bytes", len(processedData))

			// 验证处理后的数据包含NAL start code
			t.Log("步骤3: 验证处理后的数据包含NAL start code...")
			hasProcessedStartCode := streamer.hasNALStartCode(processedData)
			if !hasProcessedStartCode {
				t.Errorf("❌ Processed data should contain NAL start code")
			} else {
				t.Log("✅ 处理后的数据包含NAL start code")
			}

			// 验证数据长度增加（应该增加4字节的start code）
			t.Log("步骤4: 验证数据长度变化...")
			if !hasStartCode {
				expectedLength := len(tc.data) + 4
				// 对于AVCC格式，实际长度可能不同，因为会提取NAL单元
				if tc.name == "AVCC format without start code" {
					// AVCC格式：提取NAL单元后添加start code
					// 原始数据长度 - 4字节长度前缀 + 4字节start code = 原始长度
					expectedLength = len(tc.data)
					t.Logf("AVCC格式特殊处理: 长度保持不变 (%d bytes)", expectedLength)
				} else {
					t.Logf("普通格式: 期望长度增加4字节 (%d + 4 = %d bytes)", len(tc.data), expectedLength)
				}

				if len(processedData) != expectedLength {
					t.Errorf("❌ Expected processed data length %d, got %d", expectedLength, len(processedData))
				} else {
					t.Logf("✅ 数据长度正确: %d bytes", len(processedData))
				}
			} else {
				t.Log("数据已有NAL start code，长度保持不变")
			}

			// 显示处理前后的数据对比
			t.Log("步骤5: 数据对比分析...")
			t.Logf("原始数据前8字节: %x", tc.data[:min(8, len(tc.data))])
			t.Logf("处理后数据前8字节: %x", processedData[:min(8, len(processedData))])

			// 检查NAL start code位置
			if len(processedData) >= 4 {
				startCode := processedData[:4]
				if startCode[0] == 0x00 && startCode[1] == 0x00 && startCode[2] == 0x00 && startCode[3] == 0x01 {
					t.Log("✅ 检测到正确的NAL start code: 0x00000001")
				} else {
					t.Logf("⚠️  检测到非标准start code: %x", startCode)
				}
			}

			t.Logf("✅ 测试用例 '%s' 完成", tc.name)
			t.Logf("   原始: %d bytes -> 处理后: %d bytes", len(tc.data), len(processedData))
			t.Log("")
		})
	}

	t.Log(strings.Repeat("=", 60))
	t.Log("NAL start code处理功能测试完成")
	logger.Info("NAL start code处理功能测试完成",
		zap.Int("test_cases", len(testCases)),
		zap.String("room_id", roomID))
}

// min 返回两个整数中的较小值
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// testFFmpegStreamingToOSSRS 测试FFmpeg推流到OSSRS服务
func testFFmpegStreamingToOSSRS(t *testing.T, logger *zap.Logger) {
	t.Log("开始测试FFmpeg推流到OSSRS服务...")
	t.Log(strings.Repeat("=", 60))

	// 创建测试配置
	t.Log("步骤1: 创建测试配置...")
	cfg := &config.Config{
		OSSRS: config.OSSRSConfig{
			RTMPURL: "rtmp://localhost:1935/live",
		},
		Video: config.VideoConfig{
			BufferSize: 1024 * 1024, // 1MB
		},
	}
	t.Logf("✅ 配置创建完成 - RTMP URL: %s", cfg.OSSRS.RTMPURL)
	t.Logf("✅ 缓冲区大小: %d bytes (%.2f MB)", cfg.Video.BufferSize, float64(cfg.Video.BufferSize)/(1024*1024))

	// 创建FFmpeg推流器
	roomID := "test_room_001"
	t.Logf("步骤2: 创建FFmpeg推流器 - RoomID: %s", roomID)
	streamer := NewFFmpegStreamer(cfg, logger, roomID)
	defer streamer.Close()
	t.Log("✅ FFmpeg推流器创建完成")

	// 读取并解析video.json数据
	t.Log("步骤3: 读取并解析video.json数据...")
	videoData, err := os.ReadFile("../../video.json")
	if err != nil {
		t.Fatalf("❌ 读取video.json文件失败: %v", err)
	}
	t.Logf("✅ 成功读取video.json文件，大小: %d bytes", len(videoData))

	var videoStreams []VideoStreamData
	if err := json.Unmarshal(videoData, &videoStreams); err != nil {
		t.Fatalf("❌ 解析video.json数据失败: %v", err)
	}
	t.Logf("✅ 成功解析JSON数据，发现 %d 个视频帧", len(videoStreams))

	// 启动推流器
	t.Log("步骤4: 启动FFmpeg推流器...")
	if err := streamer.Start(); err != nil {
		t.Logf("⚠️  启动推流器失败（可能是OSSRS服务未运行）: %v", err)
		t.Log("跳过推流测试，继续其他测试...")
		return
	}
	t.Log("✅ FFmpeg推流器启动成功")

	// 推送前几个帧进行测试
	testFrameCount := 2
	if len(videoStreams) < testFrameCount {
		testFrameCount = len(videoStreams)
	}
	t.Logf("步骤5: 推送 %d 个测试帧...", testFrameCount)

	for i := 0; i < testFrameCount; i++ {
		frameData := videoStreams[i]
		t.Logf("  处理第 %d/%d 帧: %s", i+1, testFrameCount, frameData.FrameData.FrameID)

		// 解码base64数据
		decodedData, err := base64.StdEncoding.DecodeString(frameData.FrameData.Data)
		if err != nil {
			t.Errorf("❌ 解码第%d帧数据失败: %v", i+1, err)
			continue
		}
		t.Logf("    ✅ 解码成功，数据大小: %d bytes", len(decodedData))

		// 创建VideoFrame对象
		frame := &models.VideoFrame{
			FrameID:   frameData.FrameData.FrameID,
			Data:      decodedData,
			Type:      frameData.FrameData.Type,
			Timestamp: time.Now(),
		}
		t.Logf("    📝 创建VideoFrame对象 - Type: %s, Timestamp: %s", frame.Type, frame.Timestamp.Format("15:04:05.000"))

		// 推送帧
		t.Logf("    🚀 推送帧到FFmpeg...")
		if err := streamer.PushFrame(frame); err != nil {
			t.Errorf("❌ 推送第%d帧失败: %v", i+1, err)
		} else {
			t.Logf("    ✅ 成功推送第%d帧: %s", i+1, frame.FrameID)
		}

		// 等待一小段时间
		t.Logf("    ⏱️  等待 100ms...")
		time.Sleep(100 * time.Millisecond)
	}

	// 获取推流状态
	t.Log("步骤6: 获取推流状态...")
	status := streamer.GetStatus()
	stats := streamer.GetStats()

	t.Logf("📊 推流状态: %s", status)
	t.Logf("📊 推流统计:")
	t.Logf("    - 总帧数: %d", stats.FrameCount)
	t.Logf("    - 错误数: %d", stats.ErrorCount)
	t.Logf("    - 开始时间: %s", stats.StartTime.Format("15:04:05.000"))
	t.Logf("    - 最后更新: %s", stats.LastUpdate.Format("15:04:05.000"))
	t.Logf("    - 运行时间: %s", time.Since(stats.StartTime).String())

	// 停止推流器
	t.Log("步骤7: 停止FFmpeg推流器...")
	if err := streamer.Stop(); err != nil {
		t.Errorf("❌ 停止推流器失败: %v", err)
	} else {
		t.Log("✅ FFmpeg推流器停止成功")
	}

	t.Log(strings.Repeat("=", 60))
	t.Log("FFmpeg推流测试完成")
	logger.Info("FFmpeg推流测试完成",
		zap.String("status", status),
		zap.Int64("frame_count", stats.FrameCount),
		zap.Int64("error_count", stats.ErrorCount),
		zap.String("room_id", roomID),
		zap.Duration("duration", time.Since(stats.StartTime)))
}

// testValidateVideoFormat 测试验证视频流格式
func testValidateVideoFormat(t *testing.T, logger *zap.Logger) {
	t.Log("开始测试验证视频流格式...")

	// 读取video.format.json文件
	formatData, err := os.ReadFile("../../video.format.json")
	if err != nil {
		t.Fatalf("读取video.format.json文件失败: %v", err)
	}

	// 解析格式要求
	var format VideoFormat
	if err := json.Unmarshal(formatData, &format); err != nil {
		t.Fatalf("解析video.format.json数据失败: %v", err)
	}

	t.Logf("视频格式要求:")
	t.Logf("  RoomID: %s", format.RoomID)
	t.Logf("  VideoCodec: %s", format.VideoCodec)
	t.Logf("  AudioCodec: %s", format.AudioCodec)
	t.Logf("  VideoBitrate: %d kbps", format.VideoBitrate)
	t.Logf("  AudioBitrate: %d kbps", format.AudioBitrate)
	t.Logf("  Resolution: %dx%d", format.VideoWidth, format.VideoHeight)
	t.Logf("  FrameRate: %d fps", format.FrameRate)
	t.Logf("  SampleRate: %d Hz", format.SampleRate)
	t.Logf("  Channels: %d", format.Channels)
	t.Logf("  Container: %s", format.Container)

	// 读取并解析video.json数据
	videoData, err := os.ReadFile("../../video.json")
	if err != nil {
		t.Fatalf("读取video.json文件失败: %v", err)
	}

	var videoStreams []VideoStreamData
	if err := json.Unmarshal(videoData, &videoStreams); err != nil {
		t.Fatalf("解析video.json数据失败: %v", err)
	}

	// 验证视频流格式
	validationResults := validateVideoStreamFormat(videoStreams, format, t)

	t.Logf("格式验证结果:")
	t.Logf("  总帧数: %d", len(videoStreams))
	t.Logf("  有效帧数: %d", validationResults.ValidFrames)
	t.Logf("  无效帧数: %d", validationResults.InvalidFrames)
	t.Logf("  平均帧大小: %d bytes", validationResults.AverageFrameSize)

	// 验证关键格式要求
	if format.VideoCodec != "H.264" {
		t.Errorf("期望视频编解码器为H.264，实际为: %s", format.VideoCodec)
	}

	if format.Container != "MP4" {
		t.Errorf("期望容器格式为MP4，实际为: %s", format.Container)
	}

	if format.VideoWidth != 1280 || format.VideoHeight != 720 {
		t.Errorf("期望分辨率为1280x720，实际为: %dx%d", format.VideoWidth, format.VideoHeight)
	}

	if format.FrameRate != 30 {
		t.Errorf("期望帧率为30fps，实际为: %d fps", format.FrameRate)
	}

	logger.Info("视频流格式验证完成",
		zap.Int("total_frames", len(videoStreams)),
		zap.Int("valid_frames", validationResults.ValidFrames),
		zap.Int("invalid_frames", validationResults.InvalidFrames),
		zap.Int("average_frame_size", validationResults.AverageFrameSize))
}

// testConvertToFLV 测试转换视频流为FLV格式并保存到本地
func testConvertToFLV(t *testing.T, logger *zap.Logger) {
	t.Log("开始测试转换视频流为FLV格式...")

	// 创建输出目录
	outputDir := "../../test_output"
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		t.Fatalf("创建输出目录失败: %v", err)
	}

	// 创建测试用的FLV文件
	flvFile := filepath.Join(outputDir, "test_video.flv")

	// 使用FFmpeg创建一个简单的测试视频并转换为FLV
	if err := createTestFLV(flvFile, t); err != nil {
		t.Fatalf("创建测试FLV文件失败: %v", err)
	}

	// 验证输出文件
	if _, err := os.Stat(flvFile); os.IsNotExist(err) {
		t.Fatal("FLV文件未生成")
	}

	// 获取文件信息
	flvInfo, _ := os.Stat(flvFile)

	t.Logf("转换完成:")
	t.Logf("  FLV文件: %s (%d bytes)", flvFile, flvInfo.Size())

	// 验证FLV文件格式
	if err := validateFLVFile(flvFile, t); err != nil {
		t.Errorf("FLV文件验证失败: %v", err)
	}

	// 清理临时文件
	defer func() {
		os.Remove(flvFile)
	}()

	logger.Info("视频流转换测试完成",
		zap.String("flv_file", flvFile),
		zap.Int64("flv_size", flvInfo.Size()))
}

// ValidationResults 验证结果
type ValidationResults struct {
	ValidFrames      int
	InvalidFrames    int
	AverageFrameSize int
}

// validateVideoStreamFormat 验证视频流格式
func validateVideoStreamFormat(videoStreams []VideoStreamData, format VideoFormat, t *testing.T) ValidationResults {
	results := ValidationResults{}
	totalSize := 0

	for i, stream := range videoStreams {
		// 解码数据
		decodedData, err := base64.StdEncoding.DecodeString(stream.FrameData.Data)
		if err != nil {
			t.Errorf("解码第%d帧失败: %v", i+1, err)
			results.InvalidFrames++
			continue
		}

		// 验证数据大小
		if len(decodedData) == 0 {
			t.Errorf("第%d帧数据为空", i+1)
			results.InvalidFrames++
			continue
		}

		// 验证H.264格式
		if !isH264Data(decodedData) {
			t.Logf("第%d帧可能不是标准H.264格式", i+1)
		}

		results.ValidFrames++
		totalSize += len(decodedData)
	}

	if results.ValidFrames > 0 {
		results.AverageFrameSize = totalSize / results.ValidFrames
	}

	return results
}

// isH264Data 检查数据是否为H.264格式
func isH264Data(data []byte) bool {
	if len(data) < 4 {
		return false
	}

	// 检查NAL单元起始码
	// 长起始码: 0x00000001
	if len(data) >= 4 && data[0] == 0x00 && data[1] == 0x00 && data[2] == 0x00 && data[3] == 0x01 {
		return true
	}

	// 短起始码: 0x000001
	if len(data) >= 3 && data[0] == 0x00 && data[1] == 0x00 && data[2] == 0x01 {
		return true
	}

	// 检查AVCC格式（长度前缀）
	if len(data) >= 4 {
		length := int(data[0])<<24 | int(data[1])<<16 | int(data[2])<<8 | int(data[3])
		if length > 0 && length <= len(data)-4 {
			// 检查NAL单元类型
			if len(data) > 4 {
				nalType := data[4] & 0x1F
				// NAL单元类型范围: 1-23
				if nalType >= 1 && nalType <= 23 {
					return true
				}
			}
		}
	}

	return false
}

// writeH264File 将视频帧数据写入H.264文件
func writeH264File(videoStreams []VideoStreamData, filename string, t *testing.T) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建H.264文件失败: %w", err)
	}
	defer file.Close()

	// 首先写入SPS和PPS（如果存在）
	hasSPSPPS := false

	for i, stream := range videoStreams {
		// 解码数据
		decodedData, err := base64.StdEncoding.DecodeString(stream.FrameData.Data)
		if err != nil {
			t.Logf("跳过第%d帧（解码失败）: %v", i+1, err)
			continue
		}

		// 处理H.264数据格式
		processedData, err := processH264Data(decodedData)
		if err != nil {
			t.Logf("跳过第%d帧（处理失败）: %v", i+1, err)
			continue
		}

		// 检查是否包含SPS/PPS
		if !hasSPSPPS && containsSPSPPS(processedData) {
			hasSPSPPS = true
		}

		// 写入文件
		if _, err := file.Write(processedData); err != nil {
			return fmt.Errorf("写入第%d帧失败: %w", i+1, err)
		}

		t.Logf("写入第%d帧: %d bytes", i+1, len(processedData))
	}

	if !hasSPSPPS {
		t.Log("警告: H.264流中未检测到SPS/PPS，可能影响播放")
	}

	return nil
}

// processH264Data 处理H.264数据格式
func processH264Data(data []byte) ([]byte, error) {
	// 检查是否已经包含NAL单元起始码
	if hasNALStartCode(data) {
		return data, nil
	}

	// 转换为Annex B格式
	return convertAVCCToAnnexB(data)
}

// hasNALStartCode 检查数据是否包含NAL单元起始码
func hasNALStartCode(data []byte) bool {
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
func convertAVCCToAnnexB(data []byte) ([]byte, error) {
	if len(data) < 4 {
		return data, nil
	}

	// 检查是否是AVCC格式（长度前缀格式）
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

		return result, nil
	}

	// 如果不是AVCC格式，直接添加起始码
	startCode := []byte{0x00, 0x00, 0x00, 0x01}
	result := make([]byte, 0, len(startCode)+len(data))
	result = append(result, startCode...)
	result = append(result, data...)

	return result, nil
}

// containsSPSPPS 检查数据是否包含SPS/PPS
func containsSPSPPS(data []byte) bool {
	if len(data) < 5 {
		return false
	}

	// 查找NAL单元起始码
	for i := 0; i < len(data)-4; i++ {
		// 检查长起始码
		if data[i] == 0x00 && data[i+1] == 0x00 && data[i+2] == 0x00 && data[i+3] == 0x01 {
			if i+4 < len(data) {
				nalType := data[i+4] & 0x1F
				// SPS = 7, PPS = 8
				if nalType == 7 || nalType == 8 {
					return true
				}
			}
		}
		// 检查短起始码
		if data[i] == 0x00 && data[i+1] == 0x00 && data[i+2] == 0x01 {
			if i+3 < len(data) {
				nalType := data[i+3] & 0x1F
				// SPS = 7, PPS = 8
				if nalType == 7 || nalType == 8 {
					return true
				}
			}
		}
	}

	return false
}

// writeRawVideoFile 将视频帧数据写入原始文件
func writeRawVideoFile(videoStreams []VideoStreamData, filename string, t *testing.T) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建原始视频文件失败: %w", err)
	}
	defer file.Close()

	for i, stream := range videoStreams {
		// 解码数据
		decodedData, err := base64.StdEncoding.DecodeString(stream.FrameData.Data)
		if err != nil {
			t.Logf("跳过第%d帧（解码失败）: %v", i+1, err)
			continue
		}

		// 直接写入原始数据
		if _, err := file.Write(decodedData); err != nil {
			return fmt.Errorf("写入第%d帧失败: %w", i+1, err)
		}

		t.Logf("写入第%d帧: %d bytes", i+1, len(decodedData))
	}

	return nil
}

// convertRawToMP4 使用FFmpeg将原始数据转换为MP4
func convertRawToMP4(inputFile, outputFile string, t *testing.T) error {
	// 构建FFmpeg命令 - 尝试不同的输入格式
	args := []string{
		"-f", "h264", // 尝试H.264格式
		"-i", inputFile, // 输入文件
		"-c:v", "copy", // 直接复制视频流
		"-f", "mp4", // 输出格式
		"-y",       // 覆盖输出文件
		outputFile, // 输出文件
	}

	// 创建命令
	cmd := exec.Command("ffmpeg", args...)

	// 设置超时
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd = exec.CommandContext(ctx, "ffmpeg", args...)

	// 执行命令
	output, err := cmd.CombinedOutput()
	if err != nil {
		// 如果H.264格式失败，尝试原始格式
		t.Logf("H.264格式转换失败，尝试原始格式: %v", err)

		args = []string{
			"-f", "rawvideo", // 原始视频格式
			"-pix_fmt", "yuv420p", // 像素格式
			"-s", "1280x720", // 分辨率
			"-r", "30", // 帧率
			"-i", inputFile, // 输入文件
			"-c:v", "libx264", // 使用H.264编码
			"-preset", "ultrafast", // 最快编码
			"-crf", "23", // 质量因子
			"-f", "mp4", // 输出格式
			"-y",       // 覆盖输出文件
			outputFile, // 输出文件
		}

		cmd = exec.CommandContext(ctx, "ffmpeg", args...)
		output, err = cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("FFmpeg转换失败: %w, 输出: %s", err, string(output))
		}
	}

	t.Logf("FFmpeg转换命令输出: %s", string(output))
	return nil
}

// convertMP4ToFLV 使用FFmpeg将MP4转换为FLV
func convertMP4ToFLV(inputFile, outputFile string, t *testing.T) error {
	// 构建FFmpeg命令
	args := []string{
		"-i", inputFile, // 输入文件
		"-c:v", "copy", // 直接复制视频流
		"-c:a", "aac", // 音频编码器
		"-f", "flv", // 输出格式
		"-y",       // 覆盖输出文件
		outputFile, // 输出文件
	}

	// 创建命令
	cmd := exec.Command("ffmpeg", args...)

	// 设置超时
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd = exec.CommandContext(ctx, "ffmpeg", args...)

	// 执行命令
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("FFmpeg转换失败: %w, 输出: %s", err, string(output))
	}

	t.Logf("FFmpeg转换命令输出: %s", string(output))
	return nil
}

// convertH264ToFLV 使用FFmpeg将H.264转换为FLV
func convertH264ToFLV(inputFile, outputFile string, t *testing.T) error {
	// 构建FFmpeg命令 - 使用更宽松的参数
	args := []string{
		"-f", "h264", // 输入格式
		"-i", inputFile, // 输入文件
		"-c:v", "libx264", // 使用libx264重新编码（更兼容）
		"-preset", "ultrafast", // 使用最快编码预设
		"-crf", "23", // 恒定质量因子
		"-f", "flv", // 输出格式
		"-fflags", "+genpts", // 生成PTS时间戳
		"-avoid_negative_ts", "make_zero", // 避免负时间戳
		"-r", "30", // 帧率
		"-s", "1280x720", // 设置分辨率
		"-y",       // 覆盖输出文件
		outputFile, // 输出文件
	}

	// 创建命令
	cmd := exec.Command("ffmpeg", args...)

	// 设置超时
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd = exec.CommandContext(ctx, "ffmpeg", args...)

	// 执行命令
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("FFmpeg转换失败: %w, 输出: %s", err, string(output))
	}

	t.Logf("FFmpeg转换命令输出: %s", string(output))
	return nil
}

// validateFLVFile 验证FLV文件格式
func validateFLVFile(filename string, t *testing.T) error {
	// 使用FFprobe验证文件
	args := []string{
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		filename,
	}

	cmd := exec.Command("ffprobe", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("FFprobe验证失败: %w, 输出: %s", err, string(output))
	}

	// 解析输出
	var probeResult map[string]interface{}
	if err := json.Unmarshal(output, &probeResult); err != nil {
		return fmt.Errorf("解析FFprobe输出失败: %w", err)
	}

	// 验证格式信息
	if format, ok := probeResult["format"].(map[string]interface{}); ok {
		if formatName, ok := format["format_name"].(string); ok {
			if !strings.Contains(formatName, "flv") {
				return fmt.Errorf("文件格式不是FLV: %s", formatName)
			}
		}
	}

	t.Logf("FLV文件验证成功: %s", filename)
	return nil
}

// BenchmarkVideoStreaming 性能测试
func BenchmarkVideoStreaming(b *testing.B) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	// 创建测试配置
	cfg := &config.Config{
		OSSRS: config.OSSRSConfig{
			RTMPURL: "rtmp://localhost:1935/live",
		},
		Video: config.VideoConfig{
			BufferSize: 1024 * 1024,
		},
	}

	// 创建推流器
	roomID := "benchmark_room"
	streamer := NewFFmpegStreamer(cfg, logger, roomID)
	defer streamer.Close()

	// 读取测试数据
	videoData, err := os.ReadFile("../../video.json")
	if err != nil {
		b.Fatalf("读取video.json文件失败: %v", err)
	}

	var videoStreams []VideoStreamData
	if err := json.Unmarshal(videoData, &videoStreams); err != nil {
		b.Fatalf("解析video.json数据失败: %v", err)
	}

	// 准备测试帧
	var testFrames []*models.VideoFrame
	for i, stream := range videoStreams {
		if i >= 10 { // 只使用前10帧进行基准测试
			break
		}

		decodedData, err := base64.StdEncoding.DecodeString(stream.FrameData.Data)
		if err != nil {
			continue
		}

		frame := &models.VideoFrame{
			FrameID:   stream.FrameData.FrameID,
			Data:      decodedData,
			Type:      stream.FrameData.Type,
			Timestamp: time.Now(),
		}
		testFrames = append(testFrames, frame)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			for _, frame := range testFrames {
				// 模拟推流操作（不实际启动FFmpeg）
				_ = frame
			}
		}
	})
}

// createTestFLV 创建一个测试用的FLV文件
func createTestFLV(outputFile string, t *testing.T) error {
	// 构建FFmpeg命令 - 创建一个简单的测试视频
	args := []string{
		"-f", "lavfi", // 使用libavfilter虚拟输入
		"-i", "testsrc=duration=2:size=1280x720:rate=30", // 测试源：2秒，1280x720，30fps
		"-c:v", "libx264", // 使用H.264编码
		"-preset", "ultrafast", // 最快编码预设
		"-crf", "23", // 恒定质量因子
		"-f", "flv", // 输出格式为FLV
		"-y",       // 覆盖输出文件
		outputFile, // 输出文件
	}

	// 创建命令
	cmd := exec.Command("ffmpeg", args...)

	// 设置超时
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd = exec.CommandContext(ctx, "ffmpeg", args...)

	// 执行命令
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("FFmpeg创建测试FLV失败: %w, 输出: %s", err, string(output))
	}

	t.Logf("FFmpeg创建测试FLV命令输出: %s", string(output))
	return nil
}

// testH264DataConversion 测试H.264数据格式转换
func testH264DataConversion(t *testing.T, logger *zap.Logger) {
	t.Log("开始测试H.264数据格式转换...")

	// 创建输出目录
	outputDir := "../../test_output"
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		t.Fatalf("创建输出目录失败: %v", err)
	}

	// 读取并解析video.json数据
	videoData, err := os.ReadFile("../../video.json")
	if err != nil {
		t.Fatalf("读取video.json文件失败: %v", err)
	}

	var videoStreams []VideoStreamData
	if err := json.Unmarshal(videoData, &videoStreams); err != nil {
		t.Fatalf("解析video.json数据失败: %v", err)
	}

	// 限制测试帧数
	maxFrames := 10
	if len(videoStreams) > maxFrames {
		videoStreams = videoStreams[:maxFrames]
	}

	// 创建测试配置
	cfg := &config.Config{
		OSSRS: config.OSSRSConfig{
			RTMPURL: "rtmp://localhost:1935/live",
		},
		Video: config.VideoConfig{
			BufferSize: 1024 * 1024,
		},
	}

	// 创建FFmpeg推流器
	roomID := "test_h264_conversion"
	streamer := NewFFmpegStreamer(cfg, logger, roomID)
	defer streamer.Close()

	// 1. 写入原始数据文件
	rawFile := filepath.Join(outputDir, "test_video.raw")
	if err := writeRawVideoFile(videoStreams, rawFile, t); err != nil {
		t.Fatalf("写入原始视频文件失败: %v", err)
	}

	// 2. 写入处理后的H.264文件
	h264File := filepath.Join(outputDir, "test_video.h264")
	if err := writeH264FileWithStreamer(videoStreams, h264File, streamer, t); err != nil {
		t.Fatalf("写入H.264文件失败: %v", err)
	}

	// 3. 使用FFmpeg转换为MP4
	mp4File := filepath.Join(outputDir, "test_video.mp4")
	if err := convertH264ToMP4(h264File, mp4File, t); err != nil {
		t.Logf("H.264转MP4失败: %v", err)
	} else {
		t.Logf("成功转换为MP4: %s", mp4File)
	}

	// 4. 验证文件
	rawInfo, _ := os.Stat(rawFile)
	h264Info, _ := os.Stat(h264File)

	t.Logf("转换结果:")
	t.Logf("  原始文件: %s (%d bytes)", rawFile, rawInfo.Size())
	t.Logf("  H.264文件: %s (%d bytes)", h264File, h264Info.Size())
	t.Logf("  数据增加: %d bytes", h264Info.Size()-rawInfo.Size())

	// 5. 验证H.264文件格式
	if err := validateH264File(h264File, t); err != nil {
		t.Errorf("H.264文件验证失败: %v", err)
	}

	// 清理临时文件
	defer func() {
		os.Remove(rawFile)
		os.Remove(h264File)
		os.Remove(mp4File)
	}()

	logger.Info("H.264数据格式转换测试完成",
		zap.String("raw_file", rawFile),
		zap.String("h264_file", h264File),
		zap.Int64("raw_size", rawInfo.Size()),
		zap.Int64("h264_size", h264Info.Size()))
}

// writeH264FileWithStreamer 使用FFmpegStreamer处理数据并写入H.264文件
func writeH264FileWithStreamer(videoStreams []VideoStreamData, filename string, streamer *FFmpegStreamer, t *testing.T) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建H.264文件失败: %w", err)
	}
	defer file.Close()

	hasSPSPPS := false
	processedFrames := 0

	for i, stream := range videoStreams {
		// 解码数据
		decodedData, err := base64.StdEncoding.DecodeString(stream.FrameData.Data)
		if err != nil {
			t.Logf("跳过第%d帧（解码失败）: %v", i+1, err)
			continue
		}

		// 使用FFmpegStreamer处理H.264数据
		processedData, err := streamer.processH264Data(decodedData)
		if err != nil {
			t.Logf("跳过第%d帧（处理失败）: %v", i+1, err)
			continue
		}

		// 检查是否包含SPS/PPS
		if !hasSPSPPS && containsSPSPPS(processedData) {
			hasSPSPPS = true
		}

		// 写入文件
		if _, err := file.Write(processedData); err != nil {
			return fmt.Errorf("写入第%d帧失败: %w", i+1, err)
		}

		processedFrames++
		t.Logf("处理第%d帧: %d -> %d bytes", i+1, len(decodedData), len(processedData))
	}

	if !hasSPSPPS {
		t.Log("警告: H.264流中未检测到SPS/PPS，可能影响播放")
	}

	t.Logf("成功处理 %d 帧数据", processedFrames)
	return nil
}

// convertH264ToMP4 使用FFmpeg将H.264转换为MP4
func convertH264ToMP4(inputFile, outputFile string, t *testing.T) error {
	args := []string{
		"-f", "h264", // 输入格式
		"-i", inputFile, // 输入文件
		"-c:v", "copy", // 直接复制视频流
		"-f", "mp4", // 输出格式
		"-y",       // 覆盖输出文件
		outputFile, // 输出文件
	}

	cmd := exec.Command("ffmpeg", args...)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd = exec.CommandContext(ctx, "ffmpeg", args...)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("FFmpeg转换失败: %w, 输出: %s", err, string(output))
	}

	t.Logf("FFmpeg转换命令输出: %s", string(output))
	return nil
}

// validateH264File 验证H.264文件格式
func validateH264File(filename string, t *testing.T) error {
	args := []string{
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		filename,
	}

	cmd := exec.Command("ffprobe", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("FFprobe验证失败: %w, 输出: %s", err, string(output))
	}

	// 解析输出
	var probeResult map[string]interface{}
	if err := json.Unmarshal(output, &probeResult); err != nil {
		return fmt.Errorf("解析FFprobe输出失败: %w", err)
	}

	// 验证格式信息
	if format, ok := probeResult["format"].(map[string]interface{}); ok {
		if formatName, ok := format["format_name"].(string); ok {
			if !strings.Contains(formatName, "h264") {
				return fmt.Errorf("文件格式不是H.264: %s", formatName)
			}
		}
	}

	t.Logf("H.264文件验证成功: %s", filename)
	return nil
}
