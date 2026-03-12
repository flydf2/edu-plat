package service

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/repository"
)

// CommentServiceImpl 评论服务实现
type CommentServiceImpl struct {
	commentRepo repository.CommentRepository
}

// NewCommentService 创建评论服务实例
func NewCommentService(commentRepo repository.CommentRepository) CommentService {
	return &CommentServiceImpl{commentRepo: commentRepo}
}

// CreateComment 创建评论
func (s *CommentServiceImpl) CreateComment(ctx context.Context, comment *model.Comment) error {
	// 设置主评论深度为0
	if comment.ParentID == 0 {
		comment.Depth = 0
	}

	// 1. 创建评论
	if err := s.commentRepo.Create(ctx, comment); err != nil {
		return err
	}

	// 2. 更新评分汇总
	// 如果是主评论且有评分，则更新评分汇总
	if comment.ParentID == 0 && comment.Rating > 0 {
		if comment.ObjectType != "" && comment.ObjectID > 0 {
			// 使用新的通用对象评分更新方法
			return s.updateObjectRatingSummary(ctx, comment.ObjectType, comment.ObjectID, comment.Rating)
		} else if comment.CourseID > 0 {
			// 向后兼容：使用原有的课程评分更新方法
			return s.updateRatingSummary(ctx, comment.CourseID, comment.Rating)
		}
	}

	return nil
}

// GetCommentByID 根据ID获取评论
func (s *CommentServiceImpl) GetCommentByID(ctx context.Context, id int64) (*model.Comment, error) {
	return s.commentRepo.GetByID(ctx, id)
}

// GetCommentsByCourseID 根据课程ID获取评论列表
func (s *CommentServiceImpl) GetCommentsByCourseID(ctx context.Context, courseID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	return s.commentRepo.GetListByCourseID(ctx, courseID, page, pageSize)
}

// GetCommentsByUserID 根据用户ID获取评论列表
func (s *CommentServiceImpl) GetCommentsByUserID(ctx context.Context, userID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	return s.commentRepo.GetListByUserID(ctx, userID, page, pageSize)
}

// UpdateComment 更新评论
func (s *CommentServiceImpl) UpdateComment(ctx context.Context, comment *model.Comment) error {
	// 1. 获取旧评论
	oldComment, err := s.commentRepo.GetByID(ctx, comment.ID)
	if err != nil {
		return err
	}

	// 2. 更新评论
	if err := s.commentRepo.Update(ctx, comment); err != nil {
		return err
	}

	// 3. 如果评分发生变化，更新评分汇总
	if oldComment.Rating != comment.Rating {
		// 如果是主评论且有评分变化
		if comment.ParentID == 0 {
			if comment.ObjectType != "" && comment.ObjectID > 0 {
				// 使用新的通用对象评分更新方法
				return s.updateObjectRatingSummaryAfterUpdate(ctx, comment.ObjectType, comment.ObjectID, oldComment.Rating, comment.Rating)
			} else if comment.CourseID > 0 {
				// 向后兼容：使用原有的课程评分更新方法
				return s.updateRatingSummaryAfterUpdate(ctx, comment.CourseID, oldComment.Rating, comment.Rating)
			}
		}
	}

	return nil
}

// DeleteComment 删除评论
func (s *CommentServiceImpl) DeleteComment(ctx context.Context, id int64) error {
	// 1. 获取要删除的评论
	comment, err := s.commentRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 2. 删除评论
	if err := s.commentRepo.Delete(ctx, id); err != nil {
		return err
	}

	// 3. 如果是主评论（parent_id=0），更新评分汇总
	if comment.ParentID == 0 {
		if comment.ObjectType != "" && comment.ObjectID > 0 {
			// 使用新的通用对象评分更新方法
			return s.updateObjectRatingSummaryAfterDelete(ctx, comment.ObjectType, comment.ObjectID, comment.Rating)
		} else if comment.CourseID > 0 {
			// 向后兼容：使用原有的课程评分更新方法
			return s.updateRatingSummaryAfterDelete(ctx, comment.CourseID, comment.Rating)
		}
	}

	return nil
}

// GetRepliesByCommentID 根据评论ID获取子评论
func (s *CommentServiceImpl) GetRepliesByCommentID(ctx context.Context, commentID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	return s.commentRepo.GetRepliesByCommentID(ctx, commentID, page, pageSize)
}

// GetCommentsWithRepliesByCourseID 根据课程ID获取带回复的评论列表（仅一级回复）
func (s *CommentServiceImpl) GetCommentsWithRepliesByCourseID(ctx context.Context, courseID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	return s.commentRepo.GetCommentsWithRepliesByCourseID(ctx, courseID, page, pageSize)
}

// GetCommentsWithAllRepliesByCourseID 根据课程ID获取带所有层级回复的评论列表
func (s *CommentServiceImpl) GetCommentsWithAllRepliesByCourseID(ctx context.Context, courseID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	comments, total, err := s.commentRepo.GetCommentsWithAllRepliesByCourseID(ctx, courseID, page, pageSize)
	if err != nil {
		return nil, 0, errors.New("failed to get comments with all replies: " + err.Error())
	}
	return comments, total, nil
}

