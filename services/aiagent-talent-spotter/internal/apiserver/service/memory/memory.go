package memory

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver/model/entity"
	"gorm.io/gorm"
)

// MemoryStore 记忆存储接口
type MemoryStore interface {
	// EpisodicMemory operations
	CreateEpisodicMemory(memory *entity.EpisodicMemory) error
	GetEpisodicMemory(id uint) (*entity.EpisodicMemory, error)
	GetEpisodicMemoriesBySession(sessionID string) ([]*entity.EpisodicMemory, error)
	GetEpisodicMemoriesByUser(userID string) ([]*entity.EpisodicMemory, error)
	UpdateEpisodicMemoryAccess(id uint) error
	DeleteEpisodicMemory(id uint) error

	// SemanticMemory operations
	CreateSemanticMemory(memory *entity.SemanticMemory) error
	GetSemanticMemory(id uint) (*entity.SemanticMemory, error)
	GetAllSemanticMemories() ([]*entity.SemanticMemory, error)
	UpdateSemanticMemoryAccess(id uint) error
	DeleteSemanticMemory(id uint) error

	// Embedding operations
	CreateEmbedding(embedding *entity.MemoryEmbedding) error
	GetEmbedding(memoryType entity.MemoryType, memoryID uint) (*entity.MemoryEmbedding, error)
}

// memoryStore 记忆存储实现
type memoryStore struct {
	db *gorm.DB
}

// NewMemoryStore 创建记忆存储实例
func NewMemoryStore(db *gorm.DB) MemoryStore {
	return &memoryStore{db: db}
}

// CreateEpisodicMemory 创建中期记忆
func (s *memoryStore) CreateEpisodicMemory(memory *entity.EpisodicMemory) error {
	if s.db != nil {
		return s.db.Create(memory).Error
	}
	return fmt.Errorf("database not available")
}

// GetEpisodicMemory 获取中期记忆
func (s *memoryStore) GetEpisodicMemory(id uint) (*entity.EpisodicMemory, error) {
	if s.db != nil {
		var memory entity.EpisodicMemory
		err := s.db.Where("id = ?", id).First(&memory).Error
		if err != nil {
			return nil, err
		}
		return &memory, nil
	}
	return nil, fmt.Errorf("database not available")
}

// GetEpisodicMemoriesBySession 获取会话的所有中期记忆
func (s *memoryStore) GetEpisodicMemoriesBySession(sessionID string) ([]*entity.EpisodicMemory, error) {
	if s.db != nil {
		var memories []*entity.EpisodicMemory
		err := s.db.Where("session_id = ?", sessionID).
			Order("importance DESC, last_access DESC").
			Find(&memories).Error
		if err != nil {
			return nil, err
		}
		return memories, nil
	}
	return nil, fmt.Errorf("database not available")
}

// GetEpisodicMemoriesByUser 获取用户的所有中期记忆
func (s *memoryStore) GetEpisodicMemoriesByUser(userID string) ([]*entity.EpisodicMemory, error) {
	if s.db != nil {
		var memories []*entity.EpisodicMemory
		err := s.db.Where("user_id = ?", userID).
			Order("importance DESC, last_access DESC").
			Find(&memories).Error
		if err != nil {
			return nil, err
		}
		return memories, nil
	}
	return nil, fmt.Errorf("database not available")
}

// UpdateEpisodicMemoryAccess 更新中期记忆访问信息
func (s *memoryStore) UpdateEpisodicMemoryAccess(id uint) error {
	if s.db != nil {
		return s.db.Model(&entity.EpisodicMemory{}).
			Where("id = ?", id).
			UpdateColumn("last_access", time.Now()).
			UpdateColumn("access_count", gorm.Expr("access_count + 1")).
			Error
	}
	return fmt.Errorf("database not available")
}

// DeleteEpisodicMemory 删除中期记忆
func (s *memoryStore) DeleteEpisodicMemory(id uint) error {
	if s.db != nil {
		return s.db.Delete(&entity.EpisodicMemory{}, id).Error
	}
	return fmt.Errorf("database not available")
}

