package service

import (
	"context"
	"errors"

	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/constants"
	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/repository"
)

// NotificationService 通知服务接口
type NotificationService interface {
	// 创建通知
	CreateNotification(ctx context.Context, notification *model.Notification) error
	// 批量创建通知
	CreateNotifications(ctx context.Context, notifications []*model.Notification) error
	// 获取通知详情
	GetNotification(ctx context.Context, id uint) (*model.Notification, error)
	// 获取用户通知列表
	GetUserNotifications(ctx context.Context, userID uint, page, pageSize int) ([]*model.Notification, int64, error)
	// 获取用户未读通知数量
	GetUnreadNotificationCount(ctx context.Context, userID uint) (int64, error)
	// 标记通知为已读
	MarkNotificationAsRead(ctx context.Context, id uint) error
	// 批量标记通知为已读
	MarkNotificationsAsRead(ctx context.Context, userID uint, ids []uint) error
	// 删除通知
	DeleteNotification(ctx context.Context, id uint) error
}

// notificationService 通知服务实现
type notificationService struct {
	notificationRepo repository.NotificationRepository
}

// NewNotificationService 创建通知服务实例
func NewNotificationService(notificationRepo repository.NotificationRepository) NotificationService {
	return &notificationService{
		notificationRepo: notificationRepo,
	}
}

// CreateNotification 创建通知
func (s *notificationService) CreateNotification(ctx context.Context, notification *model.Notification) error {
	// 基础字段验证
	if notification.UserID == 0 {
		return errors.New("user_id is required")
	}
	if notification.Title == "" {
		return errors.New("title is required")
	}
	if notification.Content == "" {
		return errors.New("content is required")
	}
	if notification.Type == "" {
		return errors.New("type is required")
	}
	if notification.TargetUserID == 0 {
		return errors.New("target_user_id is required")
	}
	if notification.TargetID == 0 {
		return errors.New("target_id is required")
	}
	if notification.TargetType == "" {
		return errors.New("target_type is required")
	}

	// 业务逻辑验证
	if err := s.validateNotificationBusinessRules(notification); err != nil {
		return err
	}

	return s.notificationRepo.Create(ctx, notification)
}

// validateNotificationBusinessRules 验证通知业务规则
func (s *notificationService) validateNotificationBusinessRules(notification *model.Notification) error {
	// 验证通知类型是否有效
	if !constants.IsValidNotificationType(string(notification.Type)) {
		return errors.New("invalid notification type")
	}

	// 验证目标类型长度
	if len(notification.TargetType) > 50 {
		return errors.New("target_type too long, maximum 50 characters")
	}

	// 验证标题长度
	if len(notification.Title) > 255 {
		return errors.New("title too long, maximum 255 characters")
	}

	return nil
}

// CreateNotifications 批量创建通知
func (s *notificationService) CreateNotifications(ctx context.Context, notifications []*model.Notification) error {
	// 验证每个通知
	for _, notification := range notifications {
		if notification.UserID == 0 {
			return errors.New("user_id is required")
		}
		if notification.Title == "" {
			return errors.New("title is required")
		}
		if notification.Content == "" {
			return errors.New("content is required")
		}
		if notification.Type == "" {
			return errors.New("type is required")
		}
	}

	return s.notificationRepo.CreateBatch(ctx, notifications)
}

// GetNotification 获取通知详情
func (s *notificationService) GetNotification(ctx context.Context, id uint) (*model.Notification, error) {
	notification, err := s.notificationRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return notification, nil
}

// GetUserNotifications 获取用户通知列表
func (s *notificationService) GetUserNotifications(ctx context.Context, userID uint, page, pageSize int) ([]*model.Notification, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	return s.notificationRepo.GetByUserID(ctx, userID, page, pageSize)
}

// GetUnreadNotificationCount 获取用户未读通知数量
func (s *notificationService) GetUnreadNotificationCount(ctx context.Context, userID uint) (int64, error) {
	return s.notificationRepo.GetUnreadCount(ctx, userID)
}

// MarkNotificationAsRead 标记通知为已读
func (s *notificationService) MarkNotificationAsRead(ctx context.Context, id uint) error {
	return s.notificationRepo.MarkAsRead(ctx, id)
}

// MarkNotificationsAsRead 批量标记通知为已读
func (s *notificationService) MarkNotificationsAsRead(ctx context.Context, userID uint, ids []uint) error {
	if len(ids) == 0 {
		return errors.New("notification ids are required")
	}

	return s.notificationRepo.MarkBatchAsRead(ctx, userID, ids)
}

// DeleteNotification 删除通知
func (s *notificationService) DeleteNotification(ctx context.Context, id uint) error {
	return s.notificationRepo.Delete(ctx, id)
}
