package response

import (
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/model"
)

// TraceResponse 追踪响应
type TraceResponse struct {
	TraceID       string                 `json:"traceId"`
	RootSpanID    string                 `json:"rootSpanId"`
	ServiceName   string                 `json:"serviceName"`
	OperationName string                 `json:"operationName"`
	StartTime     int64                  `json:"startTime"`
	EndTime       int64                  `json:"endTime"`
	Duration      int64                  `json:"duration"`
	Status        model.TraceStatus      `json:"status"`
	ErrorMessage  *string                `json:"errorMessage,omitempty"`
	Tags          map[string]interface{} `json:"tags,omitempty"`
	CreatedAt     int64                  `json:"createdAt"`
	UpdatedAt     int64                  `json:"updatedAt"`
}

// SpanResponse 跨度响应
type SpanResponse struct {
	SpanID        string                 `json:"spanId"`
	TraceID       string                 `json:"traceId"`
	ParentSpanID  *string                `json:"parentSpanId,omitempty"`
	ServiceName   string                 `json:"serviceName"`
	OperationName string                 `json:"operationName"`
	StartTime     int64                  `json:"startTime"`
	EndTime       int64                  `json:"endTime"`
	Duration      int64                  `json:"duration"`
	Status        model.TraceStatus      `json:"status"`
	ErrorMessage  *string                `json:"errorMessage,omitempty"`
	Tags          map[string]interface{} `json:"tags,omitempty"`
	Logs          map[string]interface{} `json:"logs,omitempty"`
	CreatedAt     int64                  `json:"createdAt"`
	UpdatedAt     int64                  `json:"updatedAt"`
}

// SpanEventResponse 跨度事件响应
type SpanEventResponse struct {
	ID        int64                  `json:"id"`
	SpanID    string                 `json:"spanId"`
	TraceID   string                 `json:"traceId"`
	EventTime int64                  `json:"eventTime"`
	EventName string                 `json:"eventName"`
	EventData map[string]interface{} `json:"eventData,omitempty"`
	CreatedAt int64                  `json:"createdAt"`
}

// TraceDetailResponse 追踪详细信息响应
type TraceDetailResponse struct {
	Trace *TraceResponse `json:"trace"`
	Spans []SpanResponse `json:"spans"`
	Tree  *SpanTreeNode  `json:"tree"`
}

// SpanTreeNode 跨度树节点
type SpanTreeNode struct {
	Span     *SpanResponse   `json:"span"`
	Children []*SpanTreeNode `json:"children,omitempty"`
}

// SpanDetailResponse 跨度详细信息响应
type SpanDetailResponse struct {
	Span     *SpanResponse       `json:"span"`
	Events   []SpanEventResponse `json:"events"`
	Parent   *SpanResponse       `json:"parent,omitempty"`
	Children []SpanResponse      `json:"children,omitempty"`
}

// StatisticsResponse 统计信息响应
type StatisticsResponse struct {
	TotalTraces     int64   `json:"totalTraces"`
	SuccessTraces   int64   `json:"successTraces"`
	ErrorTraces     int64   `json:"errorTraces"`
	TimeoutTraces   int64   `json:"timeoutTraces"`
	SuccessRate     float64 `json:"successRate"`
	ErrorRate       float64 `json:"errorRate"`
	AverageDuration int64   `json:"averageDuration"`
	P50Duration     int64   `json:"p50Duration"`
	P95Duration     int64   `json:"p95Duration"`
	P99Duration     int64   `json:"p99Duration"`
}

// ServiceStatisticsResponse 服务统计信息响应
type ServiceStatisticsResponse struct {
	ServiceName     string  `json:"serviceName"`
	TotalSpans      int64   `json:"totalSpans"`
	SuccessSpans    int64   `json:"successSpans"`
	ErrorSpans      int64   `json:"errorSpans"`
	TimeoutSpans    int64   `json:"timeoutSpans"`
	SuccessRate     float64 `json:"successRate"`
	ErrorRate       float64 `json:"errorRate"`
	AverageDuration int64   `json:"averageDuration"`
	P50Duration     int64   `json:"p50Duration"`
	P95Duration     int64   `json:"p95Duration"`
	P99Duration     int64   `json:"p99Duration"`
}

// OperationStatisticsResponse 操作统计信息响应
type OperationStatisticsResponse struct {
	ServiceName     string  `json:"serviceName"`
	OperationName   string  `json:"operationName"`
	TotalSpans      int64   `json:"totalSpans"`
	SuccessSpans    int64   `json:"successSpans"`
	ErrorSpans      int64   `json:"errorSpans"`
	TimeoutSpans    int64   `json:"timeoutSpans"`
	SuccessRate     float64 `json:"successRate"`
	ErrorRate       float64 `json:"errorRate"`
	AverageDuration int64   `json:"averageDuration"`
	P50Duration     int64   `json:"p50Duration"`
	P95Duration     int64   `json:"p95Duration"`
	P99Duration     int64   `json:"p99Duration"`
}

// TimeSeriesPoint 时序数据点
type TimeSeriesPoint struct {
	Timestamp int64   `json:"timestamp"`
	Value     float64 `json:"value"`
}

// TimeSeriesResponse 时序数据响应
type TimeSeriesResponse struct {
	MetricName string            `json:"metricName"`
	Points     []TimeSeriesPoint `json:"points"`
}

// ServiceDependencyResponse 服务依赖关系响应
type ServiceDependencyResponse struct {
	Source      string  `json:"source"`
	Target      string  `json:"target"`
	CallCount   int64   `json:"callCount"`
	ErrorCount  int64   `json:"errorCount"`
	SuccessRate float64 `json:"successRate"`
	AvgDuration int64   `json:"avgDuration"`
}

// ServiceTopologyResponse 服务拓扑响应
type ServiceTopologyResponse struct {
	Services     []string                    `json:"services"`
	Dependencies []ServiceDependencyResponse `json:"dependencies"`
}

// HealthResponse 健康检查响应
type HealthResponse struct {
	Status    string `json:"status"`
	Version   string `json:"version"`
	Timestamp int64  `json:"timestamp"`
	Database  string `json:"database"`
	Redis     string `json:"redis"`
}

// CleanupResponse 清理响应
type CleanupResponse struct {
	DeletedTraces int64 `json:"deletedTraces"`
	DeletedSpans  int64 `json:"deletedSpans"`
	DeletedEvents int64 `json:"deletedEvents"`
	DryRun        bool  `json:"dryRun"`
}

// TraceListResponse 追踪列表响应（支持分页）
type TraceListResponse struct {
	Traces   []TraceResponse `json:"traces"`
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
	HasNext  bool            `json:"hasNext"`
	HasPrev  bool            `json:"hasPrev"`
}

// SpanListResponse 跨度列表响应（支持分页）
type SpanListResponse struct {
	Spans    []SpanResponse `json:"spans"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
	HasNext  bool           `json:"hasNext"`
	HasPrev  bool           `json:"hasPrev"`
}
