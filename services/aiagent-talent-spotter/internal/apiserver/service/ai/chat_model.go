package ai

import (
	"context"
	"fmt"
	"math/rand"
	"net"
	"strings"
	"time"

	"encoding/json"

	"github.com/cloudwego/eino-ext/components/model/ollama"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver/dao"
	"github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/pkg/config"
)

// ChatModel Eino ChatModel 组件
type ChatModel struct {
	chatModels    []*ollama.ChatModel
	servers       []string
	models        []string
	specialModels []string
	requestCount  int // 请求计数，用于每10次随机使用一次 minimax-m2.5:cloud
}

// getOllamaConfig 从数据库或配置文件中获取Ollama配置
func getOllamaConfig() ([]string, []string, []string) {
	// 1. 尝试从数据库中读取配置
	configDAO := dao.NewConfigDAO()
	servers, models, specialModels := configDAO.GetOllamaConfig()
	if servers != nil && models != nil && specialModels != nil {
		return servers, models, specialModels
	}

	// 2. 从配置文件中读取配置
	return config.Config.Ollama.Servers, config.Config.Ollama.Models, config.Config.Ollama.SpecialModels
}

// NewChatModel 创建 ChatModel 实例
func NewChatModel() *ChatModel {
	// 初始化随机种子
	rand.Seed(time.Now().UnixNano())

	// 从数据库或配置文件中获取Ollama配置
	servers, models, specialModels := getOllamaConfig()

	// 创建多个 Ollama 模型实例（主服务和备用服务）
	var chatModels []*ollama.ChatModel

	ctx := context.Background()
	for _, server := range servers {
		// 先检查IP端口是否可用
		if !checkPortAvailable(server) {
			fmt.Printf("Warning: Ollama server %s is not available, skipping\n", server)
			continue
		}

		chatModel, err := ollama.NewChatModel(ctx, &ollama.ChatModelConfig{
			BaseURL: server,
		})
		if err != nil {
			fmt.Printf("Warning: failed to create Ollama chat model for %s: %v\n", server, err)
			continue
		}
		chatModels = append(chatModels, chatModel)
	}

	return &ChatModel{
		chatModels:    chatModels,
		servers:       servers,
		models:        models,
		specialModels: specialModels,
		requestCount:  0,
	}
}

// GetRandomModel 获取随机模型
func (c *ChatModel) GetRandomModel() string {
	c.requestCount++

	// 每10次请求随机使用一次特殊模型
	if c.requestCount%10 == 0 && len(c.specialModels) > 0 {
		return c.specialModels[rand.Intn(len(c.specialModels))]
	}

	// 随机选择其他模型
	if len(c.models) > 0 {
		return c.models[rand.Intn(len(c.models))]
	}

	//  fallback 模型
	return "qwen3.5:2b"
}

// escapeJSON 对 JSON 字符串进行转义处理
func escapeJSON(s string) string {
	replacer := strings.NewReplacer(
		"\\", "\\\\",
		"\"", "\\\"",
		"\n", "\\n",
		"\r", "\\r",
		"\t", "\\t",
		"\b", "\\b",
		"\f", "\\f",
	)
	return replacer.Replace(s)
}

// processResponse 处理 AI 响应内容，删除收尾的 ``` 字符串并增加纠错能力
func processResponse(content string) string {
	// 去除首尾空白字符
	content = strings.TrimSpace(content)

	// 删除开头的 ``` 字符串
	if strings.HasPrefix(content, "```") {
		content = strings.TrimPrefix(content, "```")
		// 处理可能的语言标识，如 ```json
		content = strings.TrimSpace(content)
	}

	// 删除结尾的 ``` 字符串
	if strings.HasSuffix(content, "```") {
		content = strings.TrimSuffix(content, "```")
		content = strings.TrimSpace(content)
	}

	return content
}

