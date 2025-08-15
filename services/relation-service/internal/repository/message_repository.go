package repository

import (
	"context"
	"time"

	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/model"
	"gorm.io/gorm"
)

// relationRepository 消息仓库接口
type relationRepository interface {
	Create(ctx context.Context, relation *model.relation) error
	CreateBatch(ctx context.Context, relations []*model.relation) error
	GetByID(ctx context.Context, id uint) (*model.relation, error)
	GetByChatID(ctx context.Context, chatID uint, userID uint, before time.Time, limit int) ([]*model.relation, error)
	GetRecentByChatID(ctx context.Context, chatID uint, userID uint, limit int) ([]*model.relation, error)
	Update(ctx context.Context, relation *model.relation) error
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

// relationReadReceiptRepository 消息已读回执仓库接口
type relationReadReceiptRepository interface {
	Create(ctx context.Context, receipt *model.relationReadReceipt) error
	CreateBatch(ctx context.Context, receipts []*model.relationReadReceipt) error
	GetByrelationID(ctx context.Context, relationID uint) ([]*model.relationReadReceipt, error)
	GetByUserID(ctx context.Context, userID uint) ([]*model.relationReadReceipt, error)
	MarkAsRead(ctx context.Context, relationID, userID uint) error
	GetUnreadCount(ctx context.Context, chatID, userID uint) (int64, error)
}

// relationRepository 消息仓库实现
type relationRepository struct {
	db *gorm.DB
}

// NewrelationRepository 创建消息仓库实例
func NewrelationRepository(db *gorm.DB) relationRepository {
	return &relationRepository{db: db}
}

func (r *relationRepository) Create(ctx context.Context, relation *model.relation) error {
	return r.db.WithContext(ctx).Create(relation).Error
}

func (r *relationRepository) CreateBatch(ctx context.Context, relations []*model.relation) error {
	return r.db.WithContext(ctx).CreateInBatches(relations, 100).Error
}

func (r *relationRepository) GetByID(ctx context.Context, id uint) (*model.relation, error) {
	var relation model.relation
	err := r.db.WithContext(ctx).Preload("Sender").Preload("Reply").First(&relation, id).Error
	if err != nil {
		return nil, err
	}
	return &relation, nil
}

func (r *relationRepository) GetByChatID(ctx context.Context, chatID uint, userID uint, before time.Time, limit int) ([]*model.relation, error) {
	var relations []*model.relation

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
		Model(&model.relation{}).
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

	err = query.Limit(limit).Find(&relations).Error
	return relations, err
}

func (r *relationRepository) GetRecentByChatID(ctx context.Context, chatID uint, userID uint, limit int) ([]*model.relation, error) {
	return r.GetByChatID(ctx, chatID, userID, time.Time{}, limit)
}

func (r *relationRepository) Update(ctx context.Context, relation *model.relation) error {
	return r.db.WithContext(ctx).Save(relation).Error
}

func (r *relationRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.relation{}, id).Error
}

func (r *relationRepository) MarkAsDeleted(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&model.relation{}).Where("id = ?", id).Update("is_deleted", true).Error
}

func (r *relationRepository) GetUnreadCount(ctx context.Context, chatID, userID uint) (int64, error) {
	var count int64

	// 获取用户在该聊天室的最后阅读时间
	var lastReadTime time.Time
	err := r.db.WithContext(ctx).
		Raw("SELECT COALESCE(MAX(read_at), '1970-01-01') FROM relation_read_receipts WHERE user_id = ? AND relation_id IN (SELECT id FROM relations WHERE chat_id = ?)", userID, chatID).
		Scan(&lastReadTime).Error
	if err != nil {
		return 0, err
	}

	// 计算未读消息数量
	err = r.db.WithContext(ctx).
		Model(&model.relation{}).
		Where("chat_id = ? AND sender_id != ? AND is_deleted = ? AND created_at > ?",
			chatID, userID, false, lastReadTime).
		Count(&count).Error

	return count, err
}

func (r *relationRepository) GetTotalUnreadCount(ctx context.Context, userID uint) (int64, error) {
	var count int64

	// 获取用户参与的所有聊天室
	subQuery := r.db.WithContext(ctx).
		Model(&model.ChatMember{}).
		Select("chat_id").
		Where("user_id = ? AND is_deleted = ?", userID, false)

	// 计算所有聊天室的总未读消息数量
	err := r.db.WithContext(ctx).
		Raw("SELECT COUNT(*) FROM relations m WHERE m.chat_id IN (?) AND m.sender_id != ? AND m.is_deleted = ? AND m.created_at > COALESCE((SELECT MAX(read_at) FROM relation_read_receipts WHERE user_id = ? AND relation_id IN (SELECT id FROM relations WHERE chat_id = m.chat_id)), '1970-01-01')", subQuery, userID, false, userID).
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

// relationReadReceiptRepository 消息已读回执仓库实现
type relationReadReceiptRepository struct {
	db *gorm.DB
}

// NewrelationReadReceiptRepository 创建消息已读回执仓库实例
func NewrelationReadReceiptRepository(db *gorm.DB) relationReadReceiptRepository {
	return &relationReadReceiptRepository{db: db}
}

func (r *relationReadReceiptRepository) Create(ctx context.Context, receipt *model.relationReadReceipt) error {
	return r.db.WithContext(ctx).Create(receipt).Error
}

func (r *relationReadReceiptRepository) CreateBatch(ctx context.Context, receipts []*model.relationReadReceipt) error {
	return r.db.WithContext(ctx).CreateInBatches(receipts, 100).Error
}

func (r *relationReadReceiptRepository) GetByrelationID(ctx context.Context, relationID uint) ([]*model.relationReadReceipt, error) {
	var receipts []*model.relationReadReceipt
	err := r.db.WithContext(ctx).
		Where("relation_id = ?", relationID).
		Preload("User").
		Find(&receipts).Error
	return receipts, err
}

func (r *relationReadReceiptRepository) GetByUserID(ctx context.Context, userID uint) ([]*model.relationReadReceipt, error) {
	var receipts []*model.relationReadReceipt
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Preload("relation").
		Find(&receipts).Error
	return receipts, err
}

func (r *relationReadReceiptRepository) MarkAsRead(ctx context.Context, relationID, userID uint) error {
	// 检查是否已存在
	var existing model.relationReadReceipt
	err := r.db.WithContext(ctx).
		Where("relation_id = ? AND user_id = ?", relationID, userID).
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
			Create(&model.relationReadReceipt{
				relationID: relationID,
				UserID:     userID,
				ReadAt:     time.Now(),
			}).Error
	}

	return err
}

func (r *relationReadReceiptRepository) GetUnreadCount(ctx context.Context, chatID, userID uint) (int64, error) {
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
		Model(&model.relation{}).
		Where("chat_id = ? AND sender_id != ? AND is_deleted = ?", chatID, userID, false).
		Where("id NOT IN (?)",
			r.db.Model(&model.relationReadReceipt{}).
				Select("relation_id").
				Where("user_id = ?", userID),
		)

	// 如果用户删除了会话，只计算删除时间之后的消息
	if deletedAt != nil {
		query = query.Where("created_at > ?", *deletedAt)
	}

	err = query.Count(&count).Error
	return count, err
}