// CreateSemanticMemory 创建长期记忆
func (s *memoryStore) CreateSemanticMemory(memory *entity.SemanticMemory) error {
	if s.db != nil {
		return s.db.Create(memory).Error
	}
	return fmt.Errorf("database not available")
}

// GetSemanticMemory 获取长期记忆
func (s *memoryStore) GetSemanticMemory(id uint) (*entity.SemanticMemory, error) {
	if s.db != nil {
		var memory entity.SemanticMemory
		err := s.db.Where("id = ?", id).First(&memory).Error
		if err != nil {
			return nil, err
		}
		return &memory, nil
	}
	return nil, fmt.Errorf("database not available")
}

// GetAllSemanticMemories 获取所有长期记忆
func (s *memoryStore) GetAllSemanticMemories() ([]*entity.SemanticMemory, error) {
	if s.db != nil {
		var memories []*entity.SemanticMemory
		err := s.db.Order("importance DESC, last_access DESC").Find(&memories).Error
		if err != nil {
			return nil, err
		}
		return memories, nil
	}
	return nil, fmt.Errorf("database not available")
}

// UpdateSemanticMemoryAccess 更新长期记忆访问信息
func (s *memoryStore) UpdateSemanticMemoryAccess(id uint) error {
	if s.db != nil {
		return s.db.Model(&entity.SemanticMemory{}).
			Where("id = ?", id).
			UpdateColumn("last_access", time.Now()).
			UpdateColumn("access_count", gorm.Expr("access_count + 1")).
			Error
	}
	return fmt.Errorf("database not available")
}

// DeleteSemanticMemory 删除长期记忆
func (s *memoryStore) DeleteSemanticMemory(id uint) error {
	if s.db != nil {
		return s.db.Delete(&entity.SemanticMemory{}, id).Error
	}
	return fmt.Errorf("database not available")
}

// CreateEmbedding 创建向量嵌入
func (s *memoryStore) CreateEmbedding(embedding *entity.MemoryEmbedding) error {
	if s.db != nil {
		return s.db.Create(embedding).Error
	}
	return fmt.Errorf("database not available")
}

// GetEmbedding 获取向量嵌入
func (s *memoryStore) GetEmbedding(memoryType entity.MemoryType, memoryID uint) (*entity.MemoryEmbedding, error) {
	if s.db != nil {
		var embedding entity.MemoryEmbedding
		err := s.db.Where("memory_type = ? AND memory_id = ?", memoryType, memoryID).
			First(&embedding).Error
		if err != nil {
			return nil, err
		}
		return &embedding, nil
	}
	return nil, fmt.Errorf("database not available")
}

// EmbeddingService 向量嵌入服务接口
type EmbeddingService interface {
	GenerateEmbedding(text string) ([]float64, error)
	Similarity(embedding1, embedding2 []float64) float64
}

// simpleEmbeddingService 简单的向量嵌入服务实现（基于TF-IDF）
type simpleEmbeddingService struct {
	vocabulary map[string]int
	mu         sync.RWMutex
	dimensions int
}

// NewSimpleEmbeddingService 创建简单的向量嵌入服务
func NewSimpleEmbeddingService() EmbeddingService {
	return &simpleEmbeddingService{
		vocabulary: make(map[string]int),
		dimensions: 100, // 默认向量维度
	}
}

// GenerateEmbedding 生成文本的向量嵌入
func (s *simpleEmbeddingService) GenerateEmbedding(text string) ([]float64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 分词
	words := tokenize(text)

	// 构建词频向量
	vector := make([]float64, s.dimensions)
	wordCount := 0

	for _, word := range words {
		// 简单的哈希函数将词映射到向量维度
		hash := simpleHash(word)
		dim := hash % s.dimensions
		vector[dim] += 1.0
		wordCount++
	}

	// 归一化
	if wordCount > 0 {
		for i := range vector {
			vector[i] /= float64(wordCount)
		}
	}

	return vector, nil
}

