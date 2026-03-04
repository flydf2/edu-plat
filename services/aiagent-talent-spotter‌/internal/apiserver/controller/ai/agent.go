package ai

import (
	"context"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	aiModel "github.com/gjing1st/hertz-admin/internal/apiserver/model/ai"
	aiService "github.com/gjing1st/hertz-admin/internal/apiserver/service/ai"
)

// AgentController AI 代理控制器
type AgentController struct {
	agentService *aiService.AgentService
}

// NewAgentController 创建 AI 代理控制器实例
func NewAgentController() *AgentController {
	return &AgentController{
		agentService: aiService.NewAgentService(),
	}
}

// CreateSession 创建新会话
// @Summary 创建新会话
// @Description 创建一个新的对话会话
// @Tags AI Agent
// @Accept json
// @Produce json
// @Success 200 {object} aiModel.SessionResponse "会话创建响应"
// @Failure 500 {object} map[string]string "内部服务错误"
// @Router /ai/session [post]
func (c *AgentController) CreateSession(ctx context.Context, req *app.RequestContext) {
	sessionID, err := c.agentService.CreateSession()
	if err != nil {
		req.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	response := &aiModel.SessionResponse{
		SessionID: sessionID,
		CreatedAt: time.Now().Format(time.RFC3339),
	}

	req.JSON(consts.StatusOK, response)
}

// Chat 处理 AI 对话请求
// @Summary 与 AI 模型对话
// @Description 发送消息到 AI 模型并获取响应
// @Tags AI Agent
// @Accept json
// @Produce json
// @Param request body aiModel.AgentRequest true "对话请求"
// @Success 200 {object} aiModel.AgentResponse "对话响应"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 500 {object} map[string]string "内部服务错误"
// @Router /ai/chat [post]
func (c *AgentController) Chat(ctx context.Context, req *app.RequestContext) {
	var agentReq aiModel.AgentRequest
	if err := req.Bind(&agentReq); err != nil {
		req.JSON(consts.StatusBadRequest, map[string]string{
			"error": "Invalid request parameters",
		})
		return
	}

	response, err := c.agentService.Chat(&agentReq)
	if err != nil {
		req.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	req.JSON(consts.StatusOK, response)
}

// GetSessionHistory 获取会话历史
// @Summary 获取会话历史
// @Description 获取指定会话的历史消息
// @Tags AI Agent
// @Accept json
// @Produce json
// @Param session_id path string true "会话ID"
// @Success 200 {object} aiModel.SessionHistoryResponse "会话历史响应"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 500 {object} map[string]string "内部服务错误"
// @Router /ai/session/{session_id} [get]
func (c *AgentController) GetSessionHistory(ctx context.Context, req *app.RequestContext) {
	sessionID := req.Param("session_id")
	if sessionID == "" {
		req.JSON(consts.StatusBadRequest, map[string]string{
			"error": "Session ID is required",
		})
		return
	}

	response, err := c.agentService.GetSessionHistory(sessionID)
	if err != nil {
		req.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	req.JSON(consts.StatusOK, response)
}
