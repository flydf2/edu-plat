package repository

import (
	"services/relation-service/internal/model"

	"gorm.io/gorm"
)

// BlacklistRepository 黑名单仓库接口
type BlacklistRepository interface {
	// 添加到黑名单
	Create(blacklist *model.Blacklist) error
	// 从黑名单移除
	Delete(userID, blockedID uint) error
	// 获取我的黑名单列表
	GetMyBlacklist(userID uint) ([]model.Blacklist, error)
	// 检查是否在黑名单中
	IsBlocked(userID, blockedID uint) (bool, error)
}

// blacklistRepository 黑名单仓库实现
 type blacklistRepository struct {
	db *gorm.DB
}

// NewBlacklistRepository 创建黑名单仓库实例
func NewBlacklistRepository(db *gorm.DB) BlacklistRepository {
	return &blacklistRepository{db: db}
}

// Create 添加到黑名单
func (r *blacklistRepository) Create(blacklist *model.Blacklist) error {
	return r.db.Create(blacklist).Error
}

// Delete 从黑名单移除
func (r *blacklistRepository) Delete(userID, blockedID uint) error {
	return r.db.Where("user_id = ? AND blocked_id = ?", userID, blockedID).Delete(&model.Blacklist{}).Error
}

// GetMyBlacklist 获取我的黑名单列表
func (r *blacklistRepository) GetMyBlacklist(userID uint) ([]model.Blacklist, error) {
	var blacklists []model.Blacklist
	err := r.db.Where("user_id = ?", userID).Preload("BlockedUser").Find(&blacklists).Error
	return blacklists, err
}

// IsBlocked 检查是否在黑名单中
func (r *blacklistRepository) IsBlocked(userID, blockedID uint) (bool, error) {
	var count int64
	err := r.db.Model(&model.Blacklist{}).Where("user_id = ? AND blocked_id = ?", userID, blockedID).Count(&count).Error
	return count > 0, err
}