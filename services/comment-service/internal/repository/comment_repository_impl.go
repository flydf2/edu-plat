package repository

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/model"
	"gorm.io/gorm"
)

// CommentRepositoryImpl 评论仓库实现
type CommentRepositoryImpl struct {
	db *gorm.DB
}

// NewCommentRepository 创建评论仓库实例
func NewCommentRepository(db *gorm.DB) CommentRepository {
	return &CommentRepositoryImpl{db: db}
}

// Create 创建评论
func (r *CommentRepositoryImpl) Create(ctx context.Context, comment *model.Comment) error {
	return r.db.WithContext(ctx).Create(comment).Error
}

// GetByID 根据ID获取评论
func (r *CommentRepositoryImpl) GetByID(ctx context.Context, id int64) (*model.Comment, error) {
	var comment model.Comment
	if err := r.db.WithContext(ctx).First(&comment, id).Error; err != nil {
		return nil, err
	}
	return &comment, nil
}

// GetListByCourseID 根据课程ID获取评论列表
func (r *CommentRepositoryImpl) GetListByCourseID(ctx context.Context, courseID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	var comments []*model.Comment
	var total int64

	// 计算偏移量
	offset := max(0, (page-1)*pageSize)

	// 查询总数
	if err := r.db.WithContext(ctx).Model(&model.Comment{}).Where("course_id = ?", courseID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询列表
	if err := r.db.WithContext(ctx).Where("course_id = ?", courseID).Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&comments).Error; err != nil {
		return nil, 0, err
	}

	return comments, total, nil
}

// GetListByUserID 根据用户ID获取评论列表
func (r *CommentRepositoryImpl) GetListByUserID(ctx context.Context, userID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	var comments []*model.Comment
	var total int64

	// 计算偏移量
	offset := max(0, (page-1)*pageSize)

	// 查询总数
	if err := r.db.WithContext(ctx).Model(&model.Comment{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询列表
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&comments).Error; err != nil {
		return nil, 0, err
	}

	return comments, total, nil
}

// Update 更新评论
func (r *CommentRepositoryImpl) Update(ctx context.Context, comment *model.Comment) error {
	return r.db.WithContext(ctx).Save(comment).Error
}

// Delete 删除评论
func (r *CommentRepositoryImpl) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&model.Comment{}, id).Error
}

// GetRatingSummaryByCourseID 获取课程评分汇总
func (r *CommentRepositoryImpl) GetRatingSummaryByCourseID(ctx context.Context, courseID int64) (*model.RatingSummary, error) {
	var summary model.RatingSummary
	if err := r.db.WithContext(ctx).First(&summary, "course_id = ?", courseID).Error; err != nil {
		return nil, err
	}
	return &summary, nil
}

// UpdateRatingSummary 更新课程评分汇总
func (r *CommentRepositoryImpl) UpdateRatingSummary(ctx context.Context, summary *model.RatingSummary) error {
	return r.db.WithContext(ctx).Save(summary).Error
}

// CreateRatingSummary 创建课程评分汇总
func (r *CommentRepositoryImpl) CreateRatingSummary(ctx context.Context, summary *model.RatingSummary) error {
	return r.db.WithContext(ctx).Create(summary).Error
}
