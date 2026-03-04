package v1

import (
	"github.com/cloudwego/hertz/pkg/route"
	"github.com/gjing1st/hertz-admin/internal/apiserver/controller/ai"
)

var agentController = ai.NewAgentController()
var wsController = ai.NewWebSocketController()

// initAiRouter 初始化 AI 相关路由
func initAiRouter(r *route.RouterGroup) {
	aiGroup := r.Group("ai")
	{
		// 创建会话接口
		aiGroup.POST("session", agentController.CreateSession)
		// 获取会话历史接口
		aiGroup.GET("session/:session_id", agentController.GetSessionHistory)
		// 获取所有会话列表接口
		aiGroup.GET("sessions", agentController.GetAllSessions)
		// AI 对话接口
		aiGroup.POST("chat", agentController.Chat)
		// WebSocket 接口
		aiGroup.GET("ws", wsController.WebSocket)
	}
}
