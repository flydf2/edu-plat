package service

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/model"
)

// CommentService 评论服务接口
type CommentService interface {
	// CreateComment 创建评论
	CreateComment(ctx context.Context, comment *model.Comment) error
	// GetCommentByID 根据ID获取评论
	GetCommentByID(ctx context.Context, id int64) (*model.Comment, error)
	// GetCommentsByCourseID 根据课程ID获取评论列表
	GetCommentsByCourseID(ctx context.Context, courseID int64, page, pageSize int) ([]*model.Comment, int64, error)
	// GetCommentsByUserID 根据用户ID获取评论列表
	GetCommentsByUserID(ctx context.Context, userID int64, page, pageSize int) ([]*model.Comment, int64, error)
	// UpdateComment 更新评论
	UpdateComment(ctx context.Context, comment *model.Comment) error
	// DeleteComment 删除评论
	DeleteComment(ctx context.Context, id int64) error
	// GetCourseRating 获取课程评分
	GetCourseRating(ctx context.Context, courseID int64) (*model.RatingSummary, error)
}