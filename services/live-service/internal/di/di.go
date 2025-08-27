package di

import (
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/live-service/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// LiveDI 直播服务依赖注入
type LiveDI struct {
	// Handlers
	HealthHandler      *handler.HealthHandler
	LiveRoomHandler    *handler.LiveRoomHandler
	LiveViewerHandler  *handler.LiveViewerHandler
	LiveChatHandler    *handler.LiveChatHandler
	StreamHandler      *handler.StreamHandler
	PublishHandler     *handler.PublishHandler
	AuthHandler        *handler.AuthHandler
	WebSocketHandler   *handler.WebSocketHandler
	WebSocketV2Handler *handler.WebSocketV2Handler

	// Services
	liveRoomService     service.LiveRoomService
	liveViewerService   service.LiveViewerService
	liveChatService     service.LiveChatService
	streamServerService service.StreamServerService

	// Repositories
	liveRoomRepo   repository.LiveRoomRepository
	liveViewerRepo repository.LiveViewerRepository
	liveChatRepo   repository.LiveChatRepository
	streamRepo     repository.StreamRepository
}

// NewLiveDI 创建直播服务依赖注入实例
func NewLiveDI(db *gorm.DB, cfg *config.Config) *LiveDI {
	// 创建仓库层
	liveRoomRepo := repository.NewLiveRoomRepository(db)
	liveViewerRepo := repository.NewLiveViewerRepository(db)
	liveChatRepo := repository.NewLiveChatRepository(db)
	streamRepo := repository.NewMockStreamRepository() // 使用模拟实现

	// 创建服务层
	liveRoomService := service.NewLiveRoomService(liveRoomRepo, liveViewerRepo)
	liveViewerService := service.NewLiveViewerService(liveViewerRepo, liveRoomRepo)
	liveChatService := service.NewLiveChatService(liveChatRepo, liveRoomRepo, liveViewerRepo)
	streamServerService := service.NewStreamServerService(liveRoomRepo, streamRepo)

	// 创建日志记录器
	zapLogger := logger.NewLogger(cfg.Log.Level, cfg.Log.Output)
	// 获取底层的zap.Logger实例
	var underlyingLogger *zap.Logger
	if zapLoggerImpl, ok := zapLogger.(logger.ZapLogger); ok {
		underlyingLogger = zapLoggerImpl.GetUnderlyingLogger()
	} else {
		// 如果无法获取，创建一个新的zap.Logger
		underlyingLogger, _ = zap.NewDevelopment()
	}

	// 创建处理器层
	healthHandler := handler.NewHealthHandler()
	liveRoomHandler := handler.NewLiveRoomHandler(liveRoomService)
	liveViewerHandler := handler.NewLiveViewerHandler(liveViewerService)
	liveChatHandler := handler.NewLiveChatHandler(liveChatService)
	streamHandler := handler.NewStreamHandler(streamServerService, cfg)
	publishHandler := handler.NewPublishHandler(liveRoomService, streamServerService, cfg)
	authHandler := handler.NewAuthHandler(streamServerService, liveRoomService)
	webSocketHandler := handler.NewWebSocketHandler(liveRoomService, streamServerService, cfg, underlyingLogger)
	webSocketV2Handler := handler.NewWebSocketV2Handler(liveRoomService, streamServerService, cfg, underlyingLogger)

	return &LiveDI{
		// Handlers
		HealthHandler:      healthHandler,
		LiveRoomHandler:    liveRoomHandler,
		LiveViewerHandler:  liveViewerHandler,
		LiveChatHandler:    liveChatHandler,
		StreamHandler:      streamHandler,
		PublishHandler:     publishHandler,
		AuthHandler:        authHandler,
		WebSocketHandler:   webSocketHandler,
		WebSocketV2Handler: webSocketV2Handler,

		// Services
		liveRoomService:     liveRoomService,
		liveViewerService:   liveViewerService,
		liveChatService:     liveChatService,
		streamServerService: streamServerService,

		// Repositories
		liveRoomRepo:   liveRoomRepo,
		liveViewerRepo: liveViewerRepo,
		liveChatRepo:   liveChatRepo,
		streamRepo:     streamRepo,
	}
}

// RegisterRoutes 注册直播服务路由
func (di *LiveDI) RegisterRoutes(routerGroup interface{}, authMiddleware *middleware.AuthMiddleware) {
	// 实际应用中，这里应该将路由注册到Gin的路由组
	// 这里只是提供一个接口，具体实现会在main.go中调用
}
