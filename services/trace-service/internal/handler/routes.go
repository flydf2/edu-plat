package handler

import (
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/service"
	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes(cfg *config.Config, traceService service.TraceService) *gin.Engine {
	// 创建Gin实例
	if cfg.Logging.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// 基础中间件
	r.Use(middleware.ErrorHandlingMiddleware())
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.LoggingMiddleware())
	r.Use(middleware.RequestIDMiddleware())

	// 创建处理器
	traceHandler := NewTraceHandler(traceService)
	analyticsHandler := NewAnalyticsHandler(traceService)
	healthHandler := NewHealthHandler(traceService)

	// 公开路由（无需认证）
	public := r.Group("/")
	{
		public.GET("/health", healthHandler.Health)
		public.GET("/metrics", healthHandler.GetMetrics)
	}

	// API路由（需要认证）
	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
	{
		// 追踪相关路由
		traces := api.Group("/traces")
		{
			traces.POST("", traceHandler.CreateTrace)                   // 创建追踪
			traces.GET("", traceHandler.ListTraces)                     // 查询追踪列表
			traces.GET("/:traceId", traceHandler.GetTrace)              // 获取追踪详情
			traces.PUT("/:traceId", traceHandler.UpdateTrace)           // 更新追踪
			traces.DELETE("/:traceId", traceHandler.DeleteTrace)        // 删除追踪
			traces.POST("/:traceId/finish", traceHandler.FinishTrace)   // 完成追踪
			traces.GET("/:traceId/spans", traceHandler.GetSpansByTrace) // 获取追踪的所有跨度
		}

		// 跨度相关路由
		spans := api.Group("/spans")
		{
			spans.POST("", traceHandler.CreateSpan)                  // 创建跨度
			spans.GET("", traceHandler.ListSpans)                    // 查询跨度列表
			spans.GET("/:spanId", traceHandler.GetSpan)              // 获取跨度详情
			spans.PUT("/:spanId", traceHandler.UpdateSpan)           // 更新跨度
			spans.DELETE("/:spanId", traceHandler.DeleteSpan)        // 删除跨度
			spans.POST("/:spanId/finish", traceHandler.FinishSpan)   // 完成跨度
			spans.GET("/:spanId/events", traceHandler.GetSpanEvents) // 获取跨度事件
			spans.POST("/batch", traceHandler.BatchCreateSpans)      // 批量创建跨度
			spans.PUT("/batch", traceHandler.BatchUpdateSpans)       // 批量更新跨度
		}

		// 跨度事件相关路由
		events := api.Group("/events")
		{
			events.POST("", traceHandler.CreateSpanEvent) // 创建跨度事件
		}

		// 分析和统计路由
		analytics := api.Group("/analytics")
		{
			analytics.GET("/statistics", analyticsHandler.GetStatistics)                 // 获取统计信息
			analytics.GET("/services", analyticsHandler.GetServiceStatistics)            // 获取服务统计
			analytics.GET("/operations", analyticsHandler.GetOperationStatistics)        // 获取操作统计
			analytics.GET("/topology", analyticsHandler.GetServiceTopology)              // 获取服务拓扑
			analytics.GET("/timeseries", analyticsHandler.GetTimeSeries)                 // 获取时序数据
			analytics.GET("/comprehensive", analyticsHandler.GetComprehensiveStatistics) // 获取综合统计数据
		}

		// 管理路由
		admin := api.Group("/admin")
		{
			admin.POST("/cleanup", healthHandler.CleanupData) // 数据清理
		}
	}

	// 查询路由（可选认证）
	query := r.Group("/query")
	query.Use(middleware.OptionalAuthMiddleware(cfg.JWT.Secret))
	{
		// 只读查询接口，可以不需要强制认证
		query.GET("/traces", traceHandler.ListTraces)
		query.GET("/traces/:traceId", traceHandler.GetTrace)
		query.GET("/spans", traceHandler.ListSpans)
		query.GET("/spans/:spanId", traceHandler.GetSpan)
		query.GET("/analytics/statistics", analyticsHandler.GetStatistics)
		query.GET("/analytics/services", analyticsHandler.GetServiceStatistics)
		query.GET("/analytics/topology", analyticsHandler.GetServiceTopology)
		query.GET("/analytics/timeseries", analyticsHandler.GetTimeSeries)
		query.GET("/analytics/comprehensive", analyticsHandler.GetComprehensiveStatistics)
	}

	// SDK快速接入路由（简化版）
	sdk := r.Group("/sdk")
	sdk.Use(middleware.OptionalAuthMiddleware(cfg.JWT.Secret))
	{
		// 简化的接口，便于SDK调用
		sdk.POST("/trace/start", traceHandler.CreateTrace)
		sdk.POST("/trace/:traceId/finish", traceHandler.FinishTrace)
		sdk.POST("/span/start", traceHandler.CreateSpan)
		sdk.POST("/span/:spanId/finish", traceHandler.FinishSpan)
		sdk.POST("/span/:spanId/event", traceHandler.CreateSpanEvent)
	}

	return r
}

