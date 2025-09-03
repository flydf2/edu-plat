package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// TraceStatus 追踪状态枚举
type TraceStatus string

const (
	TraceStatusRunning TraceStatus = "running"
	TraceStatusSuccess TraceStatus = "success"
	TraceStatusError   TraceStatus = "error"
	TraceStatusTimeout TraceStatus = "timeout"
)

// JSON 类型用于存储JSON数据
type JSON map[string]interface{}

// Value 实现driver.Valuer接口
func (j JSON) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan 实现sql.Scanner接口
func (j *JSON) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, j)
}

// Trace 追踪模型
type Trace struct {
	TraceID       string      `gorm:"column:trace_id;type:varchar(32);primaryKey" json:"traceId"`
	RootSpanID    string      `gorm:"column:root_span_id;type:varchar(16);not null;index" json:"rootSpanId"`
	ServiceName   string      `gorm:"column:service_name;type:varchar(100);not null;index:idx_service_time" json:"serviceName"`
	OperationName string      `gorm:"column:operation_name;type:varchar(200);not null" json:"operationName"`
	StartTime     int64       `gorm:"column:start_time;type:bigint;not null;index:idx_service_time" json:"startTime"`
	EndTime       int64       `gorm:"column:end_time;type:bigint;default:0" json:"endTime"`
	Duration      int64       `gorm:"column:duration;type:bigint;default:0;index:idx_duration" json:"duration"`
	Status        TraceStatus `gorm:"column:status;type:enum('running','success','error','timeout');default:'running';index:idx_status_time" json:"status"`
	ErrorMessage  *string     `gorm:"column:error_message;type:text" json:"errorMessage,omitempty"`
	Tags          JSON        `gorm:"column:tags;type:json" json:"tags,omitempty"`
	CreatedAt     time.Time   `gorm:"column:created_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"createdAt"`
	UpdatedAt     time.Time   `gorm:"column:updated_at;type:timestamp;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" json:"updatedAt"`
}

// TableName 返回表名
func (Trace) TableName() string {
	return "trace_service_tracetraces"
}

// Span 跨度模型
type Span struct {
	SpanID        string      `gorm:"column:span_id;type:varchar(16);primaryKey" json:"spanId"`
	TraceID       string      `gorm:"column:trace_id;type:varchar(32);not null;index:idx_trace_id" json:"traceId"`
	ParentSpanID  *string     `gorm:"column:parent_span_id;type:varchar(16);index:idx_parent_span" json:"parentSpanId,omitempty"`
	ServiceName   string      `gorm:"column:service_name;type:varchar(100);not null;index:idx_service_operation" json:"serviceName"`
	OperationName string      `gorm:"column:operation_name;type:varchar(200);not null;index:idx_service_operation" json:"operationName"`
	StartTime     int64       `gorm:"column:start_time;type:bigint;not null;index:idx_start_time" json:"startTime"`
	EndTime       int64       `gorm:"column:end_time;type:bigint;default:0" json:"endTime"`
	Duration      int64       `gorm:"column:duration;type:bigint;default:0" json:"duration"`
	Status        TraceStatus `gorm:"column:status;type:enum('running','success','error','timeout');default:'running'" json:"status"`
	ErrorMessage  *string     `gorm:"column:error_message;type:text" json:"errorMessage,omitempty"`
	Tags          JSON        `gorm:"column:tags;type:json" json:"tags,omitempty"`
	Logs          JSON        `gorm:"column:logs;type:json" json:"logs,omitempty"`
	CreatedAt     time.Time   `gorm:"column:created_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"createdAt"`
	UpdatedAt     time.Time   `gorm:"column:updated_at;type:timestamp;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" json:"updatedAt"`

	// 关联关系
	Trace      Trace       `gorm:"foreignKey:TraceID;references:TraceID" json:"trace,omitempty"`
	ParentSpan *Span       `gorm:"foreignKey:ParentSpanID;references:SpanID" json:"parentSpan,omitempty"`
	ChildSpans []Span      `gorm:"foreignKey:ParentSpanID;references:SpanID" json:"childSpans,omitempty"`
	Events     []SpanEvent `gorm:"foreignKey:SpanID;references:SpanID" json:"events,omitempty"`
}

