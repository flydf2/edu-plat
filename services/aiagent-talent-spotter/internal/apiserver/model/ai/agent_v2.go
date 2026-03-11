package ai

// AgentV2Request AI 代理 v2 请求结构
type AgentV2Request struct {
	SessionID      string `json:"session_id" binding:"required"`      // 会话ID
	Message        string `json:"message" binding:"required"`         // 用户输入消息
	Model          string `json:"model"`                              // 模型名称
	ConversationID string `json:"conversation_id"`                     // 对话ID（可选）
	Temperature    float64 `json:"temperature,omitempty"`              // 温度参数（可选）
	MaxTokens      int    `json:"max_tokens,omitempty"`                // 最大令牌数（可选）
}

// AgentV2Response AI 代理 v2 响应结构
type AgentV2Response struct {
	Message        string `json:"message"`         // 模型响应消息
	Model          string `json:"model"`           // 使用的模型名称
	Server         string `json:"server"`          // 使用的服务器地址
	ResponseTime   int    `json:"response_time"`   // 响应时间（毫秒）
	Time           string `json:"time"`            // 响应时间
	SessionID      string `json:"session_id"`      // 会话ID
	ConversationID string `json:"conversation_id"` // 对话ID
}

// UpdateSessionRequest 更新会话请求结构
type UpdateSessionRequest struct {
	Title       string `json:"title"`       // 会话标题
	Description string `json:"description"` // 会话描述（可选）
}

// SessionInfoResponse 会话信息响应结构
type SessionInfoResponse struct {
	SessionID     string `json:"session_id"`     // 会话ID
	CreatedAt     string `json:"created_at"`     // 创建时间
	UpdatedAt     string `json:"updated_at"`     // 更新时间
	Title         string `json:"title"`          // 会话标题
	LatestMessage string `json:"latest_message"` // 最新消息
	MessageCount  int    `json:"message_count"`  // 消息数量
}

// SessionHistoryResponse 会话历史响应结构
type SessionHistoryResponse struct {
	SessionID string            `json:"session_id"` // 会话ID
	CreatedAt string            `json:"created_at"` // 创建时间
	Messages  []*MessageResponse `json:"messages"`  // 消息列表
}

// MessageResponse 消息响应结构
type MessageResponse struct {
	Role          string `json:"role"`          // 角色（user/assistant）
	Content       string `json:"content"`       // 内容
	Prompt        string `json:"prompt,omitempty"`        // 提示词（可选）
	Model         string `json:"model,omitempty"`         // 使用的模型（可选）
	ServerAddress string `json:"server_address,omitempty"` // 服务器地址（可选）
	ResponseTime  int    `json:"response_time,omitempty"`  // 响应时间（可选）
	CreatedAt     string `json:"created_at"`     // 创建时间
}

// SessionResponse 会话创建响应结构
type SessionResponse struct {
	SessionID string `json:"session_id"` // 会话ID
	CreatedAt string `json:"created_at"` // 创建时间
}
