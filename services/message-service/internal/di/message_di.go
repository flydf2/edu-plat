package di

import (
	"github.com/edt-platform/service-edt-plat/services/message-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/message-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/message-service/internal/service"
	"gorm.io/gorm"
)

// MessageDI 消息服务依赖注入
type MessageDI struct {
	MessageHandler *handler.MessageHandler
	MessageService service.MessageService
	MessageRepo    repository.MessageRepository
}

// NewMessageDI 创建消息服务依赖注入实例
func NewMessageDI(db *gorm.DB) *MessageDI {
	// 创建仓库层
	messageRepo := repository.NewMessageRepository(db)

	// 创建服务层
	messageService := service.NewMessageService(
		messageRepo,
		repository.NewChatRepository(db),
		repository.NewChatMemberRepository(db),
		repository.NewMessageReadReceiptRepository(db),
	)

	// 创建处理器层
	messageHandler := handler.NewMessageHandler(messageService)

	return &MessageDI{
		MessageHandler: messageHandler,
		MessageService: messageService,
		MessageRepo:    messageRepo,
	}
}

// RegisterRoutes 注册消息服务路由
func (di *MessageDI) RegisterRoutes(routerGroup interface{}) {
	// 实际应用中，这里应该将路由注册到Gin的路由组
	// 这里只是提供一个接口，具体实现会在main.go中调用
}