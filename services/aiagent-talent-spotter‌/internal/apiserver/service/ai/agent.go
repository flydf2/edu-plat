package ai

import (
	"fmt"
	"strings"
	"time"

	"github.com/gjing1st/hertz-admin/internal/apiserver/model/ai"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/internal/apiserver/service/memory"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AgentService AI 代理服务
type AgentService struct {
	sessionStore  store.SessionStore
	messageStore  store.MessageStore
	memoryService *memory.MemoryService
	transform     *Transform
	chatModel     *ChatModel
}

// NewAgentService 创建 AI 代理服务实例
func NewAgentService() *AgentService {
	db := store.GetDB()
	return &AgentService{
		sessionStore:  store.NewSessionStore(db),
		messageStore:  store.NewMessageStore(db),
		memoryService: memory.NewMemoryService(db),
		transform:     NewTransform(),
		chatModel:     NewChatModel(),
	}
}

// CreateSession 创建新会话
func (s *AgentService) CreateSession() (string, error) {
	sessionID := uuid.New().String()
	session := &entity.Session{
		ID:        sessionID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := s.sessionStore.Create(session)
	if err != nil {
		return "", fmt.Errorf("create session failed: %w", err)
	}

	return sessionID, nil
}

// Chat 与 AI 模型对话
func (s *AgentService) Chat(req *ai.AgentRequest) (*ai.AgentResponse, error) {
	// 验证会话是否存在
	_, err := s.sessionStore.Get(req.SessionID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("session not found")
		}
		return nil, fmt.Errorf("get session failed: %w", err)
	}

	// 获取会话历史
	messages, err := s.messageStore.GetBySessionID(req.SessionID)
	if err != nil {
		return nil, fmt.Errorf("get messages failed: %w", err)
	}

	// 从记忆系统中检索相关记忆
	relevantMemories, err := s.memoryService.GetRelevantMemories(req.Message, 3)
	if err != nil {
		// 记忆检索失败不影响对话，记录日志即可
		fmt.Printf("Warning: failed to retrieve relevant memories: %v\n", err)
	}

	// 使用 Transform 节点将历史记录注入到 Prompt 中
	prompt := s.transform.TransformHistory(messages, req.Message, relevantMemories)

	// 使用可用的模型
	model := req.Model
	// if model == "" || model == "llama2" {
	model = s.chatModel.GetRandomModel()
	// }
	// 记录开始时间
	startTime := time.Now()

	// 使用 ChatModel 组件生成响应
	aiResponse, usedServer, err := s.chatModel.Generate(model, prompt)
	if err != nil {
		return nil, fmt.Errorf("generate AI response failed: %w", err)
	}

	// 计算响应时间（毫秒）
	responseTime := int(time.Since(startTime).Milliseconds())

	// 获取当前时间
	now := time.Now()

	// 存储用户消息
	userMessage := &entity.Message{
		SessionID: req.SessionID,
		Role:      "user",
		Content:   req.Message,
		Model:     model,
		CreatedAt: now,
	}
	if err := s.messageStore.Create(userMessage); err != nil {
		return nil, fmt.Errorf("store user message failed: %w", err)
	}

	// 存储AI响应
	aiMessage := &entity.Message{
		SessionID:     req.SessionID,
		Role:          "assistant",
		Content:       aiResponse,
		Prompt:        prompt,
		Model:         model,
		ServerAddress: usedServer,
		ResponseTime:  responseTime,
		CreatedAt:     now,
	}
	if err := s.messageStore.Create(aiMessage); err != nil {
		return nil, fmt.Errorf("store AI message failed: %w", err)
	}

	// 更新会话的 updated_at 字段
	session, err := s.sessionStore.Get(req.SessionID)
	if err == nil {
		session.UpdatedAt = now
		// 这里我们直接更新数据库，因为会话存储的 Create 方法会覆盖整个会话
		if db := store.GetDB(); db != nil {
			db.Model(&entity.Session{}).Where("id = ?", req.SessionID).Update("updated_at", now)
		}
	}

	// 提取并存储重要信息到记忆系统
	go s.extractAndStoreMemories(req.SessionID, req.Message, aiResponse)

	// 构建响应
	response := &ai.AgentResponse{
		Message:   aiResponse,
		Model:     model,
		Server:    usedServer,
		Time:      time.Now().Format(time.RFC3339),
		SessionID: req.SessionID,
	}

	return response, nil
}

// extractAndStoreMemories 提取并存储重要信息到记忆系统
func (s *AgentService) extractAndStoreMemories(sessionID, userMessage, aiResponse string) {
	// 简单的记忆提取策略：基于关键词和长度判断重要性
	keywords := extractKeywords(userMessage)

	// 如果用户消息包含重要关键词，存储为中期记忆
	if len(keywords) > 0 {
		summary := generateSummary(userMessage, aiResponse)
		importance := entity.PriorityMedium

		// 根据关键词数量和消息长度确定重要性
		if len(keywords) >= 3 || len(userMessage) > 50 {
			importance = entity.PriorityHigh
		}

		// 存储中期记忆
		if err := s.memoryService.StoreEpisodicMemory(
			sessionID,
			"", // 暂时不使用用户ID
			userMessage,
			summary,
			strings.Join(keywords, ","),
			importance,
		); err != nil {
			fmt.Printf("Warning: failed to store episodic memory: %v\n", err)
		}
	}
}

// extractKeywords 从文本中提取关键词
func extractKeywords(text string) []string {
	// 定义家教相关的关键词
	importantKeywords := map[string]bool{
		"家教": true, "老师": true, "学生": true, "课程": true,
		"数学": true, "英语": true, "物理": true, "化学": true,
		"生物": true, "语文": true, "历史": true, "地理": true,
		"政治": true, "成绩": true, "学习": true, "习惯": true,
		"经验": true, "资质": true, "收费": true, "时间": true,
		"目标": true, "期望": true, "预算": true, "方法": true,
		"风格": true, "能力": true, "优势": true, "劣势": true,
		"建议": true, "问题": true, "回答": true, "准备": true,
		"任务": true, "发布": true, "匹配": true, "推荐": true,
		"线上": true, "线下": true, "辅导": true, "教学": true,
	}

	var foundKeywords []string
	for keyword := range importantKeywords {
		if strings.Contains(text, keyword) {
			foundKeywords = append(foundKeywords, keyword)
		}
	}

	return foundKeywords
}

// generateSummary 生成对话摘要
func generateSummary(userMessage, aiResponse string) string {
	// 简单的摘要生成：截取AI响应的前100个字符
	if len(aiResponse) > 100 {
		return aiResponse[:100] + "..."
	}
	return aiResponse
}

// GetSessionHistory 获取会话历史
func (s *AgentService) GetSessionHistory(sessionID string) (*ai.SessionHistoryResponse, error) {
	// 验证会话是否存在
	session, err := s.sessionStore.Get(sessionID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("session not found")
		}
		return nil, fmt.Errorf("get session failed: %w", err)
	}

	// 获取会话消息
	messages, err := s.messageStore.GetBySessionID(sessionID)
	if err != nil {
		return nil, fmt.Errorf("get messages failed: %w", err)
	}

	// 构建响应
	var messageResponses []*ai.MessageResponse
	for _, msg := range messages {
		messageResponses = append(messageResponses, &ai.MessageResponse{
			Role:          msg.Role,
			Content:       msg.Content,
			Prompt:        msg.Prompt,
			Model:         msg.Model,
			ServerAddress: msg.ServerAddress,
			ResponseTime:  msg.ResponseTime,
			CreatedAt:     msg.CreatedAt.Format(time.RFC3339),
		})
	}

	response := &ai.SessionHistoryResponse{
		SessionID: session.ID,
		CreatedAt: session.CreatedAt.Format(time.RFC3339),
		Messages:  messageResponses,
	}

	return response, nil
}

