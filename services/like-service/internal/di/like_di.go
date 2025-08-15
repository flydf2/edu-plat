package di

import (
	"github.com/edt-platform/service-edt-plat/services/like-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/like-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/like-service/internal/service"
	"gorm.io/gorm"
)

// LikeDI 点赞服务依赖注入容器
type LikeDI struct {
	LikeHandler *handler.LikeHandler
}

// NewLikeDI 创建点赞服务依赖注入容器
func NewLikeDI(db *gorm.DB) *LikeDI {
	// 初始化仓库
	likeRepo := repository.NewLikeRepository(db)

	// 初始化服务
	likeService := service.NewLikeService(likeRepo)

	// 初始化处理器
	likeHandler := handler.NewLikeHandler(likeService)

	return &LikeDI{
		LikeHandler: likeHandler,
	}
}
