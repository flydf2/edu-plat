//go:build example

package main

import (
	"fmt"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	// 测试WebSocket连接
	fmt.Println("🚀 测试WebSocket连接...")

	// 连接到WebSocket服务器
	url := "ws://localhost:8098/api/v1/live/ws/publish/test_stream_key"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		fmt.Printf("❌ 连接WebSocket失败: %v\n", err)
		return
	}
	defer conn.Close()

	fmt.Println("✅ WebSocket连接成功")

	// 发送初始化消息
	initMsg := map[string]interface{}{
		"type":      "init",
		"timestamp": time.Now().Unix(),
	}

	if err := conn.WriteJSON(initMsg); err != nil {
		fmt.Printf("❌ 发送初始化消息失败: %v\n", err)
		return
	}

	fmt.Println("📤 发送初始化消息")

	// 发送开始推流消息
	startMsg := map[string]interface{}{
		"type":      "start",
		"timestamp": time.Now().Unix(),
	}

	if err := conn.WriteJSON(startMsg); err != nil {
		fmt.Printf("❌ 发送开始推流消息失败: %v\n", err)
		return
	}

	fmt.Println("📤 发送开始推流消息")

	// 发送一些测试的二进制数据
	for i := 0; i < 5; i++ {
		testData := make([]byte, 1024)
		for j := range testData {
			testData[j] = byte(i + j)
		}

		if err := conn.WriteMessage(websocket.BinaryMessage, testData); err != nil {
			fmt.Printf("❌ 发送二进制数据失败: %v\n", err)
			return
		}

		fmt.Printf("📤 发送测试数据包 %d (大小: %d 字节)\n", i+1, len(testData))
		time.Sleep(1 * time.Second)
	}

	// 发送停止消息
	stopMsg := map[string]interface{}{
		"type":      "stop",
		"timestamp": time.Now().Unix(),
	}

	if err := conn.WriteJSON(stopMsg); err != nil {
		fmt.Printf("❌ 发送停止消息失败: %v\n", err)
		return
	}

	fmt.Println("📤 发送停止推流消息")

	// 等待几秒钟让数据处理完成
	time.Sleep(3 * time.Second)
	fmt.Println("✅ 测试完成")
}
