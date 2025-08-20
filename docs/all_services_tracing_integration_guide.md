# 所有服务分布式追踪集成指南

## 概述

本文档提供了为所有微服务集成分布式追踪功能的完整指南。通过集成trace-service，可以实现跨服务的请求链路追踪，提高系统的可观测性和问题排查能力。

## 集成步骤

### 1. 添加依赖

为每个服务的 `go.mod` 文件添加以下内容：

```go
require (
    github.com/edt-platform/service-edt-plat/services/trace-service v0.0.0-00010101000000-000000000000
    // ... 其他依赖
)

replace github.com/edt-platform/service-edt-plat/services/trace-service => ../trace-service
```

### 2. 创建追踪中间件

为每个服务创建 `internal/middleware/tracing.go` 文件：

```go
package middleware

import (
    "context"
    "time"

    "github.com/edt-platform/service-edt-plat/services/[service-name]/internal/config"
    "github.com/edt-platform/service-edt-plat/services/trace-service/pkg/sdk"
    "github.com/gin-gonic/gin"
)

// TracingMiddleware 链路追踪中间件
type TracingMiddleware struct {
    traceClient *sdk.TraceClient
    config      TracingConfig
}

// TracingConfig 追踪配置
type TracingConfig = config.TracingConfig

// NewTracingMiddleware 创建新的追踪中间件
func NewTracingMiddleware(config TracingConfig) *TracingMiddleware {
    if !config.Enabled {
        return &TracingMiddleware{
            traceClient: nil,
            config:      config,
        }
    }

    // 解析批量超时时间
    batchTimeout, err := time.ParseDuration(config.BatchTimeout)
    if err != nil {
        batchTimeout = 5 * time.Second
    }

    sdkConfig := &sdk.Config{
        BatchSize:     config.BatchSize,
        BatchTimeout:  batchTimeout,
        SamplingRate:  config.SamplingRate,
        EnableRetry:   config.EnableRetry,
        JWTToken:      config.JWTToken,
        Debug:         config.Debug,
    }

    traceClient := sdk.NewTraceClient(config.ServiceName, config.TraceService, sdkConfig)

    return &TracingMiddleware{
        traceClient: traceClient,
        config:      config,
    }
}

// Trace 追踪中间件
func (t *TracingMiddleware) Trace() gin.HandlerFunc {
    return func(c *gin.Context) {
        if t.traceClient == nil {
            c.Next()
            return
        }

        // 从请求头获取traceId（如果存在）
        traceID := c.GetHeader("X-Trace-Id")
        var span *sdk.Span
        var spanCtx context.Context

        if traceID != "" {
            // 如果存在traceId，创建子span
            span = t.traceClient.StartSpan(traceID, "", "[service_name]_request")
            spanCtx = c.Request.Context()
        } else {
            // 创建新的trace和span
            trace := t.traceClient.StartTrace("[service_name]_request")
            span = trace.StartSpan("[service_name]_request")
            spanCtx = c.Request.Context()
        }

        if span != nil {
            defer span.Finish()

            // 设置请求相关的标签
            span.SetTag("http.method", c.Request.Method)
            span.SetTag("http.url", c.Request.URL.String())
            span.SetTag("http.user_agent", c.Request.UserAgent())
            span.SetTag("http.client_ip", c.ClientIP())
            span.SetTag("http.host", c.Request.Host)
            span.SetTag("http.scheme", c.Request.URL.Scheme)
            span.SetTag("http.path", c.Request.URL.Path)
            span.SetTag("http.query", c.Request.URL.RawQuery)
            span.SetTag("http.referer", c.Request.Referer())
            span.SetTag("http.content_length", c.Request.ContentLength)
            span.SetTag("http.content_type", c.Request.Header.Get("Content-Type"))

            // 设置用户相关标签
            if userID := c.GetHeader("X-User-ID"); userID != "" {
                span.SetTag("user.id", userID)
            }
            if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
                span.SetTag("request.id", requestID)
            }
            if authorization := c.GetHeader("Authorization"); authorization != "" {
                if len(authorization) > 10 {
                    span.SetTag("authorization", authorization[:10]+"...")
                } else {
                    span.SetTag("authorization", authorization)
                }
            }

            // 设置服务信息
            span.SetTag("service.name", t.config.ServiceName)
            span.SetTag("service.type", "[service-name]")

            // 添加事件：请求开始
            span.AddEvent("request_started", map[string]interface{}{
                "timestamp": time.Now().UnixNano(),
                "method":    c.Request.Method,
                "path":      c.Request.URL.Path,
                "client_ip": c.ClientIP(),
            })

            // 将span context传递给后续处理器
            c.Request = c.Request.WithContext(spanCtx)
        }

        // 记录请求开始时间
        start := time.Now()

        // 处理请求
        c.Next()

        // 计算请求处理时间
        duration := time.Since(start)

        // 记录响应信息
        if span != nil {
            span.SetTag("http.status_code", c.Writer.Status())
            span.SetTag("http.response_size", c.Writer.Size())
            span.SetTag("http.duration_ms", duration.Milliseconds())

            // 添加事件：请求完成
            span.AddEvent("request_completed", map[string]interface{}{
                "timestamp":     time.Now().UnixNano(),
                "duration":      duration.Milliseconds(),
                "status":        c.Writer.Status(),
                "response_size": c.Writer.Size(),
            })
        }

        // 在响应头中添加traceId
        if span != nil {
            c.Header("X-Trace-Id", span.GetTraceID())
        }
    }
}

// StartSpanFromContext 从context开始新的span
func (t *TracingMiddleware) StartSpanFromContext(ctx context.Context, operationName string) (*sdk.Span, context.Context) {
    if t.traceClient == nil {
        return nil, ctx
    }
    // 从context中获取traceId，如果没有则创建新的
    traceID := ""
    if span := ctx.Value("trace_id"); span != nil {
        if s, ok := span.(*sdk.Span); ok {
            traceID = s.GetTraceID()
        }
    }
    
    if traceID != "" {
        span := t.traceClient.StartSpan(traceID, "", operationName)
        return span, ctx
    }
    
    trace := t.traceClient.StartTrace(operationName)
    span := trace.StartSpan(operationName)
    return span, ctx
}

// StartSpan 开始新的span
func (t *TracingMiddleware) StartSpan(operationName string) (*sdk.Span, context.Context) {
    if t.traceClient == nil {
        return nil, context.Background()
    }
    trace := t.traceClient.StartTrace(operationName)
    span := trace.StartSpan(operationName)
    return span, context.Background()
}

// Close 关闭追踪中间件
func (t *TracingMiddleware) Close() {
    if t.traceClient != nil {
        t.traceClient.Close()
    }
}
```