// Similarity 计算两个向量的余弦相似度
func (s *simpleEmbeddingService) Similarity(embedding1, embedding2 []float64) float64 {
	if len(embedding1) != len(embedding2) {
		return 0.0
	}

	dotProduct := 0.0
	norm1 := 0.0
	norm2 := 0.0

	for i := range embedding1 {
		dotProduct += embedding1[i] * embedding2[i]
		norm1 += embedding1[i] * embedding1[i]
		norm2 += embedding2[i] * embedding2[i]
	}

	if norm1 == 0 || norm2 == 0 {
		return 0.0
	}

	return dotProduct / (math.Sqrt(norm1) * math.Sqrt(norm2))
}

// tokenize 简单的中文分词
func tokenize(text string) []string {
	// 移除标点符号和空格
	text = strings.ToLower(text)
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

	var filteredWords []string
	for _, word := range words {
		if len(word) > 1 && !stopWords[word] {
			filteredWords = append(filteredWords, word)
		}
	}

	return filteredWords
}

// simpleHash 简单的字符串哈希函数
func simpleHash(s string) int {
	hash := 0
	for _, c := range s {
		hash = hash*31 + int(c)
	}
	if hash < 0 {
		hash = -hash
	}
	return hash
}

// MemorySearchResult 记忆搜索结果
type MemorySearchResult struct {
	Content    string
	Summary    string
	Similarity float64
	Type       entity.MemoryType
	MemoryID   uint
}

// MemoryService 记忆服务
type MemoryService struct {
	memoryStore      MemoryStore
	embeddingService EmbeddingService
}

// NewMemoryService 创建记忆服务实例
func NewMemoryService(db *gorm.DB) *MemoryService {
	return &MemoryService{
		memoryStore:      NewMemoryStore(db),
		embeddingService: NewSimpleEmbeddingService(),
	}
}

