package repository

import (
	"context"
	"time"

	"github.com/edt-platform/service-edt-plat/services/message-service/internal/model"
	"gorm.io/gorm"
)

// MessageRepository 消息仓库接口
type MessageRepository interface {
	Create(ctx context.Context, message *model.Message) error
	CreateBatch(ctx context.Context, messages []*model.Message) error
	GetByID(ctx context.Context, id uint) (*model.Message, error)
	GetByChatID(ctx context.Context, chatID uint, userID uint, before time.Time, limit int) ([]*model.Message, error)
	GetRecentByChatID(ctx context.Context, chatID uint, userID uint, limit int) ([]*model.Message, error)
	Update(ctx context.Context, message *model.Message) error
	Delete(ctx context.Context, id uint) error
	MarkAsDeleted(ctx context.Context, id uint) error
	GetUnreadCount(ctx context.Context, chatID, userID uint) (int64, error)
	GetTotalUnreadCount(ctx context.Context, userID uint) (int64, error)
}

// ChatRepository 聊天室仓库接口
type ChatRepository interface {
	Create(ctx context.Context, chat *model.Chat) error
	GetByID(ctx context.Context, id uint) (*model.Chat, error)
	GetPrivateChat(ctx context.Context, userID1, userID2 uint) (*model.Chat, error)
	GetUserChats(ctx context.Context, userID uint, page, pageSize int) ([]*model.Chat, int64, error)
	Update(ctx context.Context, chat *model.Chat) error
	Delete(ctx context.Context, id uint) error
}

// ChatMemberRepository 聊天成员仓库接口
type ChatMemberRepository interface {
	Create(ctx context.Context, member *model.ChatMember) error
	CreateBatch(ctx context.Context, members []*model.ChatMember) error
	GetByChatID(ctx context.Context, chatID uint) ([]*model.ChatMember, error)
	GetByUserID(ctx context.Context, userID uint) ([]*model.ChatMember, error)
	GetMember(ctx context.Context, chatID, userID uint) (*model.ChatMember, error)
	Update(ctx context.Context, member *model.ChatMember) error
	Delete(ctx context.Context, chatID, userID uint) error
	SoftDelete(ctx context.Context, chatID, userID uint) error
}

// MessageReadReceiptRepository 消息已读回执仓库接口
type MessageReadReceiptRepository interface {
	Create(ctx context.Context, receipt *model.MessageReadReceipt) error
	CreateBatch(ctx context.Context, receipts []*model.MessageReadReceipt) error
	GetByMessageID(ctx context.Context, messageID uint) ([]*model.MessageReadReceipt, error)
	GetByUserID(ctx context.Context, userID uint) ([]*model.MessageReadReceipt, error)
	MarkAsRead(ctx context.Context, messageID, userID uint) error
	GetUnreadCount(ctx context.Context, chatID, userID uint) (int64, error)
}

// messageRepository 消息仓库实现
type messageRepository struct {
	db *gorm.DB
}

// NewMessageRepository 创建消息仓库实例
func NewMessageRepository(db *gorm.DB) MessageRepository {
	return &messageRepository{db: db}
}

func (r *messageRepository) Create(ctx context.Context, message *model.Message) error {
	return r.db.WithContext(ctx).Create(message).Error
}

func (r *messageRepository) CreateBatch(ctx context.Context, messages []*model.Message) error {
	return r.db.WithContext(ctx).CreateInBatches(messages, 100).Error
}

func (r *messageRepository) GetByID(ctx context.Context, id uint) (*model.Message, error) {
	var message model.Message
	err := r.db.WithContext(ctx).Preload("Sender").Preload("Reply").First(&message, id).Error
	if err != nil {
		return nil, err
	}
	return &message, nil
}

func (r *messageRepository) GetByChatID(ctx context.Context, chatID uint, userID uint, before time.Time, limit int) ([]*model.Message, error) {
	var messages []*model.Message
	
	// 获取用户的删除时间
	var member model.ChatMember
	err := r.db.WithContext(ctx).
		Where("chat_id = ? AND user_id = ?", chatID, userID).
		First(&member).Error
	
	var deletedAt *time.Time
	if err == nil && member.IsDeleted {
		deletedAt = member.DeletedAt
	}
	
	query := r.db.WithContext(ctx).
		Model(&model.Message{}).
		Where("chat_id = ? AND is_deleted = ?", chatID, false).
		Preload("Sender").
		Preload("Reply").
		Order("created_at DESC")
	
	// 如果用户删除了会话，只显示删除时间之后的消息
	if deletedAt != nil {
		query = query.Where("created_at > ?", *deletedAt)
	}
	
	if !before.IsZero() {
		query = query.Where("created_at < ?", before)
	}
	
	err = query.Limit(limit).Find(&messages).Error
	return messages, err
}

func (r *messageRepository) GetRecentByChatID(ctx context.Context, chatID uint, userID uint, limit int) ([]*model.Message, error) {
	return r.GetByChatID(ctx, chatID, userID, time.Time{}, limit)
}

