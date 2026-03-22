package ai

import (
	"fmt"
	"strings"
	"time"

	"github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver/model/ai"
	"github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver/model/entity"
	"github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver/service/memory"
	"github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver/store"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AgentV2Service AI 代理 v2 服务
type AgentV2Service struct {
	sessionStore  store.SessionStore
	messageStore  store.MessageStore
	memoryService *memory.MemoryService
	transform     *Transform
	chatModel     *ChatModel
}

// NewAgentV2Service 创建 AI 代理 v2 服务实例
func NewAgentV2Service() *AgentV2Service {
	db := store.GetDB()
	return &AgentV2Service{
		sessionStore:  store.NewSessionStore(db),
		messageStore:  store.NewMessageStore(db),
		memoryService: memory.NewMemoryService(db),
		transform:     NewTransform(),
		chatModel:     NewChatModel(),
	}
}

// CreateSession 创建新会话
func (s *AgentV2Service) CreateSession() (string, error) {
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

// GetAllSessions 获取所有会话列表，支持分页和排序
func (s *AgentV2Service) GetAllSessions(page, pageSize int, sort, order string) ([]*ai.SessionInfoResponse, int64, error) {
	// 获取所有会话
	sessions, err := s.sessionStore.GetAll()
	if err != nil {
		return nil, 0, fmt.Errorf("get all sessions failed: %w", err)
	}

	// 计算总数
	total := int64(len(sessions))

	// 排序会话
	s.sortedSessions(sessions, sort, order)

	// 分页
	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= len(sessions) {
		return []*ai.SessionInfoResponse{}, total, nil
	}
	if end > len(sessions) {
		end = len(sessions)
	}
	pagedSessions := sessions[start:end]

	// 构建响应
	var sessionResponses []*ai.SessionInfoResponse
	for _, session := range pagedSessions {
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

// sortedSessions 对会话进行排序
func (s *AgentV2Service) sortedSessions(sessions []*entity.Session, sort, order string) {
	for i := 0; i < len(sessions); i++ {
		for j := i + 1; j < len(sessions); j++ {
			swap := false
			switch sort {
			case "created_at":
				if order == "asc" {
					swap = sessions[i].CreatedAt.After(sessions[j].CreatedAt)
				} else {
					swap = sessions[i].CreatedAt.Before(sessions[j].CreatedAt)
				}
			case "updated_at":
				if order == "asc" {
					swap = sessions[i].UpdatedAt.After(sessions[j].UpdatedAt)
				} else {
					swap = sessions[i].UpdatedAt.Before(sessions[j].UpdatedAt)
				}
			}
			if swap {
				sessions[i], sessions[j] = sessions[j], sessions[i]
			}
		}
	}
}

// Chat 与 AI 模型对话
func (s *AgentV2Service) Chat(req *ai.AgentV2Request) (*ai.AgentV2Response, error) {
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
	if model == "" || model == "llama2" {
		model = s.chatModel.GetRandomModel()
	}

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
	response := &ai.AgentV2Response{
		Message:        aiResponse,
		Model:          model,
		Server:         usedServer,
		ResponseTime:   responseTime,
		Time:           now.Format(time.RFC3339),
		SessionID:      req.SessionID,
		ConversationID: req.ConversationID,
	}

	return response, nil
}

// GetSessionHistory 获取会话历史，支持限制和偏移
func (s *AgentV2Service) GetSessionHistory(sessionID string, limit, offset int) (*ai.SessionHistoryResponse, error) {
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

	// 应用限制和偏移
	if offset > len(messages) {
		offset = len(messages)
	}
	end := offset + limit
	if end > len(messages) {
		end = len(messages)
	}
	pagedMessages := messages[offset:end]

	// 构建响应
	var messageResponses []*ai.MessageResponse
	for _, msg := range pagedMessages {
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

// UpdateSession 更新会话信息
func (s *AgentV2Service) UpdateSession(sessionID string, req *ai.UpdateSessionRequest) error {
	// 验证会话是否存在
	session, err := s.sessionStore.Get(sessionID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("session not found")
		}
		return fmt.Errorf("get session failed: %w", err)
	}

	// 更新会话信息
	if req.Title != "" {
		// 这里可以添加标题更新逻辑，需要在实体中添加 Title 字段
		// 暂时只更新 updated_at
	}

	session.UpdatedAt = time.Now()

	// 更新数据库
	if db := store.GetDB(); db != nil {
		if err := db.Save(session).Error; err != nil {
			return fmt.Errorf("update session failed: %w", err)
		}
	}

	return nil
}

// DeleteSession 删除会话
func (s *AgentV2Service) DeleteSession(sessionID string) error {
	// 验证会话是否存在
	_, err := s.sessionStore.Get(sessionID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("session not found")
		}
		return fmt.Errorf("get session failed: %w", err)
	}

	// 删除会话
	if err := s.sessionStore.Delete(sessionID); err != nil {
		return fmt.Errorf("delete session failed: %w", err)
	}

	return nil
}

// GetModels 获取模型列表
func (s *AgentV2Service) GetModels() ([]string, error) {
	// 返回可用的模型列表
	return []string{
		"Hituzip/gemma3-tools:4b",
		"gemma3:latest",
		"llama3.2:latest",
		"minimax-m2.5:cloud",
	}, nil
}

// GetStats 获取会话统计信息
func (s *AgentV2Service) GetStats() (map[string]interface{}, error) {
	// 获取所有会话
	sessions, err := s.sessionStore.GetAll()
	if err != nil {
		return nil, fmt.Errorf("get all sessions failed: %w", err)
	}

	// 计算统计信息
	totalSessions := len(sessions)
	totalMessages := 0
	recentSessions := 0
	now := time.Now()

	for _, session := range sessions {
		// 计算最近7天的会话
		if now.Sub(session.CreatedAt) <= 7*24*time.Hour {
			recentSessions++
		}

		// 计算消息数量
		messages, err := s.messageStore.GetBySessionID(session.ID)
		if err == nil {
			totalMessages += len(messages)
		}
	}

	// 构建统计信息
	stats := map[string]interface{}{
		"total_sessions":   totalSessions,
		"total_messages":   totalMessages,
		"recent_sessions":  recentSessions,
		"average_messages": 0.0,
	}

	// 计算平均消息数
	if totalSessions > 0 {
		stats["average_messages"] = float64(totalMessages) / float64(totalSessions)
	}

	return stats, nil
}

// ChatWithoutSession 不需要会话ID的AI对话接口
func (s *AgentV2Service) ChatWithoutSession(req *ai.AgentV2Request) (*ai.AgentV2Response, error) {
	// 生成临时会话ID
	tempSessionID := uuid.New().String()

	// 使用可用的模型
	model := req.Model
	if model == "" || model == "llama2" {
		model = s.chatModel.GetRandomModel()
	}

	// 记录开始时间
	startTime := time.Now()

	// 直接使用用户消息作为提示词，不包含历史记录
	prompt := req.Message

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
		SessionID: tempSessionID,
		Role:      "user",
		Content:   req.Message,
		Model:     model,
		CreatedAt: now,
	}
	if err := s.messageStore.Create(userMessage); err != nil {
		// 存储失败不影响响应，记录日志即可
		fmt.Printf("Warning: store user message failed: %v\n", err)
	}

	// 存储AI响应
	aiMessage := &entity.Message{
		SessionID:     tempSessionID,
		Role:          "assistant",
		Content:       aiResponse,
		Prompt:        prompt,
		Model:         model,
		ServerAddress: usedServer,
		ResponseTime:  responseTime,
		CreatedAt:     now,
	}
	if err := s.messageStore.Create(aiMessage); err != nil {
		// 存储失败不影响响应，记录日志即可
		fmt.Printf("Warning: store AI message failed: %v\n", err)
	}

	// 构建响应
	response := &ai.AgentV2Response{
		Message:        aiResponse,
		Model:          model,
		Server:         usedServer,
		ResponseTime:   responseTime,
		Time:           now.Format(time.RFC3339),
		SessionID:      tempSessionID,
		ConversationID: req.ConversationID,
	}

	return response, nil
}

// extractAndStoreMemories 提取并存储重要信息到记忆系统
func (s *AgentV2Service) extractAndStoreMemories(sessionID, userMessage, aiResponse string) {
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

// Stream 与 AI 模型对话（流式输出）
func (s *AgentV2Service) Stream(req *ai.AgentV2Request, callback func(msgType string, content string)) (string, error) {
	// 验证会话是否存在
	_, err := s.sessionStore.Get(req.SessionID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", fmt.Errorf("session not found")
		}
		return "", fmt.Errorf("get session failed: %w", err)
	}

	// 获取会话历史
	messages, err := s.messageStore.GetBySessionID(req.SessionID)
	if err != nil {
		return "", fmt.Errorf("get messages failed: %w", err)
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
	if model == "" || model == "llama2" {
		model = s.chatModel.GetRandomModel()
	}

	// 存储用户消息
	now := time.Now()
	userMessage := &entity.Message{
		SessionID: req.SessionID,
		Role:      "user",
		Content:   req.Message,
		Model:     model,
		CreatedAt: now,
	}
	if err := s.messageStore.Create(userMessage); err != nil {
		return "", fmt.Errorf("store user message failed: %w", err)
	}

	// 收集完整的 AI 响应
	var aiResponse string

	// 包装回调函数，收集完整的响应
	wrappedCallback := func(msgType string, content string) {
		// 只收集 CONTENT 类型的消息作为正式响应
		if msgType == "CONTENT" {
			aiResponse += content
		}
		// 调用原始回调函数
		callback(msgType, content)
	}

	// 记录开始时间
	startTime := time.Now()

	// 使用 ChatModel 组件生成流式响应
	usedServer, err := s.chatModel.Stream(model, prompt, wrappedCallback)
	if err != nil {
		return "", fmt.Errorf("generate AI response failed: %w", err)
	}

	// 计算响应时间（毫秒）
	responseTime := int(time.Since(startTime).Milliseconds())

	// 存储 AI 响应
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
		// 存储失败不影响流式输出，记录日志即可
		fmt.Printf("Warning: store AI message failed: %v\n", err)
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

	return usedServer, nil
}

// extractKeywords 从文本中提取关键词
func extractKeywords(text string) []string {
	// 简单的关键词提取实现
	// 移除标点符号
	text = strings.ReplaceAll(text, "，", " ")
	text = strings.ReplaceAll(text, "。", " ")
	text = strings.ReplaceAll(text, "！", " ")
	text = strings.ReplaceAll(text, "？", " ")
	text = strings.ReplaceAll(text, "、", " ")
	text = strings.ReplaceAll(text, "：", " ")
	text = strings.ReplaceAll(text, "；", " ")
	text = strings.ReplaceAll(text, "  ", " ")

	// 按空格分词
	words := strings.Fields(text)

	// 过滤停用词
	stopWords := map[string]bool{
		"的": true, "了": true, "在": true, "是": true, "我": true,
		"有": true, "和": true, "就": true, "不": true, "人": true,
		"都": true, "一": true, "一个": true, "上": true, "也": true,
		"很": true, "到": true, "说": true, "要": true, "去": true,
		"你": true, "会": true, "着": true, "没有": true, "看": true,
		"好": true, "自己": true, "这": true,
	}

	var keywords []string
	for _, word := range words {
		if len(word) > 1 && !stopWords[word] {
			keywords = append(keywords, word)
		}
	}

	// 限制关键词数量
	if len(keywords) > 10 {
		keywords = keywords[:10]
	}

	return keywords
}

// generateSummary 生成文本摘要
func generateSummary(userMessage, aiResponse string) string {
	// 简单的摘要生成实现
	// 截取用户消息和AI响应的前50个字符
	summary := ""
	if len(userMessage) > 0 {
		if len(userMessage) > 50 {
			summary += userMessage[:50] + "..."
		} else {
			summary += userMessage
		}
	}

	if len(aiResponse) > 0 {
		if len(summary) > 0 {
			summary += " | "
		}
		if len(aiResponse) > 50 {
			summary += aiResponse[:50] + "..."
		} else {
			summary += aiResponse
		}
	}

	return summary
}
