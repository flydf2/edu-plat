package service

import (
	"services/relation-service/internal/model"
	"services/relation-service/internal/repository"
)

// BlacklistService 黑名单服务接口
type BlacklistService interface {
	// 添加到黑名单
	AddToBlacklist(userID, blockedID uint, reason string) error
	// 从黑名单移除
	RemoveFromBlacklist(userID, blockedID uint) error
	// 获取我的黑名单列表
	GetMyBlacklist(userID uint) ([]model.Blacklist, error)
	// 检查是否在黑名单中
	IsBlocked(userID, blockedID uint) (bool, error)
}

// blacklistService 黑名单服务实现
 type blacklistService struct {
	blacklistRepo repository.BlacklistRepository
}

// NewBlacklistService 创建黑名单服务实例
func NewBlacklistService(blacklistRepo repository.BlacklistRepository) BlacklistService {
	return &blacklistService{blacklistRepo: blacklistRepo}
}

// AddToBlacklist 添加到黑名单
func (s *blacklistService) AddToBlacklist(userID, blockedID uint, reason string) error {
	// 检查是否已经在黑名单中
	isBlocked, err := s.blacklistRepo.IsBlocked(userID, blockedID)
	if err != nil {
		return err
	}
	if isBlocked {
		return nil // 已经在黑名单中，无需重复操作
	}

	// 创建黑名单记录
	blacklist := &model.Blacklist{
		UserID:    userID,
		BlockedID: blockedID,
		Reason:    reason,
	}
	return s.blacklistRepo.Create(blacklist)
}

// RemoveFromBlacklist 从黑名单移除
func (s *blacklistService) RemoveFromBlacklist(userID, blockedID uint) error {
	return s.blacklistRepo.Delete(userID, blockedID)
}

// GetMyBlacklist 获取我的黑名单列表
func (s *blacklistService) GetMyBlacklist(userID uint) ([]model.Blacklist, error) {
	return s.blacklistRepo.GetMyBlacklist(userID)
}

// IsBlocked 检查是否在黑名单中
func (s *blacklistService) IsBlocked(userID, blockedID uint) (bool, error) {
	return s.blacklistRepo.IsBlocked(userID, blockedID)
}