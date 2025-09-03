package repository

import (
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"gorm.io/gorm"
)

// LiveChatRepository 直播聊天仓库接口
type LiveChatRepository interface {
	Create(chat *model.LiveChat) error
	GetByID(id uint) (*model.LiveChat, error)
	GetRoomChats(roomID string, page, pageSize int) ([]*model.LiveChat, int64, error)
	GetRecentChats(roomID string, limit int) ([]*model.LiveChat, error)
	Update(chat *model.LiveChat) error
	Delete(id uint) error
	GetChatCount(roomID string) (int64, error)
}

// liveChatRepository 直播聊天仓库实现
type liveChatRepository struct {
	db *gorm.DB
}

// NewLiveChatRepository 创建直播聊天仓库实例
func NewLiveChatRepository(db *gorm.DB) LiveChatRepository {
	return &liveChatRepository{db: db}
}

// Create 创建聊天消息
func (r *liveChatRepository) Create(chat *model.LiveChat) error {
	return r.db.Create(chat).Error
}

// GetByID 根据ID获取聊天消息
func (r *liveChatRepository) GetByID(id uint) (*model.LiveChat, error) {
	var chat model.LiveChat
	err := r.db.Preload("User").Where("id = ? AND is_deleted = ?", id, false).First(&chat).Error
	if err != nil {
		return nil, err
	}
	return &chat, nil
}

// GetRoomChats 获取房间聊天记录（分页）
func (r *liveChatRepository) GetRoomChats(roomID string, page, pageSize int) ([]*model.LiveChat, int64, error) {
	var chats []*model.LiveChat
	var total int64

	query := r.db.Model(&model.LiveChat{}).Preload("User").
		Where("room_id = ? AND is_deleted = ?", roomID, false)

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&chats).Error

	return chats, total, err
}

// GetRecentChats 获取最近的聊天消息
func (r *liveChatRepository) GetRecentChats(roomID string, limit int) ([]*model.LiveChat, error) {
	var chats []*model.LiveChat
	err := r.db.Preload("User").
		Where("room_id = ? AND is_deleted = ?", roomID, false).
		Order("created_at DESC").
		Limit(limit).
		Find(&chats).Error
	return chats, err
}

// Update 更新聊天消息
func (r *liveChatRepository) Update(chat *model.LiveChat) error {
	return r.db.Save(chat).Error
}

// Delete 删除聊天消息（软删除）
func (r *liveChatRepository) Delete(id uint) error {
	return r.db.Model(&model.LiveChat{}).Where("id = ?", id).Update("is_deleted", true).Error
}

// GetChatCount 获取房间聊天消息数量
func (r *liveChatRepository) GetChatCount(roomID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.LiveChat{}).
		Where("room_id = ? AND is_deleted = ?", roomID, false).
		Count(&count).Error
	return count, err
}
