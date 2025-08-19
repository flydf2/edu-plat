package repository

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/model"
)

// CommentRepository 评论仓库接口
type CommentRepository interface {
	// Create 创建评论
	Create(ctx context.Context, comment *model.Comment) error
	// GetByID 根据ID获取评论
	GetByID(ctx context.Context, id int64) (*model.Comment, error)
	// GetListByCourseID 根据课程ID获取评论列表
	GetListByCourseID(ctx context.Context, courseID int64, page, pageSize int) ([]*model.Comment, int64, error)
	// GetListByUserID 根据用户ID获取评论列表
	GetListByUserID(ctx context.Context, userID int64, page, pageSize int) ([]*model.Comment, int64, error)
	// GetRepliesByCommentID 根据评论ID获取子评论
	GetRepliesByCommentID(ctx context.Context, commentID int64, page, pageSize int) ([]*model.Comment, int64, error)
	// GetCommentsWithRepliesByCourseID 根据课程ID获取带回复的评论列表（仅一级回复）
	GetCommentsWithRepliesByCourseID(ctx context.Context, courseID int64, page, pageSize int) ([]*model.Comment, int64, error)
	// GetCommentsWithAllRepliesByCourseID 根据课程ID获取带所有层级回复的评论列表
	GetCommentsWithAllRepliesByCourseID(ctx context.Context, courseID int64, page, pageSize int) ([]*model.Comment, int64, error)
	// Update 更新评论
	Update(ctx context.Context, comment *model.Comment) error
	// Delete 删除评论
	Delete(ctx context.Context, id int64) error
	// GetRatingSummaryByCourseID 获取课程评分汇总
	GetRatingSummaryByCourseID(ctx context.Context, courseID int64) (*model.RatingSummary, error)
	// UpdateRatingSummary 更新课程评分汇总
	UpdateRatingSummary(ctx context.Context, summary *model.RatingSummary) error
	// CreateRatingSummary 创建课程评分汇总
	CreateRatingSummary(ctx context.Context, summary *model.RatingSummary) error
}