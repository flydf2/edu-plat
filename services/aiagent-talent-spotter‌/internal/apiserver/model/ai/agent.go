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
	Server    string `json:"server"`     // 使用的服务器地址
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
	Role          string `json:"role"`           // 角色（user/assistant）
	Content       string `json:"content"`        // 消息内容
	Prompt        string `json:"prompt"`         // 发送给AI的完整提示词
	Model         string `json:"model"`          // 使用的AI模型
	ServerAddress string `json:"server_address"` // AI服务器地址
	ResponseTime  int    `json:"response_time"`  // AI响应时间（毫秒）
	CreatedAt     string `json:"created_at"`     // 创建时间
}

// SessionHistoryResponse 会话历史响应结构
type SessionHistoryResponse struct {
	SessionID string             `json:"session_id"` // 会话ID
	CreatedAt string             `json:"created_at"` // 创建时间
	Messages  []*MessageResponse `json:"messages"`   // 消息列表
}

// SessionInfoResponse 会话信息响应结构
type SessionInfoResponse struct {
	SessionID     string `json:"session_id"`     // 会话ID
	CreatedAt     string `json:"created_at"`     // 创建时间
	UpdatedAt     string `json:"updated_at"`     // 更新时间
	Title         string `json:"title"`          // 会话标题（用户第一条消息的前10个字）
	LatestMessage string `json:"latest_message"` // 最新消息
	MessageCount  int    `json:"message_count"`  // 消息数量
}
