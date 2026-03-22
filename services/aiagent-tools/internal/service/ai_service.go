package service

import (
	"github.com/flydf2/edu-plat/services/aiagent-tools/internal/config"
	"github.com/flydf2/edu-plat/services/aiagent-tools/pkg/logger"
	"bytes"
	"encoding/json"
	"fmt"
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
	// 去除多个连续空白字符为一个
	prompt += strings.Join(strings.Fields(naturalLanguage), " ")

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

	// 创建HTTP客户端，设置10分钟超时
	client := &http.Client{
		Timeout: 10 * time.Minute,
	}
	httpReq, err := http.NewRequest("POST", s.config.Services.TalentSpotterServiceURL+"/ha/v1/ai/v2/chat-without-session", bytes.NewBuffer(data))
	if err != nil {
		logger.Error("Failed to create HTTP request: %v", err)
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")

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
	// 去掉开头的```json 或 ```
	jsonContent = strings.TrimPrefix(jsonContent, "```json")
	jsonContent = strings.TrimPrefix(jsonContent, "```")
	// 去掉开头的"json"字符串（如果存在）
	jsonContent = strings.TrimPrefix(jsonContent, "json")
	// 去除首尾空白字符
	jsonContent = strings.TrimSpace(jsonContent)
	// 去掉结尾的```
	jsonContent = strings.TrimSuffix(jsonContent, "```")
	// 再次去除首尾空白字符
	jsonContent = strings.TrimSpace(jsonContent)

	// 打印返回的JSON内容，以便调试
	logger.Info("AI service returned JSON content: %s", jsonContent)

	// 解析JSON
	var result interface{}
	if err := json.Unmarshal([]byte(jsonContent), &result); err != nil {
		logger.Error("Failed to unmarshal JSON response: %v", err)
		return nil, err
	}

	// 确保taskRequirements和teachingApproach字段是字符串类型
	if resultMap, ok := result.(map[string]interface{}); ok {
		// 处理taskRequirements字段
		if taskReq, ok := resultMap["taskRequirements"]; ok {
			if _, ok := taskReq.(string); !ok {
				// 如果是map类型，尝试获取其值
				if taskReqMap, ok := taskReq.(map[string]interface{}); ok {
					// 尝试获取第一个值作为字符串
					for _, v := range taskReqMap {
						if strValue, ok := v.(string); ok {
							resultMap["taskRequirements"] = strValue
							break
						}
					}
				} else {
					// 其他类型，转换为字符串
					resultMap["taskRequirements"] = fmt.Sprintf("%v", taskReq)
				}
			}
		}
		// 处理teachingApproach字段
		if teachApp, ok := resultMap["teachingApproach"]; ok {
			if _, ok := teachApp.(string); !ok {
				// 如果是map类型，尝试获取其值
				if teachAppMap, ok := teachApp.(map[string]interface{}); ok {
					// 尝试获取第一个值作为字符串
					for _, v := range teachAppMap {
						if strValue, ok := v.(string); ok {
							resultMap["teachingApproach"] = strValue
							break
						}
					}
				} else {
					// 其他类型，转换为字符串
					resultMap["teachingApproach"] = fmt.Sprintf("%v", teachApp)
				}
			}
		}
	}

	// 适配处理：确保返回的JSON结构符合预期
	// 处理可能的类型转换问题
	if resultMap, ok := result.(map[string]interface{}); ok {
		// 遍历所有字段，确保字符串类型字段都是字符串
		for key, value := range resultMap {
			// 检查是否是对象类型，如果是，转换为字符串
			if _, isObject := value.(map[string]interface{}); isObject {
				// 将对象转换为JSON字符串
				if objJSON, err := json.Marshal(value); err == nil {
					resultMap[key] = string(objJSON)
				}
			}
			// 检查是否是数组类型，如果是，转换为字符串
			if _, isArray := value.([]interface{}); isArray {
				// 将数组转换为JSON字符串
				if arrJSON, err := json.Marshal(value); err == nil {
					resultMap[key] = string(arrJSON)
				}
			}
		}
	}

	return result, nil
}
