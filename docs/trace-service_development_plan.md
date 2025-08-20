# 链路追踪(TraceID)服务开发方案

## 项目概述

开发一个独立的 Go 微服务用于链路追踪，为整个微服务架构提供分布式请求追踪能力，帮助监控和诊断跨服务的请求流向。

## 核心目标

1. **TraceID 生成与传播**：自动生成唯一的追踪 ID，并在服务间传播
2. **Span 管理**：记录服务调用的开始、结束时间及状态
3. **数据存储**：高效存储追踪数据，支持后期查询分析
4. **SDK 提供**：简单易用的 SDK，让其他服务快速接入
5. **查询分析**：强大的数据查询能力，支持复杂的追踪分析

## 技术架构

### 核心技术栈
- **Go 1.23+**：主要开发语言
- **Gin**：HTTP 框架
- **GORM**：ORM 框架
- **MySQL**：主数据库存储
- **Redis**：缓存和临时数据存储
- **gRPC**：服务间高性能通信
- **OpenTelemetry**：标准化追踪协议

### 数据模型设计

#### 1. Trace（追踪）
```sql
CREATE TABLE traces (
    trace_id VARCHAR(32) PRIMARY KEY,
    root_span_id VARCHAR(16) NOT NULL,
    service_name VARCHAR(100) NOT NULL,
    operation_name VARCHAR(200) NOT NULL,
    start_time BIGINT NOT NULL,
    end_time BIGINT DEFAULT 0,
    duration BIGINT DEFAULT 0,
    status ENUM('running', 'success', 'error', 'timeout') DEFAULT 'running',
    error_message TEXT,
    tags JSON,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_service_time (service_name, start_time),
    INDEX idx_status_time (status, start_time),
    INDEX idx_duration (duration)
);
```

#### 2. Span（跨度）
```sql
CREATE TABLE spans (
    span_id VARCHAR(16) PRIMARY KEY,
    trace_id VARCHAR(32) NOT NULL,
    parent_span_id VARCHAR(16),
    service_name VARCHAR(100) NOT NULL,
    operation_name VARCHAR(200) NOT NULL,
    start_time BIGINT NOT NULL,
    end_time BIGINT DEFAULT 0,
    duration BIGINT DEFAULT 0,
    status ENUM('running', 'success', 'error', 'timeout') DEFAULT 'running',
    error_message TEXT,
    tags JSON,
    logs JSON,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (trace_id) REFERENCES traces(trace_id) ON DELETE CASCADE,
    INDEX idx_trace_id (trace_id),
    INDEX idx_parent_span (parent_span_id),
    INDEX idx_service_operation (service_name, operation_name),
    INDEX idx_start_time (start_time)
);
```

#### 3. Span Events（事件日志）
```sql
CREATE TABLE span_events (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    span_id VARCHAR(16) NOT NULL,
    trace_id VARCHAR(32) NOT NULL,
    event_time BIGINT NOT NULL,
    event_name VARCHAR(200) NOT NULL,
    event_data JSON,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (span_id) REFERENCES spans(span_id) ON DELETE CASCADE,
    FOREIGN KEY (trace_id) REFERENCES traces(trace_id) ON DELETE CASCADE,
    INDEX idx_span_time (span_id, event_time),
    INDEX idx_trace_time (trace_id, event_time)
);
```

### 服务架构

```
┌─────────────────┐    HTTP/gRPC    ┌─────────────────┐
│   API Gateway   │ ───────────────→ │ Trace Service   │
│   (8080)        │                 │   (8090)        │
└─────────────────┘                 └─────────────────┘
                                            │
                    ┌───────────────────────┼───────────────────────┐
                    │                       │                       │
                    ▼                       ▼                       ▼
           ┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
           │     MySQL       │    │     Redis       │    │   gRPC Server   │
           │  (Traces/Spans) │    │    (Cache)      │    │  (Service API)  │
           └─────────────────┘    └─────────────────┘    └─────────────────┘
```

## 开发计划

### Phase 1: 基础架构搭建 (完成时间：预计1天)
- [x] 创建标准服务目录结构
- [x] 配置管理和环境设置
- [x] 数据库连接和 Redis 配置
- [x] 基础日志和健康检查

