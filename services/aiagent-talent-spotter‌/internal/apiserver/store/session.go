package store

import (
	"sync"

	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"gorm.io/gorm"
)

// SessionStore 会话存储接口
type SessionStore interface {
	Create(session *entity.Session) error
	Get(sessionID string) (*entity.Session, error)
	Delete(sessionID string) error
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
