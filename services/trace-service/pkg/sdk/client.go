package sdk

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/edt-platform/service-edt-plat/services/trace-service/pkg/utils"
)

// TraceClient 追踪客户端
type TraceClient struct {
	serviceName string
	baseURL     string
	httpClient  *http.Client
	config      *Config
	mu          sync.RWMutex
	activeSpans map[string]*Span
}

// Config 客户端配置
type Config struct {
	// 批量发送相关
	BatchSize     int           `json:"batchSize"`
	BatchTimeout  time.Duration `json:"batchTimeout"`
	FlushInterval time.Duration `json:"flushInterval"`

	// 采样相关
	SamplingRate float64 `json:"samplingRate"`

	// 错误处理
	EnableRetry   bool          `json:"enableRetry"`
	MaxRetries    int           `json:"maxRetries"`
	RetryInterval time.Duration `json:"retryInterval"`

	// 认证相关
	APIKey   string `json:"apiKey"`
	JWTToken string `json:"jwtToken"`

	// 调试相关
	Debug   bool          `json:"debug"`
	Timeout time.Duration `json:"timeout"`
}

// DefaultConfig 默认配置
func DefaultConfig() *Config {
	return &Config{
		BatchSize:     100,
		BatchTimeout:  time.Second * 5,
		FlushInterval: time.Second * 10,
		SamplingRate:  1.0,
		EnableRetry:   true,
		MaxRetries:    3,
		RetryInterval: time.Second * 1,
		Debug:         false,
		Timeout:       time.Second * 30,
	}
}

// NewTraceClient 创建追踪客户端
func NewTraceClient(serviceName, baseURL string, config *Config) *TraceClient {
	if config == nil {
		config = DefaultConfig()
	}

	client := &TraceClient{
		serviceName: serviceName,
		baseURL:     baseURL,
		config:      config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		activeSpans: make(map[string]*Span),
	}

	return client
}

// StartTrace 开始追踪
func (c *TraceClient) StartTrace(operationName string) *Trace {
	traceID := utils.GenerateTraceID()
	rootSpanID := utils.GenerateSpanID()

	// 检查采样率
	if !c.shouldSample() {
		return NewNoOpTrace(traceID)
	}

	trace := &Trace{
		TraceID:       traceID,
		RootSpanID:    rootSpanID,
		ServiceName:   c.serviceName,
		OperationName: operationName,
		StartTime:     utils.GetCurrentTimestamp(),
		client:        c,
		spans:         make(map[string]*Span),
		sampled:       true,
	}

	// 创建根跨度
	rootSpan := &Span{
		SpanID:        rootSpanID,
		TraceID:       traceID,
		ServiceName:   c.serviceName,
		OperationName: operationName,
		StartTime:     trace.StartTime,
		client:        c,
		trace:         trace,
		tags:          make(map[string]interface{}),
		logs:          make(map[string]interface{}),
	}

	trace.spans[rootSpanID] = rootSpan
	c.mu.Lock()
	c.activeSpans[rootSpanID] = rootSpan
	c.mu.Unlock()

	// 异步发送创建请求
	go c.sendCreateTrace(trace)

	return trace
}

// StartSpan 开始跨度
func (c *TraceClient) StartSpan(traceID, parentSpanID, operationName string) *Span {
	spanID := utils.GenerateSpanID()

	// 检查采样率
	if !c.shouldSample() {
		return NewNoOpSpan(spanID, traceID)
	}

	span := &Span{
		SpanID:        spanID,
		TraceID:       traceID,
		ParentSpanID:  parentSpanID,
		ServiceName:   c.serviceName,
		OperationName: operationName,
		StartTime:     utils.GetCurrentTimestamp(),
		client:        c,
		tags:          make(map[string]interface{}),
		logs:          make(map[string]interface{}),
		sampled:       true, // 设置采样状态为true
	}

	c.mu.Lock()
	c.activeSpans[spanID] = span
	c.mu.Unlock()

	// 异步发送创建请求
	go c.sendCreateSpan(span)

	return span
}

// GetActiveSpan 获取活跃跨度
func (c *TraceClient) GetActiveSpan(spanID string) *Span {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.activeSpans[spanID]
}

// shouldSample 检查是否应该采样
func (c *TraceClient) shouldSample() bool {
	return c.config.SamplingRate >= 1.0 ||
		(c.config.SamplingRate > 0 && utils.GenerateSpanID()[0:2] < fmt.Sprintf("%02x", int(c.config.SamplingRate*256)))
}