### Phase 2: 数据模型和存储层 (完成时间：预计1天)
- [ ] 设计和创建数据库表结构
- [ ] 实现 GORM 模型
- [ ] 开发 Repository 层
- [ ] 实现数据库迁移

### Phase 3: 核心追踪逻辑 (完成时间：预计2天)
- [ ] TraceID 和 SpanID 生成算法
- [ ] Trace 和 Span 生命周期管理
- [ ] 上下文传播机制
- [ ] 异步数据写入优化

### Phase 4: API 接口开发 (完成时间：预计1天)
- [ ] HTTP REST API
- [ ] gRPC 服务接口
- [ ] 数据查询和聚合 API
- [ ] 管理接口（统计、清理等）

### Phase 5: SDK 开发 (完成时间：预计2天)
- [ ] Go SDK 开发
- [ ] 中间件集成（Gin/Echo）
- [ ] 使用示例和测试
- [ ] 其他服务快速接入工具

### Phase 6: 查询优化和分析 (完成时间：预计1天)
- [ ] 复杂查询接口
- [ ] 数据聚合和统计
- [ ] 性能监控指标
- [ ] 数据导出功能

### Phase 7: 文档和测试 (完成时间：预计1天)
- [ ] API 文档编写
- [ ] SDK 使用指南
- [ ] 单元测试和集成测试
- [ ] 部署和运维文档

## SDK 设计方案

### 1. 基础 SDK 结构
```go
package tracer

type TraceClient struct {
    httpClient *http.Client
    grpcConn   *grpc.ClientConn
    serviceName string
    config     *Config
}

type Span struct {
    TraceID   string
    SpanID    string
    ParentID  string
    Operation string
    StartTime time.Time
    Tags      map[string]interface{}
    client    *TraceClient
}
```

### 2. 中间件设计
```go
// Gin 中间件
func GinTraceMiddleware(client *TraceClient) gin.HandlerFunc {
    return func(c *gin.Context) {
        span := client.StartSpan(c.Request.URL.Path)
        defer span.Finish()
        
        c.Set("trace_id", span.TraceID)
        c.Set("span", span)
        c.Next()
    }
}

// HTTP 客户端中间件
func HTTPClientMiddleware(client *TraceClient) func(http.RoundTripper) http.RoundTripper {
    return func(rt http.RoundTripper) http.RoundTripper {
        return &traceRoundTripper{
            client: client,
            base:   rt,
        }
    }
}
```

### 3. 简化集成方案
```go
// 一行代码接入
func main() {
    // 初始化追踪客户端
    tracer := trace.NewClient("user-service", "http://trace-service:8090")
    
    // 集成到 Gin
    r := gin.Default()
    r.Use(tracer.GinMiddleware())
    
    // 自动追踪所有 HTTP 调用
    http.DefaultClient = tracer.WrapHTTPClient(http.DefaultClient)
}
```

## 查询能力设计

### 1. 基础查询
- 根据 TraceID 查询完整调用链
- 根据服务名查询相关追踪
- 时间范围查询
- 状态过滤查询

### 2. 高级查询
- 跨服务调用分析
- 性能瓶颈识别
- 错误链路分析
- 依赖关系图谱

### 3. 聚合统计
- 服务调用频次统计
- 平均响应时间分析
- 错误率统计
- 服务依赖强度分析

## 性能优化策略

### 1. 存储优化
- 异步写入数据库
- 批量写入优化
- 热数据 Redis 缓存
- 历史数据分表存储

### 2. 查询优化
- 多维度索引设计
- 查询结果缓存
- 分页查询优化
- 聚合计算缓存

### 3. 网络优化
- gRPC 连接池
- 数据压缩传输
- 批量数据上报
- 失败重试机制

## 部署和运维

### 1. 服务配置
- 端口：8090 (HTTP) / 9090 (gRPC)
- 数据库：trace_service
- Redis DB: 5

### 2. 监控指标
- 追踪数据写入 QPS
- 查询接口响应时间
- 存储空间使用情况
- 错误率监控

### 3. 数据管理
- 定期数据清理策略
- 数据备份和恢复
- 性能监控和告警

## 总结

这个链路追踪服务将为整个微服务架构提供强大的观测能力，通过标准化的 SDK 和简单的集成方式，让所有服务都能快速接入追踪系统。同时通过灵活的查询接口和优化的存储方案，为后期的系统监控、问题排查和性能优化提供强有力的数据支持。
