package service

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/dto/request"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/model"
)

// TraceService 追踪服务接口
type TraceService interface {
	// Trace 相关操作
	CreateTrace(ctx context.Context, req *request.CreateTraceRequest) (*response.TraceResponse, error)
	GetTrace(ctx context.Context, traceID string) (*response.TraceDetailResponse, error)
	UpdateTrace(ctx context.Context, traceID string, req *request.UpdateTraceRequest) (*response.TraceResponse, error)
	DeleteTrace(ctx context.Context, traceID string) error
	ListTraces(ctx context.Context, req *request.QueryTraceRequest) (*response.PagedResponse, error)

	// Span 相关操作
	CreateSpan(ctx context.Context, req *request.CreateSpanRequest) (*response.SpanResponse, error)
	GetSpan(ctx context.Context, spanID string) (*response.SpanDetailResponse, error)
	UpdateSpan(ctx context.Context, spanID string, req *request.UpdateSpanRequest) (*response.SpanResponse, error)
	DeleteSpan(ctx context.Context, spanID string) error
	ListSpans(ctx context.Context, req *request.QuerySpanRequest) (*response.PagedResponse, error)
	GetSpansByTrace(ctx context.Context, traceID string) ([]response.SpanResponse, error)

	// SpanEvent 相关操作
	CreateSpanEvent(ctx context.Context, req *request.CreateSpanEventRequest) (*response.SpanEventResponse, error)
	GetSpanEvents(ctx context.Context, spanID string) ([]response.SpanEventResponse, error)

	// 批量操作
	BatchCreateSpans(ctx context.Context, req *request.BatchCreateSpansRequest) error
	BatchUpdateSpans(ctx context.Context, req *request.BatchUpdateSpansRequest) error

	// 统计和分析
	GetStatistics(ctx context.Context, req *request.GetStatisticsRequest) (*response.StatisticsResponse, error)
	GetServiceStatistics(ctx context.Context, req *request.GetStatisticsRequest) ([]response.ServiceStatisticsResponse, error)
	GetOperationStatistics(ctx context.Context, req *request.GetStatisticsRequest) ([]response.OperationStatisticsResponse, error)
	GetServiceTopology(ctx context.Context, startTime, endTime int64) (*response.ServiceTopologyResponse, error)
	GetTimeSeries(ctx context.Context, metric, serviceName string, startTime, endTime int64, interval string) ([]response.TimeSeriesResponse, error)

	// 工具方法
	FinishTrace(ctx context.Context, traceID string, status model.TraceStatus, errorMessage string) error
	FinishSpan(ctx context.Context, spanID string, status model.TraceStatus, errorMessage string) error

	// 数据维护
	CleanupData(ctx context.Context, req *request.CleanupDataRequest) (*response.CleanupResponse, error)
	GetHealth(ctx context.Context) (*response.HealthResponse, error)
}

// SpanTreeBuilder 跨度树构建器接口
type SpanTreeBuilder interface {
	BuildSpanTree(spans []model.Span) *response.SpanTreeNode
	FindRootSpans(spans []model.Span) []model.Span
	BuildChildTree(spans []model.Span, parentSpanID string) []*response.SpanTreeNode
}
