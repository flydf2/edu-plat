# Trace Service API 集成指南

本文档详细说明了 Trace Service 的 API 接口，以及如何与前端项目进行集成。

## 🎯 概述

Trace Service 是一个完整的分布式链路追踪服务，提供以下核心功能：

- **链路追踪管理**: 创建、查询、更新和删除 Trace 和 Span
- **统计分析**: 多维度性能指标统计和时序数据分析
- **服务拓扑**: 服务依赖关系可视化
- **高性能查询**: 支持分页、过滤和排序的查询接口
- **多协议支持**: HTTP 和 gRPC 接口
- **认证授权**: JWT 认证和权限控制

## 🔗 接口映射表

### 前端 API 与后端接口对应关系

| 前端 API 方法 | 后端接口 | 说明 |
|---------------|----------|------|
| `traceApi.listTraces()` | `GET /api/v1/traces` | 查询链路列表（需要认证） |
| `traceApi.getTrace()` | `GET /api/v1/traces/{traceId}` | 获取链路详情（需要认证） |
| `traceApi.createTrace()` | `POST /api/v1/traces` | 创建链路（需要认证） |
| `traceApi.updateTrace()` | `PUT /api/v1/traces/{traceId}` | 更新链路（需要认证） |
| `traceApi.deleteTrace()` | `DELETE /api/v1/traces/{traceId}` | 删除链路（需要认证） |
| `traceApi.finishTrace()` | `POST /api/v1/traces/{traceId}/finish` | 完成链路（需要认证） |
| `traceApi.getSpansByTrace()` | `GET /api/v1/traces/{traceId}/spans` | 获取链路的所有跨度（需要认证） |
| `traceApi.getTraceDetail()` | 组合接口 | 获取链路详细信息（包含span树） |
| `traceApi.listSpans()` | `GET /api/v1/spans` | 查询跨度列表（需要认证） |
| `traceApi.getSpan()` | `GET /api/v1/spans/{spanId}` | 获取跨度详情（需要认证） |
| `traceApi.createSpan()` | `POST /api/v1/spans` | 创建跨度（需要认证） |
| `traceApi.updateSpan()` | `PUT /api/v1/spans/{spanId}` | 更新跨度（需要认证） |
| `traceApi.deleteSpan()` | `DELETE /api/v1/spans/{spanId}` | 删除跨度（需要认证） |
| `traceApi.finishSpan()` | `POST /api/v1/spans/{spanId}/finish` | 完成跨度（需要认证） |
| `traceApi.getSpanEvents()` | `GET /api/v1/spans/{spanId}/events` | 获取跨度事件列表（需要认证） |
| `traceApi.createSpanEvent()` | `POST /api/v1/events` | 创建跨度事件（需要认证） |
| `traceApi.batchCreateSpans()` | `POST /api/v1/spans/batch` | 批量创建跨度（需要认证） |
| `traceApi.batchUpdateSpans()` | `PUT /api/v1/spans/batch` | 批量更新跨度（需要认证） |

### 查询接口（可选认证）

| 前端 API 方法 | 后端接口 | 说明 |
|---------------|----------|------|
| `queryApi.listTraces()` | `GET /query/traces` | 查询链路列表（可选认证） |
| `queryApi.getTrace()` | `GET /query/traces/{traceId}` | 获取链路详情（可选认证） |
| `queryApi.listSpans()` | `GET /query/spans` | 查询跨度列表（可选认证） |
| `queryApi.getSpan()` | `GET /query/spans/{spanId}` | 获取跨度详情（可选认证） |

### 统计分析接口

