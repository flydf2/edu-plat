package ai

// AgentRequest AI 代理请求结构
type AgentRequest struct {
	SessionID string `json:"session_id" binding:"required"` // 会话ID
	Message   string `json:"message" binding:"required"`    // 用户输入消息
	Model     string `json:"model" binding:"required"`      // 模型名称
}

// AgentResponse AI 代理响应结构
type AgentResponse struct {
	Message   string `json:"message"`    // 模型响应消息
	Model     string `json:"model"`      // 使用的模型名称
	Time      string `json:"time"`       // 响应时间
	SessionID string `json:"session_id"` // 会话ID
}

// SessionResponse 会话创建响应结构
type SessionResponse struct {
	SessionID string `json:"session_id"` // 会话ID
	CreatedAt string `json:"created_at"` // 创建时间
}

// MessageResponse 消息响应结构
type MessageResponse struct {
	Role      string `json:"role"`       // 角色（user/assistant）
	Content   string `json:"content"`    // 消息内容
	Prompt    string `json:"prompt"`     // 发送给AI的完整提示词
	CreatedAt string `json:"created_at"` // 创建时间
}

// SessionHistoryResponse 会话历史响应结构
type SessionHistoryResponse struct {
	SessionID string             `json:"session_id"` // 会话ID
	CreatedAt string             `json:"created_at"` // 创建时间
	Messages  []*MessageResponse `json:"messages"`   // 消息列表
}