// SetupTestRoutes 设置测试路由（仅用于开发和测试）
func SetupTestRoutes(cfg *config.Config, traceService service.TraceService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// 基础中间件
	r.Use(middleware.ErrorHandlingMiddleware())
	r.Use(middleware.CORSMiddleware())

	// 创建处理器
	traceHandler := NewTraceHandler(traceService)
	analyticsHandler := NewAnalyticsHandler(traceService)
	healthHandler := NewHealthHandler(traceService)

	// 所有路由都不需要认证（测试环境）
	api := r.Group("/api/v1")
	{
		// 追踪相关
		api.POST("/traces", traceHandler.CreateTrace)
		api.GET("/traces", traceHandler.ListTraces)
		api.GET("/traces/:traceId", traceHandler.GetTrace)
		api.PUT("/traces/:traceId", traceHandler.UpdateTrace)
		api.DELETE("/traceId", traceHandler.DeleteTrace)
		api.POST("/traces/:traceId/finish", traceHandler.FinishTrace)
		api.GET("/traces/:traceId/spans", traceHandler.GetSpansByTrace)

		// 跨度相关
		api.POST("/spans", traceHandler.CreateSpan)
		api.GET("/spans", traceHandler.ListSpans)
		api.GET("/spans/:spanId", traceHandler.GetSpan)
		api.PUT("/spans/:spanId", traceHandler.UpdateSpan)
		api.DELETE("/spans/:spanId", traceHandler.DeleteSpan)
		api.POST("/spans/:spanId/finish", traceHandler.FinishSpan)
		api.GET("/spans/:spanId/events", traceHandler.GetSpanEvents)
		api.POST("/spans/batch", traceHandler.BatchCreateSpans)
		api.PUT("/spans/batch", traceHandler.BatchUpdateSpans)

		// 事件相关
		api.POST("/events", traceHandler.CreateSpanEvent)

		// 分析相关
		api.GET("/analytics/statistics", analyticsHandler.GetStatistics)
		api.GET("/analytics/services", analyticsHandler.GetServiceStatistics)
		api.GET("/analytics/operations", analyticsHandler.GetOperationStatistics)
		api.GET("/analytics/topology", analyticsHandler.GetServiceTopology)
		api.GET("/analytics/timeseries", analyticsHandler.GetTimeSeries)
		api.GET("/analytics/comprehensive", analyticsHandler.GetComprehensiveStatistics)
	}

	// SDK快速接入路由（简化版）
	sdk := r.Group("/sdk")
	{
		// 简化的接口，便于SDK调用
		sdk.POST("/trace/start", traceHandler.CreateTrace)
		sdk.POST("/trace/:traceId/finish", traceHandler.FinishTrace)
		sdk.POST("/span/start", traceHandler.CreateSpan)
		sdk.POST("/span/:spanId/finish", traceHandler.FinishSpan)
		sdk.POST("/span/:spanId/event", traceHandler.CreateSpanEvent)
	}

	// 查询路由（可选认证）
	query := r.Group("/query")
	{
		// 只读查询接口，可以不需要强制认证
		query.GET("/traces", traceHandler.ListTraces)
		query.GET("/traces/:traceId", traceHandler.GetTrace)
		query.GET("/spans", traceHandler.ListSpans)
		query.GET("/spans/:spanId", traceHandler.GetSpan)
		query.GET("/analytics/statistics", analyticsHandler.GetStatistics)
		query.GET("/analytics/services", analyticsHandler.GetServiceStatistics)
		query.GET("/analytics/topology", analyticsHandler.GetServiceTopology)
		query.GET("/analytics/timeseries", analyticsHandler.GetTimeSeries)
		query.GET("/analytics/comprehensive", analyticsHandler.GetComprehensiveStatistics)
	}

	// 健康检查
	r.GET("/health", healthHandler.Health)
	r.GET("/metrics", healthHandler.GetMetrics)

	return r
}
