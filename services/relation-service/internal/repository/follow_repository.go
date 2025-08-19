package repository

import (
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/model"
	"gorm.io/gorm"
)

// FollowRepository 关注仓库接口
type FollowRepository interface {
	// 创建关注关系
	Create(follow *model.Follow) error
	// 取消关注
	Delete(userID, followID uint) error
	// 获取我的关注列表
	GetMyFollows(userID uint) ([]model.Follow, error)
	// 获取我的粉丝列表
	GetMyFollowers(userID uint) ([]model.Follow, error)
	// 检查是否关注
	IsFollowing(userID, followID uint) (bool, error)
	// 检查是否互相关注
	IsMutualFollowing(userID, otherID uint) (bool, error)
}

// followRepository 关注仓库实现
type followRepository struct {
	db *gorm.DB
}

// NewFollowRepository 创建关注仓库实例
func NewFollowRepository(db *gorm.DB) FollowRepository {
	return &followRepository{db: db}
}

// Create 创建关注关系
func (r *followRepository) Create(follow *model.Follow) error {
	return r.db.Create(follow).Error
}

// Delete 取消关注
func (r *followRepository) Delete(userID, followID uint) error {
	return r.db.Where("user_id = ? AND follow_id = ?", userID, followID).Delete(&model.Follow{}).Error
}

// GetMyFollows 获取我的关注列表
func (r *followRepository) GetMyFollows(userID uint) ([]model.Follow, error) {
	var follows []model.Follow
	err := r.db.Where("user_id = ?", userID).Find(&follows).Error
	return follows, err
}

// GetMyFollowers 获取我的粉丝列表
func (r *followRepository) GetMyFollowers(userID uint) ([]model.Follow, error) {
	var follows []model.Follow
	err := r.db.Where("follow_id = ?", userID).Find(&follows).Error
	return follows, err
}

// IsFollowing 检查是否关注
func (r *followRepository) IsFollowing(userID, followID uint) (bool, error) {
	var count int64
	err := r.db.Model(&model.Follow{}).Where("user_id = ? AND follow_id = ?", userID, followID).Count(&count).Error
	return count > 0, err
}

// IsMutualFollowing 检查是否互相关注
func (r *followRepository) IsMutualFollowing(userID, otherID uint) (bool, error) {
	// 检查userID是否关注otherID
	isFollowing, err := r.IsFollowing(userID, otherID)
	if err != nil || !isFollowing {
		return false, err
	}
	// 检查otherID是否关注userID
	return r.IsFollowing(otherID, userID)
}
