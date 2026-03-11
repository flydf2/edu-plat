// Package sdk 提供链路追踪SDK，让其他服务可以快速接入追踪功能
//
// 这个SDK提供了以下功能：
// - 分布式链路追踪
// - 自动上下文传播
// - 多种中间件支持
// - 采样控制
// - 批量数据发送
// - 错误处理和重试
//
// 基础使用方法：
//
//	// 1. 创建客户端
//	client := sdk.NewTraceClient("my-service", "http://trace-service:8090", nil)
//	defer client.Close()
//
//	// 2. 开始追踪
//	trace := client.StartTrace("myOperation")
//	defer trace.Finish()
//
//	// 3. 设置标签和事件
//	trace.SetTag("user.id", "12345")
//	trace.AddEvent("important_event", map[string]interface{}{"key": "value"})
//
// 中间件集成：
//
//	// Gin框架
//	r := gin.Default()
//	r.Use(sdk.GinMiddleware(client))
//
//	// HTTP客户端
//	httpClient := &http.Client{
//		Transport: sdk.HTTPClientMiddleware(client)(http.DefaultTransport),
//	}
//
// 上下文使用：
//
//	// 从上下文开始跨度
//	span, ctx := sdk.StartSpanFromContext(ctx, client, "operation")
//	defer span.Finish()
//
//	// 函数包装
//	err := sdk.WrapFunction(ctx, client, "business_logic", func(ctx context.Context) error {
//		// 业务逻辑
//		return nil
//	})
package sdk

import (
	"context"
	"fmt"
	"time"
)

// 版本信息
const (
	Version = "1.0.0"
	Name    = "trace-sdk"
)

// 全局配置选项
var (
	DefaultTimeout      = time.Second * 30
	DefaultBatchSize    = 100
	DefaultSamplingRate = 1.0
)

// TraceManager 追踪管理器，提供全局追踪功能
type TraceManager struct {
	client *TraceClient
	config *Config
}

// NewTraceManager 创建追踪管理器
func NewTraceManager(serviceName, baseURL string, config *Config) *TraceManager {
	return &TraceManager{
		client: NewTraceClient(serviceName, baseURL, config),
		config: config,
	}
}

// StartTrace 开始追踪
func (tm *TraceManager) StartTrace(operationName string) *Trace {
	return tm.client.StartTrace(operationName)
}

// StartSpan 开始跨度
func (tm *TraceManager) StartSpan(traceID, parentSpanID, operationName string) *Span {
	return tm.client.StartSpan(traceID, parentSpanID, operationName)
}

// GinMiddleware 返回Gin中间件
func (tm *TraceManager) GinMiddleware() func(interface{}) {
	return func(interface{}) {
		// 实际的Gin中间件实现
		// 这里只是占位符，实际使用时需要类型断言
	}
}

// Close 关闭管理器
func (tm *TraceManager) Close() error {
	return tm.client.Close()
}

// 便利函数

// Quick 快速开始追踪（用于简单场景）
func Quick(serviceName, operationName string) *Trace {
	client := NewTraceClient(serviceName, "http://localhost:8090", DefaultConfig())
	return client.StartTrace(operationName)
}

// QuickSpan 快速创建跨度
func QuickSpan(ctx context.Context, operationName string) (*Span, context.Context) {
	// 尝试从上下文获取客户端信息
	// 这里需要实际的实现逻辑
	client := NewTraceClient("unknown-service", "http://localhost:8090", DefaultConfig())
	return StartSpanFromContext(ctx, client, operationName)
}

// 工具函数

// IsValidTraceID 验证追踪ID格式
func IsValidTraceID(traceID string) bool {
	return len(traceID) == 32
}

// IsValidSpanID 验证跨度ID格式
func IsValidSpanID(spanID string) bool {
	return len(spanID) == 16
}

// FormatDuration 格式化持续时间
func FormatDuration(duration time.Duration) string {
	if duration < time.Microsecond {
		return fmt.Sprintf("%.0fns", float64(duration.Nanoseconds()))
	} else if duration < time.Millisecond {
		return fmt.Sprintf("%.0fμs", float64(duration.Nanoseconds())/1000)
	} else if duration < time.Second {
		return fmt.Sprintf("%.2fms", float64(duration.Nanoseconds())/1000000)
	} else {
		return fmt.Sprintf("%.2fs", duration.Seconds())
	}
}

// 常用标签键
const (
	TagServiceName    = "service.name"
	TagServiceVersion = "service.version"
	TagSpanKind       = "span.kind"
	TagComponent      = "component"
	TagError          = "error"
	TagErrorMessage   = "error.message"
	TagHTTPMethod     = "http.method"
	TagHTTPURL        = "http.url"
	TagHTTPStatusCode = "http.status_code"
	TagDBSystem       = "db.system"
	TagDBOperation    = "db.operation"
	TagDBStatement    = "db.statement"
	TagRPCSystem      = "rpc.system"
	TagRPCMethod      = "rpc.method"
	TagRPCService     = "rpc.service"
	TagUserID         = "user.id"
	TagSessionID      = "session.id"
)

// 常用跨度类型
const (
	SpanKindClient   = "client"
	SpanKindServer   = "server"
	SpanKindInternal = "internal"
	SpanKindProducer = "producer"
	SpanKindConsumer = "consumer"
)

// 常用组件名
const (
	ComponentHTTPClient = "http-client"
	ComponentHTTPServer = "http-server"
	ComponentGRPC       = "grpc"
	ComponentMySQL      = "mysql"
	ComponentRedis      = "redis"
	ComponentMongoDB    = "mongodb"
	ComponentKafka      = "kafka"
	ComponentRabbitMQ   = "rabbitmq"
)

// 错误类型
var (
	ErrClientNotInitialized = fmt.Errorf("trace client not initialized")
	ErrInvalidTraceID       = fmt.Errorf("invalid trace ID format")
	ErrInvalidSpanID        = fmt.Errorf("invalid span ID format")
	ErrSpanAlreadyFinished  = fmt.Errorf("span already finished")
	ErrTraceAlreadyFinished = fmt.Errorf("trace already finished")
)

// 配置预设
func ProductionConfig() *Config {
	return &Config{
		BatchSize:     200,
		BatchTimeout:  time.Second * 5,
		FlushInterval: time.Second * 30,
		SamplingRate:  0.01, // 1%采样
		EnableRetry:   true,
		MaxRetries:    3,
		RetryInterval: time.Second * 2,
		Debug:         false,
		Timeout:       time.Second * 10,
	}
}

func DevelopmentConfig() *Config {
	return &Config{
		BatchSize:     10,
		BatchTimeout:  time.Second * 1,
		FlushInterval: time.Second * 5,
		SamplingRate:  1.0, // 100%采样
		EnableRetry:   false,
		Debug:         true,
		Timeout:       time.Second * 30,
	}
}

func TestConfig() *Config {
	return &Config{
		BatchSize:     1,
		BatchTimeout:  time.Millisecond * 100,
		FlushInterval: time.Second * 1,
		SamplingRate:  1.0,
		EnableRetry:   false,
		Debug:         true,
		Timeout:       time.Second * 5,
	}
}

// 健康检查
func HealthCheck(baseURL string) error {
	// 实现健康检查逻辑
	// 这里只是占位符
	return nil
}

// 获取版本信息
func GetVersion() string {
	return fmt.Sprintf("%s v%s", Name, Version)
}

// 设置全局默认值
func SetGlobalDefaults(timeout time.Duration, batchSize int, samplingRate float64) {
	DefaultTimeout = timeout
	DefaultBatchSize = batchSize
	DefaultSamplingRate = samplingRate
}
