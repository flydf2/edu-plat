# 网关服务完整追踪信息记录指南

## 概述

本文档详细说明了网关服务如何记录每次请求的完整信息到trace-service中，确保所有请求细节都能被追踪和监控。

## 追踪信息覆盖范围

### 1. 网关请求层面 (`gateway_request`)

#### 1.1 HTTP请求基本信息

```json
{
  "http.method": "GET",
  "http.url": "http://localhost:8080/api/v1/users/123",
  "http.route": "/api/*path",
  "http.host": "localhost:8080",
  "http.scheme": "http",
  "http.path": "/api/v1/users/123",
  "http.query": "page=1&size=10",
  "http.referer": "http://localhost:3000/",
  "http.content_length": 0,
  "http.content_type": "application/json",
  "http.user_agent": "Mozilla/5.0...",
  "http.remote_addr": "192.168.1.100"
}
```

#### 1.2 请求头信息（过滤敏感信息）

```json
{
  "user.id": "12345",
  "request.id": "req_001",
  "http.authorization": "Bearer eyJ0eX...",
  "http.request_body_size": "present"
}
```

#### 1.3 网关服务信息

```json
{
  "service.name": "gateway-service",
  "service.type": "gateway",
  "gateway.request_id": "req_1703123456789_abc12345",
  "gateway.timestamp": 1703123456789000000
}
```

#### 1.4 响应信息

```json
{
  "http.status_code": "200",
  "http.response_size": "1024",
  "http.duration_ms": 150,
  "http.duration_ns": 150000000,
  "http.response_time": 1703123456939000000,
  "http.response_headers": {...}
}
```

#### 1.5 错误信息（如果有）

```json
{
  "error": true,
  "error.count": 2,
  "error.0": "数据库连接失败",
  "error.1": "超时错误"
}
```

### 2. 代理请求层面 (`proxy_request`)

#### 2.1 代理服务信息

```json
{
  "proxy.service": "user-service",
  "proxy.target_url": "http://localhost:8083",
  "proxy.prefix": "/api/v1/users,/api/v1/teachers,/api/v1/students",
  "proxy.timeout": "30s",
  "proxy.retry_count": 3,
  "proxy.health_status": true,
  "proxy.request_path": "/api/v1/users/123",
  "proxy.request_method": "GET",
  "proxy.client_ip": "192.168.1.100",
  "proxy.user_agent": "Mozilla/5.0...",
  "proxy.content_type": "application/json",
  "proxy.content_length": 0
}
```

#### 2.2 代理请求头信息

```json
{
  "proxy.user.id": "12345",
  "proxy.request.id": "req_001",
  "proxy.authorization": "Bearer eyJ0eX..."
}
```

#### 2.3 代理服务标识

```json
{
  "service.name": "gateway-service",
  "service.type": "proxy",
  "gateway.proxy_id": "proxy_1703123456789_def67890"
}
```

#### 2.4 代理响应信息

```json
{
  "proxy.duration_ms": 120,
  "proxy.status_code": 200,
  "proxy.response_size": 1024,
  "proxy.response_headers": {...}
}
```

## 事件记录

### 1. 请求开始事件

```json
{
  "event_name": "request_started",
  "event_data": {
    "timestamp": 1703123456789000000,
    "path": "/api/v1/users/123",
    "method": "GET",
    "client_ip": "192.168.1.100",
    "user_agent": "Mozilla/5.0..."
  }
}
```

### 2. 请求完成事件

```json
{
  "event_name": "request_completed",
  "event_data": {
    "timestamp": 1703123456939000000,
    "duration": 150,
    "status": 200,
    "response_size": 1024
  }
}
```

### 3. 代理开始事件

```json
{
  "event_name": "proxy_started",
  "event_data": {
    "timestamp": 1703123456789000000,
    "service": "user-service",
    "path": "/api/v1/users/123",
    "method": "GET",
    "client_ip": "192.168.1.100",
    "target_url": "http://localhost:8083",
    "timeout": "30s"
  }
}
```

### 4. 代理完成事件

```json
{
  "event_name": "proxy_completed",
  "event_data": {
    "timestamp": 1703123456909000000,
    "duration": 120,
    "status": 200,
    "response_size": 1024
  }
}
```

## 日志记录

### 1. 追踪开始日志

```
INFO 开始追踪请求
  trace_id=abc12345def67890
  span_id=span12345
  method=GET
  path=/api/v1/users/123
  client_ip=192.168.1.100
```

### 2. 追踪完成日志

```
INFO 请求追踪完成
  trace_id=abc12345def67890
  span_id=span12345
  method=GET
  path=/api/v1/users/123
  status=200
  duration=150ms
  response_size=1024
  client_ip=192.168.1.100
```

### 3. 代理追踪开始日志

```
INFO 开始代理请求追踪
  trace_id=abc12345def67890
  span_id=span67890
  service=user-service
  path=/api/v1/users/123
  method=GET
  target_url=http://localhost:8083
```

