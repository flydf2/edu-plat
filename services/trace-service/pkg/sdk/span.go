package sdk

import (
	"context"
	"sync"

	"github.com/edt-platform/service-edt-plat/services/trace-service/pkg/utils"
)

// Span 跨度
type Span struct {
	SpanID        string `json:"spanId"`
	TraceID       string `json:"traceId"`
	ParentSpanID  string `json:"parentSpanId"`
	ServiceName   string `json:"serviceName"`
	OperationName string `json:"operationName"`
	StartTime     int64  `json:"startTime"`
	EndTime       int64  `json:"endTime"`

	client   *TraceClient
	trace    *Trace
	tags     map[string]interface{}
	logs     map[string]interface{}
	mu       sync.RWMutex
	finished bool
	sampled  bool
}

// NewNoOpSpan 创建无操作跨度（未采样）
func NewNoOpSpan(spanID, traceID string) *Span {
	return &Span{
		SpanID:  spanID,
		TraceID: traceID,
		sampled: false,
		tags:    make(map[string]interface{}),
		logs:    make(map[string]interface{}),
	}
}

// GetSpanID 获取跨度ID
func (s *Span) GetSpanID() string {
	return s.SpanID
}

// GetTraceID 获取追踪ID
func (s *Span) GetTraceID() string {
	return s.TraceID
}

// GetParentSpanID 获取父跨度ID
func (s *Span) GetParentSpanID() string {
	return s.ParentSpanID
}

