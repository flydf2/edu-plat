package entity

import (
	"time"
)

// MemoryType 记忆类型枚举
type MemoryType string

const (
	MemoryTypeEpisodic MemoryType = "episodic" // 中期记忆：对话片段
	MemoryTypeSemantic MemoryType = "semantic" // 长期记忆：知识和事实
	MemoryTypeWorking  MemoryType = "working"  // 短期记忆：当前会话
)

// MemoryPriority 记忆优先级
type MemoryPriority int

const (
	PriorityLow    MemoryPriority = 1
	PriorityMedium MemoryPriority = 2
	PriorityHigh   MemoryPriority = 3
	PriorityCritical MemoryPriority = 4
)

// EpisodicMemory 中期记忆实体：存储重要的对话片段和事件
type EpisodicMemory struct {
	ID          uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	SessionID   string         `gorm:"type:varchar(36);index" json:"session_id"`
	UserID      string         `gorm:"type:varchar(36);index" json:"user_id"` // 用户ID，支持跨会话记忆
	Content     string         `gorm:"type:text" json:"content"`           // 记忆内容
	Summary     string         `gorm:"type:text" json:"summary"`           // 记忆摘要
	Keywords    string         `gorm:"type:text" json:"keywords"`          // 关键词，逗号分隔
	Importance  MemoryPriority `gorm:"type:int" json:"importance"`         // 重要性
	AccessCount int            `gorm:"type:int;default:0" json:"access_count"` // 访问次数
	LastAccess  time.Time      `gorm:"type:datetime" json:"last_access"`   // 最后访问时间
	CreatedAt   time.Time      `gorm:"type:datetime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"type:datetime" json:"updated_at"`
}

// TableName 指定表名
func (EpisodicMemory) TableName() string {
	return "episodic_memories"
}

// SemanticMemory 长期记忆实体：存储知识和事实
type SemanticMemory struct {
	ID          uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Content     string         `gorm:"type:text" json:"content"`     // 知识内容
	Summary     string         `gorm:"type:text" json:"summary"`     // 知识摘要
	Category    string         `gorm:"type:varchar(100)" json:"category"` // 知识分类
	Keywords    string         `gorm:"type:text" json:"keywords"`    // 关键词，逗号分隔
	Importance  MemoryPriority `gorm:"type:int" json:"importance"`  // 重要性
	AccessCount int            `gorm:"type:int;default:0" json:"access_count"` // 访问次数
	LastAccess  time.Time      `gorm:"type:datetime" json:"last_access"`   // 最后访问时间
	CreatedAt   time.Time      `gorm:"type:datetime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"type:datetime" json:"updated_at"`
}

// TableName 指定表名
func (SemanticMemory) TableName() string {
	return "semantic_memories"
}

// MemoryEmbedding 向量嵌入实体：存储文本的向量表示
type MemoryEmbedding struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	MemoryType  MemoryType `gorm:"type:varchar(20);index" json:"memory_type"` // 记忆类型
	MemoryID   uint      `gorm:"type:int;index" json:"memory_id"`          // 关联的记忆ID
	Embedding  string    `gorm:"type:text" json:"embedding"`              // 向量数据，JSON格式
	Dimensions int       `gorm:"type:int" json:"dimensions"`             // 向量维度
	CreatedAt time.Time `gorm:"type:datetime" json:"created_at"`
}

// TableName 指定表名
func (MemoryEmbedding) TableName() string {
	return "memory_embeddings"
}