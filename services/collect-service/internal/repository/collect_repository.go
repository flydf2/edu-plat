package repository

import (
	"context"
	"github.com/edt-platform/service-edt-plat/services/collect-service/internal/model"
	"gorm.io/gorm"
)

// CollectRepository 收藏仓库接口
type CollectRepository interface {
	// Create 创建收藏
	Create(ctx context.Context, collect *model.Collect) error
	
	// Delete 取消收藏
	Delete(ctx context.Context, userID, contentID uint, contentType string) error
	
	// GetByUserIDAndContent 获取用户对特定内容的收藏
	GetByUserIDAndContent(ctx context.Context, userID, contentID uint, contentType string) (*model.Collect, error)
	
	// GetListByUserID 获取用户的收藏列表
	GetListByUserID(ctx context.Context, userID uint, contentType string, page, pageSize int) ([]*model.Collect, int64, error)
	
	// CountByUserIDAndContentType 统计用户某类型的收藏数量
	CountByUserIDAndContentType(ctx context.Context, userID uint, contentType string) (int64, error)
	
	// CountByContentTypeAndContentID 统计指定内容对象的收藏数量
	CountByContentTypeAndContentID(ctx context.Context, contentType string, contentID uint) (int64, error)
}

// collectRepository 收藏仓库实现
type collectRepository struct {
	db *gorm.DB
}

// NewCollectRepository 创建收藏仓库实例
func NewCollectRepository(db *gorm.DB) CollectRepository {
	return &collectRepository{db: db}
}

// Create 创建收藏
func (r *collectRepository) Create(ctx context.Context, collect *model.Collect) error {
	return r.db.WithContext(ctx).Create(collect).Error
}

// Delete 取消收藏
func (r *collectRepository) Delete(ctx context.Context, userID, contentID uint, contentType string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND content_id = ? AND content_type = ?", userID, contentID, contentType).
		Delete(&model.Collect{}).Error
}

// GetByUserIDAndContent 获取用户对特定内容的收藏
func (r *collectRepository) GetByUserIDAndContent(ctx context.Context, userID, contentID uint, contentType string) (*model.Collect, error) {
	var collect model.Collect
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND content_id = ? AND content_type = ?", userID, contentID, contentType).
		First(&collect).Error
	if err != nil {
		return nil, err
	}
	return &collect, nil
}

// GetListByUserID 获取用户的收藏列表
func (r *collectRepository) GetListByUserID(ctx context.Context, userID uint, contentType string, page, pageSize int) ([]*model.Collect, int64, error) {
	var collects []*model.Collect
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Collect{}).Where("user_id = ?", userID)

	if contentType != "" {
		query = query.Where("content_type = ?", contentType)
	}

	// 计算总数
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	err = query.
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&collects).Error

	return collects, total, err
}

// CountByUserIDAndContentType 统计用户某类型的收藏数量
func (r *collectRepository) CountByUserIDAndContentType(ctx context.Context, userID uint, contentType string) (int64, error) {
	var count int64

	query := r.db.WithContext(ctx).Model(&model.Collect{}).Where("user_id = ?", userID)

	if contentType != "" {
		query = query.Where("content_type = ?", contentType)
	}

	err := query.Count(&count).Error
	return count, err
}

// CountByContentTypeAndContentID 统计指定内容对象的收藏数量
func (r *collectRepository) CountByContentTypeAndContentID(ctx context.Context, contentType string, contentID uint) (int64, error) {
	var count int64

	err := r.db.WithContext(ctx).
		Model(&model.Collect{}).
		Where("content_type = ? AND content_id = ?", contentType, contentID).
		Count(&count).Error

	return count, err
}