// r/ checkPortAvailable 检查IP端口是否可用
func checkPortAvailable(baseURL string) bool {
	// 从baseURL中提取主机和端口
	host := ""
	port := ""

	// 简单的解析，假设格式为 http://host:port 或 https://host:port
	if len(baseURL) > 7 {
		// 去掉协议部分
		urlWithoutProtocol := baseURL
		if baseURL[:7] == "http://" {
			urlWithoutProtocol = baseURL[7:]
		} else if baseURL[:8] == "https://" {
			urlWithoutProtocol = baseURL[8:]
		}

		// 提取主机和端口
		for i, char := range urlWithoutProtocol {
			if char == '/' {
				host = urlWithoutProtocol[:i]
				break
			}
		}
		if host == "" {
			host = urlWithoutProtocol
		}

		// 分离主机和端口
		for i, char := range host {
			if char == ':' {
				port = host[i+1:]
				host = host[:i]
				break
			}
		}
	}

	// 如果没有找到端口，使用默认端口11434
	if port == "" {
		port = "11434"
	}

	// 检查端口是否可用
	address := fmt.Sprintf("%s:%s", host, port)
	conn, err := net.DialTimeout("tcp", address, 5*time.Second)
	if err != nil {
		fmt.Printf("Port check failed for %s: %v\n", address, err)
		return false
	}
	conn.Close()
	fmt.Printf("Port check passed for %s\n", address)
	return true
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

	// 检查chatModels是否为空
	if len(c.chatModels) == 0 {
		fmt.Printf("Warning: no chat models available, chatModels length: %d\n", len(c.chatModels))
		return "", "", fmt.Errorf("no chat models initialized")
	}

	ctx := context.Background()
	for i, chatModel := range c.chatModels {
		// 打印当前尝试的服务器和模型
		fmt.Printf("Trying Ollama server %s with model %s\n", c.servers[i], modelName)

		// 设置超时时间为10分钟
		timeoutCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()

		// 生成响应
		input := []*schema.Message{
			{
				Role:    schema.System,
				Content: "你是一个简练的助手。请直接给出结论，不要进行复杂的推理或长篇大论的思考。",
			},
			{
				Role:    schema.User,
				Content: prompt,
			},
		}

		// 打印 curl 请求格式
		fmt.Printf("=== Curl Request ===\n")
		fmt.Printf("curl -X POST %s/api/chat \\n", c.servers[i])
		fmt.Printf("  -H \"Content-Type: application/json\" \\n")
		jsonBytes, _ := json.Marshal(input)
		fmt.Printf("  -d '{\"model\":\"%s\",\"messages\":%s}'\n", modelName, string(jsonBytes))
		fmt.Printf("====================\n")

		resp, err := chatModel.Generate(timeoutCtx, input, model.WithModel(modelName))
		fmt.Printf("=== Response ===\n")
		fmt.Printf("%+v\n", resp.Content)
		fmt.Printf("====================\n")

		// 处理响应内容
		resp.Content = processResponse(resp.Content)
		fmt.Printf("Processed Content: %s\n", resp.Content)

		// 打印响应和错误信息
		if err != nil {
			fmt.Printf("Error from server %s: %v\n", c.servers[i], err)
		} else if resp == nil {
			fmt.Printf("Server %s returned nil response\n", c.servers[i])
		} else if resp.Content == "" {
			fmt.Printf("Server %s returned empty content\n", c.servers[i])
		} else {
			// 记录使用的服务器地址
			usedServer = c.servers[i]
			fmt.Printf("Successfully got response from server %s\n", c.servers[i])
			return resp.Content, usedServer, nil
		}

		lastErr = err
		// 打印切换日志
		fmt.Printf("Ollama server %s failed: %v, switching to next server\n", c.servers[i], err)
	}

	if lastErr != nil {
		return "", "", fmt.Errorf("all ollama servers failed: %w", lastErr)
	}

	return "", "", fmt.Errorf("no ollama servers available")
}

