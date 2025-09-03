package repository

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/model"
	"gorm.io/gorm"
)

// NotificationReadRepository 通知读取状态仓库接口
type NotificationReadRepository interface {
	// 创建或更新读取状态
	CreateOrUpdate(ctx context.Context, userID, notificationID uint, isRead bool) error
	// 批量创建或更新读取状态
	CreateOrUpdateBatch(ctx context.Context, userID uint, notificationIDs []uint, isRead bool) error
	// 获取用户的读取状态
	GetByUserAndNotification(ctx context.Context, userID, notificationID uint) (*model.NotificationRead, error)
	// 获取用户对多个通知的读取状态
	GetByUserAndNotifications(ctx context.Context, userID uint, notificationIDs []uint) ([]*model.NotificationRead, error)
	// 删除读取状态记录
	Delete(ctx context.Context, userID, notificationID uint) error
	// 获取用户未读的全局通知数量
	GetUnreadGlobalCount(ctx context.Context, userID uint) (int64, error)
}

// notificationReadRepository 通知读取状态仓库实现
type notificationReadRepository struct {
	db *gorm.DB
}

// NewNotificationReadRepository 创建通知读取状态仓库实例
func NewNotificationReadRepository(db *gorm.DB) NotificationReadRepository {
	return &notificationReadRepository{
		db: db,
	}
}

// CreateOrUpdate 创建或更新读取状态
func (r *notificationReadRepository) CreateOrUpdate(ctx context.Context, userID, notificationID uint, isRead bool) error {
	var readStatus model.NotificationRead

	// 尝试查找现有记录
	err := r.db.WithContext(ctx).Where("user_id = ? AND notification_id = ?", userID, notificationID).First(&readStatus).Error

	if err == gorm.ErrRecordNotFound {
		// 记录不存在，创建新记录
		readStatus = model.NotificationRead{
			UserID:         userID,
			NotificationID: notificationID,
			IsRead:         isRead,
		}
		return r.db.WithContext(ctx).Create(&readStatus).Error
	} else if err != nil {
		// 其他错误
		return err
	}

	// 记录存在，更新状态
	readStatus.IsRead = isRead
	return r.db.WithContext(ctx).Save(&readStatus).Error
}

// CreateOrUpdateBatch 批量创建或更新读取状态
func (r *notificationReadRepository) CreateOrUpdateBatch(ctx context.Context, userID uint, notificationIDs []uint, isRead bool) error {
	if len(notificationIDs) == 0 {
		return nil
	}

	// 使用事务批量处理
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, notificationID := range notificationIDs {
			if err := r.CreateOrUpdate(ctx, userID, notificationID, isRead); err != nil {
				return err
			}
		}
		return nil
	})
}

// GetByUserAndNotification 获取用户的读取状态
func (r *notificationReadRepository) GetByUserAndNotification(ctx context.Context, userID, notificationID uint) (*model.NotificationRead, error) {
	var readStatus model.NotificationRead
	err := r.db.WithContext(ctx).Where("user_id = ? AND notification_id = ?", userID, notificationID).First(&readStatus).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// 记录不存在，返回默认未读状态
			return &model.NotificationRead{
				UserID:         userID,
				NotificationID: notificationID,
				IsRead:         false,
			}, nil
		}
		return nil, err
	}
	return &readStatus, nil
}

// GetByUserAndNotifications 获取用户对多个通知的读取状态
func (r *notificationReadRepository) GetByUserAndNotifications(ctx context.Context, userID uint, notificationIDs []uint) ([]*model.NotificationRead, error) {
	if len(notificationIDs) == 0 {
		return []*model.NotificationRead{}, nil
	}

	var readStatuses []*model.NotificationRead
	err := r.db.WithContext(ctx).Where("user_id = ? AND notification_id IN ?", userID, notificationIDs).Find(&readStatuses).Error
	if err != nil {
		return nil, err
	}

	// 创建读取状态映射
	readStatusMap := make(map[uint]*model.NotificationRead)
	for _, status := range readStatuses {
		readStatusMap[status.NotificationID] = status
	}

	// 为不存在的记录创建默认未读状态
	var result []*model.NotificationRead
	for _, notificationID := range notificationIDs {
		if status, exists := readStatusMap[notificationID]; exists {
			result = append(result, status)
		} else {
			result = append(result, &model.NotificationRead{
				UserID:         userID,
				NotificationID: notificationID,
				IsRead:         false,
			})
		}
	}

	return result, nil
}

// Delete 删除读取状态记录
func (r *notificationReadRepository) Delete(ctx context.Context, userID, notificationID uint) error {
	return r.db.WithContext(ctx).Where("user_id = ? AND notification_id = ?", userID, notificationID).Delete(&model.NotificationRead{}).Error
}

// GetUnreadGlobalCount 获取用户未读的全局通知数量
func (r *notificationReadRepository) GetUnreadGlobalCount(ctx context.Context, userID uint) (int64, error) {
	var count int64

	// 查询全局通知总数
	var totalGlobalCount int64
	err := r.db.WithContext(ctx).Model(&model.Notification{}).
		Where("target_user_id = ?", 0).
		Count(&totalGlobalCount).Error
	if err != nil {
		return 0, err
	}

	// 查询用户已读的全局通知数量
	var readGlobalCount int64
	err = r.db.WithContext(ctx).Model(&model.NotificationRead{}).
		Joins("JOIN notice_service_notifications ON notice_service_notification_reads.notification_id = notice_service_notifications.id").
		Where("notice_service_notification_reads.user_id = ? AND notice_service_notifications.target_user_id = ? AND notice_service_notification_reads.is_read = ?",
			userID, 0, true).
		Count(&readGlobalCount).Error
	if err != nil {
		return 0, err
	}

	count = totalGlobalCount - readGlobalCount
	return count, nil
}