// TableName 返回表名
func (Span) TableName() string {
	return "trace_service_spans"
}

// SpanEvent 跨度事件模型
type SpanEvent struct {
	ID        int64     `gorm:"column:id;type:bigint;primaryKey;autoIncrement" json:"id"`
	SpanID    string    `gorm:"column:span_id;type:varchar(16);not null;index:idx_span_time" json:"spanId"`
	TraceID   string    `gorm:"column:trace_id;type:varchar(32);not null;index:idx_trace_time" json:"traceId"`
	EventTime int64     `gorm:"column:event_time;type:bigint;not null;index:idx_span_time,idx_trace_time" json:"eventTime"`
	EventName string    `gorm:"column:event_name;type:varchar(200);not null" json:"eventName"`
	EventData JSON      `gorm:"column:event_data;type:json" json:"eventData,omitempty"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamp;default:CURRENT_TIMESTAMP" json:"createdAt"`

	// 关联关系
	Span  Span  `gorm:"foreignKey:SpanID;references:SpanID" json:"span,omitempty"`
	Trace Trace `gorm:"foreignKey:TraceID;references:TraceID" json:"trace,omitempty"`
}

// TableName 返回表名
func (SpanEvent) TableName() string {
	return "trace_service_span_events"
}

// 常用查询结构体

// TraceQuery 追踪查询参数
type TraceQuery struct {
	TraceID       string      `json:"traceId,omitempty"`
	ServiceName   string      `json:"serviceName,omitempty"`
	OperationName string      `json:"operationName,omitempty"`
	Status        TraceStatus `json:"status,omitempty"`
	StartTimeFrom int64       `json:"startTimeFrom,omitempty"`
	StartTimeTo   int64       `json:"startTimeTo,omitempty"`
	DurationFrom  int64       `json:"durationFrom,omitempty"`
	DurationTo    int64       `json:"durationTo,omitempty"`
	Tags          JSON        `json:"tags,omitempty"`
	Page          int         `json:"page,omitempty"`
	PageSize      int         `json:"pageSize,omitempty"`
	SortBy        string      `json:"sortBy,omitempty"`
	SortOrder     string      `json:"sortOrder,omitempty"`
}

// SpanQuery 跨度查询参数
type SpanQuery struct {
	TraceID       string      `json:"traceId,omitempty"`
	SpanID        string      `json:"spanId,omitempty"`
	ParentSpanID  string      `json:"parentSpanId,omitempty"`
	ServiceName   string      `json:"serviceName,omitempty"`
	OperationName string      `json:"operationName,omitempty"`
	Status        TraceStatus `json:"status,omitempty"`
	StartTimeFrom int64       `json:"startTimeFrom,omitempty"`
	StartTimeTo   int64       `json:"startTimeTo,omitempty"`
	Page          int         `json:"page,omitempty"`
	PageSize      int         `json:"pageSize,omitempty"`
}

// TraceStatistics 追踪统计信息
type TraceStatistics struct {
	TotalTraces     int64   `json:"totalTraces"`
	SuccessTraces   int64   `json:"successTraces"`
	ErrorTraces     int64   `json:"errorTraces"`
	SuccessRate     float64 `json:"successRate"`
	AverageDuration int64   `json:"averageDuration"`
	P95Duration     int64   `json:"p95Duration"`
	P99Duration     int64   `json:"p99Duration"`
}

// ServiceStatistics 服务统计信息
type ServiceStatistics struct {
	ServiceName     string  `json:"serviceName"`
	TotalSpans      int64   `json:"totalSpans"`
	SuccessSpans    int64   `json:"successSpans"`
	ErrorSpans      int64   `json:"errorSpans"`
	SuccessRate     float64 `json:"successRate"`
	AverageDuration int64   `json:"averageDuration"`
	P95Duration     int64   `json:"p95Duration"`
	P99Duration     int64   `json:"p99Duration"`
}
