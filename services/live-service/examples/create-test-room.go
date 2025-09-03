//go:build example

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type CreateRoomRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	CoverURL    string `json:"cover_url"`
}

type CreateRoomResponse struct {
	Code int `json:"code"`
	Data struct {
		ID        string `json:"id"`
		StreamKey string `json:"stream_key"`
	} `json:"data"`
	Message string `json:"message"`
}

func main() {
	// 创建测试房间
	fmt.Println("🚀 创建测试房间...")

	// 准备请求数据
	requestData := CreateRoomRequest{
		Title:       "WebSocket RTMP 测试房间",
		Description: "用于测试WebSocket到RTMP转发功能",
		Category:    "test",
		CoverURL:    "https://example.com/cover.jpg",
	}

	// 将请求数据转换为JSON
	jsonData, err := json.Marshal(requestData)
	if err != nil {
		log.Fatalf("序列化请求数据失败: %v", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", "http://localhost:8098/api/v1/live/rooms", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("创建HTTP请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	// 注意：在实际应用中，这里需要有效的认证令牌
	// req.Header.Set("Authorization", "Bearer your-token-here")

	// 发送请求
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("发送HTTP请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("读取响应失败: %v", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		log.Fatalf("HTTP请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var createResp CreateRoomResponse
	if err := json.Unmarshal(body, &createResp); err != nil {
		log.Fatalf("解析响应失败: %v, 响应内容: %s", err, string(body))
	}

	// 检查响应码
	if createResp.Code != 0 {
		log.Fatalf("创建房间失败，错误码: %d, 消息: %s", createResp.Code, createResp.Message)
	}

	// 输出房间信息
	fmt.Printf("✅ 房间创建成功\n")
	fmt.Printf("   房间ID: %s\n", createResp.Data.ID)
	fmt.Printf("   流密钥: %s\n", createResp.Data.StreamKey)

	// 准备推流
	fmt.Println("📤 准备推流...")
	prepareURL := fmt.Sprintf("http://localhost:8098/api/v1/live/publish/%s/prepare", createResp.Data.ID)
	prepareReq, err := http.NewRequest("POST", prepareURL, nil)
	if err != nil {
		log.Fatalf("创建准备推流请求失败: %v", err)
	}
	prepareReq.Header.Set("Content-Type", "application/json")
	// prepareReq.Header.Set("Authorization", "Bearer your-token-here")

	prepareResp, err := client.Do(prepareReq)
	if err != nil {
		log.Fatalf("发送准备推流请求失败: %v", err)
	}
	defer prepareResp.Body.Close()

	prepareBody, err := io.ReadAll(prepareResp.Body)
	if err != nil {
		log.Fatalf("读取准备推流响应失败: %v", err)
	}

	if prepareResp.StatusCode != http.StatusOK {
		log.Fatalf("准备推流失败，状态码: %d, 响应: %s", prepareResp.StatusCode, string(prepareBody))
	}

	fmt.Printf("✅ 推流准备完成\n")
	fmt.Printf("   WebSocket推流地址: ws://localhost:8098/api/v1/live/ws/publish/%s\n", createResp.Data.StreamKey)
}
