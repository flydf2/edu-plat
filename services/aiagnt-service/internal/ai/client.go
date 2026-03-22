package ai

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/flydf2/edu-plat/services/aiagnt-service/internal/config"
)

// AIClient AI客户端接口
type AIClient interface {
	GenerateCourseInfo(prompt string) (string, error)
}

// OpenAIClient OpenAI客户端实现
type OpenAIClient struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// NewOpenAIClient 创建新的OpenAI客户端
func NewOpenAIClient(cfg *config.Config) *OpenAIClient {
	return &OpenAIClient{
		apiKey:  cfg.OpenAIAPIKey,
		baseURL: "https://api.openai.com/v1",
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// OllamaClient Ollama客户端实现
type OllamaClient struct {
	baseURL string
	model   string
	client  *http.Client
}

// NewOllamaClient 创建新的Ollama客户端
func NewOllamaClient(cfg *config.Config) *OllamaClient {
	return &OllamaClient{
		baseURL: cfg.OllamaBaseURL,
		model:   cfg.OllamaModel,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// NewAIClient 根据配置创建AI客户端
func NewAIClient(cfg *config.Config) AIClient {
	if cfg.UseOllama {
		log.Println("Using Ollama AI client with model:", cfg.OllamaModel)
		return NewOllamaClient(cfg)
	} else {
		log.Println("Using OpenAI AI client")
		return NewOpenAIClient(cfg)
	}
}

// ChatRequest OpenAI聊天请求结构
type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens"`
	Temperature float64   `json:"temperature"`
}

// Message 消息结构
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatResponse OpenAI聊天响应结构
type ChatResponse struct {
	Choices []Choice `json:"choices"`
}

// Choice 选择结构
type Choice struct {
	Message Message `json:"message"`
}

// OllamaChatRequest Ollama聊天请求结构
type OllamaChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

// OllamaChatResponse Ollama聊天响应结构
type OllamaChatResponse struct {
	Message Message `json:"message"`
}

// GenerateCourseInfo 生成课程信息（OpenAI实现）
func (c *OpenAIClient) GenerateCourseInfo(prompt string) (string, error) {
	// 构建请求体
	request := ChatRequest{
		Model: "gpt-3.5-turbo",
		Messages: []Message{
			{
				Role:    "system",
				Content: "你是一个专业的课程内容生成器，能够根据给定的主题生成完整的课程信息，包括课程标题、描述、详情、价格评估、章节和课时信息等。",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
		MaxTokens:   4000,
		Temperature: 0.7,
	}

	// 序列化请求体
	requestBody, err := json.Marshal(request)
	if err != nil {
		log.Printf("Error marshaling request: %v\n", err)
		return "", err
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", c.baseURL+"/chat/completions", bytes.NewBuffer(requestBody))
	if err != nil {
		log.Printf("Error creating request: %v\n", err)
		return "", err
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	// 发送请求
	resp, err := c.client.Do(req)
	if err != nil {
		log.Printf("Error sending request: %v\n", err)
		return "", err
	}
	defer resp.Body.Close()

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		log.Printf("Error response from OpenAI: status code %d\n", resp.StatusCode)
		return "", err
	}

	// 解析响应
	var response ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		log.Printf("Error decoding response: %v\n", err)
		return "", err
	}

	// 提取生成的内容
	if len(response.Choices) == 0 {
		log.Println("No choices in response")
		return "", nil
	}

	return response.Choices[0].Message.Content, nil
}

// GenerateCourseInfo 生成课程信息（Ollama实现）
func (c *OllamaClient) GenerateCourseInfo(prompt string) (string, error) {
	// 构建请求体
	request := OllamaChatRequest{
		Model: c.model,
		Messages: []Message{
			{
				Role:    "system",
				Content: "你是一个专业的课程内容生成器，能够根据给定的主题生成完整的课程信息，包括课程标题、描述、详情、价格评估、章节和课时信息等。",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Stream: false,
	}

	// 序列化请求体
	requestBody, err := json.Marshal(request)
	if err != nil {
		log.Printf("Error marshaling request: %v\n", err)
		return "", err
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", c.baseURL+"/chat", bytes.NewBuffer(requestBody))
	if err != nil {
		log.Printf("Error creating request: %v\n", err)
		return "", err
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := c.client.Do(req)
	if err != nil {
		log.Printf("Error sending request: %v\n", err)
		return "", err
	}
	defer resp.Body.Close()

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		log.Printf("Error response from Ollama: status code %d\n", resp.StatusCode)
		return "", err
	}

	// 解析响应
	var response OllamaChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		log.Printf("Error decoding response: %v\n", err)
		return "", err
	}

	// 提取生成的内容
	if response.Message.Content == "" {
		log.Println("Empty content in response")
		return "", nil
	}

	return response.Message.Content, nil
}