// GetAllSessions 获取所有会话列表
func (s *AgentService) GetAllSessions(page, pageSize int) ([]*ai.SessionInfoResponse, int64, error) {
	// 默认为第1页，每页10条
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	// 分页获取会话
	sessions, total, err := s.sessionStore.GetAllWithPagination(page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("get all sessions failed: %w", err)
	}

	// 构建响应
	var sessionResponses []*ai.SessionInfoResponse
	for _, session := range sessions {
		// 获取每个会话的消息
		messages, err := s.messageStore.GetBySessionID(session.ID)
		if err != nil {
			// 消息获取失败不影响会话列表，记录日志即可
			fmt.Printf("Warning: failed to get messages for session %s: %v\n", session.ID, err)
			continue
		}

		// 获取最新消息内容
		latestMessage := ""
		if len(messages) > 0 {
			latestMessage = messages[len(messages)-1].Content
			// 限制消息长度，避免响应过大
			if len(latestMessage) > 100 {
				latestMessage = latestMessage[:100] + "..."
			}
		}

		// 提取会话标题（用户第一条消息的前10个字）
		title := "新会话"
		for _, msg := range messages {
			if msg.Role == "user" {
				// 提取前10个字作为标题
				if len(msg.Content) > 10 {
					title = msg.Content[:10]
				} else {
					title = msg.Content
				}
				break
			}
		}

		sessionResponses = append(sessionResponses, &ai.SessionInfoResponse{
			SessionID:     session.ID,
			CreatedAt:     session.CreatedAt.Format(time.RFC3339),
			UpdatedAt:     session.UpdatedAt.Format(time.RFC3339),
			Title:         title,
			LatestMessage: latestMessage,
			MessageCount:  len(messages),
		})
	}

	return sessionResponses, total, nil
}