// CreateReply 创建回复
func (s *CommentServiceImpl) CreateReply(ctx context.Context, reply *model.Comment) error {
	// 1. 验证父评论是否存在
	parentComment, err := s.commentRepo.GetByID(ctx, reply.ParentID)
	if err != nil {
		return err
	}

	// 2. 检查评论深度，确保不超过最大深度2（三级评论）
	if parentComment.Depth >= 2 {
		return errors.New("comment depth exceeds maximum limit of 2")
	}

	// 3. 设置回复的对象信息与父评论相同
	reply.ObjectType = parentComment.ObjectType
	reply.ObjectID = parentComment.ObjectID
	// 向后兼容：设置课程ID
	if parentComment.CourseID > 0 {
		reply.CourseID = parentComment.CourseID
	}
	// 回复不需要评分
	reply.Rating = 0
	// 设置回复的深度为父评论深度+1
	reply.Depth = parentComment.Depth + 1

	// 4. 创建回复
	return s.commentRepo.Create(ctx, reply)
}

// GetCourseRating 获取课程评分
func (s *CommentServiceImpl) GetCourseRating(ctx context.Context, courseID int64) (*model.RatingSummary, error) {
	// 先尝试获取课程评分汇总
	summary, err := s.commentRepo.GetRatingSummaryByCourseID(ctx, courseID)
	if err == nil {
		return summary, nil
	}
	
	// 如果课程评分汇总不存在，尝试获取通用对象评分汇总（object_type=course, object_id=courseID）
	summary, err = s.commentRepo.GetRatingSummaryByObject(ctx, "course", courseID)
	if err == nil {
		return summary, nil
	}
	
	// 如果都不存在，返回错误
	return nil, err
}

// updateRatingSummary 更新评分汇总（创建新评论时）
func (s *CommentServiceImpl) updateRatingSummary(ctx context.Context, courseID int64, rating float64) error {
	// 1. 尝试获取现有评分汇总
	summary, err := s.commentRepo.GetRatingSummaryByCourseID(ctx, courseID)
	if err != nil {
		// 如果不存在，则创建新的评分汇总
		summary = &model.RatingSummary{
			CourseID:  courseID,
			Average:   rating,
			Count:     1,
			UpdatedAt: time.Now(),
		}

		// 根据评分设置对应的星级计数
		s.setStarCount(summary, rating, 1)

		return s.commentRepo.CreateRatingSummary(ctx, summary)
	}

	// 2. 更新评分汇总
	summary.Count++
	// 计算新的平均分（保留两位小数）
	summary.Average = math.Round((summary.Average*float64(summary.Count-1)+rating)*100) / 100 / float64(summary.Count)
	// 根据评分更新对应的星级计数
	s.setStarCount(summary, rating, 1)
	summary.UpdatedAt = time.Now()

	return s.commentRepo.UpdateRatingSummary(ctx, summary)
}

// updateRatingSummaryAfterUpdate 更新评分汇总（更新评论时）
func (s *CommentServiceImpl) updateRatingSummaryAfterUpdate(ctx context.Context, courseID int64, oldRating, newRating float64) error {
	summary, err := s.commentRepo.GetRatingSummaryByCourseID(ctx, courseID)
	if err != nil {
		return err
	}

	// 减去旧评分对应的星级计数
	s.setStarCount(summary, oldRating, -1)
	// 加上新评分对应的星级计数
	s.setStarCount(summary, newRating, 1)

	// 重新计算平均分
	var total float64
	if summary.Count > 0 {
		total = summary.Average * float64(summary.Count)
		total = total - oldRating + newRating
		summary.Average = math.Round(total*100/float64(summary.Count)) / 100
	}

	summary.UpdatedAt = time.Now()
	return s.commentRepo.UpdateRatingSummary(ctx, summary)
}

// updateRatingSummaryAfterDelete 更新评分汇总（删除评论时）
func (s *CommentServiceImpl) updateRatingSummaryAfterDelete(ctx context.Context, courseID int64, rating float64) error {
	summary, err := s.commentRepo.GetRatingSummaryByCourseID(ctx, courseID)
	if err != nil {
		return err
	}

	// 如果只有一条评论，删除评分汇总
	if summary.Count == 1 {
		return s.commentRepo.Delete(ctx, summary.ID)
	}

	// 减去评分对应的星级计数
	s.setStarCount(summary, rating, -1)
	summary.Count--

	// 重新计算平均分
	var total float64
	if summary.Count > 0 {
		total = summary.Average * float64(summary.Count+1)
		total -= rating
		summary.Average = math.Round(total*100/float64(summary.Count)) / 100
	}

	summary.UpdatedAt = time.Now()
	return s.commentRepo.UpdateRatingSummary(ctx, summary)
}

