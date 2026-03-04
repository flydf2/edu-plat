package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/ai"
	aiService "github.com/gjing1st/hertz-admin/internal/apiserver/service/ai"
	"github.com/hertz-contrib/websocket"
)

// WebSocketController WebSocket控制器
type WebSocketController struct {
	agentService *aiService.AgentService
	upgrader     websocket.HertzUpgrader
}

// NewWebSocketController 创建WebSocket控制器实例
func NewWebSocketController() *WebSocketController {
	return &WebSocketController{
		agentService: aiService.NewAgentService(),
		upgrader: websocket.HertzUpgrader{
			CheckOrigin: func(c *app.RequestContext) bool {
				return true // 允许所有来源的WebSocket连接
			},
		},
	}
}

// WebSocketMessage WebSocket消息结构
type WebSocketMessage struct {
	Type      string `json:"type"`      // 消息类型: "chat", "error", "session"
	SessionID string `json:"session_id"` // 会话ID
	Message   string `json:"message"`    // 消息内容
	Model     string `json:"model"`      // AI模型
}

// WebSocket 处理WebSocket连接
func (c *WebSocketController) WebSocket(ctx context.Context, req *app.RequestContext) {
	// 升级HTTP连接为WebSocket连接
	err := c.upgrader.Upgrade(req, func(conn *websocket.Conn) {
		defer conn.Close()

		// 处理WebSocket消息
		for {
			// 读取消息
			messageType, message, err := conn.ReadMessage()
			if err != nil {
				fmt.Printf("WebSocket read error: %v\n", err)
				break
			}

			// 解析消息
			var wsMsg WebSocketMessage
			if err := json.Unmarshal(message, &wsMsg); err != nil {
				// 发送错误消息
				errorMsg := WebSocketMessage{
					Type:    "error",
					Message: "Invalid message format",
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
					errorMsg := WebSocketMessage{
						Type:    "error",
						Message: "Failed to create session",
					}
					errorMsgBytes, _ := json.Marshal(errorMsg)
					conn.WriteMessage(messageType, errorMsgBytes)
					continue
				}
				// 发送会话ID
				sessionMsg := WebSocketMessage{
					Type:      "session",
					SessionID: sessionID,
					Message:   "Session created",
				}
				sessionMsgBytes, _ := json.Marshal(sessionMsg)
				conn.WriteMessage(messageType, sessionMsgBytes)

			case "chat":
				// 检查会话ID
				if wsMsg.SessionID == "" {
					errorMsg := WebSocketMessage{
						Type:    "error",
						Message: "Session ID is required",
					}
					errorMsgBytes, _ := json.Marshal(errorMsg)
					conn.WriteMessage(messageType, errorMsgBytes)
					continue
				}

				// 构建AI请求
				agentReq := &ai.AgentRequest{
					SessionID: wsMsg.SessionID,
					Message:   wsMsg.Message,
					Model:     wsMsg.Model,
				}

				// 调用AI服务
				response, err := c.agentService.Chat(agentReq)
				if err != nil {
					errorMsg := WebSocketMessage{
						Type:      "error",
						SessionID: wsMsg.SessionID,
						Message:   "Failed to process message: " + err.Error(),
					}
					errorMsgBytes, _ := json.Marshal(errorMsg)
					conn.WriteMessage(messageType, errorMsgBytes)
					continue
				}

				// 发送AI响应
				chatMsg := WebSocketMessage{
					Type:      "chat",
					SessionID: response.SessionID,
					Message:   response.Message,
					Model:     response.Model,
				}
				chatMsgBytes, _ := json.Marshal(chatMsg)
				conn.WriteMessage(messageType, chatMsgBytes)

			default:
				errorMsg := WebSocketMessage{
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
