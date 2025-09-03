package di

import (
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/repository"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/live-service/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// LiveDI 直播服务依赖注入
type LiveDI struct {
	// Handlers
	HealthHandler     *handler.HealthHandler
	LiveRoomHandler   *handler.LiveRoomHandler
	LiveViewerHandler *handler.LiveViewerHandler
	LiveChatHandler   *handler.LiveChatHandler
	// StreamHandler      *handler.StreamHandler  // 暂时禁用
	PublishHandler     *handler.PublishHandler
	AuthHandler        *handler.AuthHandler
	WebSocketHandler   *handler.WebSocketHandler
	WebSocketV2Handler *handler.WebSocketV2Handler
	SRSCallbackHandler *handler.SRSCallbackHandler
	PlaybackHandler    *handler.PlaybackHandler

	// Services
	liveRoomService   service.LiveRoomService
	liveViewerService service.LiveViewerService
	liveChatService   service.LiveChatService
	streamService     service.StreamService

	// Repositories
	liveRoomRepo       repository.LiveRoomRepository
	liveViewerRepo     repository.LiveViewerRepository
	liveChatRepo       repository.LiveChatRepository
	streamRepo         repository.StreamRepository
	liveRoomStreamRepo *repository.LiveRoomStreamRepository
}

// NewLiveDI 创建直播服务依赖注入实例
func NewLiveDI(db *gorm.DB, cfg *config.Config) *LiveDI {
	// 创建仓库层
	liveRoomRepo := repository.NewLiveRoomRepository(db)
	liveViewerRepo := repository.NewLiveViewerRepository(db)
	liveChatRepo := repository.NewLiveChatRepository(db)
	streamRepo := repository.NewMockStreamRepository() // 使用模拟实现
	liveRoomStreamRepo := repository.NewLiveRoomStreamRepository(db)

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

	// 创建服务层
	liveRoomService := service.NewLiveRoomService(liveRoomRepo, liveViewerRepo)
	liveViewerService := service.NewLiveViewerService(liveViewerRepo, liveRoomRepo)
	liveChatService := service.NewLiveChatService(liveChatRepo, liveRoomRepo, liveViewerRepo)
	streamService := service.NewStreamService(liveRoomStreamRepo, underlyingLogger)

	// 创建处理器层
	healthHandler := handler.NewHealthHandler()
	liveRoomHandler := handler.NewLiveRoomHandler(liveRoomService)
	liveViewerHandler := handler.NewLiveViewerHandler(liveViewerService)
	liveChatHandler := handler.NewLiveChatHandler(liveChatService)
	// streamHandler := handler.NewStreamHandler(StreamManager, cfg)  // 暂时禁用
	publishHandler := handler.NewPublishHandler(liveRoomService, streamService, cfg)
	authHandler := handler.NewAuthHandler(liveRoomService)
	webSocketHandler := handler.NewWebSocketHandler(liveRoomService, streamService, cfg, underlyingLogger)
	webSocketV2Handler := handler.NewWebSocketV2Handler(liveRoomService, streamService, liveRoomStreamRepo, cfg, underlyingLogger)
	srsCallbackHandler := handler.NewSRSCallbackHandler(liveRoomService, streamService, liveRoomStreamRepo, underlyingLogger)
	playbackHandler := handler.NewPlaybackHandler(underlyingLogger)

	return &LiveDI{
		// Handlers
		HealthHandler:     healthHandler,
		LiveRoomHandler:   liveRoomHandler,
		LiveViewerHandler: liveViewerHandler,
		LiveChatHandler:   liveChatHandler,
		// StreamHandler:      streamHandler,  // 暂时禁用
		PublishHandler:     publishHandler,
		AuthHandler:        authHandler,
		WebSocketHandler:   webSocketHandler,
		WebSocketV2Handler: webSocketV2Handler,
		SRSCallbackHandler: srsCallbackHandler,
		PlaybackHandler:    playbackHandler,

		// Services
		liveRoomService:   liveRoomService,
		liveViewerService: liveViewerService,
		liveChatService:   liveChatService,
		streamService:     streamService,

		// Repositories
		liveRoomRepo:       liveRoomRepo,
		liveViewerRepo:     liveViewerRepo,
		liveChatRepo:       liveChatRepo,
		streamRepo:         streamRepo,
		liveRoomStreamRepo: liveRoomStreamRepo,
	}
}