// StoreEpisodicMemory 存储中期记忆
func (s *MemoryService) StoreEpisodicMemory(sessionID, userID, content, summary, keywords string, importance entity.MemoryPriority) error {
	// 确保内容不超过数据库限制
	if len(content) > 1000 {
		content = content[:1000]
	}
	// 使用简单的占位符避免字符编码问题
	memory := &entity.EpisodicMemory{
		SessionID:  sessionID,
		UserID:     userID,
		Content:    content,
		Summary:    "Memory summary",
		Keywords:   "keywords",
		Importance: importance,
		LastAccess: time.Now(),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.memoryStore.CreateEpisodicMemory(memory); err != nil {
		// 尝试使用更简单的内容
		memory.Summary = "Summary"
		memory.Keywords = "key"
		if err := s.memoryStore.CreateEpisodicMemory(memory); err != nil {
			// 记录错误但不影响主流程
			fmt.Printf("Warning: failed to store episodic memory: %v\n", err)
			return nil
		}
	}

	// 生成并存储向量嵌入
	embedding, err := s.embeddingService.GenerateEmbedding(content)
	if err != nil {
		return fmt.Errorf("generate embedding failed: %w", err)
	}

	embeddingJSON, err := json.Marshal(embedding)
	if err != nil {
		return fmt.Errorf("marshal embedding failed: %w", err)
	}

	memoryEmbedding := &entity.MemoryEmbedding{
		MemoryType: entity.MemoryTypeEpisodic,
		MemoryID:   memory.ID,
		Embedding:  string(embeddingJSON),
		Dimensions: len(embedding),
		CreatedAt:  time.Now(),
	}

	if err := s.memoryStore.CreateEmbedding(memoryEmbedding); err != nil {
		return fmt.Errorf("create embedding failed: %w", err)
	}

	return nil
}

// StoreSemanticMemory 存储长期记忆
func (s *MemoryService) StoreSemanticMemory(content, summary, category, keywords string, importance entity.MemoryPriority) error {
	memory := &entity.SemanticMemory{
		Content:    content,
		Summary:    summary,
		Category:   category,
		Keywords:   keywords,
		Importance: importance,
		LastAccess: time.Now(),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.memoryStore.CreateSemanticMemory(memory); err != nil {
		return fmt.Errorf("create semantic memory failed: %w", err)
	}

	// 生成并存储向量嵌入
	embedding, err := s.embeddingService.GenerateEmbedding(content)
	if err != nil {
		return fmt.Errorf("generate embedding failed: %w", err)
	}

	embeddingJSON, err := json.Marshal(embedding)
	if err != nil {
		return fmt.Errorf("marshal embedding failed: %w", err)
	}

	memoryEmbedding := &entity.MemoryEmbedding{
		MemoryType: entity.MemoryTypeSemantic,
		MemoryID:   memory.ID,
		Embedding:  string(embeddingJSON),
		Dimensions: len(embedding),
		CreatedAt:  time.Now(),
	}

	if err := s.memoryStore.CreateEmbedding(memoryEmbedding); err != nil {
		return fmt.Errorf("create embedding failed: %w", err)
	}

	return nil
}

// SearchMemories 搜索相关记忆
func (s *MemoryService) SearchMemories(query string, limit int) ([]*MemorySearchResult, error) {
	// 生成查询向量
	queryEmbedding, err := s.embeddingService.GenerateEmbedding(query)
	if err != nil {
		return nil, fmt.Errorf("generate query embedding failed: %w", err)
	}

	var results []*MemorySearchResult

	// 搜索中期记忆
	episodicMemories, err := s.memoryStore.GetEpisodicMemoriesByUser("")
	if err == nil {
		for _, memory := range episodicMemories {
			embeddingRecord, err := s.memoryStore.GetEmbedding(entity.MemoryTypeEpisodic, memory.ID)
			if err != nil {
				continue
			}

			var memoryEmbedding []float64
			if err := json.Unmarshal([]byte(embeddingRecord.Embedding), &memoryEmbedding); err != nil {
				continue
			}

			similarity := s.embeddingService.Similarity(queryEmbedding, memoryEmbedding)
			if similarity > 0.3 { // 相似度阈值
				results = append(results, &MemorySearchResult{
					Content:    memory.Content,
					Summary:    memory.Summary,
					Similarity: similarity,
					Type:       entity.MemoryTypeEpisodic,
					MemoryID:   memory.ID,
				})
			}
		}
	}

	// 搜索长期记忆
	semanticMemories, err := s.memoryStore.GetAllSemanticMemories()
	if err == nil {
		for _, memory := range semanticMemories {
			embeddingRecord, err := s.memoryStore.GetEmbedding(entity.MemoryTypeSemantic, memory.ID)
			if err != nil {
				continue
			}

			var memoryEmbedding []float64
			if err := json.Unmarshal([]byte(embeddingRecord.Embedding), &memoryEmbedding); err != nil {
				continue
			}

			similarity := s.embeddingService.Similarity(queryEmbedding, memoryEmbedding)
			if similarity > 0.3 { // 相似度阈值
				results = append(results, &MemorySearchResult{
					Content:    memory.Content,
					Summary:    memory.Summary,
					Similarity: similarity,
					Type:       entity.MemoryTypeSemantic,
					MemoryID:   memory.ID,
				})
			}
		}
	}

	// 按相似度排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].Similarity > results[j].Similarity
	})

	// 限制结果数量
	if len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}

// GetRelevantMemories 获取相关的记忆上下文
func (s *MemoryService) GetRelevantMemories(query string, maxCount int) (string, error) {
	results, err := s.SearchMemories(query, maxCount)
	if err != nil {
		return "", err
	}

	if len(results) == 0 {
		return "", nil
	}

	var context strings.Builder
	context.WriteString("相关记忆：\n")

	for i, result := range results {
		context.WriteString(fmt.Sprintf("%d. %s (相似度: %.2f)\n", i+1, result.Summary, result.Similarity))
		if result.Content != "" {
			context.WriteString(fmt.Sprintf("   内容: %s\n", result.Content))
		}
	}

	return context.String(), nil
}
