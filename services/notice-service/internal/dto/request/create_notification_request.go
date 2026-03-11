package request

import (
	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/constants"
	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/model"
)

// CreateNotificationRequest 创建通知请求
type CreateNotificationRequest struct {
	UserID       uint   `json:"user_id" binding:"required" validate:"required"`
	TargetUserID uint   `json:"target_user_id" binding:"required" validate:"required"`
	Title        string `json:"title" binding:"required" validate:"required,min=1,max=255"`
	Content      string `json:"content" binding:"required" validate:"required,min=1"`
	Type         string `json:"type" binding:"required" validate:"required"`
	TargetID     uint   `json:"target_id" binding:"required" validate:"required"`
	TargetType   string `json:"target_type" binding:"required" validate:"required,min=1,max=50"`
}

// ToModel 转换为模型
func (r *CreateNotificationRequest) ToModel() *model.Notification {
	return &model.Notification{
		UserID:       r.UserID,
		TargetUserID: r.TargetUserID,
		Title:        r.Title,
		Content:      r.Content,
		Type:         model.NotificationType(r.Type),
		TargetID:     r.TargetID,
		TargetType:   r.TargetType,
		IsRead:       false,
	}
}

// Validate 验证请求
func (r *CreateNotificationRequest) Validate() error {
	if r.UserID == 0 {
		return ErrUserIDRequired
	}
	if r.TargetUserID == 0 {
		return ErrTargetUserIDRequired
	}
	if r.Title == "" {
		return ErrTitleRequired
	}
	if r.Content == "" {
		return ErrContentRequired
	}
	if r.Type == "" {
		return ErrTypeRequired
	}
	if r.TargetID == 0 {
		return ErrTargetIDRequired
	}
	if r.TargetType == "" {
		return ErrTargetTypeRequired
	}

	// 验证通知类型是否有效
	if !constants.IsValidNotificationType(r.Type) {
		return ErrInvalidType
	}

	return nil
}
