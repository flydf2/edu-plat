package ai

import (
	"context"
	"strconv"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	aiModel "github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver/model/ai"
	aiService "github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver/service/ai"
)

// AgentV2Controller AI 代理 v2 控制器
type AgentV2Controller struct {
	agentService *aiService.AgentV2Service
}

// NewAgentV2Controller 创建 AI 代理 v2 控制器实例
func NewAgentV2Controller() *AgentV2Controller {
	return &AgentV2Controller{
		agentService: aiService.NewAgentV2Service(),
	}
}

// CreateSession 创建新会话
// @Summary 创建新会话
// @Description 创建一个新的对话会话
// @Tags AI Agent V2
// @Accept json
// @Produce json
// @Success 200 {object} aiModel.SessionResponse "会话创建响应"
// @Failure 500 {object} map[string]string "内部服务错误"
// @Router /ai/v2/session [post]
func (c *AgentV2Controller) CreateSession(ctx context.Context, req *app.RequestContext) {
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

// GetAllSessions 获取所有会话列表
// @Summary 获取所有会话列表
// @Description 获取所有会话的基本信息列表，支持分页
// @Tags AI Agent V2
// @Accept json
// @Produce json
// @Param page query int false "页码，默认为1"
// @Param page_size query int false "每页条数，默认为10"
// @Param sort query string false "排序字段，默认为updated_at"
// @Param order query string false "排序方向，默认为desc"
// @Success 200 {object} map[string]interface{} "会话列表响应"
// @Failure 500 {object} map[string]string "内部服务错误"
// @Router /ai/v2/sessions [get]
func (c *AgentV2Controller) GetAllSessions(ctx context.Context, req *app.RequestContext) {
	// 获取分页参数
	page := 1
	pageSize := 10
	sort := "updated_at"
	order := "desc"

	// 尝试解析分页参数
	if pageStr := req.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if pageSizeStr := req.Query("page_size"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 {
			pageSize = ps
		}
	}

	if sortStr := req.Query("sort"); sortStr != "" {
		sort = sortStr
	}

	if orderStr := req.Query("order"); orderStr != "" {
		order = orderStr
	}

	response, total, err := c.agentService.GetAllSessions(page, pageSize, sort, order)
	if err != nil {
		req.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// 构建分页响应
	paginationResponse := map[string]interface{}{
		"list":  response,
		"total": total,
		"page":  page,
		"size":  pageSize,
		"sort":  sort,
		"order": order,
	}

	req.JSON(consts.StatusOK, paginationResponse)
}

// Chat 处理 AI 对话请求
// @Summary 与 AI 模型对话
// @Description 发送消息到 AI 模型并获取响应
// @Tags AI Agent V2
// @Accept json
// @Produce json
// @Param request body aiModel.AgentV2Request true "对话请求"
// @Success 200 {object} aiModel.AgentV2Response "对话响应"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 500 {object} map[string]string "内部服务错误"
// @Router /ai/v2/chat [post]
func (c *AgentV2Controller) Chat(ctx context.Context, req *app.RequestContext) {
	var agentReq aiModel.AgentV2Request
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
// @Tags AI Agent V2
// @Accept json
// @Produce json
// @Param session_id path string true "会话ID"
// @Param limit query int false "限制返回消息数量，默认为50"
// @Param offset query int false "偏移量，默认为0"
// @Success 200 {object} aiModel.SessionHistoryResponse "会话历史响应"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 500 {object} map[string]string "内部服务错误"
// @Router /ai/v2/session/{session_id} [get]
func (c *AgentV2Controller) GetSessionHistory(ctx context.Context, req *app.RequestContext) {
	sessionID := req.Param("session_id")
	if sessionID == "" {
		req.JSON(consts.StatusBadRequest, map[string]string{
			"error": "Session ID is required",
		})
		return
	}

	limit := 50
	offset := 0

	if limitStr := req.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr := req.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	response, err := c.agentService.GetSessionHistory(sessionID, limit, offset)
	if err != nil {
		req.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	req.JSON(consts.StatusOK, response)
}

// UpdateSession 更新会话信息
// @Summary 更新会话信息
// @Description 更新指定会话的信息，如标题等
// @Tags AI Agent V2
// @Accept json
// @Produce json
// @Param session_id path string true "会话ID"
// @Param request body aiModel.UpdateSessionRequest true "更新会话请求"
// @Success 200 {object} map[string]string "更新成功响应"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 500 {object} map[string]string "内部服务错误"
// @Router /ai/v2/session/{session_id} [put]
func (c *AgentV2Controller) UpdateSession(ctx context.Context, req *app.RequestContext) {
	sessionID := req.Param("session_id")
	if sessionID == "" {
		req.JSON(consts.StatusBadRequest, map[string]string{
			"error": "Session ID is required",
		})
		return
	}

	var updateReq aiModel.UpdateSessionRequest
	if err := req.Bind(&updateReq); err != nil {
		req.JSON(consts.StatusBadRequest, map[string]string{
			"error": "Invalid request parameters",
		})
		return
	}

	if err := c.agentService.UpdateSession(sessionID, &updateReq); err != nil {
		req.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	req.JSON(consts.StatusOK, map[string]string{
		"message": "Session updated successfully",
	})
}

// DeleteSession 删除会话
// @Summary 删除会话
// @Description 删除指定的会话及其所有消息
// @Tags AI Agent V2
// @Accept json
// @Produce json
// @Param session_id path string true "会话ID"
// @Success 200 {object} map[string]string "删除成功响应"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 500 {object} map[string]string "内部服务错误"
// @Router /ai/v2/session/{session_id} [delete]
func (c *AgentV2Controller) DeleteSession(ctx context.Context, req *app.RequestContext) {
	sessionID := req.Param("session_id")
	if sessionID == "" {
		req.JSON(consts.StatusBadRequest, map[string]string{
			"error": "Session ID is required",
		})
		return
	}

	if err := c.agentService.DeleteSession(sessionID); err != nil {
		req.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	req.JSON(consts.StatusOK, map[string]string{
		"message": "Session deleted successfully",
	})
}

// GetModels 获取模型列表
// @Summary 获取模型列表
// @Description 获取所有可用的 AI 模型列表
// @Tags AI Agent V2
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "模型列表响应"
// @Failure 500 {object} map[string]string "内部服务错误"
// @Router /ai/v2/models [get]
func (c *AgentV2Controller) GetModels(ctx context.Context, req *app.RequestContext) {
	models, err := c.agentService.GetModels()
	if err != nil {
		req.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	req.JSON(consts.StatusOK, map[string]interface{}{
		"models": models,
	})
}

// GetStats 获取会话统计信息
// @Summary 获取会话统计信息
// @Description 获取系统会话的统计信息
// @Tags AI Agent V2
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "统计信息响应"
// @Failure 500 {object} map[string]string "内部服务错误"
// @Router /ai/v2/stats [get]
func (c *AgentV2Controller) GetStats(ctx context.Context, req *app.RequestContext) {
	stats, err := c.agentService.GetStats()
	if err != nil {
		req.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	req.JSON(consts.StatusOK, stats)
}

// ChatWithoutSession 处理不需要会话ID的AI对话请求
// @Summary 不需要会话ID的AI对话
// @Description 直接调用AI大数据的接口，不需要会话ID，不需要记忆功能
// @Tags AI Agent V2
// @Accept json
// @Produce json
// @Param request body aiModel.AgentV2Request true "对话请求"
// @Success 200 {object} aiModel.AgentV2Response "对话响应"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 500 {object} map[string]string "内部服务错误"
// @Router /ai/v2/chat-without-session [post]
func (c *AgentV2Controller) ChatWithoutSession(ctx context.Context, req *app.RequestContext) {
	var agentReq aiModel.AgentV2Request
	if err := req.Bind(&agentReq); err != nil {
		req.JSON(consts.StatusBadRequest, map[string]string{
			"error": "Invalid request parameters",
		})
		return
	}

	response, err := c.agentService.ChatWithoutSession(&agentReq)
	if err != nil {
		req.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	req.JSON(consts.StatusOK, response)
}
