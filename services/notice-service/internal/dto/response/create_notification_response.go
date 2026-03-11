package response

import (
	"time"
)

// CreateNotificationResponse 创建通知响应
type CreateNotificationResponse struct {
	ID        uint      `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateNotificationSuccessResponse 创建通知成功响应
type CreateNotificationSuccessResponse struct {
	Success bool                        `json:"success"`
	Message string                      `json:"message"`
	Data    *CreateNotificationResponse `json:"data"`
}

// NewCreateNotificationSuccessResponse 创建成功响应
func NewCreateNotificationSuccessResponse(id uint, createdAt time.Time) *CreateNotificationSuccessResponse {
	return &CreateNotificationSuccessResponse{
		Success: true,
		Message: "通知发送成功",
		Data: &CreateNotificationResponse{
			ID:        id,
			CreatedAt: createdAt,
		},
	}
}
