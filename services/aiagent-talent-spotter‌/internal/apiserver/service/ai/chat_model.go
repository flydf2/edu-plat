package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"time"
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
	baseURLs      []string
	currentServer string // 当前使用的服务器地址
	requestCount  int    // 请求计数，用于每10次随机使用一次 minimax-m2.5:cloud
}

// NewChatModel 创建 ChatModel 实例
func NewChatModel() *ChatModel {
	// 初始化随机种子
	rand.Seed(time.Now().UnixNano())

	return &ChatModel{
		baseURLs: []string{
			"http://192.168.1.11:11434/api/generate", // 主服务
			"http://127.0.0.1:11434/api/generate",    // 备用服务
		},
		requestCount: 0,
	}
}

// GetRandomModel 获取随机模型
func (c *ChatModel) GetRandomModel() string {
	c.requestCount++

	// 每10次请求随机使用一次 minimax-m2.5:cloud
	if c.requestCount%10 == 0 {
		return "minimax-m2.5:cloud"
	}

	// 随机选择其他模型
	models := []string{
		"Hituzip/gemma3-tools:4b",
		"gemma3:latest",
		"llama3.2:latest",
	}

	return models[rand.Intn(len(models))]
}

// isServerAvailable 检查服务器是否可用
func (c *ChatModel) isServerAvailable(serverURL string) bool {
	// 解析 URL 以获取主机和端口
	parsedURL, err := url.Parse(serverURL)
	if err != nil {
		return false
	}

	host := parsedURL.Host

	// 设置连接超时为 2 秒
	conn, err := net.DialTimeout("tcp", host, 2*time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// Generate 使用 AI 模型生成响应
func (c *ChatModel) Generate(model string, prompt string) (string, string, error) {
	// 如果没有指定模型，使用随机模型
	if model == "" || model == "llama2" {
		model = c.GetRandomModel()
	}

	// 构建请求结构
	req := OllamaRequest{
		Model:  model,
		Prompt: prompt,
		Stream: false,
	}

	// 转换为 JSON
	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", "", fmt.Errorf("marshal request failed: %w", err)
	}

	// 尝试调用所有 Ollama 服务，失败时切换到备用服务
	var resp *http.Response
	var lastErr error
	var usedServer string

	for _, baseURL := range c.baseURLs {
		// 先检查服务器是否可用
		if !c.isServerAvailable(baseURL) {
			fmt.Printf("Ollama server %s is not available, switching to next server\n", baseURL)
			continue
		}

		// 服务器可用，尝试发送请求
		resp, err = http.Post(baseURL, "application/json", bytes.NewBuffer(reqBody))
		if err == nil && resp.StatusCode == http.StatusOK {
			usedServer = baseURL
			c.currentServer = baseURL
			break
		}
		lastErr = err
		if resp != nil {
			resp.Body.Close()
		}
		// 打印切换日志
		fmt.Printf("Ollama server %s failed: %v, switching to next server\n", baseURL, err)
	}

	if resp == nil {
		return "", "", fmt.Errorf("all ollama servers failed: %w", lastErr)
	}
	defer resp.Body.Close()

	// 解析响应
	var ollamaResp OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", "", fmt.Errorf("decode response failed: %w", err)
	}

	// 检查响应是否有效
	if ollamaResp.Response == "" {
		return "", "", fmt.Errorf("AI returned empty response")
	}

	return ollamaResp.Response, usedServer, nil
}