### 4. 代理追踪完成日志

```
INFO 代理请求追踪完成
  trace_id=abc12345def67890
  span_id=span67890
  service=user-service
  method=GET
  path=/api/v1/users/123
  status=200
  duration=120ms
  response_size=1024
```

## 配置优化

### 1. 采样率设置

```yaml
tracing:
  enabled: true
  sampling_rate: 1.0  # 100%采样，确保所有请求都被追踪
  batch_size: 100     # 批量大小
  batch_timeout: "5s" # 批量超时
  enable_retry: true  # 启用重试
  debug: false        # 生产环境关闭调试
```

### 2. 性能优化

- **采样率**: 开发环境100%，生产环境根据需求调整（如1%）
- **批量大小**: 根据网络性能调整，建议100-200
- **批量超时**: 根据实时性要求调整，建议5-10秒
- **重试机制**: 生产环境建议启用，提高可靠性

## 监控和查询

### 1. 查询特定请求的完整链路

```sql
-- 查询网关请求
SELECT * FROM trace_service_tracetraces 
WHERE trace_id = 'abc12345def67890';

-- 查询所有相关跨度
SELECT * FROM trace_service_spans 
WHERE trace_id = 'abc12345def67890'
ORDER BY start_time;

-- 查询所有相关事件
SELECT * FROM trace_service_span_events 
WHERE trace_id = 'abc12345def67890'
ORDER BY event_time;
```

### 2. 查询特定服务的请求

```sql
-- 查询网关服务的所有请求
SELECT * FROM trace_service_tracetraces 
WHERE service_name = 'gateway-service'
AND start_time >= 1703123456789000000
ORDER BY start_time DESC;

-- 查询代理到特定服务的请求
SELECT * FROM trace_service_spans 
WHERE service_name = 'gateway-service'
AND operation_name = 'proxy_request'
AND tags->>'$.proxy.service' = 'user-service'
ORDER BY start_time DESC;
```

### 3. 性能分析查询

```sql
-- 统计响应时间分布
SELECT 
    CASE 
        WHEN duration < 100000000 THEN '<100ms'
        WHEN duration < 500000000 THEN '100-500ms'
        WHEN duration < 1000000000 THEN '500ms-1s'
        ELSE '>1s'
    END as duration_range,
    COUNT(*) as request_count,
    AVG(duration) as avg_duration
FROM trace_service_tracetraces
WHERE service_name = 'gateway-service'
AND start_time >= 1703123456789000000
GROUP BY duration_range
ORDER BY avg_duration;
```

## 故障排查

### 1. 追踪数据不显示

**检查项**:
- 追踪服务是否正常运行 (`http://localhost:8097/health`)
- 采样率配置是否正确
- 网络连接是否正常
- 日志中是否有错误信息

**排查命令**:
```bash
# 检查追踪服务状态
curl http://localhost:8097/health

# 检查网关日志
tail -f logs/gateway-service.log | grep "追踪"

# 检查网络连接
telnet localhost 8097
```

### 2. 部分信息缺失

**检查项**:
- 请求头是否正确设置
- 响应信息是否完整
- 错误处理是否正确

**排查方法**:
```bash
# 查看完整的追踪记录
curl "http://localhost:8097/api/v1/traces/{traceId}"

# 检查特定标签
curl "http://localhost:8097/api/v1/traces?tags=http.method=GET"
```

### 3. 性能问题

**检查项**:
- 采样率是否过高
- 批量配置是否合理
- 网络延迟是否过高

**优化建议**:
```yaml
# 生产环境优化配置
tracing:
  sampling_rate: 0.01  # 降低到1%
  batch_size: 200      # 增加批量大小
  batch_timeout: "10s" # 增加批量超时
  enable_retry: true   # 启用重试
```

## 最佳实践

### 1. 数据完整性

- 确保所有关键请求都被追踪
- 记录完整的请求和响应信息
- 保留足够的上下文信息

### 2. 性能平衡

- 根据环境调整采样率
- 优化批量发送参数
- 监控追踪服务的性能影响

### 3. 安全性

- 过滤敏感信息（如完整token）
- 记录必要的认证信息
- 避免记录用户隐私数据

### 4. 运维支持

- 提供完整的查询接口
- 支持灵活的过滤和排序
- 提供性能分析工具

## 总结

通过以上配置和优化，网关服务现在能够：

1. **完整记录**: 每次请求的所有相关信息都被记录
2. **分层追踪**: 网关请求和代理请求分别追踪
3. **详细标签**: 包含HTTP信息、服务信息、性能指标等
4. **事件记录**: 记录请求的关键时间点和状态变化
5. **日志关联**: 日志和追踪数据通过trace_id关联
6. **性能监控**: 支持响应时间、错误率等性能分析
7. **故障排查**: 提供完整的请求链路信息

这样确保了每次请求的相关信息都能在trace-service中完整查看，为微服务架构的监控、调试和性能优化提供了强有力的支持。
