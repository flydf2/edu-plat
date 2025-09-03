//go:build example

package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	// 设置WebSocket连接
	url := "ws://localhost:8098/api/v1/live/ws/publish/test_stream_key_001"
	fmt.Printf("连接到WebSocket服务器: %s\n", url)

	// 配置WebSocket连接
	header := http.Header{}
	header.Set("Origin", "http://localhost:8098")

	// 连接WebSocket服务器
	conn, resp, err := websocket.DefaultDialer.Dial(url, header)
	if err != nil {
		log.Fatalf("连接WebSocket服务器失败: %v (HTTP状态码: %s)", err, resp.Status)
	}
	defer conn.Close()

	fmt.Println("✅ WebSocket连接成功")

	// 监听服务器消息
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			messageType, message, err := conn.ReadMessage()
			if err != nil {
				log.Printf("读取消息失败: %v", err)
				return
			}

			if messageType == websocket.TextMessage {
				fmt.Printf("📥 收到文本消息: %s\n", message)
			} else if messageType == websocket.BinaryMessage {
				fmt.Printf("📥 收到二进制消息，大小: %d 字节\n", len(message))
			}
		}
	}()

	// 发送初始化消息
	initMsg := map[string]interface{}{
		"type":      "init",
		"timestamp": time.Now().Unix(),
	}
	if err := conn.WriteJSON(initMsg); err != nil {
		log.Fatalf("发送初始化消息失败: %v", err)
	}
	fmt.Println("📤 发送初始化消息")

	// 等待服务器响应
	time.Sleep(1 * time.Second)

	// 发送开始推流消息
	startMsg := map[string]interface{}{
		"type":      "start",
		"timestamp": time.Now().Unix(),
	}
	if err := conn.WriteJSON(startMsg); err != nil {
		log.Fatalf("发送开始推流消息失败: %v", err)
	}
	fmt.Println("📤 发送开始推流消息")

	// 发送一些测试数据
	for i := 0; i < 10; i++ {
		// 创建测试数据
		testData := make([]byte, 1024+i*100) // 逐渐增加数据大小
		for j := range testData {
			testData[j] = byte((i + j) % 256)
		}

		// 发送二进制数据
		if err := conn.WriteMessage(websocket.BinaryMessage, testData); err != nil {
			log.Printf("发送二进制数据失败: %v", err)
			break
		}
		fmt.Printf("📤 发送测试数据包 %d，大小: %d 字节\n", i+1, len(testData))
		time.Sleep(500 * time.Millisecond)
	}

	// 发送停止消息
	stopMsg := map[string]interface{}{
		"type":      "stop",
		"timestamp": time.Now().Unix(),
	}
	if err := conn.WriteJSON(stopMsg); err != nil {
		log.Printf("发送停止消息失败: %v", err)
	} else {
		fmt.Println("📤 发送停止推流消息")
	}

	// 等待一段时间以确保所有消息都被处理
	time.Sleep(3 * time.Second)
	fmt.Println("✅ 测试完成")
}
