package service

import (
	"aiagent-tools/internal/config"
	"aiagent-tools/pkg/logger"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type AIService struct {
	config *config.Config
}

type TalentSpotterRequest struct {
	Model          string `json:"model"`
	Message        string `json:"message"`
	ConversationID string `json:"conversation_id,omitempty"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type TalentSpotterResponse struct {
	Message string `json:"message"`
}

func NewAIService(cfg *config.Config) *AIService {
	return &AIService{config: cfg}
}

func (s *AIService) NaturalLanguageToJSON(naturalLanguage, expectedSchema, model string) (interface{}, error) {
	// 构建提示词
	prompt := "Convert the following natural language to JSON format:\n\n"
	prompt += naturalLanguage

	if expectedSchema != "" {
		prompt += "\n\nExpected schema:\n"
		prompt += expectedSchema
	}

	// 构建请求
	// 如果没有指定模型，使用默认模型
	if model == "" {
		model = "qwen3.5:0.8b"
	}
	req := TalentSpotterRequest{
		Model:   model,
		Message: prompt,
	}

	// 发送请求
	data, err := json.Marshal(req)
	if err != nil {
		logger.Error("Failed to marshal TalentSpotter request: %v", err)
		return nil, err
	}

	// 压缩请求内容
	var buf bytes.Buffer
	gzipWriter := gzip.NewWriter(&buf)
	if _, err := gzipWriter.Write(data); err != nil {
		logger.Error("Failed to compress request: %v", err)
		return nil, err
	}
	if err := gzipWriter.Close(); err != nil {
		logger.Error("Failed to close gzip writer: %v", err)
		return nil, err
	}

	// 创建HTTP客户端，设置10分钟超时
	client := &http.Client{
		Timeout: 10 * time.Minute,
	}
	httpReq, err := http.NewRequest("POST", s.config.Services.TalentSpotterServiceURL+"/ha/v1/ai/v2/chat-without-session", &buf)
	if err != nil {
		logger.Error("Failed to create HTTP request: %v", err)
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Content-Encoding", "gzip")

	resp, err := client.Do(httpReq)
	if err != nil {
		logger.Error("Failed to send TalentSpotter request: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	// 解析响应
	var talentSpotterResp TalentSpotterResponse
	if err := json.NewDecoder(resp.Body).Decode(&talentSpotterResp); err != nil {
		logger.Error("Failed to decode TalentSpotter response: %v", err)
		return nil, err
	}

	// 提取纯JSON内容，去掉Markdown代码块标记
	jsonContent := talentSpotterResp.Message
	// 去掉开头的```json
	jsonContent = strings.TrimPrefix(jsonContent, "```json")
	// 去掉结尾的```
	jsonContent = strings.TrimSuffix(jsonContent, "```")
	// 去除首尾空白字符
	jsonContent = strings.TrimSpace(jsonContent)

	// 解析JSON
	var result interface{}
	if err := json.Unmarshal([]byte(jsonContent), &result); err != nil {
		logger.Error("Failed to unmarshal JSON response: %v", err)
		return nil, err
	}

	return result, nil
}
