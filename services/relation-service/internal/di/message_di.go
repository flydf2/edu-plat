package di

import (
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/service"
	"gorm.io/gorm"
)

// relationDI 消息服务依赖注入
type relationDI struct {
	relationHandler *handler.relationHandler
	relationService service.relationService
	relationRepo    repository.relationRepository
}

// NewrelationDI 创建消息服务依赖注入实例
func NewrelationDI(db *gorm.DB) *relationDI {
	// 创建仓库层
	relationRepo := repository.NewrelationRepository(db)

	// 创建服务层
	relationService := service.NewrelationService(
		relationRepo,
		repository.NewChatRepository(db),
		repository.NewChatMemberRepository(db),
		repository.NewrelationReadReceiptRepository(db),
	)

	// 创建处理器层
	relationHandler := handler.NewrelationHandler(relationService)

	return &relationDI{
		relationHandler: relationHandler,
		relationService: relationService,
		relationRepo:    relationRepo,
	}
}

// RegisterRoutes 注册消息服务路由
func (di *relationDI) RegisterRoutes(routerGroup interface{}) {
	// 实际应用中，这里应该将路由注册到Gin的路由组
	// 这里只是提供一个接口，具体实现会在main.go中调用
}