// Stream 使用 AI 模型生成流式响应
func (c *ChatModel) Stream(modelName string, prompt string, callback func(msgType string, content string)) (string, error) {
	// 如果没有指定模型，使用随机模型
	if modelName == "" || modelName == "llama2" {
		modelName = c.GetRandomModel()
	}

	// 尝试使用所有可用的 ChatModel 实例
	var lastErr error
	var usedServer string

	ctx := context.Background()
	for i, chatModel := range c.chatModels {
		// 设置超时时间为10分钟
		timeoutCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()

		// 打印请求内容
		fmt.Printf("=== AI Stream Request ===\n")
		fmt.Printf("Model: %s\n", modelName)
		fmt.Printf("System Prompt: 你是一个简练的助手。请直接给出结论，不要进行复杂的推理或长篇大论的思考。\n")
		fmt.Printf("User Prompt: %s\n", prompt)
		fmt.Printf("=========================\n")

		// 打印 curl 请求格式
		fmt.Printf("=== Curl Stream Request ===\n")
		fmt.Printf("curl -X POST %s/api/chat \\n", c.servers[i])
		fmt.Printf("  -H \"Content-Type: application/json\" \\n")
		fmt.Printf("  -d '{\"model\":\"%s\",\"messages\":[{\"role\":\"system\",\"content\":\"你是一个简练的助手。请直接给出结论，不要进行复杂的推理或长篇大论的思考。\"},{\"role\":\"user\",\"content\":\"%s\"}],\"stream\":true}'\n", escapeJSON(modelName), escapeJSON(prompt))
		fmt.Printf("=============================\n")

		// 生成流式响应
		stream, err := chatModel.Stream(timeoutCtx, []*schema.Message{
			{
				Role:    schema.System,
				Content: "你是一个简练的助手。请直接给出结论，不要进行复杂的推理或长篇大论的思考。",
			},
			{
				Role:    schema.User,
				Content: prompt,
			},
		}, model.WithModel(modelName))

		if err != nil {
			lastErr = err
			// 打印切换日志
			fmt.Printf("Ollama server %s failed: %v, switching to next server\n", c.servers[i], err)
			continue
		}

		// 读取流式响应
		var fullResponse string
		var reasoningBuffer string
		var contentBuffer string
		const bufferLimit = 180

		for {
			msg, err := stream.Recv()
			if err != nil {
				fmt.Printf("ChatModel: Stream.Recv error: %v\n", err)
				break
			}
			fmt.Printf("ChatModel: Received message: %+v\n", msg)
			if msg != nil {

				// 1. 提取思考过程 (Reasoning)
				// 很多新模型（如 DeepSeek）会将思考内容放在这个独立字段
				if msg.ReasoningContent != "" {
					reasoningBuffer += msg.ReasoningContent
					// 当缓冲区超过 80 个字符时输出
					if len(reasoningBuffer) >= bufferLimit {
						// 如果是前端展示，可以加上特殊的 UI 样式
						fmt.Printf("正在思考: %s\n", reasoningBuffer)
						callback("REASONING", reasoningBuffer)
						reasoningBuffer = ""
					}
				}

				// 2. 提取正式回答 (Content)
				if msg.Content != "" {
					// 确保最后一次内容的输出（不足 80 个字符）
					if reasoningBuffer != "" {
						fmt.Printf("正在思考: %s\n", reasoningBuffer)
						callback("REASONING", reasoningBuffer)
					}

					contentBuffer += msg.Content
					fullResponse += msg.Content
					// 当缓冲区超过 80 个字符时输出
					if len(contentBuffer) >= bufferLimit {
						fmt.Printf("生成内容: %s\n", contentBuffer)
						callback("CONTENT", contentBuffer)
						contentBuffer = ""
					}
				}
			}
		}

		if contentBuffer != "" {
			fmt.Printf("生成内容: %s\n", contentBuffer)
			callback("CONTENT", contentBuffer)
		}

		fmt.Printf("ChatModel: Full response length: %d, content: %s\n", len(fullResponse), fullResponse)
		if fullResponse != "" {
			// 记录使用的服务器地址
			usedServer = c.servers[i]
			return usedServer, nil
		}
	}

	if lastErr != nil {
		return "", fmt.Errorf("all ollama servers failed: %w", lastErr)
	}

	return "", fmt.Errorf("no ollama servers available")
}
