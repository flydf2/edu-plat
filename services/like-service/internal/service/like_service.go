package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/edt-platform/service-edt-plat/services/like-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/like-service/internal/repository"
)

// LikeService 点赞服务接口
type LikeService interface {
	Like(ctx context.Context, userID uint, targetID uint, targetType string) (int64, error)
	Unlike(ctx context.Context, userID uint, targetID uint, targetType string) (int64, error)
	CheckLike(ctx context.Context, userID uint, targetID uint, targetType string) (bool, error)
	GetLikeCount(ctx context.Context, targetID uint, targetType string) (int64, error)
	GetUserLikes(ctx context.Context, userID uint, page, pageSize int) ([]model.Like, int64, error)
}

type likeServiceImpl struct {
	likeRepo repository.LikeRepository
}

// NewLikeService 创建点赞服务实例
func NewLikeService(likeRepo repository.LikeRepository) LikeService {
	return &likeServiceImpl{
		likeRepo: likeRepo,
	}
}

// Like 点赞
type LikeRequest struct {
	TargetID   uint   `json:"target_id" binding:"required"`
	TargetType string `json:"target_type" binding:"required,oneof=comment article course"`
}

// Like 执行点赞操作
func (s *likeServiceImpl) Like(ctx context.Context, userID, targetID uint, targetType string) (int64, error) {
	// 检查是否已经点赞
	liked, err := s.likeRepo.CheckLike(ctx, userID, targetID, targetType)
	if err != nil {
		return 0, fmt.Errorf("failed to check like: %w", err)
	}

	if liked {
		return 0, errors.New("already liked")
	}

	// 创建点赞
	like := &model.Like{
		UserID:    userID,
		TargetID:  targetID,
		TargetType: targetType,
	}

	if err := s.likeRepo.Create(ctx, like); err != nil {
		return 0, fmt.Errorf("failed to create like: %w", err)
	}

	// 获取最新点赞数
	count, err := s.likeRepo.CountLikes(ctx, targetID, targetType)
	if err != nil {
		return 0, fmt.Errorf("failed to get like count: %w", err)
	}

	return count, nil
}

// Unlike 取消点赞
func (s *likeServiceImpl) Unlike(ctx context.Context, userID, targetID uint, targetType string) (int64, error) {
	// 检查是否已经点赞
	liked, err := s.likeRepo.CheckLike(ctx, userID, targetID, targetType)
	if err != nil {
		return 0, fmt.Errorf("failed to check like: %w", err)
	}

	if !liked {
		return 0, errors.New("not liked yet")
	}

	// 删除点赞
	if err := s.likeRepo.Delete(ctx, userID, targetID, targetType); err != nil {
		return 0, fmt.Errorf("failed to delete like: %w", err)
	}

	// 获取最新点赞数
	count, err := s.likeRepo.CountLikes(ctx, targetID, targetType)
	if err != nil {
		return 0, fmt.Errorf("failed to get like count: %w", err)
	}

	return count, nil
}

// CheckLike 检查是否点赞
func (s *likeServiceImpl) CheckLike(ctx context.Context, userID, targetID uint, targetType string) (bool, error) {
	return s.likeRepo.CheckLike(ctx, userID, targetID, targetType)
}

// GetLikeCount 获取点赞数
func (s *likeServiceImpl) GetLikeCount(ctx context.Context, targetID uint, targetType string) (int64, error) {
	return s.likeRepo.CountLikes(ctx, targetID, targetType)
}

// GetUserLikes 获取用户的点赞列表
func (s *likeServiceImpl) GetUserLikes(ctx context.Context, userID uint, page, pageSize int) ([]model.Like, int64, error) {
	likes, total, err := s.likeRepo.GetUserLikes(ctx, userID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	// 转换指针切片为值切片
	result := make([]model.Like, len(likes))
	for i, like := range likes {
		result[i] = *like
	}

	return result, total, nil
}