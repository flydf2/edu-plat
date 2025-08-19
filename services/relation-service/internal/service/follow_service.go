package service

import (
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/repository"
)

// FollowService 关注服务接口
type FollowService interface {
	// 关注用户
	FollowUser(userID, followID uint) error
	// 取消关注
	UnfollowUser(userID, followID uint) error
	// 获取我的关注列表
	GetMyFollows(userID uint) ([]model.Follow, error)
	// 获取我的粉丝列表
	GetMyFollowers(userID uint) ([]model.Follow, error)
	// 检查是否关注
	IsFollowing(userID, followID uint) (bool, error)
	// 检查是否互相关注
	IsMutualFollowing(userID, otherID uint) (bool, error)
}

// followService 关注服务实现
type followService struct {
	followRepo repository.FollowRepository
}

// NewFollowService 创建关注服务实例
func NewFollowService(followRepo repository.FollowRepository) FollowService {
	return &followService{followRepo: followRepo}
}

// FollowUser 关注用户
func (s *followService) FollowUser(userID, followID uint) error {
	// 检查是否已经关注
	isFollowing, err := s.followRepo.IsFollowing(userID, followID)
	if err != nil {
		return err
	}
	if isFollowing {
		return nil // 已经关注，无需重复操作
	}

	// 创建关注关系
	follow := &model.Follow{
		UserID:   userID,
		FollowID: followID,
	}
	return s.followRepo.Create(follow)
}

// UnfollowUser 取消关注
func (s *followService) UnfollowUser(userID, followID uint) error {
	return s.followRepo.Delete(userID, followID)
}

// GetMyFollows 获取我的关注列表
func (s *followService) GetMyFollows(userID uint) ([]model.Follow, error) {
	return s.followRepo.GetMyFollows(userID)
}

// GetMyFollowers 获取我的粉丝列表
func (s *followService) GetMyFollowers(userID uint) ([]model.Follow, error) {
	return s.followRepo.GetMyFollowers(userID)
}

// IsFollowing 检查是否关注
func (s *followService) IsFollowing(userID, followID uint) (bool, error) {
	return s.followRepo.IsFollowing(userID, followID)
}

// IsMutualFollowing 检查是否互相关注
func (s *followService) IsMutualFollowing(userID, otherID uint) (bool, error) {
	return s.followRepo.IsMutualFollowing(userID, otherID)
}
