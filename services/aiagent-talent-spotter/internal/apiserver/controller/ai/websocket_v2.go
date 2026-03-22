package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/hertz/pkg/app"
	aiModel "github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver/model/ai"
	aiService "github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver/service/ai"
	"github.com/hertz-contrib/websocket"
)

// WebSocketV2Controller WebSocket v2 控制器
type WebSocketV2Controller struct {
	agentService *aiService.AgentV2Service
	upgrader     websocket.HertzUpgrader
}

// NewWebSocketV2Controller 创建 WebSocket v2 控制器实例
func NewWebSocketV2Controller() *WebSocketV2Controller {
	return &WebSocketV2Controller{
		agentService: aiService.NewAgentV2Service(),
		upgrader: websocket.HertzUpgrader{
			CheckOrigin: func(c *app.RequestContext) bool {
				return true // 允许所有来源的 WebSocket 连接
			},
		},
	}
}

// WebSocketV2Message WebSocket v2 消息结构
type WebSocketV2Message struct {
	Type        string `json:"type"`         // 消息类型: "chat", "error", "session"
	SessionID   string `json:"session_id"`   // 会话ID
	MessageType string `json:"message_type"` // 消息类型
	Message     string `json:"message"`      // 消息内容
	Model       string `json:"model"`        // AI模型
	Stream      bool   `json:"stream"`       // 是否启用流式输出
}

// WebSocketV2 处理 WebSocket v2 连接
func (c *WebSocketV2Controller) WebSocketV2(ctx context.Context, req *app.RequestContext) {
	// 升级 HTTP 连接为 WebSocket 连接
	err := c.upgrader.Upgrade(req, func(conn *websocket.Conn) {
		defer conn.Close()

		// 处理 WebSocket 消息
		for {
			// 读取消息
			messageType, message, err := conn.ReadMessage()
			if err != nil {
				fmt.Printf("WebSocket read error: %v\n", err)
				break
			}

			// 解析消息
			var wsMsg WebSocketV2Message
			if err := json.Unmarshal(message, &wsMsg); err != nil {
				// 发送错误消息
				errorMsg := WebSocketV2Message{
					Type:        "error",
					MessageType: "invalid",
					Message:     "Invalid message format",
				}
				errorMsgBytes, _ := json.Marshal(errorMsg)
				conn.WriteMessage(messageType, errorMsgBytes)
				continue
			}

			// 处理不同类型的消息
			switch wsMsg.Type {
			case "session":
				// 创建新会话
				sessionID, err := c.agentService.CreateSession()
				if err != nil {
					// 发送错误消息
					errorMsg := WebSocketV2Message{
						Type:    "error",
						Message: "Failed to create session",
					}
					errorMsgBytes, _ := json.Marshal(errorMsg)
					conn.WriteMessage(messageType, errorMsgBytes)
					continue
				}
				// 发送会话ID
				sessionMsg := WebSocketV2Message{
					Type:      "session",
					SessionID: sessionID,
					Message:   "Session created",
				}
				sessionMsgBytes, _ := json.Marshal(sessionMsg)
				conn.WriteMessage(messageType, sessionMsgBytes)

			case "chat":
				// 检查会话ID
				if wsMsg.SessionID == "" {
					errorMsg := WebSocketV2Message{
						Type:    "error",
						Message: "Session ID is required",
					}
					errorMsgBytes, _ := json.Marshal(errorMsg)
					conn.WriteMessage(messageType, errorMsgBytes)
					continue
				}

				// 构建 AI 请求
				agentReq := &aiModel.AgentV2Request{
					SessionID: wsMsg.SessionID,
					Message:   wsMsg.Message,
					Model:     wsMsg.Model,
				}

				// 检查是否启用流式输出
				if wsMsg.Stream {
					// 流式输出模式
					fmt.Printf("WebSocket: Processing streaming request for session %s with message: %s\n", wsMsg.SessionID, wsMsg.Message)
					_, err := c.agentService.Stream(agentReq, func(msgType string, chunk string) {
						// 发送流式数据
						fmt.Printf("WebSocket: Sending chunk for session %s: %s\n", wsMsg.SessionID, msgType+":"+chunk)
						streamMsg := WebSocketV2Message{
							Type:        "chat",
							SessionID:   wsMsg.SessionID,
							MessageType: msgType,
							Message:     chunk,
							Model:       wsMsg.Model,
							Stream:      true,
						}
						streamMsgBytes, _ := json.Marshal(streamMsg)
						conn.WriteMessage(messageType, streamMsgBytes)
					})

					if err != nil {
						fmt.Printf("WebSocket: Error processing streaming request: %v\n", err)
						errorMsg := WebSocketV2Message{
							Type:      "error",
							SessionID: wsMsg.SessionID,
							Message:   "Failed to process message: " + err.Error(),
						}
						errorMsgBytes, _ := json.Marshal(errorMsg)
						conn.WriteMessage(messageType, errorMsgBytes)
						continue
					}

					// 发送完成消息
					fmt.Printf("WebSocket: Streaming completed for session %s\n", wsMsg.SessionID)
					completeMsg := WebSocketV2Message{
						Type:      "chat",
						SessionID: wsMsg.SessionID,
						Message:   "",
						Model:     wsMsg.Model,
						Stream:    false,
					}
					completeMsgBytes, _ := json.Marshal(completeMsg)
					conn.WriteMessage(messageType, completeMsgBytes)
				} else {
					// 非流式输出模式
					fmt.Printf("WebSocket: Processing non-streaming request for session %s with message: %s\n", wsMsg.SessionID, wsMsg.Message)
					response, err := c.agentService.Chat(agentReq)
					if err != nil {
						fmt.Printf("WebSocket: Error processing non-streaming request: %v\n", err)
						errorMsg := WebSocketV2Message{
							Type:      "error",
							SessionID: wsMsg.SessionID,
							Message:   "Failed to process message: " + err.Error(),
						}
						errorMsgBytes, _ := json.Marshal(errorMsg)
						conn.WriteMessage(messageType, errorMsgBytes)
						continue
					}

					// 发送 AI 响应
					fmt.Printf("WebSocket: Sending non-streaming response for session %s\n", wsMsg.SessionID)
					chatMsg := WebSocketV2Message{
						Type:      "chat",
						SessionID: response.SessionID,
						Message:   response.Message,
						Model:     response.Model,
						Stream:    false,
					}
					chatMsgBytes, _ := json.Marshal(chatMsg)
					conn.WriteMessage(messageType, chatMsgBytes)
				}

			default:
				errorMsg := WebSocketV2Message{
					Type:    "error",
					Message: "Unknown message type",
				}
				errorMsgBytes, _ := json.Marshal(errorMsg)
				conn.WriteMessage(messageType, errorMsgBytes)
			}
		}
	})
	if err != nil {
		fmt.Printf("WebSocket upgrade failed: %v\n", err)
		return
	}
}
