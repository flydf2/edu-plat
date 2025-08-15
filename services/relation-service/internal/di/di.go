package di

import (
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/relation-service/internal/service"
	"gorm.io/gorm"
)

// RelationDI 关系服务依赖注入
type RelationDI struct {
	FollowHandler    *handler.FollowHandler
	BlacklistHandler *handler.BlacklistHandler
	followService    service.FollowService
	blacklistService service.BlacklistService
	followRepo       repository.FollowRepository
	blacklistRepo    repository.BlacklistRepository
}

// NewRelationDI 创建关系服务依赖注入实例
func NewRelationDI(db *gorm.DB) *RelationDI {
	// 创建仓库层
	followRepo := repository.NewFollowRepository(db)
	blacklistRepo := repository.NewBlacklistRepository(db)

	// 创建服务层
	followService := service.NewFollowService(followRepo)
	blacklistService := service.NewBlacklistService(blacklistRepo)

	// 创建处理器层
	followHandler := handler.NewFollowHandler(followService)
	blacklistHandler := handler.NewBlacklistHandler(blacklistService)

	return &RelationDI{
		FollowHandler:    followHandler,
		BlacklistHandler: blacklistHandler,
		followService:    followService,
		blacklistService: blacklistService,
		followRepo:       followRepo,
		blacklistRepo:    blacklistRepo,
	}
}

// RegisterRoutes 注册关系服务路由
func (di *RelationDI) RegisterRoutes(routerGroup interface{}, authMiddleware *middleware.AuthMiddleware) {
	// 实际应用中，这里应该将路由注册到Gin的路由组
	// 这里只是提供一个接口，具体实现会在main.go中调用
}
