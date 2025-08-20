# 链路追踪服务 - 快速上手指南

## 概述

链路追踪服务为整个微服务架构提供分布式请求追踪功能，帮助监控和诊断跨服务的请求流向。

## 服务信息

- **服务名称**: trace-service
- **HTTP端口**: 8090
- **数据库**: trace_service
- **Redis DB**: 5

## 1. 服务启动

### 配置文件
```yaml
# configs/config.yaml
app:
  name: "trace-service"
  version: "1.0.0"

server:
  port: "8090"

database:
  host: "localhost"
  port: "3306"
  username: "root"
  password: "123456"
  database: "trace_service"

redis:
  host: "localhost"
  port: "6379"
  db: 5
```

### 启动步骤
```bash
# 1. 运行数据库迁移
go run cmd/migrate/main.go

# 2. 启动HTTP服务
go run cmd/http/main.go
```

## 2. 其他服务快速接入

### 步骤1: 导入SDK
```go
import "github.com/edt-platform/service-edt-plat/services/trace-service/pkg/sdk"
```

### 步骤2: 初始化客户端
```go
// 在main函数中初始化
func main() {
    // 创建追踪客户端
    traceClient := sdk.NewTraceClient(
        "user-service",                    // 服务名
        "http://localhost:8090",           // 追踪服务地址
        nil,                              // 使用默认配置
    )
    defer traceClient.Close()
    
    // 集成到Gin框架
    r := gin.Default()
    r.Use(sdk.GinMiddleware(traceClient))
    
    // 配置HTTP客户端追踪
    http.DefaultClient = &http.Client{
        Transport: sdk.HTTPClientMiddleware(traceClient)(http.DefaultTransport),
    }
    
    r.Run(":8083")
}
```

### 步骤3: 在业务代码中使用
```go
func getUserHandler(c *gin.Context) {
    // 获取当前跨度（自动由中间件创建）
    ctx := c.Request.Context()
    
    // 方法1: 直接从上下文获取跨度
    if span, ok := sdk.SpanFromContext(ctx); ok {
        span.SetTag("user.id", c.Param("id"))
        span.AddEvent("handler_started", map[string]interface{}{
            "route": "/users/:id",
        })
    }
    
    // 方法2: 创建子操作
    span, spanCtx := sdk.StartSpanFromContext(ctx, traceClient, "database_query")
    defer span.Finish()
    
    span.SetTag("query", "SELECT * FROM users WHERE id = ?")
    span.SetTag("db.system", "mysql")
    
    // 执行数据库查询
    user, err := getUserFromDB(spanCtx, c.Param("id"))
    if err != nil {
        span.SetError(err)
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(200, user)
}
```

## 3. 常用集成模式

### 一行代码接入模式
```go
// 最简集成 - 仅添加中间件
r.Use(sdk.GinMiddleware(sdk.NewTraceClient("my-service", "http://localhost:8090", nil)))
```

### 完整配置模式
```go
// 生产环境配置
config := &sdk.Config{
    SamplingRate:  0.01,              // 1%采样率
    BatchSize:     200,               // 批量大小
    BatchTimeout:  time.Second * 5,   // 批量超时
    EnableRetry:   true,              // 启用重试
    JWTToken:      "your-jwt-token",  // 认证令牌
    Debug:         false,             // 关闭调试
}

client := sdk.NewTraceClient("my-service", "http://localhost:8090", config)
```

### 函数包装模式
```go
// 自动追踪任何函数
err := sdk.WrapFunction(ctx, traceClient, "business_logic", func(ctx context.Context) error {
    // 业务逻辑代码
    sdk.SetTagToCurrentSpan(ctx, "operation.type", "calculation")
    sdk.LogToCurrentSpan(ctx, "info", "calculation started", nil)
    
    result := performCalculation()
    
    sdk.AddEventToCurrentSpan(ctx, "calculation_completed", map[string]interface{}{
        "result": result,
    })
    
    return nil
})
```

## 4. 数据查询示例

### 查询追踪记录
```bash
curl "http://localhost:8090/api/v1/traces?serviceName=user-service&page=1&pageSize=20"
```

### 获取追踪详情
```bash
curl "http://localhost:8090/api/v1/traces/{traceId}"
```

### 获取服务统计
```bash
curl "http://localhost:8090/api/v1/analytics/statistics?serviceName=user-service&startTimeFrom=1640995200000000&startTimeTo=1641081600000000"
```

### 获取服务拓扑
```bash
curl "http://localhost:8090/api/v1/analytics/topology?startTimeFrom=1640995200000000&startTimeTo=1641081600000000"
```

## 5. 监控和维护

### 健康检查
```bash
curl http://localhost:8090/health
```

### 监控指标
```bash
curl http://localhost:8090/metrics
```

### 数据清理
```bash
curl -X POST http://localhost:8090/api/v1/admin/cleanup \
  -H "Content-Type: application/json" \
  -d '{
    "beforeTime": 1640995200000000,
    "dryRun": true
  }'
```

## 6. 常见问题

### Q: 如何减少性能影响？
A: 
- 调整采样率（如0.01表示1%采样）
- 使用批量发送
- 启用异步处理

```go
config := &sdk.Config{
    SamplingRate: 0.01,              // 1%采样
    BatchSize:    100,               // 批量处理
    BatchTimeout: time.Second * 5,   // 批量超时
}
```

### Q: 如何在现有项目中集成？
A: 只需要添加一行中间件代码：
```go
r.Use(sdk.GinMiddleware(traceClient))
```

### Q: 如何追踪数据库查询？
A: 在查询前后手动创建跨度：
```go
span, ctx := sdk.StartSpanFromContext(ctx, client, "db_query")
defer span.Finish()
span.SetTag("db.statement", "SELECT * FROM users")
result := db.QueryContext(ctx, "SELECT * FROM users")
```

### Q: 如何处理敏感信息？
A: 避免在标签中记录敏感信息，可以记录哈希值或ID：
```go
span.SetTag("user.id", userID)           // ✅ 好
span.SetTag("password", password)        // ❌ 危险
span.SetTag("email.hash", hashEmail)     // ✅ 安全的替代方案
```

## 7. 下一步

1. **集成到网关**: 在API网关添加追踪中间件
2. **数据库追踪**: 为GORM或其他ORM添加追踪插件  
3. **消息队列**: 为RabbitMQ、Kafka等添加追踪
4. **监控告警**: 基于追踪数据设置监控告警
5. **性能分析**: 使用追踪数据进行性能瓶颈分析

## 8. 技术支持

- **文档**: `/docs` 目录下的详细文档
- **示例**: `pkg/sdk/examples.go` 中的使用示例
- **API文档**: `http://localhost:8090/docs` (服务启动后访问)

开始使用链路追踪，让你的微服务系统更加透明和可观测！
