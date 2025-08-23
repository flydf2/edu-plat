package service

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/model"
)

// CommentService 评论服务接口
type CommentService interface {
	// 原有方法（向后兼容）
	// CreateComment 创建评论
	CreateComment(ctx context.Context, comment *model.Comment) error
	// GetCommentByID 根据ID获取评论
	GetCommentByID(ctx context.Context, id int64) (*model.Comment, error)
	// GetCommentsByCourseID 根据课程ID获取评论列表
	GetCommentsByCourseID(ctx context.Context, courseID int64, page, pageSize int) ([]*model.Comment, int64, error)
	// GetCommentsByUserID 根据用户ID获取评论列表
	GetCommentsByUserID(ctx context.Context, userID int64, page, pageSize int) ([]*model.Comment, int64, error)
	// GetRepliesByCommentID 根据评论ID获取子评论
	GetRepliesByCommentID(ctx context.Context, commentID int64, page, pageSize int) ([]*model.Comment, int64, error)
	// GetCommentsWithRepliesByCourseID 根据课程ID获取带回复的评论列表（仅一级回复）
	GetCommentsWithRepliesByCourseID(ctx context.Context, courseID int64, page, pageSize int) ([]*model.Comment, int64, error)
	// GetCommentsWithAllRepliesByCourseID 根据课程ID获取带所有层级回复的评论列表
	GetCommentsWithAllRepliesByCourseID(ctx context.Context, courseID int64, page, pageSize int) ([]*model.Comment, int64, error)
	// CreateReply 创建回复
	CreateReply(ctx context.Context, reply *model.Comment) error
	// UpdateComment 更新评论
	UpdateComment(ctx context.Context, comment *model.Comment) error
	// DeleteComment 删除评论
	DeleteComment(ctx context.Context, id int64) error
	// GetCourseRating 获取课程评分
	GetCourseRating(ctx context.Context, courseID int64) (*model.RatingSummary, error)

	// 新增通用对象评论方法
	// GetCommentsByObject 根据对象类型和ID获取评论列表
	GetCommentsByObject(ctx context.Context, objectType string, objectID int64, page, pageSize int) ([]*model.Comment, int64, error)
	// GetCommentsWithRepliesByObject 根据对象类型和ID获取带回复的评论列表（仅一级回复）
	GetCommentsWithRepliesByObject(ctx context.Context, objectType string, objectID int64, page, pageSize int) ([]*model.Comment, int64, error)
	// GetCommentsWithAllRepliesByObject 根据对象类型和ID获取带所有层级回复的评论列表
	GetCommentsWithAllRepliesByObject(ctx context.Context, objectType string, objectID int64, page, pageSize int) ([]*model.Comment, int64, error)
	// GetObjectRating 获取对象评分
	GetObjectRating(ctx context.Context, objectType string, objectID int64) (*model.RatingSummary, error)
}
