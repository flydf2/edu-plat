package sdk

import (
	"context"
	"sync"

	"github.com/edt-platform/service-edt-plat/services/trace-service/pkg/utils"
)

// Trace 追踪
type Trace struct {
	TraceID       string                 `json:"traceId"`
	RootSpanID    string                 `json:"rootSpanId"`
	ServiceName   string                 `json:"serviceName"`
	OperationName string                 `json:"operationName"`
	StartTime     int64                  `json:"startTime"`
	EndTime       int64                  `json:"endTime"`
	Tags          map[string]interface{} `json:"tags"`

	client   *TraceClient
	spans    map[string]*Span
	mu       sync.RWMutex
	sampled  bool
	finished bool
}

// NewNoOpTrace 创建无操作追踪（未采样）
func NewNoOpTrace(traceID string) *Trace {
	return &Trace{
		TraceID: traceID,
		sampled: false,
		Tags:    make(map[string]interface{}),
		spans:   make(map[string]*Span),
	}
}

// GetTraceID 获取追踪ID
func (t *Trace) GetTraceID() string {
	return t.TraceID
}

// GetRootSpanID 获取根跨度ID
func (t *Trace) GetRootSpanID() string {
	return t.RootSpanID
}

// SetTag 设置标签
func (t *Trace) SetTag(key string, value interface{}) *Trace {
	if !t.sampled {
		return t
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.Tags == nil {
		t.Tags = make(map[string]interface{})
	}
	t.Tags[key] = value
	return t
}

// SetTags 设置多个标签
func (t *Trace) SetTags(tags map[string]interface{}) *Trace {
	if !t.sampled {
		return t
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.Tags == nil {
		t.Tags = make(map[string]interface{})
	}
	for k, v := range tags {
		t.Tags[k] = v
	}
	return t
}

// GetTag 获取标签
func (t *Trace) GetTag(key string) (interface{}, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if t.Tags == nil {
		return nil, false
	}
	val, exists := t.Tags[key]
	return val, exists
}

// StartSpan 开始新的跨度
func (t *Trace) StartSpan(operationName string) *Span {
	if !t.sampled {
		return NewNoOpSpan(utils.GenerateSpanID(), t.TraceID)
	}

	span := t.client.StartSpan(t.TraceID, t.RootSpanID, operationName)
	span.trace = t

	// 确保子跨度继承追踪的采样状态
	if span != nil && !span.sampled {
		span.sampled = true
	}

	t.mu.Lock()
	t.spans[span.SpanID] = span
	t.mu.Unlock()

	return span
}

// StartChildSpan 从指定父跨度开始新的子跨度
func (t *Trace) StartChildSpan(parentSpanID, operationName string) *Span {
	if !t.sampled {
		return NewNoOpSpan(utils.GenerateSpanID(), t.TraceID)
	}

	span := t.client.StartSpan(t.TraceID, parentSpanID, operationName)
	span.trace = t

	// 确保子跨度继承追踪的采样状态
	if span != nil && !span.sampled {
		span.sampled = true
	}

	t.mu.Lock()
	t.spans[span.SpanID] = span
	t.mu.Unlock()

	return span
}

// GetSpan 获取指定跨度
func (t *Trace) GetSpan(spanID string) *Span {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.spans[spanID]
}

// GetActiveSpans 获取所有活跃跨度
func (t *Trace) GetActiveSpans() []*Span {
	t.mu.RLock()
	defer t.mu.RUnlock()

	spans := make([]*Span, 0, len(t.spans))
	for _, span := range t.spans {
		if !span.finished {
			spans = append(spans, span)
		}
	}
	return spans
}

// AddEvent 添加事件
func (t *Trace) AddEvent(eventName string, data map[string]interface{}) *Trace {
	if !t.sampled {
		return t
	}

	// 添加到根跨度
	if rootSpan := t.GetSpan(t.RootSpanID); rootSpan != nil {
		rootSpan.AddEvent(eventName, data)
	}
	return t
}

// SetError 设置错误
func (t *Trace) SetError(err error) *Trace {
	if !t.sampled || err == nil {
		return t
	}

	t.SetTag("error", true)
	t.SetTag("error.message", err.Error())

	// 设置根跨度错误
	if rootSpan := t.GetSpan(t.RootSpanID); rootSpan != nil {
		rootSpan.SetError(err)
	}

	return t
}

// Finish 完成追踪
func (t *Trace) Finish() {
	if !t.sampled || t.finished {
		return
	}

	t.mu.Lock()
	t.finished = true
	t.EndTime = utils.GetCurrentTimestamp()
	t.mu.Unlock()

	// 完成所有未完成的跨度
	for _, span := range t.spans {
		if !span.finished {
			span.Finish()
		}
	}

	// 发送完成请求
	status := "success"
	errorMessage := ""
	if errorTag, exists := t.GetTag("error"); exists && errorTag == true {
		status = "error"
		if errMsg, exists := t.GetTag("error.message"); exists {
			if msg, ok := errMsg.(string); ok {
				errorMessage = msg
			}
		}
	}

	if t.client != nil {
		t.client.finishTrace(t, status, errorMessage)
	}
}

// FinishWithError 以错误状态完成追踪
func (t *Trace) FinishWithError(err error) {
	if err != nil {
		t.SetError(err)
	}
	t.Finish()
}

// Context 返回带有追踪信息的上下文
func (t *Trace) Context(ctx context.Context) context.Context {
	return context.WithValue(ctx, traceContextKey, t)
}

// 上下文键
type contextKey string

const traceContextKey contextKey = "trace"

// FromContext 从上下文中获取追踪
func FromContext(ctx context.Context) (*Trace, bool) {
	trace, ok := ctx.Value(traceContextKey).(*Trace)
	return trace, ok
}

// GetOrCreateTrace 从上下文获取或创建新的追踪
func GetOrCreateTrace(ctx context.Context, client *TraceClient, operationName string) (*Trace, context.Context) {
	if trace, ok := FromContext(ctx); ok {
		return trace, ctx
	}

	trace := client.StartTrace(operationName)
	return trace, trace.Context(ctx)
}
