package service

import (
	"context"
	"errors"

	"github.com/edt-platform/service-edt-plat/services/collect-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/collect-service/internal/repository"
)

// CollectService 收藏服务接口
type CollectService interface {
	// CreateCollect 创建收藏
	CreateCollect(ctx context.Context, userID, contentID uint, contentType string) (int64, error)

	// CancelCollect 取消收藏
	CancelCollect(ctx context.Context, userID, contentID uint, contentType string) (int64, error)

	// IsCollected 检查是否已收藏
	IsCollected(ctx context.Context, userID, contentID uint, contentType string) (bool, error)

	// GetCollectList 获取收藏列表
	GetCollectList(ctx context.Context, userID uint, contentType string, page, pageSize int) ([]*model.Collect, int64, error)

	// GetCollectCount 获取收藏数量
	GetCollectCount(ctx context.Context, userID uint, contentType string) (int64, error)

	// GetCollectCountByContentTypeAndContentID 获取指定内容对象的收藏数量
	GetCollectCountByContentTypeAndContentID(ctx context.Context, contentType string, contentID uint) (int64, error)
}

// CreateCollectRequest 创建收藏请求
type CreateCollectRequest struct {
	ContentID   uint   `json:"content_id" binding:"required"`
	ContentType string `json:"content_type" binding:"required,oneof=course article video teacher"`
}

// collectService 收藏服务实现
type collectService struct {
	collectRepo repository.CollectRepository
}

// NewCollectService 创建收藏服务实例
func NewCollectService(collectRepo repository.CollectRepository) CollectService {
	return &collectService{
		collectRepo: collectRepo,
	}
}

// CreateCollect 创建收藏
func (s *collectService) CreateCollect(ctx context.Context, userID, contentID uint, contentType string) (int64, error) {
	// 检查是否已收藏
	_, err := s.collectRepo.GetByUserIDAndContent(ctx, userID, contentID, contentType)
	if err == nil {
		return 0, errors.New("already collected")
	}

	// 创建收藏
	collect := &model.Collect{
		UserID:      userID,
		ContentID:   contentID,
		ContentType: contentType,
	}

	if err := s.collectRepo.Create(ctx, collect); err != nil {
		return 0, err
	}

	// 获取最新收藏数
	count, err := s.collectRepo.CountByContentTypeAndContentID(ctx, contentType, contentID)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// CancelCollect 取消收藏
func (s *collectService) CancelCollect(ctx context.Context, userID, contentID uint, contentType string) (int64, error) {
	if err := s.collectRepo.Delete(ctx, userID, contentID, contentType); err != nil {
		return 0, err
	}

	// 获取最新收藏数
	count, err := s.collectRepo.CountByContentTypeAndContentID(ctx, contentType, contentID)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// IsCollected 检查是否已收藏
func (s *collectService) IsCollected(ctx context.Context, userID, contentID uint, contentType string) (bool, error) {
	collect, err := s.collectRepo.GetByUserIDAndContent(ctx, userID, contentID, contentType)
	if err != nil {
		return false, nil
	}
	return collect != nil, nil
}

// GetCollectList 获取收藏列表
func (s *collectService) GetCollectList(ctx context.Context, userID uint, contentType string, page, pageSize int) ([]*model.Collect, int64, error) {
	return s.collectRepo.GetListByUserID(ctx, userID, contentType, page, pageSize)
}

// GetCollectCount 获取收藏数量
func (s *collectService) GetCollectCount(ctx context.Context, userID uint, contentType string) (int64, error) {
	return s.collectRepo.CountByUserIDAndContentType(ctx, userID, contentType)
}

// GetCollectCountByContentTypeAndContentID 获取指定内容对象的收藏数量
func (s *collectService) GetCollectCountByContentTypeAndContentID(ctx context.Context, contentType string, contentID uint) (int64, error) {
	return s.collectRepo.CountByContentTypeAndContentID(ctx, contentType, contentID)
}
