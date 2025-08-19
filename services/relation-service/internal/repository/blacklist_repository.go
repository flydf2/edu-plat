package repository

import (
	"gorm.io/gorm"
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/model"
)

// BlacklistRepository 黑名单仓库接口
type BlacklistRepository interface {
	Create(blacklist *model.Blacklist) error
	Delete(userID, blockedID uint) error
	FindByUserID(userID uint) ([]model.Blacklist, error)
	IsBlocked(userID, checkedID uint) (bool, error)
}

// blacklistRepository 黑名单仓库实现
type blacklistRepository struct {
	db *gorm.DB
}

// NewBlacklistRepository 创建黑名单仓库实例
func NewBlacklistRepository(db *gorm.DB) BlacklistRepository {
	return &blacklistRepository{
	db: db,
	}
}

// Create 创建黑名单记录
func (r *blacklistRepository) Create(blacklist *model.Blacklist) error {
	return r.db.Create(blacklist).Error
}

// Delete 删除黑名单记录
func (r *blacklistRepository) Delete(userID, blockedID uint) error {
	return r.db.Where("user_id = ? AND blocked_id = ?", userID, blockedID).Delete(&model.Blacklist{}).Error
}

// FindByUserID 根据用户ID查找黑名单
func (r *blacklistRepository) FindByUserID(userID uint) ([]model.Blacklist, error) {
	var blacklists []model.Blacklist
	err := r.db.Where("user_id = ?", userID).Find(&blacklists).Error
	return blacklists, err
}

// IsBlocked 检查是否在黑名单中
func (r *blacklistRepository) IsBlocked(userID, checkedID uint) (bool, error) {
	var count int64
	err := r.db.Model(&model.Blacklist{}).Where("user_id = ? AND blocked_id = ?", userID, checkedID).Count(&count).Error
	return count > 0, err
}