| 前端 API 方法 | 后端接口 | 说明 |
|---------------|----------|------|
| `analyticsApi.getStatistics()` | `GET /api/v1/analytics/statistics` | 获取统计信息（需要认证） |
| `analyticsApi.getServiceStatistics()` | `GET /api/v1/analytics/services` | 获取服务统计（需要认证） |
| `analyticsApi.getOperationStatistics()` | `GET /api/v1/analytics/operations` | 获取操作统计（需要认证） |
| `analyticsApi.getServiceTopology()` | `GET /api/v1/analytics/topology` | 获取服务拓扑（需要认证） |
| `analyticsApi.getTimeSeries()` | `GET /api/v1/analytics/timeseries` | 获取时序数据（需要认证） |
| `analyticsApi.getPVTimeSeries()` | 基于 `getTimeSeries` | 获取PV时序数据（需要认证） |
| `analyticsApi.getUVTimeSeries()` | 基于 `getTimeSeries` | 获取UV时序数据（需要认证） |
| `analyticsApi.getDurationTimeSeries()` | 基于 `getTimeSeries` | 获取响应时间时序数据（需要认证） |
| `analyticsApi.getErrorRateTimeSeries()` | 基于 `getTimeSeries` | 获取错误率时序数据（需要认证） |
| `analyticsApi.getSuccessRateTimeSeries()` | 基于 `getTimeSeries` | 获取成功率时序数据（需要认证） |
| `analyticsApi.getComprehensiveStatistics()` | `GET /api/v1/analytics/comprehensive` | 获取综合统计数据（需要认证） |

### 查询统计分析接口（可选认证）

| 前端 API 方法 | 后端接口 | 说明 |
|---------------|----------|------|
| `queryAnalyticsApi.getStatistics()` | `GET /query/analytics/statistics` | 获取统计信息（可选认证） |
| `queryAnalyticsApi.getServiceStatistics()` | `GET /query/analytics/services` | 获取服务统计（可选认证） |
| `queryAnalyticsApi.getServiceTopology()` | `GET /query/analytics/topology` | 获取服务拓扑（可选认证） |
| `queryAnalyticsApi.getTimeSeries()` | `GET /query/analytics/timeseries` | 获取时序数据（可选认证） |

## 🔐 认证配置

### JWT 认证

所有需要认证的接口都需要在请求头中包含 JWT token：

```http
Authorization: Bearer <your-jwt-token>
```

### 可选认证接口

以下接口支持可选认证，可以不需要强制认证：

- `/query/*` - 查询接口
- `/sdk/*` - SDK 快速接入接口
- `/health` - 健康检查
- `/metrics` - 监控指标

## 📊 数据格式

### 请求格式

所有请求都使用 JSON 格式，Content-Type 为 `application/json`。

### 响应格式

标准响应格式：

```json
{
  "code": 200,
  "message": "success",
  "data": {...},
  "timestamp": 1640995200
}
```

分页响应格式：

```json
{
  "code": 200,
  "message": "success",
  "data": {...},
  "total": 100,
  "page": 1,
  "pageSize": 20,
  "totalPage": 5,
  "timestamp": 1640995200
}
```

错误响应格式：

```json
{
  "code": 400,
  "message": "Bad Request",
  "error": "详细错误信息",
  "timestamp": 1640995200
}
```

## 🚀 快速集成

### 1. 环境配置

确保 Trace Service 在 `http://localhost:8097` 上运行，或者修改前端配置中的 API 地址。

### 2. 前端配置

在前端项目中配置 API 基础地址：

```typescript
// src/config/api.ts
export const API_CONFIG = {
  BASE_URL: 'http://localhost:8097',
  API_VERSION: 'v1',
  QUERY_BASE_URL: 'http://localhost:8097/query'
};
```

### 3. 认证集成

如果使用 JWT 认证，需要实现 token 管理：

```typescript
// src/utils/auth.ts
export const getAuthHeaders = () => {
  const token = localStorage.getItem('auth_token');
  return token ? { Authorization: `Bearer ${token}` } : {};
};
```

### 4. API 调用示例

```typescript
// 获取链路列表
const getTraceList = async (params: QueryTraceRequest) => {
  const response = await fetch(`${API_CONFIG.BASE_URL}/api/${API_CONFIG.API_VERSION}/traces?${new URLSearchParams(params)}`, {
    headers: {
      ...getAuthHeaders(),
      'Content-Type': 'application/json'
    }
  });
  return response.json();
};

// 获取统计信息（无需认证）
const getStatistics = async (params: GetStatisticsRequest) => {
  const response = await fetch(`${API_CONFIG.QUERY_BASE_URL}/analytics/statistics?${new URLSearchParams(params)}`);
  return response.json();
};
```

## 🔧 错误处理

### HTTP 状态码

- `200` - 成功
- `201` - 创建成功
- `400` - 请求参数错误
- `401` - 未授权
- `403` - 禁止访问
- `404` - 资源不存在
- `500` - 服务器内部错误

### 错误处理示例

