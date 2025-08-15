package di

import (
	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/notice-service/internal/service"
	"gorm.io/gorm"
)

// NotificationDI 通知服务依赖注入
type NotificationDI struct {
	NotificationHandler *handler.NotificationHandler
	NotificationService service.NotificationService
	NotificationRepo    repository.NotificationRepository
}

// NewNotificationDI 创建通知服务依赖注入
func NewNotificationDI(db *gorm.DB) *NotificationDI {
	// 创建仓库
	notificationRepo := repository.NewNotificationRepository(db)

	// 创建服务
	notificationService := service.NewNotificationService(notificationRepo)

	// 创建处理器
	notificationHandler := handler.NewNotificationHandler(notificationService)

	return &NotificationDI{
		NotificationHandler: notificationHandler,
		NotificationService: notificationService,
		NotificationRepo:    notificationRepo,
	}
}