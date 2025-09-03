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
	// 先删除子评论
	if err := r.db.WithContext(ctx).Where("parent_id = ?", id).Delete(&model.Comment{}).Error; err != nil {
		return err
	}
	// 再删除主评论
	return r.db.WithContext(ctx).Delete(&model.Comment{}, id).Error
}

// GetRepliesByCommentID 根据评论ID获取子评论
func (r *CommentRepositoryImpl) GetRepliesByCommentID(ctx context.Context, commentID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	var replies []*model.Comment
	var total int64

	// 计算偏移量
	offset := max(0, (page-1)*pageSize)

	// 查询总数
	if err := r.db.WithContext(ctx).Model(&model.Comment{}).Where("parent_id = ?", commentID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询列表
	if err := r.db.WithContext(ctx).Where("parent_id = ?", commentID).Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&replies).Error; err != nil {
		return nil, 0, err
	}

	return replies, total, nil
}

// GetCommentsWithRepliesByCourseID 根据课程ID获取带回复的评论列表（仅一级回复）
func (r *CommentRepositoryImpl) GetCommentsWithRepliesByCourseID(ctx context.Context, courseID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	var comments []*model.Comment
	var total int64

	// 计算偏移量
	offset := max(0, (page-1)*pageSize)

	// 查询主评论总数
	if err := r.db.WithContext(ctx).Model(&model.Comment{}).Where("course_id = ? AND parent_id = 0", courseID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询主评论列表，并预加载子评论
	if err := r.db.WithContext(ctx).Where("course_id = ? AND parent_id = 0", courseID).Offset(offset).Limit(pageSize).Order("created_at DESC").Preload("Replies").Find(&comments).Error; err != nil {
		return nil, 0, err
	}

	return comments, total, nil
}

// GetCommentsWithAllRepliesByCourseID 根据课程ID获取带所有层级回复的评论列表
func (r *CommentRepositoryImpl) GetCommentsWithAllRepliesByCourseID(ctx context.Context, courseID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	var comments []*model.Comment
	var total int64

	// 计算偏移量
	offset := max(0, (page-1)*pageSize)

	// 查询主评论总数
	if err := r.db.WithContext(ctx).Model(&model.Comment{}).Where("course_id = ? AND parent_id = 0", courseID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询主评论列表，并预加载所有层级的子评论
	if err := r.db.WithContext(ctx).Where("course_id = ? AND parent_id = 0", courseID).Offset(offset).Limit(pageSize).Order("created_at DESC").Preload("Replies", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at DESC").Preload("Replies", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		})
	}).Find(&comments).Error; err != nil {
		return nil, 0, err
	}

	return comments, total, nil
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

// 新增通用对象评论方法实现

// GetListByObject 根据对象类型和ID获取评论列表
func (r *CommentRepositoryImpl) GetListByObject(ctx context.Context, objectType string, objectID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	var comments []*model.Comment
	var total int64

	// 计算偏移量
	offset := max(0, (page-1)*pageSize)

	// 查询总数
	if err := r.db.WithContext(ctx).Model(&model.Comment{}).Where("object_type = ? AND object_id = ?", objectType, objectID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询列表
	if err := r.db.WithContext(ctx).Where("object_type = ? AND object_id = ?", objectType, objectID).Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&comments).Error; err != nil {
		return nil, 0, err
	}

	return comments, total, nil
}

// GetCommentsWithRepliesByObject 根据对象类型和ID获取带回复的评论列表（仅一级回复）
func (r *CommentRepositoryImpl) GetCommentsWithRepliesByObject(ctx context.Context, objectType string, objectID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	var comments []*model.Comment
	var total int64

	// 计算偏移量
	offset := max(0, (page-1)*pageSize)

	// 查询主评论总数
	if err := r.db.WithContext(ctx).Model(&model.Comment{}).Where("object_type = ? AND object_id = ? AND parent_id = 0", objectType, objectID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询主评论列表，并预加载子评论
	if err := r.db.WithContext(ctx).Where("object_type = ? AND object_id = ? AND parent_id = 0", objectType, objectID).Offset(offset).Limit(pageSize).Order("created_at DESC").Preload("Replies").Find(&comments).Error; err != nil {
		return nil, 0, err
	}

	return comments, total, nil
}

// GetCommentsWithAllRepliesByObject 根据对象类型和ID获取带所有层级回复的评论列表
func (r *CommentRepositoryImpl) GetCommentsWithAllRepliesByObject(ctx context.Context, objectType string, objectID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	var comments []*model.Comment
	var total int64

	// 计算偏移量
	offset := max(0, (page-1)*pageSize)

	// 查询主评论总数
	if err := r.db.WithContext(ctx).Model(&model.Comment{}).Where("object_type = ? AND object_id = ? AND parent_id = 0", objectType, objectID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询主评论列表，并预加载所有层级的子评论
	if err := r.db.WithContext(ctx).Where("object_type = ? AND object_id = ? AND parent_id = 0", objectType, objectID).Offset(offset).Limit(pageSize).Order("created_at DESC").Preload("Replies", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at DESC").Preload("Replies", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		})
	}).Find(&comments).Error; err != nil {
		return nil, 0, err
	}

	return comments, total, nil
}

// GetRatingSummaryByObject 获取对象评分汇总
func (r *CommentRepositoryImpl) GetRatingSummaryByObject(ctx context.Context, objectType string, objectID int64) (*model.RatingSummary, error) {
	var summary model.RatingSummary
	if err := r.db.WithContext(ctx).First(&summary, "object_type = ? AND object_id = ?", objectType, objectID).Error; err != nil {
		return nil, err
	}
	return &summary, nil
}

// DeleteRatingSummary 删除评分汇总
func (r *CommentRepositoryImpl) DeleteRatingSummary(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&model.RatingSummary{}, id).Error
}
