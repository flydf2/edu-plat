package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

// OllamaRequest ollama API 请求结构
type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

// OllamaResponse ollama API 响应结构
type OllamaResponse struct {
	Model    string `json:"model"`
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

// ChatModel Eino ChatModel 组件
type ChatModel struct {
	baseURL string
}

// NewChatModel 创建 ChatModel 实例
func NewChatModel() *ChatModel {
	return &ChatModel{
		baseURL: "http://192.168.1.11:11434/api/generate", // Ollama API 地址
	}
}

// Generate 使用 AI 模型生成响应
func (c *ChatModel) Generate(model string, prompt string) (string, error) {
	// 构建请求结构
	req := OllamaRequest{
		Model:  model,
		Prompt: prompt,
		Stream: false,
	}

	// 转换为 JSON
	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("marshal request failed: %w", err)
	}

	// 发送请求
	resp, err := http.Post(c.baseURL, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("call AI API failed: %w", err)
	}
	defer resp.Body.Close()

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("AI API returned status %d", resp.StatusCode)
	}

	// 解析响应
	var ollamaResp OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", fmt.Errorf("decode response failed: %w", err)
	}

	// 检查响应是否有效
	if ollamaResp.Response == "" {
		return "", fmt.Errorf("AI returned empty response")
	}

	return ollamaResp.Response, nil
}
