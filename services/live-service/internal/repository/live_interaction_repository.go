package repository

import (
	"time"

	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model"
	"gorm.io/gorm"
)

// LiveInteractionRepository 直播互动仓库接口
type LiveInteractionRepository interface {
	// 创建互动记录
	Create(interaction *model.LiveInteraction) error
	// 获取直播间互动列表
	GetRoomInteractions(roomID string, interactionType model.LiveInteractionType, page, pageSize int) ([]model.LiveInteraction, int64, error)
	// 获取用户在直播间的互动记录
	GetUserRoomInteractions(roomID string, userID uint64, page, pageSize int) ([]model.LiveInteraction, int64, error)
	// 获取互动统计
	GetInteractionStats(roomID string, startTime, endTime time.Time) (map[model.LiveInteractionType]int64, error)
	// 删除互动记录
	Delete(id uint64) error
	// 更新互动可见性
	UpdateVisibility(id uint64, isVisible bool) error
	// 获取热门评论
	GetPopularComments(roomID string, limit int) ([]model.LiveInteraction, error)
	// 获取最新互动
	GetLatestInteractions(roomID string, limit int) ([]model.LiveInteraction, error)
}

// liveInteractionRepository 直播互动仓库实现
type liveInteractionRepository struct {
	db *gorm.DB
}

// NewLiveInteractionRepository 创建直播互动仓库实例
func NewLiveInteractionRepository(db *gorm.DB) LiveInteractionRepository {
	return &liveInteractionRepository{db: db}
}

// Create 创建互动记录
func (r *liveInteractionRepository) Create(interaction *model.LiveInteraction) error {
	return r.db.Create(interaction).Error
}

// GetRoomInteractions 获取直播间互动列表
func (r *liveInteractionRepository) GetRoomInteractions(roomID string, interactionType model.LiveInteractionType, page, pageSize int) ([]model.LiveInteraction, int64, error) {
	var interactions []model.LiveInteraction
	var total int64

	offset := (page - 1) * pageSize

	query := r.db.Model(&model.LiveInteraction{}).Where("room_id = ? AND is_visible = ?", roomID, true)

	if interactionType != "" {
		query = query.Where("type = ?", interactionType)
	}

	// 统计总数
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 获取数据
	err = query.Order("created_at DESC").
		Offset(offset).Limit(pageSize).Find(&interactions).Error

	return interactions, total, err
}

// GetUserRoomInteractions 获取用户在直播间的互动记录
func (r *liveInteractionRepository) GetUserRoomInteractions(roomID string, userID uint64, page, pageSize int) ([]model.LiveInteraction, int64, error) {
	var interactions []model.LiveInteraction
	var total int64

	offset := (page - 1) * pageSize

	query := r.db.Model(&model.LiveInteraction{}).Where("room_id = ? AND user_id = ? AND is_visible = ?", roomID, userID, true)

	// 统计总数
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 获取数据
	err = query.Order("created_at DESC").
		Offset(offset).Limit(pageSize).Find(&interactions).Error

	return interactions, total, err
}

// GetInteractionStats 获取互动统计
func (r *liveInteractionRepository) GetInteractionStats(roomID string, startTime, endTime time.Time) (map[model.LiveInteractionType]int64, error) {
	var results []struct {
		Type  model.LiveInteractionType `json:"type"`
		Count int64                     `json:"count"`
		Value int64                     `json:"value"`
	}

	err := r.db.Model(&model.LiveInteraction{}).
		Select("type, COUNT(*) as count, COALESCE(SUM(value), 0) as value").
		Where("room_id = ? AND created_at BETWEEN ? AND ? AND is_visible = ?", roomID, startTime, endTime, true).
		Group("type").
		Find(&results).Error

	if err != nil {
		return nil, err
	}

	stats := make(map[model.LiveInteractionType]int64)
	for _, result := range results {
		if result.Type == model.InteractionTypeGift {
			stats[result.Type] = result.Value // 礼物使用价值统计
		} else {
			stats[result.Type] = result.Count // 其他使用数量统计
		}
	}

	return stats, nil
}

// Delete 删除互动记录
func (r *liveInteractionRepository) Delete(id uint64) error {
	return r.db.Delete(&model.LiveInteraction{}, id).Error
}

// UpdateVisibility 更新互动可见性
func (r *liveInteractionRepository) UpdateVisibility(id uint64, isVisible bool) error {
	return r.db.Model(&model.LiveInteraction{}).Where("id = ?", id).Updates(map[string]interface{}{
		"is_visible": isVisible,
		"updated_at": time.Now(),
	}).Error
}

// GetPopularComments 获取热门评论
func (r *liveInteractionRepository) GetPopularComments(roomID string, limit int) ([]model.LiveInteraction, error) {
	var comments []model.LiveInteraction

	// 简单的热门评论算法：根据点赞数排序
	err := r.db.Where("room_id = ? AND type = ? AND is_visible = ?", roomID, model.InteractionTypeComment, true).
		Order("value DESC, created_at DESC").
		Limit(limit).
		Find(&comments).Error

	return comments, err
}

// GetLatestInteractions 获取最新互动
func (r *liveInteractionRepository) GetLatestInteractions(roomID string, limit int) ([]model.LiveInteraction, error) {
	var interactions []model.LiveInteraction

	err := r.db.Where("room_id = ? AND is_visible = ?", roomID, true).
		Order("created_at DESC").
		Limit(limit).
		Find(&interactions).Error

	return interactions, err
}
