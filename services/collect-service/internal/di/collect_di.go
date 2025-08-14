package di

import (
	"github.com/edt-platform/service-edt-plat/services/collect-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/collect-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/collect-service/internal/service"
	"gorm.io/gorm"
)

// CollectDI 收藏服务依赖注入
type CollectDI struct {
	CollectHandler *handler.CollectHandler
	CollectService service.CollectService
	CollectRepo    repository.CollectRepository
}

// NewCollectDI 创建收藏服务依赖注入实例
func NewCollectDI(db *gorm.DB) *CollectDI {
	// 创建仓库层
	collectRepo := repository.NewCollectRepository(db)

	// 创建服务层
	collectService := service.NewCollectService(collectRepo)

	// 创建处理器层
	collectHandler := handler.NewCollectHandler(collectService)

	return &CollectDI{
		CollectHandler: collectHandler,
		CollectService: collectService,
		CollectRepo:    collectRepo,
	}
}

// RegisterRoutes 注册收藏服务路由
func (di *CollectDI) RegisterRoutes(routerGroup interface{}) {
	// 实际应用中，这里应该将路由注册到Gin的路由组
	// 这里只是提供一个接口，具体实现会在main.go中调用
}