**注意**: 将 `[service-name]` 替换为实际的服务名称。

### 3. 更新配置结构

为每个服务的 `internal/config/config.go` 文件添加：

```go
// Config 应用配置
type Config struct {
    // ... 现有配置
    Tracing TracingConfig `yaml:"tracing" mapstructure:"tracing"`
}

// TracingConfig 追踪配置
type TracingConfig struct {
    Enabled      bool    `yaml:"enabled" mapstructure:"enabled"`
    ServiceName  string  `yaml:"service_name" mapstructure:"service_name"`
    TraceService string  `yaml:"trace_service" mapstructure:"trace_service"`
    SamplingRate float64 `yaml:"sampling_rate" mapstructure:"sampling_rate"`
    BatchSize    int     `yaml:"batch_size" mapstructure:"batch_size"`
    BatchTimeout string  `yaml:"batch_timeout" mapstructure:"batch_timeout"`
    EnableRetry  bool    `yaml:"enable_retry" mapstructure:"enable_retry"`
    JWTToken     string  `yaml:"jwt_token" mapstructure:"jwt_token"`
    Debug        bool    `yaml:"debug" mapstructure:"debug"`
}
```

### 4. 更新配置文件

为每个服务的 `configs/config.yaml` 文件添加：

```yaml
tracing:
  enabled: true
  service_name: "[service-name]"
  trace_service: "http://localhost:8097"
  sampling_rate: 1.0
  batch_size: 10
  batch_timeout: "5s"
  enable_retry: true
  jwt_token: "your-jwt-token"
  debug: false
```

**注意**: 将 `[service-name]` 替换为实际的服务名称。

### 5. 更新主程序

为每个服务的 `cmd/http/main.go` 文件添加：

```go
import (
    // ... 现有导入
    "github.com/edt-platform/service-edt-plat/services/[service-name]/internal/middleware"
)

func main() {
    // ... 现有代码

    // 初始化追踪中间件
    tracingMiddleware := middleware.NewTracingMiddleware(cfg.Tracing)

    // 设置路由
    router := gin.Default()
    // ... 其他中间件

    // 添加追踪中间件
    if cfg.Tracing.Enabled {
        router.Use(tracingMiddleware.Trace())
    }

    // ... 其他代码
}
```