// SetTag 设置标签
func (s *Span) SetTag(key string, value interface{}) *Span {
	if !s.sampled {
		return s
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.tags == nil {
		s.tags = make(map[string]interface{})
	}
	s.tags[key] = value
	return s
}

// SetTags 设置多个标签
func (s *Span) SetTags(tags map[string]interface{}) *Span {
	if !s.sampled {
		return s
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.tags == nil {
		s.tags = make(map[string]interface{})
	}
	for k, v := range tags {
		s.tags[k] = v
	}
	return s
}

// GetTag 获取标签
func (s *Span) GetTag(key string) (interface{}, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.tags == nil {
		return nil, false
	}
	val, exists := s.tags[key]
	return val, exists
}

// LogFields 记录结构化日志
func (s *Span) LogFields(fields map[string]interface{}) *Span {
	if !s.sampled {
		return s
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.logs == nil {
		s.logs = make(map[string]interface{})
	}

	timestamp := utils.GetCurrentTimestamp()
	logEntry := map[string]interface{}{
		"timestamp": timestamp,
		"fields":    fields,
	}

	// 使用时间戳作为键来保持日志顺序
	key := utils.FormatDuration(timestamp)
	s.logs[key] = logEntry

	return s
}

// Log 记录简单日志
func (s *Span) Log(message string) *Span {
	return s.LogFields(map[string]interface{}{
		"message": message,
	})
}

// AddEvent 添加事件
func (s *Span) AddEvent(eventName string, data map[string]interface{}) *Span {
	if !s.sampled {
		return s
	}

	if s.client != nil {
		s.client.addSpanEvent(s, eventName, data)
	}

	// 同时记录到本地日志
	s.LogFields(map[string]interface{}{
		"event": eventName,
		"data":  data,
	})

	return s
}

// SetError 设置错误
func (s *Span) SetError(err error) *Span {
	if !s.sampled || err == nil {
		return s
	}

	s.SetTag("error", true)
	s.SetTag("error.message", err.Error())
	s.SetTag("error.type", "error")

	s.LogFields(map[string]interface{}{
		"level":   "error",
		"error":   err.Error(),
		"message": "Span recorded error",
	})

	return s
}

// SetHTTPStatusCode 设置HTTP状态码
func (s *Span) SetHTTPStatusCode(statusCode int) *Span {
	s.SetTag("http.status_code", statusCode)

	if statusCode >= 400 {
		s.SetTag("error", true)
		if statusCode >= 500 {
			s.SetTag("error.type", "server_error")
		} else {
			s.SetTag("error.type", "client_error")
		}
	}

	return s
}

// SetComponent 设置组件标签
func (s *Span) SetComponent(component string) *Span {
	return s.SetTag("component", component)
}

// SetOperationType 设置操作类型
func (s *Span) SetOperationType(opType string) *Span {
	return s.SetTag("operation.type", opType)
}

// StartChildSpan 开始子跨度
func (s *Span) StartChildSpan(operationName string) *Span {
	if !s.sampled {
		return NewNoOpSpan(utils.GenerateSpanID(), s.TraceID)
	}

	if s.trace != nil {
		span := s.trace.StartChildSpan(s.SpanID, operationName)
		// 确保子跨度继承父跨度的采样状态
		if span != nil && !span.sampled {
			span.sampled = true
		}
		return span
	}

	if s.client != nil {
		span := s.client.StartSpan(s.TraceID, s.SpanID, operationName)
		// 确保子跨度继承父跨度的采样状态
		if span != nil && !span.sampled {
			span.sampled = true
		}
		return span
	}

	return NewNoOpSpan(utils.GenerateSpanID(), s.TraceID)
}

// Finish 完成跨度
func (s *Span) Finish() {
	if !s.sampled || s.finished {
		return
	}

	s.mu.Lock()
	s.finished = true
	s.EndTime = utils.GetCurrentTimestamp()
	s.mu.Unlock()

	// 发送完成请求
	status := "success"
	errorMessage := ""
	if errorTag, exists := s.GetTag("error"); exists && errorTag == true {
		status = "error"
		if errMsg, exists := s.GetTag("error.message"); exists {
			if msg, ok := errMsg.(string); ok {
				errorMessage = msg
			}
		}
	}

	if s.client != nil {
		s.client.finishSpan(s, status, errorMessage)
	}
}

// FinishWithError 以错误状态完成跨度
func (s *Span) FinishWithError(err error) {
	if err != nil {
		s.SetError(err)
	}
	s.Finish()
}

// Context 返回带有跨度信息的上下文
func (s *Span) Context(ctx context.Context) context.Context {
	return context.WithValue(ctx, spanContextKey, s)
}

// 跨度上下文键
const spanContextKey contextKey = "span"

// SpanFromContext 从上下文中获取跨度
func SpanFromContext(ctx context.Context) (*Span, bool) {
	span, ok := ctx.Value(spanContextKey).(*Span)
	return span, ok
}

// StartSpanFromContext 从上下文开始新跨度
func StartSpanFromContext(ctx context.Context, client *TraceClient, operationName string) (*Span, context.Context) {
	// 尝试从现有跨度创建子跨度
	if parentSpan, ok := SpanFromContext(ctx); ok {
		span := parentSpan.StartChildSpan(operationName)
		return span, span.Context(ctx)
	}

	// 尝试从追踪创建跨度
	if trace, ok := FromContext(ctx); ok {
		span := trace.StartSpan(operationName)
		return span, span.Context(ctx)
	}

	// 创建新的追踪和跨度
	trace := client.StartTrace(operationName)
	if trace == nil {
		// 如果追踪创建失败，返回无操作跨度
		noOpSpan := NewNoOpSpan(utils.GenerateSpanID(), utils.GenerateTraceID())
		return noOpSpan, noOpSpan.Context(ctx)
	}

	rootSpan := trace.GetSpan(trace.RootSpanID)
	if rootSpan == nil {
		// 如果根跨度获取失败，返回无操作跨度
		noOpSpan := NewNoOpSpan(utils.GenerateSpanID(), trace.TraceID)
		return noOpSpan, noOpSpan.Context(ctx)
	}

	// 确保根跨度继承追踪的采样状态
	if trace.sampled && !rootSpan.sampled {
		rootSpan.sampled = true
	}

	return rootSpan, rootSpan.Context(ctx)
}

// WrapFunction 包装函数以自动创建跨度
func WrapFunction(ctx context.Context, client *TraceClient, operationName string, fn func(context.Context) error) error {
	span, spanCtx := StartSpanFromContext(ctx, client, operationName)
	defer span.Finish()

	if err := fn(spanCtx); err != nil {
		span.SetError(err)
		return err
	}

	return nil
}

// WrapFunctionWithResult 包装有返回值的函数
func WrapFunctionWithResult[T any](ctx context.Context, client *TraceClient, operationName string, fn func(context.Context) (T, error)) (T, error) {
	span, spanCtx := StartSpanFromContext(ctx, client, operationName)
	defer span.Finish()

	result, err := fn(spanCtx)
	if err != nil {
		span.SetError(err)
	}

	return result, err
}
