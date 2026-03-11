package request

import (
	"github.com/edt-platform/service-edt-plat/services/trace-service/internal/model"
)

// CreateTraceRequest 创建追踪请求
type CreateTraceRequest struct {
	ServiceName   string                 `json:"serviceName" validate:"required,max=100"`
	OperationName string                 `json:"operationName" validate:"required,max=200"`
	Tags          map[string]interface{} `json:"tags,omitempty"`
}

// CreateSpanRequest 创建跨度请求
type CreateSpanRequest struct {
	TraceID       string                 `json:"traceId" validate:"required,len=32"`
	ParentSpanID  string                 `json:"parentSpanId,omitempty" validate:"omitempty,len=16"`
	ServiceName   string                 `json:"serviceName" validate:"required,max=100"`
	OperationName string                 `json:"operationName" validate:"required,max=200"`
	Tags          map[string]interface{} `json:"tags,omitempty"`
}

// UpdateTraceRequest 更新追踪请求
type UpdateTraceRequest struct {
	EndTime      int64                  `json:"endTime,omitempty"`
	Status       model.TraceStatus      `json:"status,omitempty" validate:"omitempty,oneof=running success error timeout"`
	ErrorMessage string                 `json:"errorMessage,omitempty"`
	Tags         map[string]interface{} `json:"tags,omitempty"`
}

// UpdateSpanRequest 更新跨度请求
type UpdateSpanRequest struct {
	EndTime      int64                  `json:"endTime,omitempty"`
	Status       model.TraceStatus      `json:"status,omitempty" validate:"omitempty,oneof=running success error timeout"`
	ErrorMessage string                 `json:"errorMessage,omitempty"`
	Tags         map[string]interface{} `json:"tags,omitempty"`
	Logs         map[string]interface{} `json:"logs,omitempty"`
}

// CreateSpanEventRequest 创建跨度事件请求
type CreateSpanEventRequest struct {
	SpanID    string                 `json:"spanId" validate:"required,len=16"`
	TraceID   string                 `json:"traceId" validate:"required,len=32"`
	EventName string                 `json:"eventName" validate:"required,max=200"`
	EventData map[string]interface{} `json:"eventData,omitempty"`
}

// QueryTraceRequest 查询追踪请求
type QueryTraceRequest struct {
	TraceID       string            `json:"traceId,omitempty" validate:"omitempty,len=32"`
	ServiceName   string            `json:"serviceName,omitempty" validate:"omitempty,max=100"`
	OperationName string            `json:"operationName,omitempty" validate:"omitempty,max=200"`
	Status        model.TraceStatus `json:"status,omitempty" validate:"omitempty,oneof=running success error timeout"`
	StartTimeFrom int64             `json:"startTimeFrom,omitempty"`
	StartTimeTo   int64             `json:"startTimeTo,omitempty"`
	DurationFrom  int64             `json:"durationFrom,omitempty"`
	DurationTo    int64             `json:"durationTo,omitempty"`
	Page          int               `json:"page,omitempty" validate:"omitempty,min=1"`
	PageSize      int               `json:"pageSize,omitempty" validate:"omitempty,min=1,max=1000"`
	SortBy        string            `json:"sortBy,omitempty" validate:"omitempty,oneof=start_time duration created_at"`
	SortOrder     string            `json:"sortOrder,omitempty" validate:"omitempty,oneof=asc desc"`
	Tags          map[string]string `json:"tags,omitempty"`
}

// QuerySpanRequest 查询跨度请求
type QuerySpanRequest struct {
	TraceID       string            `json:"traceId,omitempty" validate:"omitempty,len=32"`
	SpanID        string            `json:"spanId,omitempty" validate:"omitempty,len=16"`
	ParentSpanID  string            `json:"parentSpanId,omitempty" validate:"omitempty,len=16"`
	ServiceName   string            `json:"serviceName,omitempty" validate:"omitempty,max=100"`
	OperationName string            `json:"operationName,omitempty" validate:"omitempty,max=200"`
	Status        model.TraceStatus `json:"status,omitempty" validate:"omitempty,oneof=running success error timeout"`
	StartTimeFrom int64             `json:"startTimeFrom,omitempty"`
	StartTimeTo   int64             `json:"startTimeTo,omitempty"`
	Page          int               `json:"page,omitempty" validate:"omitempty,min=1"`
	PageSize      int               `json:"pageSize,omitempty" validate:"omitempty,min=1,max=1000"`
}

// BatchCreateSpansRequest 批量创建跨度请求
type BatchCreateSpansRequest struct {
	Spans []CreateSpanRequest `json:"spans" validate:"required,min=1,max=100"`
}

// BatchUpdateSpansRequest 批量更新跨度请求
type BatchUpdateSpansRequest struct {
	Updates []struct {
		SpanID string            `json:"spanId" validate:"required,len=16"`
		Data   UpdateSpanRequest `json:"data"`
	} `json:"updates" validate:"required,min=1,max=100"`
}

// GetStatisticsRequest 获取统计信息请求
type GetStatisticsRequest struct {
	ServiceName   string `json:"serviceName,omitempty" validate:"omitempty,max=100"`
	StartTimeFrom int64  `json:"startTimeFrom" validate:"required"`
	StartTimeTo   int64  `json:"startTimeTo" validate:"required"`
	GroupBy       string `json:"groupBy,omitempty" validate:"omitempty,oneof=service hour day"`
}

// CleanupDataRequest 清理数据请求
type CleanupDataRequest struct {
	BeforeTime int64 `json:"beforeTime" validate:"required"`
	DryRun     bool  `json:"dryRun,omitempty"`
}