```typescript
const handleApiError = (error: any) => {
  if (error.code === 401) {
    // 处理认证失败
    redirectToLogin();
  } else if (error.code === 400) {
    // 处理参数错误
    showValidationError(error.message);
  } else if (error.code === 500) {
    // 处理服务器错误
    showServerError();
  }
};
```

## 📈 性能优化

### 1. 批量操作

使用批量接口减少网络请求：

```typescript
// 批量创建跨度
const batchCreateSpans = async (spans: CreateSpanRequest[]) => {
  const response = await fetch(`${API_CONFIG.BASE_URL}/api/${API_CONFIG.API_VERSION}/spans/batch`, {
    method: 'POST',
    headers: {
      ...getAuthHeaders(),
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({ spans })
  });
  return response.json();
};
```

### 2. 分页查询

合理使用分页参数：

```typescript
const getTracesWithPagination = async (page: number, pageSize: number) => {
  const params = {
    page: page.toString(),
    pageSize: pageSize.toString(),
    startTimeFrom: (Date.now() - 24 * 60 * 60 * 1000).toString(),
    startTimeTo: Date.now().toString()
  };
  
  return await getTraceList(params);
};
```

### 3. 缓存策略

对于不经常变化的数据，实现客户端缓存：

```typescript
const getServiceTopologyWithCache = async (startTime: number, endTime: number) => {
  const cacheKey = `topology_${startTime}_${endTime}`;
  const cached = localStorage.getItem(cacheKey);
  
  if (cached) {
    const { data, timestamp } = JSON.parse(cached);
    // 缓存5分钟
    if (Date.now() - timestamp < 5 * 60 * 1000) {
      return data;
    }
  }
  
  const data = await getServiceTopology(startTime, endTime);
  localStorage.setItem(cacheKey, JSON.stringify({
    data,
    timestamp: Date.now()
  }));
  
  return data;
};
```

## 🧪 测试和调试

### 1. API 测试脚本

使用提供的测试脚本验证接口功能：

```bash
cd services/trace-service
./scripts/test-api.sh
```

### 2. 健康检查

```bash
curl http://localhost:8097/health
```

### 3. 监控指标

```bash
curl http://localhost:8097/metrics
```

### 4. 日志查看

```bash
tail -f logs/trace-service.log
```

## 🔄 数据同步

### 1. 实时数据更新

对于需要实时更新的数据，可以使用轮询或 WebSocket：

```typescript
// 轮询方式
const startPolling = (interval: number = 5000) => {
  setInterval(async () => {
    const data = await getLatestStatistics();
    updateDashboard(data);
  }, interval);
};

// WebSocket 方式（如果支持）
const connectWebSocket = () => {
  const ws = new WebSocket('ws://localhost:8097/ws');
  ws.onmessage = (event) => {
    const data = JSON.parse(event.data);
    handleRealTimeUpdate(data);
  };
};
```

### 2. 增量更新

使用时间戳进行增量数据同步：

```typescript
const getIncrementalData = async (lastUpdateTime: number) => {
  const params = {
    startTimeFrom: lastUpdateTime,
    startTimeTo: Date.now(),
    pageSize: 1000
  };
  
  return await getTraceList(params);
};
```

## 🚨 注意事项

### 1. 数据量控制

- 合理设置分页大小，避免一次性加载过多数据
- 使用时间范围过滤，减少查询范围
- 实现虚拟滚动或分页加载

### 2. 错误重试

实现指数退避重试机制：

```typescript
const retryWithBackoff = async (fn: Function, maxRetries: number = 3) => {
  for (let i = 0; i < maxRetries; i++) {
    try {
      return await fn();
    } catch (error) {
      if (i === maxRetries - 1) throw error;
      await new Promise(resolve => setTimeout(resolve, Math.pow(2, i) * 1000));
    }
  }
};
```

### 3. 安全性

- 在生产环境中使用 HTTPS
- 定期轮换 JWT 密钥
- 实现请求频率限制
- 验证所有输入参数

## 📚 参考资源

- [Trace Service README](../README.md)
- [API 测试脚本](../scripts/test-api.sh)
- [启动脚本](../scripts/start.sh)
- [Makefile](../Makefile)
- [配置文件](../configs/config.yaml)

## 🤝 支持

如果遇到问题或需要帮助，请：

1. 查看日志文件
2. 运行测试脚本
3. 检查配置文件
4. 提交 Issue 或联系开发团队