// sendCreateTrace 发送创建追踪请求
func (c *TraceClient) sendCreateTrace(trace *Trace) {
	// 复制 Tags 以避免并发访问冲突
	var tagsCopy map[string]interface{}
	trace.mu.RLock()
	if trace.Tags != nil {
		tagsCopy = make(map[string]interface{}, len(trace.Tags))
		for k, v := range trace.Tags {
			tagsCopy[k] = v
		}
	}
	trace.mu.RUnlock()

	req := map[string]interface{}{
		"serviceName":   trace.ServiceName,
		"operationName": trace.OperationName,
		"tags":          tagsCopy,
	}

	if err := c.sendRequest("POST", "/sdk/trace/start", req, nil); err != nil && c.config.Debug {
		fmt.Printf("Failed to create trace: %v\n", err)
	}
}

// sendCreateSpan 发送创建跨度请求
func (c *TraceClient) sendCreateSpan(span *Span) {
	// 复制 tags 以避免并发访问冲突
	var tagsCopy map[string]interface{}
	span.mu.RLock()
	if span.tags != nil {
		tagsCopy = make(map[string]interface{}, len(span.tags))
		for k, v := range span.tags {
			tagsCopy[k] = v
		}
	}
	span.mu.RUnlock()

	req := map[string]interface{}{
		"traceId":       span.TraceID,
		"parentSpanId":  span.ParentSpanID,
		"serviceName":   span.ServiceName,
		"operationName": span.OperationName,
		"tags":          tagsCopy,
	}

	if err := c.sendRequest("POST", "/sdk/span/start", req, nil); err != nil && c.config.Debug {
		fmt.Printf("Failed to create span: %v\n", err)
	}
}

// finishTrace 完成追踪
func (c *TraceClient) finishTrace(trace *Trace, status string, errorMessage string) {
	req := map[string]interface{}{
		"status": status,
	}
	if errorMessage != "" {
		req["errorMessage"] = errorMessage
	}

	path := fmt.Sprintf("/sdk/trace/%s/finish", trace.TraceID)
	if err := c.sendRequest("POST", path, req, nil); err != nil && c.config.Debug {
		fmt.Printf("Failed to finish trace: %v\n", err)
	}
}

// finishSpan 完成跨度
func (c *TraceClient) finishSpan(span *Span, status string, errorMessage string) {
	req := map[string]interface{}{
		"status": status,
	}
	if errorMessage != "" {
		req["errorMessage"] = errorMessage
	}

	path := fmt.Sprintf("/sdk/span/%s/finish", span.SpanID)
	if err := c.sendRequest("POST", path, req, nil); err != nil && c.config.Debug {
		fmt.Printf("Failed to finish span: %v\n", err)
	}

	// 从活跃跨度中移除
	c.mu.Lock()
	delete(c.activeSpans, span.SpanID)
	c.mu.Unlock()
}

// addSpanEvent 添加跨度事件
func (c *TraceClient) addSpanEvent(span *Span, eventName string, eventData map[string]interface{}) {
	// 复制 eventData 以避免并发访问冲突
	var eventDataCopy map[string]interface{}
	if eventData != nil {
		eventDataCopy = make(map[string]interface{}, len(eventData))
		for k, v := range eventData {
			eventDataCopy[k] = v
		}
	}

	req := map[string]interface{}{
		"spanId":    span.SpanID,
		"traceId":   span.TraceID,
		"eventName": eventName,
		"eventData": eventDataCopy,
	}

	path := fmt.Sprintf("/sdk/span/%s/event", span.SpanID)
	if err := c.sendRequest("POST", path, req, nil); err != nil && c.config.Debug {
		fmt.Printf("Failed to add span event: %v\n", err)
	}
}

// sendRequest 发送HTTP请求
func (c *TraceClient) sendRequest(method, path string, body interface{}, result interface{}) error {
	var bodyReader *bytes.Reader
	if body != nil {
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(bodyBytes)
	}

	url := c.baseURL + path
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// 添加认证头
	if c.config.JWTToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.JWTToken)
	} else if c.config.APIKey != "" {
		req.Header.Set("X-API-Key", c.config.APIKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("request failed with status: %d", resp.StatusCode)
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// Close 关闭客户端
func (c *TraceClient) Close() error {
	// 等待所有活跃的跨度完成
	c.mu.RLock()
	activeCount := len(c.activeSpans)
	c.mu.RUnlock()

	if activeCount > 0 && c.config.Debug {
		fmt.Printf("Warning: %d active spans when closing client\n", activeCount)
	}

	return nil
}
