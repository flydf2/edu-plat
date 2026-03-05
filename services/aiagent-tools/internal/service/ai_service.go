package service

import (
	"bytes"
	"encoding/json"
	"net/http"
	"aiagent-tools/internal/config"
	"aiagent-tools/pkg/logger"
)

type AIService struct {
	config *config.Config
}

type OpenAIRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	ResponseFormat struct {
		Type string `json:"type"`
	} `json:"response_format"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func NewAIService(cfg *config.Config) *AIService {
	return &AIService{config: cfg}
}

func (s *AIService) NaturalLanguageToJSON(naturalLanguage, expectedSchema string) (interface{}, error) {
	// 构建提示词
	prompt := "Convert the following natural language to JSON format:\n\n"
	prompt += naturalLanguage
	
	if expectedSchema != "" {
		prompt += "\n\nExpected schema:\n"
		prompt += expectedSchema
	}

	// 构建请求
	req := OpenAIRequest{
		Model: "gpt-3.5-turbo",
		Messages: []Message{
			{Role: "system", Content: "You are a helpful assistant that converts natural language to JSON."},
			{Role: "user", Content: prompt},
		},
	}
	req.ResponseFormat.Type = "json_object"

	// 发送请求
	data, err := json.Marshal(req)
	if err != nil {
		logger.Error("Failed to marshal OpenAI request: %v", err)
		return nil, err
	}

	client := &http.Client{}
	httpReq, err := http.NewRequest("POST", s.config.AI.BaseURL+"/chat/completions", bytes.NewBuffer(data))
	if err != nil {
		logger.Error("Failed to create HTTP request: %v", err)
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+s.config.AI.APIKey)

	resp, err := client.Do(httpReq)
	if err != nil {
		logger.Error("Failed to send OpenAI request: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	// 解析响应
	var openAIResp OpenAIResponse
	if err := json.NewDecoder(resp.Body).Decode(&openAIResp); err != nil {
		logger.Error("Failed to decode OpenAI response: %v", err)
		return nil, err
	}

	// 提取JSON内容
	if len(openAIResp.Choices) == 0 {
		logger.Error("No choices in OpenAI response")
		return nil, nil
	}

	// 解析JSON
	var result interface{}
	if err := json.Unmarshal([]byte(openAIResp.Choices[0].Message.Content), &result); err != nil {
		logger.Error("Failed to unmarshal JSON response: %v", err)
		return nil, err
	}

	return result, nil
}
