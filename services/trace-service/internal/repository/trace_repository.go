package repository

import (
	"context"
	"time"

	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/model"
)

// TraceRepository 追踪仓库接口
type TraceRepository interface {
	// Trace 相关操作
	CreateTrace(ctx context.Context, trace *model.Trace) error
	GetTraceByID(ctx context.Context, traceID string) (*model.Trace, error)
	UpdateTrace(ctx context.Context, traceID string, updates map[string]interface{}) error
	DeleteTrace(ctx context.Context, traceID string) error
	ListTraces(ctx context.Context, query *model.TraceQuery) ([]model.Trace, int64, error)

	// Span 相关操作
	CreateSpan(ctx context.Context, span *model.Span) error
	GetSpanByID(ctx context.Context, spanID string) (*model.Span, error)
	UpdateSpan(ctx context.Context, spanID string, updates map[string]interface{}) error
	DeleteSpan(ctx context.Context, spanID string) error
	ListSpans(ctx context.Context, query *model.SpanQuery) ([]model.Span, int64, error)
	GetSpansByTraceID(ctx context.Context, traceID string) ([]model.Span, error)
	GetChildSpans(ctx context.Context, parentSpanID string) ([]model.Span, error)

	// SpanEvent 相关操作
	CreateSpanEvent(ctx context.Context, event *model.SpanEvent) error
	GetSpanEvents(ctx context.Context, spanID string) ([]model.SpanEvent, error)
	DeleteSpanEvents(ctx context.Context, spanID string) error

	// 批量操作
	BatchCreateSpans(ctx context.Context, spans []model.Span) error
	BatchUpdateSpans(ctx context.Context, updates map[string]map[string]interface{}) error
	BatchCreateSpanEvents(ctx context.Context, events []model.SpanEvent) error

	// 统计查询
	GetTraceStatistics(ctx context.Context, serviceName string, startTime, endTime int64) (*model.TraceStatistics, error)
	GetServiceStatistics(ctx context.Context, startTime, endTime int64) ([]model.ServiceStatistics, error)
	GetOperationStatistics(ctx context.Context, serviceName string, startTime, endTime int64) ([]model.ServiceStatistics, error)

	// 依赖关系分析
	GetServiceDependencies(ctx context.Context, startTime, endTime int64) ([]ServiceDependency, error)
	GetServiceTopology(ctx context.Context, startTime, endTime int64) (*ServiceTopology, error)

	// 时序数据
	GetMetricTimeSeries(ctx context.Context, metric string, serviceName string, startTime, endTime int64, interval time.Duration) ([]TimeSeriesPoint, error)

	// 数据维护
	CleanupOldData(ctx context.Context, beforeTime int64, dryRun bool) (*CleanupResult, error)
	OptimizeDatabase(ctx context.Context) error
}

// ServiceDependency 服务依赖关系
type ServiceDependency struct {
	SourceService string  `json:"sourceService"`
	TargetService string  `json:"targetService"`
	CallCount     int64   `json:"callCount"`
	ErrorCount    int64   `json:"errorCount"`
	SuccessRate   float64 `json:"successRate"`
	AvgDuration   int64   `json:"avgDuration"`
}

// ServiceTopology 服务拓扑
type ServiceTopology struct {
	Services     []string            `json:"services"`
	Dependencies []ServiceDependency `json:"dependencies"`
}

// TimeSeriesPoint 时序数据点
type TimeSeriesPoint struct {
	Timestamp int64   `json:"timestamp"`
	Value     float64 `json:"value"`
}

// CleanupResult 清理结果
type CleanupResult struct {
	DeletedTraces int64 `json:"deletedTraces"`
	DeletedSpans  int64 `json:"deletedSpans"`
	DeletedEvents int64 `json:"deletedEvents"`
}