func (r *messageRepository) Update(ctx context.Context, message *model.Message) error {
	return r.db.WithContext(ctx).Save(message).Error
}

func (r *messageRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Message{}, id).Error
}

func (r *messageRepository) MarkAsDeleted(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&model.Message{}).Where("id = ?", id).Update("is_deleted", true).Error
}

func (r *messageRepository) GetUnreadCount(ctx context.Context, chatID, userID uint) (int64, error) {
	var count int64
	
	// 获取用户在该聊天室的最后阅读时间
	var lastReadTime time.Time
	err := r.db.WithContext(ctx).
		Raw("SELECT COALESCE(MAX(read_at), '1970-01-01') FROM message_read_receipts WHERE user_id = ? AND message_id IN (SELECT id FROM messages WHERE chat_id = ?)", userID, chatID).
		Scan(&lastReadTime).Error
	if err != nil {
		return 0, err
	}
	
	// 计算未读消息数量
	err = r.db.WithContext(ctx).
		Model(&model.Message{}).
		Where("chat_id = ? AND sender_id != ? AND is_deleted = ? AND created_at > ?", 
			chatID, userID, false, lastReadTime).
		Count(&count).Error
	
	return count, err
}

func (r *messageRepository) GetTotalUnreadCount(ctx context.Context, userID uint) (int64, error) {
	var count int64
	
	// 获取用户参与的所有聊天室
	subQuery := r.db.WithContext(ctx).
		Model(&model.ChatMember{}).
		Select("chat_id").
		Where("user_id = ? AND is_deleted = ?", userID, false)
	
	// 计算所有聊天室的总未读消息数量
	err := r.db.WithContext(ctx).
		Raw("SELECT COUNT(*) FROM messages m WHERE m.chat_id IN (?) AND m.sender_id != ? AND m.is_deleted = ? AND m.created_at > COALESCE((SELECT MAX(read_at) FROM message_read_receipts WHERE user_id = ? AND message_id IN (SELECT id FROM messages WHERE chat_id = m.chat_id)), '1970-01-01')", subQuery, userID, false, userID).
		Scan(&count).Error
	
	return count, err
}

// chatRepository 聊天室仓库实现
type chatRepository struct {
	db *gorm.DB
}

// NewChatRepository 创建聊天室仓库实例
func NewChatRepository(db *gorm.DB) ChatRepository {
	return &chatRepository{db: db}
}

func (r *chatRepository) Create(ctx context.Context, chat *model.Chat) error {
	return r.db.WithContext(ctx).Create(chat).Error
}

func (r *chatRepository) GetByID(ctx context.Context, id uint) (*model.Chat, error) {
	var chat model.Chat
	err := r.db.WithContext(ctx).Preload("Creator").Preload("Members.User").First(&chat, id).Error
	if err != nil {
		return nil, err
	}
	return &chat, nil
}

func (r *chatRepository) GetPrivateChat(ctx context.Context, userID1, userID2 uint) (*model.Chat, error) {
	var chat model.Chat
	
	// 查找两人私聊
	subQuery1 := r.db.WithContext(ctx).
		Model(&model.ChatMember{}).
		Select("chat_id").
		Where("user_id = ? AND is_deleted = ?", userID1, false)
	
	subQuery2 := r.db.WithContext(ctx).
		Model(&model.ChatMember{}).
		Select("chat_id").
		Where("user_id = ? AND is_deleted = ?", userID2, false)
	
	err := r.db.WithContext(ctx).
		Where("type = ? AND id IN (?) AND id IN (?)", "private", subQuery1, subQuery2).
		First(&chat).Error
	
	if err != nil {
		return nil, err
	}
	
	return &chat, nil
}

func (r *chatRepository) GetUserChats(ctx context.Context, userID uint, page, pageSize int) ([]*model.Chat, int64, error) {
	var chats []*model.Chat
	var total int64
	
	// 获取用户参与的聊天室
	subQuery := r.db.WithContext(ctx).
		Model(&model.ChatMember{}).
		Select("chat_id").
		Where("user_id = ? AND is_deleted = ?", userID, false)
	
	// 计算总数
	r.db.WithContext(ctx).
		Model(&model.Chat{}).
		Where("id IN (?)", subQuery).
		Count(&total)
	
	// 获取分页数据
	err := r.db.WithContext(ctx).
		Where("id IN (?)", subQuery).
		Preload("Creator").
		Preload("Members.User").
		Order("updated_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&chats).Error
	
	return chats, total, err
}

func (r *chatRepository) Update(ctx context.Context, chat *model.Chat) error {
	return r.db.WithContext(ctx).Save(chat).Error
}

func (r *chatRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Chat{}, id).Error
}

// chatMemberRepository 聊天成员仓库实现
type chatMemberRepository struct {
	db *gorm.DB
}

// NewChatMemberRepository 创建聊天成员仓库实例
func NewChatMemberRepository(db *gorm.DB) ChatMemberRepository {
	return &chatMemberRepository{db: db}
}

func (r *chatMemberRepository) Create(ctx context.Context, member *model.ChatMember) error {
	return r.db.WithContext(ctx).Create(member).Error
}

