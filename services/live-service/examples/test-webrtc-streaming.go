//go:build example

package main

import (
	"fmt"
	"log"
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs/channel"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"go.uber.org/zap"
)

func main() {
	fmt.Println("🚀 测试 WebRTC 推流功能...")

	// 创建日志记录器
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	// 创建推流服务
	streamService := service.NewStreamService(nil, logger) // 测试时不需要数据库
	defer streamService.Close()

	// 测试 WebRTC 推流
	testWebRTCStreaming(streamService, logger)

	fmt.Println("✅ WebRTC 推流测试完成")
}

func testWebRTCStreaming(streamService service.StreamService, logger *zap.Logger) {
	streamKey := "test_webrtc_stream"
	roomID := "test_room_123"
	userID := uint64(456)

	fmt.Printf("📡 测试 WebRTC 推流: %s\n", streamKey)

	// 配置 WebRTC 推流参数
	config := map[string]interface{}{
		"provider_type":   "webrtc",
		"ice_servers":     []string{"stun:stun.l.google.com:19302"},
		"data_channel_id": 1,
		"max_data_size":   65536,
		"enable_reliable": true,
		"enable_ordered":  true,
		"max_retransmits": 3,
		"priority":        "normal",
	}

	// 启动 WebRTC 推流
	fmt.Println("🔄 启动 WebRTC 推流...")
	err := streamService.StartStreamWithConfig(streamKey, "webrtc", config)
	if err != nil {
		logger.Error("启动 WebRTC 推流失败", zap.Error(err))
		return
	}

	// 等待一下让推流启动
	time.Sleep(2 * time.Second)

	// 检查推流状态
	status, exists := streamService.GetStreamStatus(streamKey)
	if exists {
		fmt.Printf("📊 推流状态: %s\n", status.Status)
		fmt.Printf("   提供者: %s\n", status.ProviderName)
		fmt.Printf("   流密钥: %s\n", status.StreamKey)
	} else {
		fmt.Println("❌ 无法获取推流状态")
	}

	// 测试兼容性方法
	fmt.Println("🔄 测试兼容性方法...")

	// StartStreamSimple
	err = streamService.StartStreamSimple(roomID, userID)
	if err != nil {
		logger.Error("StartStreamSimple 失败", zap.Error(err))
	} else {
		fmt.Println("✅ StartStreamSimple 成功")
	}

	// GeneratePlayURL
	err = streamService.GeneratePlayURL(roomID, "webrtc")
	if err != nil {
		logger.Error("GeneratePlayURL 失败", zap.Error(err))
	} else {
		fmt.Println("✅ GeneratePlayURL 成功")
	}

	// OnStreamPublish
	err = streamService.OnStreamPublish(roomID, streamKey)
	if err != nil {
		logger.Error("OnStreamPublish 失败", zap.Error(err))
	} else {
		fmt.Println("✅ OnStreamPublish 成功")
	}

	// 获取统计信息
	stats := streamService.GetStats()
	fmt.Printf("📈 服务统计信息: %+v\n", stats)

	// 停止推流
	fmt.Println("🔄 停止 WebRTC 推流...")
	err = streamService.StopStream(streamKey)
	if err != nil {
		logger.Error("停止 WebRTC 推流失败", zap.Error(err))
		return
	}

	// OnStreamUnpublish
	err = streamService.OnStreamUnpublish(roomID, streamKey)
	if err != nil {
		logger.Error("OnStreamUnpublish 失败", zap.Error(err))
	} else {
		fmt.Println("✅ OnStreamUnpublish 成功")
	}

	fmt.Println("✅ WebRTC 推流测试完成")
}

// 测试直接使用 WebRTC 提供者
func testWebRTCProviderDirectly() {
	fmt.Println("🔧 直接测试 WebRTC 提供者...")

	// 创建 OSSRS 配置
	ossrsConfig := ossrs.OSSRSConfig{
		ServerURL: "webrtc://localhost:8080",
		AppName:   "live",
		StreamKey: "test_direct",
		Timeout:   30,
	}

	// 创建 WebRTC 配置
	webrtcConfig := channel.WebRTCConfig{
		ICEServers:     []string{"stun:stun.l.google.com:19302"},
		DataChannelID:  1,
		MaxDataSize:    65536,
		EnableReliable: true,
		EnableOrdered:  true,
		MaxRetransmits: 3,
		Priority:       "normal",
	}

	// 创建日志记录器
	logger, _ := zap.NewDevelopment()

	// 创建 WebRTC 提供者
	provider := channel.NewWebRTCProvider("test_direct", ossrsConfig, webrtcConfig, logger)

	// 初始化提供者
	config := map[string]interface{}{
		"ice_servers":     []string{"stun:stun.l.google.com:19302"},
		"data_channel_id": 1,
		"max_data_size":   65536,
		"enable_reliable": true,
		"enable_ordered":  true,
		"max_retransmits": 3,
		"priority":        "normal",
	}

	err := provider.Initialize(config)
	if err != nil {
		log.Printf("初始化 WebRTC 提供者失败: %v", err)
		return
	}

	// 获取提供者信息
	fmt.Printf("📊 提供者名称: %s\n", provider.GetProviderName())
	fmt.Printf("📊 流密钥: %s\n", provider.GetStreamKey())

	status := provider.GetStatus()
	fmt.Printf("📊 状态: %s\n", status.Status)

	// 清理资源
	provider.Close()

	fmt.Println("✅ 直接 WebRTC 提供者测试完成")
}