## 服务列表

以下是需要集成追踪功能的服务列表：

### ✅ 已完成（16个服务）

- **gateway-service** - 网关服务（已完成）
- **user-service** - 用户服务（已完成）
- **course-service** - 课程服务（已完成）
- **auth-service** - 认证服务（已完成）
- **file-service** - 文件服务（已完成）
- **like-service** - 点赞服务（已完成）
- **collect-service** - 收藏服务（已完成）
- **comment-service** - 评论服务（已完成）
- **message-service** - 消息服务（已完成）
- **news-service** - 新闻服务（已完成）
- **notice-service** - 通知服务（已完成）
- **order-service** - 订单服务（已完成）
- **payment-service** - 支付服务（已完成）
- **relation-service** - 关系服务（已完成）
- **reminder-service** - 提醒服务（已完成）
- **task-service** - 任务服务（已完成）

### 🎉 所有服务集成完成！

所有16个微服务都已经成功集成了分布式追踪功能！

## 配置说明

### 追踪配置参数

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `enabled` | bool | false | 是否启用追踪功能 |
| `service_name` | string | "" | 服务名称，用于标识追踪数据来源 |
| `trace_service` | string | "" | trace-service的地址 |
| `sampling_rate` | float64 | 1.0 | 采样率，1.0表示100%采样 |
| `batch_size` | int | 10 | 批量发送的大小 |
| `batch_timeout` | string | "5s" | 批量发送的超时时间 |
| `enable_retry` | bool | true | 是否启用重试机制 |
| `jwt_token` | string | "" | 访问trace-service的JWT令牌 |
| `debug` | bool | false | 是否启用调试模式 |

### 环境变量支持

可以通过环境变量覆盖配置：

```bash
export TRACING_ENABLED=true
export TRACING_SERVICE_NAME="user-service"
export TRACING_TRACE_SERVICE="http://localhost:8097"
export TRACING_SAMPLING_RATE=1.0
```

## 测试验证

### 1. 启动trace-service

```bash
cd services/trace-service
go run cmd/http/main.go
```

### 2. 启动目标服务

```bash
cd services/[service-name]
go run cmd/http/main.go
```

### 3. 发送测试请求

```bash
curl -v -X GET "http://localhost:[port]/api/v1/[endpoint]" \
  -H "Content-Type: application/json"
```

### 4. 验证响应头

检查响应头中是否包含 `X-Trace-Id`：

```
< HTTP/1.1 200 OK
< X-Trace-Id: [trace-id]
< Content-Type: application/json
```

### 5. 查看追踪数据

访问trace-service的API查看追踪数据：

```bash
curl "http://localhost:8097/api/v1/traces"
```

## 故障排除

### 常见问题

1. **依赖解析失败**
   - 检查 `go.mod` 中的 `replace` 指令
   - 确保trace-service路径正确

2. **配置加载失败**
   - 检查YAML语法
   - 确保配置结构体字段标签正确

3. **连接trace-service失败**
   - 检查trace-service是否启动
   - 验证网络连接和端口

4. **追踪数据不显示**
   - 检查采样率配置
   - 验证JWT令牌是否有效

### 调试模式

启用调试模式获取更多信息：

```yaml
tracing:
  debug: true
```

## 性能考虑

1. **采样率**: 生产环境建议使用较低的采样率（如0.1）以减少性能影响
2. **批量发送**: 适当调整批量大小和超时时间
3. **异步处理**: 追踪数据发送是异步的，不会阻塞主请求流程

## 安全考虑

1. **JWT令牌**: 使用强密钥保护JWT令牌
2. **敏感信息**: 避免在追踪数据中记录敏感信息
3. **访问控制**: 限制对trace-service的访问

## 监控和告警

1. **追踪成功率**: 监控追踪数据发送的成功率
2. **延迟影响**: 监控追踪功能对服务性能的影响
3. **存储容量**: 监控trace-service的存储使用情况

## 总结

通过遵循本指南，可以为所有微服务集成分布式追踪功能，实现：

- 完整的请求链路追踪
- 跨服务的性能监控
- 快速的问题定位和排查
- 系统行为的可视化分析

这将显著提高系统的可观测性和运维效率。
