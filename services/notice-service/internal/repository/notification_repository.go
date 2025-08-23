package repository

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/model"
	"gorm.io/gorm"
)

// NotificationRepository 通知仓库接口
type NotificationRepository interface {
	// 创建通知
	Create(ctx context.Context, notification *model.Notification) error
	// 批量创建通知
	CreateBatch(ctx context.Context, notifications []*model.Notification) error
	// 根据ID获取通知
	GetByID(ctx context.Context, id uint) (*model.Notification, error)
	// 获取用户的通知列表
	GetByUserID(ctx context.Context, userID uint, page, pageSize int) ([]*model.Notification, int64, error)
	// 获取用户通知列表（包括全局通知和用户专属通知）
	GetByUserIDWithGlobal(ctx context.Context, userID uint, page, pageSize int) ([]*model.Notification, int64, error)
	// 获取用户通知列表（包括全局通知和用户专属通知，带已读状态）
	GetByUserIDWithGlobalAndReadStatus(ctx context.Context, userID uint, page, pageSize int) ([]*model.Notification, int64, error)
	// 获取用户未读通知数量
	GetUnreadCount(ctx context.Context, userID uint) (int64, error)
	// 标记通知为已读
	MarkAsRead(ctx context.Context, id uint) error
	// 批量标记通知为已读
	MarkBatchAsRead(ctx context.Context, userID uint, ids []uint) error
	// 删除通知
	Delete(ctx context.Context, id uint) error
}

// notificationRepository 通知仓库实现
type notificationRepository struct {
	db *gorm.DB
}

// NewNotificationRepository 创建通知仓库实例
func NewNotificationRepository(db *gorm.DB) NotificationRepository {
	return &notificationRepository{
		db: db,
	}
}

// Create 创建通知
func (r *notificationRepository) Create(ctx context.Context, notification *model.Notification) error {
	return r.db.WithContext(ctx).Create(notification).Error
}

// CreateBatch 批量创建通知
func (r *notificationRepository) CreateBatch(ctx context.Context, notifications []*model.Notification) error {
	return r.db.WithContext(ctx).CreateInBatches(notifications, 100).Error
}

// GetByID 根据ID获取通知
func (r *notificationRepository) GetByID(ctx context.Context, id uint) (*model.Notification, error) {
	var notification model.Notification
	err := r.db.WithContext(ctx).First(&notification, id).Error
	if err != nil {
		return nil, err
	}
	return &notification, nil
}

// GetByUserID 获取用户的通知列表
func (r *notificationRepository) GetByUserID(ctx context.Context, userID uint, page, pageSize int) ([]*model.Notification, int64, error) {
	var notifications []*model.Notification
	var total int64

	// 计算总数
	err := r.db.WithContext(ctx).Model(&model.Notification{}).Where("user_id = ?", userID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 查询分页数据
	err = r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&notifications).Error

	return notifications, total, err
}

// GetByUserIDWithGlobal 获取用户通知列表（包括全局通知和用户专属通知）
func (r *notificationRepository) GetByUserIDWithGlobal(ctx context.Context, userID uint, page, pageSize int) ([]*model.Notification, int64, error) {
	var notifications []*model.Notification
	var total int64

	// 计算总数：全局通知（target_user_id = 0）+ 用户专属通知（target_user_id = userID）
	err := r.db.WithContext(ctx).Model(&model.Notification{}).
		Where("(target_user_id = ? OR target_user_id = ?)", 0, userID).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 查询分页数据：全局通知 + 用户专属通知
	err = r.db.WithContext(ctx).
		Where("(target_user_id = ? OR target_user_id = ?)", 0, userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&notifications).Error

	return notifications, total, err
}

// GetByUserIDWithGlobalAndReadStatus 获取用户通知列表（包括全局通知和用户专属通知，带已读状态）
func (r *notificationRepository) GetByUserIDWithGlobalAndReadStatus(ctx context.Context, userID uint, page, pageSize int) ([]*model.Notification, int64, error) {
	var notifications []*model.Notification
	var total int64

	// 计算总数：全局通知（target_user_id = 0）+ 用户专属通知（target_user_id = userID）
	err := r.db.WithContext(ctx).Model(&model.Notification{}).
		Where("(target_user_id = ? OR target_user_id = ?)", 0, userID).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 查询分页数据：全局通知 + 用户专属通知
	err = r.db.WithContext(ctx).
		Where("(target_user_id = ? OR target_user_id = ?)", 0, userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&notifications).Error

	if err != nil {
		return nil, 0, err
	}

	// 为每个通知设置正确的已读状态
	for _, notification := range notifications {
		if notification.IsGlobalNotification() {
			// 全局通知：从读取状态表获取已读状态
			// 这里需要调用读取状态Repository，暂时设置为false
			// 实际使用时需要通过Service层调用
			notification.IsRead = false
		}
		// 用户专属通知：直接使用原表的is_read字段
	}

	return notifications, total, err
}

// GetUnreadCount 获取用户未读通知数量
func (r *notificationRepository) GetUnreadCount(ctx context.Context, userID uint) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Notification{}).
		Where("user_id = ? AND is_read = ?", userID, false).
		Count(&count).Error
	return count, err
}

// MarkAsRead 标记通知为已读
func (r *notificationRepository) MarkAsRead(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).
		Model(&model.Notification{}).
		Where("id = ?", id).
		Update("is_read", true).Error
}

// MarkBatchAsRead 批量标记通知为已读
func (r *notificationRepository) MarkBatchAsRead(ctx context.Context, userID uint, ids []uint) error {
	return r.db.WithContext(ctx).
		Model(&model.Notification{}).
		Where("user_id = ? AND id IN ?", userID, ids).
		Update("is_read", true).Error
}

// Delete 删除通知
func (r *notificationRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Notification{}, id).Error
}
