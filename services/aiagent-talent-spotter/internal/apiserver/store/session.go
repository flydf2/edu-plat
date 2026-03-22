package store

import (
	"sync"

	"github.com/flydf2/edu-plat/services/aiagent-talent-spotter/internal/apiserver/model/entity"
	"gorm.io/gorm"
)

// SessionStore 会话存储接口
type SessionStore interface {
	Create(session *entity.Session) error
	Get(sessionID string) (*entity.Session, error)
	Delete(sessionID string) error
	GetAll() ([]*entity.Session, error)
	GetAllWithPagination(page, pageSize int) ([]*entity.Session, int64, error)
}

// MessageStore 消息存储接口
type MessageStore interface {
	Create(message *entity.Message) error
	GetBySessionID(sessionID string) ([]*entity.Message, error)
}

// sessionStore 会话存储实现
type sessionStore struct {
	db *gorm.DB
	// 内存存储，用于数据库连接失败时
	sessions map[string]*entity.Session
	mutex    sync.RWMutex
}

// NewSessionStore 创建会话存储实例
func NewSessionStore(db *gorm.DB) SessionStore {
	return &sessionStore{
		db:       db,
		sessions: make(map[string]*entity.Session),
	}
}

// Create 创建会话
func (s *sessionStore) Create(session *entity.Session) error {
	if s.db != nil {
		return s.db.Create(session).Error
	}
	// 使用内存存储
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.sessions[session.ID] = session
	return nil
}

// Get 获取会话
func (s *sessionStore) Get(sessionID string) (*entity.Session, error) {
	if s.db != nil {
		var session entity.Session
		err := s.db.Where("id = ?", sessionID).First(&session).Error
		if err != nil {
			return nil, err
		}
		return &session, nil
	}
	// 使用内存存储
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	session, ok := s.sessions[sessionID]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return session, nil
}

// Delete 删除会话
func (s *sessionStore) Delete(sessionID string) error {
	if s.db != nil {
		// 先删除相关的消息
		if err := s.db.Where("session_id = ?", sessionID).Delete(&entity.Message{}).Error; err != nil {
			return err
		}
		// 再删除会话
		return s.db.Where("id = ?", sessionID).Delete(&entity.Session{}).Error
	}
	// 使用内存存储
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.sessions, sessionID)
	return nil
}

// GetAll 获取所有会话
func (s *sessionStore) GetAll() ([]*entity.Session, error) {
	if s.db != nil {
		var sessions []*entity.Session
		err := s.db.Order("updated_at desc").Find(&sessions).Error
		if err != nil {
			return nil, err
		}
		return sessions, nil
	}
	// 使用内存存储
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	var sessions []*entity.Session
	for _, session := range s.sessions {
		sessions = append(sessions, session)
	}
	// 按 updated_at 降序排序
	for i := 0; i < len(sessions); i++ {
		for j := i + 1; j < len(sessions); j++ {
			if sessions[i].UpdatedAt.Before(sessions[j].UpdatedAt) {
				sessions[i], sessions[j] = sessions[j], sessions[i]
			}
		}
	}
	return sessions, nil
}

// GetAllWithPagination 分页获取所有会话
func (s *sessionStore) GetAllWithPagination(page, pageSize int) ([]*entity.Session, int64, error) {
	if s.db != nil {
		var sessions []*entity.Session
		var total int64

		// 计算总数
		if err := s.db.Model(&entity.Session{}).Count(&total).Error; err != nil {
			return nil, 0, err
		}

		// 分页查询
		offset := (page - 1) * pageSize
		err := s.db.Order("updated_at desc").Offset(offset).Limit(pageSize).Find(&sessions).Error
		if err != nil {
			return nil, 0, err
		}

		return sessions, total, nil
	}

	// 使用内存存储
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// 转换为切片并排序
	var sessions []*entity.Session
	for _, session := range s.sessions {
		sessions = append(sessions, session)
	}

	// 按 updated_at 降序排序
	for i := 0; i < len(sessions); i++ {
		for j := i + 1; j < len(sessions); j++ {
			if sessions[i].UpdatedAt.Before(sessions[j].UpdatedAt) {
				sessions[i], sessions[j] = sessions[j], sessions[i]
			}
		}
	}

	// 计算总数和分页
	total := int64(len(sessions))
	offset := (page - 1) * pageSize
	end := offset + pageSize

	if offset >= len(sessions) {
		return []*entity.Session{}, total, nil
	}

	if end > len(sessions) {
		end = len(sessions)
	}

	return sessions[offset:end], total, nil
}

// messageStore 消息存储实现
type messageStore struct {
	db *gorm.DB
	// 内存存储，用于数据库连接失败时
	messages map[string][]*entity.Message
	mutex    sync.RWMutex
}

// NewMessageStore 创建消息存储实例
func NewMessageStore(db *gorm.DB) MessageStore {
	return &messageStore{
		db:       db,
		messages: make(map[string][]*entity.Message),
	}
}

// Create 创建消息
func (m *messageStore) Create(message *entity.Message) error {
	if m.db != nil {
		return m.db.Create(message).Error
	}
	// 使用内存存储
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.messages[message.SessionID] = append(m.messages[message.SessionID], message)
	return nil
}

// GetBySessionID 获取会话的所有消息
func (m *messageStore) GetBySessionID(sessionID string) ([]*entity.Message, error) {
	if m.db != nil {
		var messages []*entity.Message
		err := m.db.Where("session_id = ?", sessionID).Order("created_at asc").Find(&messages).Error
		if err != nil {
			return nil, err
		}
		return messages, nil
	}
	// 使用内存存储
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	messages, ok := m.messages[sessionID]
	if !ok {
		return []*entity.Message{}, nil
	}
	return messages, nil
}
