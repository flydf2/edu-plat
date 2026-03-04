package ai

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/cloudwego/eino-ext/components/model/ollama"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// ChatModel Eino ChatModel 组件
type ChatModel struct {
	chatModels   []*ollama.ChatModel
	baseURLs     []string
	requestCount int // 请求计数，用于每10次随机使用一次 minimax-m2.5:cloud
}

// NewChatModel 创建 ChatModel 实例
func NewChatModel() *ChatModel {
	// 初始化随机种子
	rand.Seed(time.Now().UnixNano())

	// 创建多个 Ollama 模型实例（主服务和备用服务）
	var chatModels []*ollama.ChatModel
	baseURLs := []string{
		"http://192.168.1.11:11434", // 主服务
		"http://127.0.0.1:11434",    // 备用服务
	}

	ctx := context.Background()
	for _, baseURL := range baseURLs {
		chatModel, err := ollama.NewChatModel(ctx, &ollama.ChatModelConfig{
			BaseURL: baseURL,
		})
		if err != nil {
			fmt.Printf("Warning: failed to create Ollama chat model for %s: %v\n", baseURL, err)
			continue
		}
		chatModels = append(chatModels, chatModel)
	}

	return &ChatModel{
		chatModels:   chatModels,
		baseURLs:     baseURLs,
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

// Generate 使用 AI 模型生成响应
func (c *ChatModel) Generate(modelName string, prompt string) (string, string, error) {
	// 如果没有指定模型，使用随机模型
	if modelName == "" || modelName == "llama2" {
		modelName = c.GetRandomModel()
	}

	// 尝试使用所有可用的 ChatModel 实例
	var lastErr error
	var usedServer string

	ctx := context.Background()
	for i, chatModel := range c.chatModels {
		// 生成响应
		resp, err := chatModel.Generate(ctx, []*schema.Message{
			{
				Role:    schema.User,
				Content: prompt,
			},
		}, model.WithModel(modelName))

		if err == nil && resp != nil && resp.Content != "" {
			// 记录使用的服务器地址
			usedServer = c.baseURLs[i]
			return resp.Content, usedServer, nil
		}

		lastErr = err
		// 打印切换日志
		fmt.Printf("Ollama server %s failed: %v, switching to next server\n", c.baseURLs[i], err)
	}

	if lastErr != nil {
		return "", "", fmt.Errorf("all ollama servers failed: %w", lastErr)
	}

	return "", "", fmt.Errorf("no ollama servers available")
}
