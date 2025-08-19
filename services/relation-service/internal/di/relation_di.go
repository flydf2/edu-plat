package di

import (
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/service"
	"gorm.io/gorm"
)

// relationDI 消息服务依赖注入
type relationDI struct {
	blacklistHandler *handler.BlacklistHandler
	blacklistService service.BlacklistService
	blacklistRepo    repository.BlacklistRepository

	followHandler *handler.FollowHandler
	followService service.FollowService
	followRepo    repository.FollowRepository
}

// NewrelationDI 创建消息服务依赖注入实例
func NewrelationDI(db *gorm.DB) *relationDI {
	// 创建仓库层
	blacklistRepo := repository.NewBlacklistRepository(db)
	// 创建服务层
	blacklistService := service.NewBlacklistService(blacklistRepo)
	// 创建处理器层
	blacklistHandler := handler.NewBlacklistHandler(blacklistService)
	// 创建仓库层
	followRepo := repository.NewFollowRepository(db)
	// 创建服务层
	followService := service.NewFollowService(followRepo)
	// 创建处理器层
	followHandler := handler.NewFollowHandler(followService)

	return &relationDI{
		blacklistHandler: blacklistHandler,
		blacklistService: blacklistService,
		blacklistRepo:    blacklistRepo,
		followHandler:    followHandler,
		followService:    followService,
		followRepo:       followRepo,
	}
}

// RegisterRoutes 注册消息服务路由
func (di *relationDI) RegisterRoutes(routerGroup interface{}) {
	// 实际应用中，这里应该将路由注册到Gin的路由组
	// 这里只是提供一个接口，具体实现会在main.go中调用
}
