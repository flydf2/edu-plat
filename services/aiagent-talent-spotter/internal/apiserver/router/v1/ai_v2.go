package v1

import (
	"github.com/cloudwego/hertz/pkg/route"
	"github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver/controller/ai"
)

var agentV2Controller = ai.NewAgentV2Controller()
var websocketV2Controller = ai.NewWebSocketV2Controller()

// initAiV2Router 初始化 AI v2 相关路由
func initAiV2Router(r *route.RouterGroup) {
	aiV2Group := r.Group("ai/v2")
	{
		// 创建会话接口
		aiV2Group.POST("session", agentV2Controller.CreateSession)
		// 获取会话历史接口
		aiV2Group.GET("session/:session_id", agentV2Controller.GetSessionHistory)
		// 获取所有会话列表接口
		aiV2Group.GET("sessions", agentV2Controller.GetAllSessions)
		// AI 对话接口
		aiV2Group.POST("chat", agentV2Controller.Chat)
		// 不需要会话ID的AI对话接口
		aiV2Group.POST("chat-without-session", agentV2Controller.ChatWithoutSession)
		// WebSocket 连接（支持流式输出）
		aiV2Group.GET("ws", websocketV2Controller.WebSocketV2)
		// 更新会话信息接口
		aiV2Group.PUT("session/:session_id", agentV2Controller.UpdateSession)
		// 删除会话接口
		aiV2Group.DELETE("session/:session_id", agentV2Controller.DeleteSession)
		// 获取模型列表接口
		aiV2Group.GET("models", agentV2Controller.GetModels)
		// 获取会话统计信息接口
		aiV2Group.GET("stats", agentV2Controller.GetStats)
	}
}
