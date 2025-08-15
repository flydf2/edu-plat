package service

import (
	"errors"
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/repository"
)

// BlacklistService 黑名单服务接口
type BlacklistService interface {
	AddToBlacklist(userID, blockedID uint) error
	RemoveFromBlacklist(userID, blockedID uint) error
	GetMyBlacklist(userID uint) ([]model.Blacklist, error)
	IsBlocked(userID, checkedID uint) (bool, error)
}

// blacklistService 黑名单服务实现
type blacklistService struct {
	blacklistRepo repository.BlacklistRepository
}

// NewBlacklistService 创建黑名单服务实例
func NewBlacklistService(blacklistRepo repository.BlacklistRepository) BlacklistService {
	return &blacklistService{
		blacklistRepo: blacklistRepo,
	}
}

// AddToBlacklist 添加到黑名单
func (s *blacklistService) AddToBlacklist(userID, blockedID uint) error {
	// 检查是否已在黑名单中
	isBlocked, err := s.blacklistRepo.IsBlocked(userID, blockedID)
	if err != nil {
		return err
	}
	if isBlocked {
		return errors.New("用户已在黑名单中")
	}

	// 创建黑名单记录
	blacklist := &model.Blacklist{
		UserID:    userID,
		BlockedID: blockedID,
	}

	return s.blacklistRepo.Create(blacklist)
}

// RemoveFromBlacklist 从黑名单移除
func (s *blacklistService) RemoveFromBlacklist(userID, blockedID uint) error {
	return s.blacklistRepo.Delete(userID, blockedID)
}

// GetMyBlacklist 获取我的黑名单
func (s *blacklistService) GetMyBlacklist(userID uint) ([]model.Blacklist, error) {
	return s.blacklistRepo.FindByUserID(userID)
}

// IsBlocked 检查是否在黑名单中
func (s *blacklistService) IsBlocked(userID, checkedID uint) (bool, error) {
	return s.blacklistRepo.IsBlocked(userID, checkedID)
}