func (r *chatMemberRepository) CreateBatch(ctx context.Context, members []*model.ChatMember) error {
	return r.db.WithContext(ctx).CreateInBatches(members, 100).Error
}

func (r *chatMemberRepository) GetByChatID(ctx context.Context, chatID uint) ([]*model.ChatMember, error) {
	var members []*model.ChatMember
	err := r.db.WithContext(ctx).
		Where("chat_id = ? AND is_deleted = ?", chatID, false).
		Preload("User").
		Find(&members).Error
	return members, err
}

func (r *chatMemberRepository) GetByUserID(ctx context.Context, userID uint) ([]*model.ChatMember, error) {
	var members []*model.ChatMember
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND is_deleted = ?", userID, false).
		Preload("Chat").
		Find(&members).Error
	return members, err
}

func (r *chatMemberRepository) GetMember(ctx context.Context, chatID, userID uint) (*model.ChatMember, error) {
	var member model.ChatMember
	err := r.db.WithContext(ctx).
		Where("chat_id = ? AND user_id = ?", chatID, userID).
		First(&member).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *chatMemberRepository) Update(ctx context.Context, member *model.ChatMember) error {
	return r.db.WithContext(ctx).Save(member).Error
}

func (r *chatMemberRepository) Delete(ctx context.Context, chatID, userID uint) error {
	return r.db.WithContext(ctx).
		Where("chat_id = ? AND user_id = ?", chatID, userID).
		Delete(&model.ChatMember{}).Error
}

func (r *chatMemberRepository) SoftDelete(ctx context.Context, chatID, userID uint) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&model.ChatMember{}).
		Where("chat_id = ? AND user_id = ?", chatID, userID).
		Updates(map[string]interface{}{
			"is_deleted": true,
			"deleted_at": now,
		}).Error
}

// messageReadReceiptRepository 消息已读回执仓库实现
type messageReadReceiptRepository struct {
	db *gorm.DB
}

// NewMessageReadReceiptRepository 创建消息已读回执仓库实例
func NewMessageReadReceiptRepository(db *gorm.DB) MessageReadReceiptRepository {
	return &messageReadReceiptRepository{db: db}
}

func (r *messageReadReceiptRepository) Create(ctx context.Context, receipt *model.MessageReadReceipt) error {
	return r.db.WithContext(ctx).Create(receipt).Error
}

func (r *messageReadReceiptRepository) CreateBatch(ctx context.Context, receipts []*model.MessageReadReceipt) error {
	return r.db.WithContext(ctx).CreateInBatches(receipts, 100).Error
}

func (r *messageReadReceiptRepository) GetByMessageID(ctx context.Context, messageID uint) ([]*model.MessageReadReceipt, error) {
	var receipts []*model.MessageReadReceipt
	err := r.db.WithContext(ctx).
		Where("message_id = ?", messageID).
		Preload("User").
		Find(&receipts).Error
	return receipts, err
}

func (r *messageReadReceiptRepository) GetByUserID(ctx context.Context, userID uint) ([]*model.MessageReadReceipt, error) {
	var receipts []*model.MessageReadReceipt
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Preload("Message").
		Find(&receipts).Error
	return receipts, err
}

func (r *messageReadReceiptRepository) MarkAsRead(ctx context.Context, messageID, userID uint) error {
	// 检查是否已存在
	var existing model.MessageReadReceipt
	err := r.db.WithContext(ctx).
		Where("message_id = ? AND user_id = ?", messageID, userID).
		First(&existing).Error
	if err == nil {
		// 已存在，更新read_at
		return r.db.WithContext(ctx).
			Model(&existing).
			Update("read_at", time.Now()).Error
	}

	if err == gorm.ErrRecordNotFound {
		// 不存在，创建新的
		return r.db.WithContext(ctx).
			Create(&model.MessageReadReceipt{
				MessageID: messageID,
				UserID:    userID,
				ReadAt:    time.Now(),
			}).Error
	}

	return err
}

func (r *messageReadReceiptRepository) GetUnreadCount(ctx context.Context, chatID, userID uint) (int64, error) {
	var count int64
	
	// 获取用户删除会话的时间
	var member model.ChatMember
	err := r.db.WithContext(ctx).
		Where("chat_id = ? AND user_id = ?", chatID, userID).
		First(&member).Error
	
	var deletedAt *time.Time
	if err == nil && member.IsDeleted {
		deletedAt = member.DeletedAt
	}
	
	query := r.db.WithContext(ctx).
		Model(&model.Message{}).
		Where("chat_id = ? AND sender_id != ? AND is_deleted = ?", chatID, userID, false).
		Where("id NOT IN (?)", 
			r.db.Model(&model.MessageReadReceipt{}).
			Select("message_id").
			Where("user_id = ?", userID),
		)
	
	// 如果用户删除了会话，只计算删除时间之后的消息
	if deletedAt != nil {
		query = query.Where("created_at > ?", *deletedAt)
	}
	
	err = query.Count(&count).Error
	return count, err
}