// setStarCount 设置星级计数
func (s *CommentServiceImpl) setStarCount(summary *model.RatingSummary, rating float64, delta int) {
	// 四舍五入到最近的整数星级
	star := int(math.Round(rating))

	switch star {
	case 5:
		summary.FiveStar += delta
	case 4:
		summary.FourStar += delta
	case 3:
		summary.ThreeStar += delta
	case 2:
		summary.TwoStar += delta
	case 1:
		summary.OneStar += delta
	}
}

// 新增通用对象评论方法实现

// GetCommentsByObject 根据对象类型和ID获取评论列表
func (s *CommentServiceImpl) GetCommentsByObject(ctx context.Context, objectType string, objectID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	return s.commentRepo.GetListByObject(ctx, objectType, objectID, page, pageSize)
}

// GetCommentsWithRepliesByObject 根据对象类型和ID获取带回复的评论列表（仅一级回复）
func (s *CommentServiceImpl) GetCommentsWithRepliesByObject(ctx context.Context, objectType string, objectID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	return s.commentRepo.GetCommentsWithRepliesByObject(ctx, objectType, objectID, page, pageSize)
}

// GetCommentsWithAllRepliesByObject 根据对象类型和ID获取带所有层级回复的评论列表
func (s *CommentServiceImpl) GetCommentsWithAllRepliesByObject(ctx context.Context, objectType string, objectID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	comments, total, err := s.commentRepo.GetCommentsWithAllRepliesByObject(ctx, objectType, objectID, page, pageSize)
	if err != nil {
		return nil, 0, errors.New("failed to get comments with all replies: " + err.Error())
	}
	return comments, total, nil
}

// GetObjectRating 获取对象评分
func (s *CommentServiceImpl) GetObjectRating(ctx context.Context, objectType string, objectID int64) (*model.RatingSummary, error) {
	return s.commentRepo.GetRatingSummaryByObject(ctx, objectType, objectID)
}

// updateObjectRatingSummary 更新对象评分汇总（创建新评论时）
func (s *CommentServiceImpl) updateObjectRatingSummary(ctx context.Context, objectType string, objectID int64, rating float64) error {
	// 1. 尝试获取现有评分汇总
	summary, err := s.commentRepo.GetRatingSummaryByObject(ctx, objectType, objectID)
	if err != nil {
		// 如果不存在，则创建新的评分汇总
		summary = &model.RatingSummary{
			ObjectType: objectType,
			ObjectID:   objectID,
			Average:    rating,
			Count:      1,
			UpdatedAt:  time.Now(),
		}

		// 根据评分设置对应的星级计数
		s.setStarCount(summary, rating, 1)

		return s.commentRepo.CreateRatingSummary(ctx, summary)
	}

	// 2. 更新评分汇总
	summary.Count++
	// 计算新的平均分（保留两位小数）
	summary.Average = math.Round((summary.Average*float64(summary.Count-1)+rating)*100) / 100 / float64(summary.Count)
	// 根据评分更新对应的星级计数
	s.setStarCount(summary, rating, 1)
	summary.UpdatedAt = time.Now()

	return s.commentRepo.UpdateRatingSummary(ctx, summary)
}

// updateObjectRatingSummaryAfterUpdate 更新对象评分汇总（更新评论时）
func (s *CommentServiceImpl) updateObjectRatingSummaryAfterUpdate(ctx context.Context, objectType string, objectID int64, oldRating, newRating float64) error {
	summary, err := s.commentRepo.GetRatingSummaryByObject(ctx, objectType, objectID)
	if err != nil {
		return err
	}

	// 减去旧评分对应的星级计数
	s.setStarCount(summary, oldRating, -1)
	// 加上新评分对应的星级计数
	s.setStarCount(summary, newRating, 1)

	// 重新计算平均分
	var total float64
	if summary.Count > 0 {
		total = summary.Average * float64(summary.Count)
		total = total - oldRating + newRating
		summary.Average = math.Round(total*100/float64(summary.Count)) / 100
	}

	summary.UpdatedAt = time.Now()
	return s.commentRepo.UpdateRatingSummary(ctx, summary)
}

// updateObjectRatingSummaryAfterDelete 更新对象评分汇总（删除评论时）
func (s *CommentServiceImpl) updateObjectRatingSummaryAfterDelete(ctx context.Context, objectType string, objectID int64, rating float64) error {
	summary, err := s.commentRepo.GetRatingSummaryByObject(ctx, objectType, objectID)
	if err != nil {
		return err
	}

	// 如果只有一条评论，删除评分汇总
	if summary.Count == 1 {
		return s.commentRepo.DeleteRatingSummary(ctx, summary.ID)
	}

	// 减去评分对应的星级计数
	s.setStarCount(summary, rating, -1)
	summary.Count--

	// 重新计算平均分
	var total float64
	if summary.Count > 0 {
		total = summary.Average * float64(summary.Count+1)
		total -= rating
		summary.Average = math.Round(total*100/float64(summary.Count)) / 100
	}

	summary.UpdatedAt = time.Now()
	return s.commentRepo.UpdateRatingSummary(ctx, summary)
}
