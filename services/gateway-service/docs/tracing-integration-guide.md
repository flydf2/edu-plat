# 网关服务链路追踪集成指南

## 概述

本文档说明如何在网关服务中集成链路追踪功能，实现对整个微服务架构的请求链路监控和追踪。

## 功能特性

- **自动请求追踪**: 自动追踪所有通过网关的API请求
- **代理请求追踪**: 追踪网关到后端服务的代理请求
- **上下文传播**: 自动在请求链路中传播追踪上下文
- **性能监控**: 监控请求响应时间和状态码
- **错误追踪**: 自动捕获和记录错误信息

## 配置说明

### 1. 配置文件设置

在 `configs/config.yaml` 中添加追踪配置：

```yaml
# 链路追踪配置
tracing:
  enabled: true                                    # 启用链路追踪
  service_name: "github.com/flydf2/edu-plat/services/gateway-service"                  # 服务名称
  trace_service: "http://localhost:8097"          # 追踪服务地址
  sampling_rate: 0.1                               # 采样率 (10%)
  batch_size: 100                                  # 批量大小
  batch_timeout: "5s"                              # 批量超时
  enable_retry: true                               # 启用重试
  jwt_token: ""                                    # JWT认证令牌（可选）
  debug: false                                     # 调试模式
```

### 2. 配置参数说明

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `enabled` | bool | false | 是否启用链路追踪 |
| `service_name` | string | - | 网关服务名称 |
| `trace_service` | string | - | 追踪服务地址 |
| `sampling_rate` | float64 | 1.0 | 采样率 (0.0-1.0) |
| `batch_size` | int | 100 | 批量发送大小 |
| `batch_timeout` | string | "5s" | 批量超时时间 |
| `enable_retry` | bool | true | 是否启用重试 |
| `jwt_token` | string | "" | JWT认证令牌 |
| `debug` | bool | false | 是否启用调试模式 |

## 使用方法

### 1. 自动追踪

启用配置后，网关会自动追踪所有请求：

```bash
# 启动网关服务
go run cmd/main.go
```

### 2. 查看追踪数据

访问追踪服务查看追踪数据：

```bash
# 查看网关服务的追踪记录
curl "http://localhost:8097/api/v1/traces?serviceName=gateway-service&page=1&pageSize=20"

# 查看特定追踪详情
curl "http://localhost:8097/api/v1/traces/{traceId}"
```

### 3. 监控指标

网关会记录以下追踪信息：

- **请求基本信息**: HTTP方法、URL、路由、用户代理、客户端IP
- **代理信息**: 目标服务、前缀、超时、重试次数
- **性能指标**: 请求响应时间、状态码、响应大小
- **错误信息**: 错误类型、错误数量、错误详情

## 追踪数据示例

### 网关请求跨度

```json
{
  "spanId": "span_001",
  "traceId": "trace_001",
  "operationName": "gateway_request",
  "tags": {
    "http.method": "GET",
    "http.url": "/api/v1/users/123",
    "http.route": "/api/*path",
    "http.user_agent": "Mozilla/5.0...",
    "http.remote_addr": "192.168.1.100",
    "user.id": "12345",
    "request.id": "req_001"
  },
  "events": [
    {
      "name": "request_started",
      "attributes": {
        "timestamp": 1640995200000000,
        "path": "/api/v1/users/123"
      }
    },
    {
      "name": "request_completed",
      "attributes": {
        "timestamp": 1640995201000000,
        "duration": 1000,
        "status": 200
      }
    }
  ]
}
```

### 代理请求跨度

```json
{
  "spanId": "span_002",
  "traceId": "trace_001",
  "parentSpanId": "span_001",
  "operationName": "proxy_request",
  "tags": {
    "proxy.service": "user-service",
    "proxy.target_url": "http://localhost:8083",
    "proxy.prefix": "/api/v1/users,/api/v1/teachers,/api/v1/students",
    "proxy.timeout": "30s",
    "proxy.retry_count": 3,
    "proxy.duration_ms": 150,
    "proxy.status_code": 200,
    "proxy.response_size": 1024
  },
  "events": [
    {
      "name": "proxy_started",
      "attributes": {
        "timestamp": 1640995200000000,
        "service": "user-service",
        "path": "/api/v1/users/123"
      }
    },
    {
      "name": "proxy_completed",
      "attributes": {
        "timestamp": 1640995200150000,
        "duration": 150,
        "status": 200
      }
    }
  ]
}
```

## 性能优化建议

### 1. 采样率调整

根据生产环境需求调整采样率：

```yaml
# 生产环境：低采样率
tracing:
  sampling_rate: 0.01  # 1%采样

# 开发环境：高采样率
tracing:
  sampling_rate: 1.0   # 100%采样
```

### 2. 批量配置

优化批量发送参数：

```yaml
tracing:
  batch_size: 200           # 增加批量大小
  batch_timeout: "10s"      # 增加批量超时
```

### 3. 重试策略

配置重试策略：

```yaml
tracing:
  enable_retry: true        # 启用重试
  # 重试参数在SDK中配置
```

## 故障排除

### 1. 追踪服务连接失败

检查追踪服务是否正常运行：

```bash
# 检查追踪服务健康状态
curl http://localhost:8097/health

# 检查网络连接
telnet localhost 8097
```

### 2. 追踪数据不显示

检查配置和采样率：

```bash
# 查看网关日志
tail -f logs/gateway-service.log

# 检查追踪配置
grep -A 10 "tracing:" configs/config.yaml
```

### 3. 性能影响

如果发现性能影响，可以：

- 降低采样率
- 增加批量大小
- 启用异步处理
- 关闭调试模式

## 监控和告警

### 1. 关键指标

监控以下关键指标：

- 请求响应时间
- 错误率
- 追踪数据发送成功率
- 内存和CPU使用率

### 2. 告警设置

设置告警规则：

- 响应时间超过阈值
- 错误率超过阈值
- 追踪服务不可用
- 内存使用率过高

## 最佳实践

### 1. 生产环境配置

```yaml
tracing:
  enabled: true
  sampling_rate: 0.01      # 低采样率
  batch_size: 200          # 大批量
  batch_timeout: "10s"     # 长超时
  enable_retry: true       # 启用重试
  debug: false             # 关闭调试
```

### 2. 开发环境配置

```yaml
tracing:
  enabled: true
  sampling_rate: 1.0       # 高采样率
  batch_size: 10           # 小批量
  batch_timeout: "1s"      # 短超时
  enable_retry: false      # 关闭重试
  debug: true              # 启用调试
```

### 3. 测试环境配置

```yaml
tracing:
  enabled: true
  sampling_rate: 0.1       # 中等采样率
  batch_size: 50           # 中等批量
  batch_timeout: "5s"      # 中等超时
  enable_retry: true       # 启用重试
  debug: false             # 关闭调试
```

## 总结

通过集成链路追踪，网关服务可以：

1. **提高可观测性**: 实时监控请求流向和性能
2. **快速故障定位**: 快速定位问题所在的服务和环节
3. **性能优化**: 识别性能瓶颈和优化点
4. **运维支持**: 为运维团队提供详细的监控数据

确保在生产环境中合理配置采样率和批量参数，以平衡监控需求和性能影响。
