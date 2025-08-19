package repository

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/like-service/internal/model"
	"gorm.io/gorm"
)

// LikeRepository 点赞仓库接口
type LikeRepository interface {
	Create(ctx context.Context, like *model.Like) error
	Delete(ctx context.Context, userID, targetID uint, targetType string) error
	CheckLike(ctx context.Context, userID, targetID uint, targetType string) (bool, error)
	CountLikes(ctx context.Context, targetID uint, targetType string) (int64, error)
	GetUserLikes(ctx context.Context, userID uint, page, pageSize int) ([]*model.Like, int64, error)
}

// likeRepositoryImpl 点赞仓库实现
type likeRepositoryImpl struct {
	db *gorm.DB
}

// NewLikeRepository 创建点赞仓库实例
func NewLikeRepository(db *gorm.DB) LikeRepository {
	return &likeRepositoryImpl{db: db}
}

func (r *likeRepositoryImpl) Create(ctx context.Context, like *model.Like) error {
	return r.db.WithContext(ctx).Create(like).Error
}

func (r *likeRepositoryImpl) Delete(ctx context.Context, userID, targetID uint, targetType string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND target_id = ? AND target_type = ?", userID, targetID, targetType).
		Delete(&model.Like{}).Error
}

func (r *likeRepositoryImpl) CheckLike(ctx context.Context, userID, targetID uint, targetType string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Like{}).
		Where("user_id = ? AND target_id = ? AND target_type = ?", userID, targetID, targetType).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *likeRepositoryImpl) CountLikes(ctx context.Context, targetID uint, targetType string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Like{}).
		Where("target_id = ? AND target_type = ?", targetID, targetType).
		Count(&count).Error
	return count, err
}

func (r *likeRepositoryImpl) GetUserLikes(ctx context.Context, userID uint, page, pageSize int) ([]*model.Like, int64, error) {
	var likes []*model.Like
	var total int64

	// 计算总记录数
	err := r.db.WithContext(ctx).
		Model(&model.Like{}).
		Where("user_id = ?", userID).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	err = r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Order("created_at DESC").
		Find(&likes).Error

	return likes, total, err
}
