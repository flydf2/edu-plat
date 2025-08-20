# Trace Service API 文档

## 基础信息

- **服务地址**: `http://localhost:8097`
- **API版本**: `v1`
- **认证方式**: JWT Bearer Token
- **数据格式**: JSON

## 认证

所有API调用需要在请求头中包含JWT token：

```
Authorization: Bearer <your-jwt-token>
```

## 核心API接口

### 1. 健康检查

#### GET /health
获取服务健康状态

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "status": "healthy",
    "version": "1.0.0",
    "timestamp": 1640995200000,
    "database": "connected",
    "redis": "connected"
  }
}
```

### 2. 追踪管理

#### GET /api/v1/traces
查询追踪列表

**查询参数**:
- `traceId` (可选): 追踪ID
- `serviceName` (可选): 服务名称
- `operationName` (可选): 操作名称
- `status` (可选): 状态 (running/success/error/timeout)
- `startTimeFrom` (必需): 开始时间戳（微秒）
- `startTimeTo` (必需): 结束时间戳（微秒）
- `durationFrom` (可选): 最小持续时间（微秒）
- `durationTo` (可选): 最大持续时间（微秒）
- `page` (可选): 页码，默认1
- `pageSize` (可选): 每页大小，默认20，最大1000
- `sortBy` (可选): 排序字段 (start_time/duration/created_at)
- `sortOrder` (可选): 排序方向 (asc/desc)

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "traces": [
      {
        "traceId": "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6",
        "rootSpanId": "a1b2c3d4e5f6g7h8",
        "serviceName": "user-service",
        "operationName": "getUserById",
        "startTime": 1640995200000000,
        "endTime": 1640995200010000,
        "duration": 10000,
        "status": "success",
        "errorMessage": null,
        "tags": {
          "userId": "12345",
          "version": "1.0.0"
        },
        "createdAt": 1640995200000000,
        "updatedAt": 1640995200010000
      }
    ],
    "total": 100,
    "page": 1,
    "pageSize": 20
  }
}
```

#### GET /api/v1/traces/{traceId}
获取追踪详情

**路径参数**:
- `traceId`: 追踪ID

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "traceId": "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6",
    "rootSpanId": "a1b2c3d4e5f6g7h8",
    "serviceName": "user-service",
    "operationName": "getUserById",
    "startTime": 1640995200000000,
    "endTime": 1640995200010000,
    "duration": 10000,
    "status": "success",
    "errorMessage": null,
    "tags": {
      "userId": "12345",
      "version": "1.0.0"
    },
    "createdAt": 1640995200000000,
    "updatedAt": 1640995200010000
  }
}
```

#### GET /api/v1/traces/{traceId}/spans
获取追踪的所有跨度

**路径参数**:
- `traceId`: 追踪ID

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "spanId": "a1b2c3d4e5f6g7h8",
      "traceId": "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6",
      "parentSpanId": null,
      "serviceName": "user-service",
      "operationName": "getUserById",
      "startTime": 1640995200000000,
      "endTime": 1640995200010000,
      "duration": 10000,
      "status": "success",
      "errorMessage": null,
      "tags": {
        "userId": "12345"
      },
      "logs": {},
      "createdAt": 1640995200000000,
      "updatedAt": 1640995200010000
    }
  ]
}
```

### 3. 跨度管理

#### GET /api/v1/spans
查询跨度列表

**查询参数**:
- `traceId` (可选): 追踪ID
- `spanId` (可选): 跨度ID
- `parentSpanId` (可选): 父跨度ID
- `serviceName` (可选): 服务名称
- `operationName` (可选): 操作名称
- `status` (可选): 状态
- `startTimeFrom` (可选): 开始时间戳
- `startTimeTo` (可选): 结束时间戳
- `page` (可选): 页码
- `pageSize` (可选): 每页大小

#### GET /api/v1/spans/{spanId}
获取跨度详情

#### GET /api/v1/spans/{spanId}/events
获取跨度事件列表

### 4. 统计分析

#### GET /api/v1/analytics/statistics
获取统计信息

**查询参数**:
- `serviceName` (可选): 服务名称
- `startTimeFrom` (必需): 开始时间戳（微秒）
- `startTimeTo` (必需): 结束时间戳（微秒）
- `groupBy` (可选): 分组方式 (service/hour/day)

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "totalTraces": 1000,
    "successTraces": 950,
    "errorTraces": 40,
    "timeoutTraces": 10,
    "successRate": 0.95,
    "errorRate": 0.04,
    "averageDuration": 50000,
    "p50Duration": 45000,
    "p95Duration": 80000,
    "p99Duration": 120000
  }
}
```

#### GET /api/v1/analytics/services
获取服务统计信息

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "serviceName": "user-service",
      "totalSpans": 5000,
      "successSpans": 4800,
      "errorSpans": 150,
      "timeoutSpans": 50,
      "successRate": 0.96,
      "errorRate": 0.03,
      "averageDuration": 45000,
      "p50Duration": 40000,
      "p95Duration": 75000,
      "p99Duration": 110000
    }
  ]
}
```

#### GET /api/v1/analytics/topology
获取服务拓扑

**查询参数**:
- `startTimeFrom` (必需): 开始时间戳
- `startTimeTo` (必需): 结束时间戳

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "services": ["user-service", "auth-service", "payment-service"],
    "dependencies": [
      {
        "source": "user-service",
        "target": "auth-service",
        "callCount": 1000,
        "errorCount": 20,
        "successRate": 0.98,
        "avgDuration": 15000
      }
    ]
  }
}
```

#### GET /api/v1/analytics/timeseries
获取时序数据

**查询参数**:
- `metric` (必需): 指标名称 (pv/uv/duration/error_rate)
- `serviceName` (可选): 服务名称
- `startTimeFrom` (必需): 开始时间戳
- `startTimeTo` (必需): 结束时间戳
- `interval` (可选): 时间间隔，默认1h

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "metricName": "pv",
    "points": [
      {
        "timestamp": 1640995200000,
        "value": 100
      },
      {
        "timestamp": 1640998800000,
        "value": 150
      }
    ]
  }
}
```

### 5. 查询接口（可选认证）

#### GET /query/traces
查询追踪列表（无需强制认证）

#### GET /query/analytics/statistics
获取统计信息（无需强制认证）

#### GET /query/analytics/timeseries
获取时序数据（无需强制认证）

## 错误响应格式

```json
{
  "code": 400,
  "message": "Bad Request",
  "data": null,
  "detail": "错误详情信息"
}
```

## 状态码说明

- `200`: 成功
- `201`: 创建成功
- `400`: 请求参数错误
- `401`: 未授权
- `404`: 资源不存在
- `500`: 服务器内部错误

## 时间格式

所有时间字段使用微秒级时间戳（Unix timestamp in microseconds）

## 分页说明

分页响应包含以下字段：
- `traces`: 数据列表
- `total`: 总记录数
- `page`: 当前页码
- `pageSize`: 每页大小

## 排序说明

支持的排序字段：
- `start_time`: 开始时间
- `duration`: 持续时间
- `created_at`: 创建时间

排序方向：
- `asc`: 升序
- `desc`: 降序
