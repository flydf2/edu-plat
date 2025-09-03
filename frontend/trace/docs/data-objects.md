# Trace Service 数据对象类型定义

## 基础响应结构

### StandardResponse
标准API响应格式

```typescript
interface StandardResponse<T = any> {
  code: number;        // 状态码
  message: string;     // 响应消息
  data: T | null;     // 响应数据
  detail?: string;     // 错误详情（可选）
}
```

## 追踪相关对象

### Trace
追踪信息

```typescript
interface Trace {
  traceId: string;           // 追踪ID (32位)
  rootSpanId: string;        // 根跨度ID (16位)
  serviceName: string;       // 服务名称
  operationName: string;     // 操作名称
  startTime: number;         // 开始时间（微秒）
  endTime: number;           // 结束时间（微秒）
  duration: number;          // 持续时间（微秒）
  status: TraceStatus;       // 状态
  errorMessage?: string;     // 错误信息（可选）
  tags?: Record<string, any>; // 标签信息（可选）
  createdAt: number;         // 创建时间（微秒）
  updatedAt: number;         // 更新时间（微秒）
}
```

### TraceStatus
追踪状态枚举

```typescript
type TraceStatus = 'running' | 'success' | 'error' | 'timeout';
```

### TraceListResponse
追踪列表响应

```typescript
interface TraceListResponse {
  traces: Trace[];
  total: number;
  page: number;
  pageSize: number;
}
```

## 跨度相关对象

### Span
跨度信息

```typescript
interface Span {
  spanId: string;            // 跨度ID (16位)
  traceId: string;           // 追踪ID (32位)
  parentSpanId?: string;     // 父跨度ID（可选）
  serviceName: string;       // 服务名称
  operationName: string;     // 操作名称
  startTime: number;         // 开始时间（微秒）
  endTime: number;           // 结束时间（微秒）
  duration: number;          // 持续时间（微秒）
  status: TraceStatus;       // 状态
  errorMessage?: string;     // 错误信息（可选）
  tags?: Record<string, any>; // 标签信息（可选）
  logs?: Record<string, any>; // 日志信息（可选）
  createdAt: number;         // 创建时间（微秒）
  updatedAt: number;         // 更新时间（微秒）
}
```

### SpanEvent
跨度事件

```typescript
interface SpanEvent {
  id: number;                // 事件ID
  spanId: string;            // 跨度ID
  traceId: string;           // 追踪ID
  eventTime: number;         // 事件时间（微秒）
  eventName: string;         // 事件名称
  eventData?: Record<string, any>; // 事件数据（可选）
  createdAt: number;         // 创建时间（微秒）
}
```

### SpanTreeNode
跨度树节点

```typescript
interface SpanTreeNode {
  span: Span;
  children?: SpanTreeNode[];
}
```

### TraceDetailResponse
追踪详细信息响应

```typescript
interface TraceDetailResponse {
  trace: Trace;
  spans: Span[];
  tree: SpanTreeNode;
}
```

## 统计分析对象

### StatisticsResponse
统计信息响应

```typescript
interface StatisticsResponse {
  totalTraces: number;       // 总追踪数
  successTraces: number;     // 成功追踪数
  errorTraces: number;       // 错误追踪数
  timeoutTraces: number;     // 超时追踪数
  successRate: number;       // 成功率
  errorRate: number;         // 错误率
  averageDuration: number;   // 平均持续时间（微秒）
  p50Duration: number;       // P50持续时间（微秒）
  p95Duration: number;       // P95持续时间（微秒）
  p99Duration: number;       // P99持续时间（微秒）
}
```

### ServiceStatisticsResponse
服务统计信息响应

```typescript
interface ServiceStatisticsResponse {
  serviceName: string;       // 服务名称
  totalSpans: number;        // 总跨度数
  successSpans: number;      // 成功跨度数
  errorSpans: number;        // 错误跨度数
  timeoutSpans: number;      // 超时跨度数
  successRate: number;       // 成功率
  errorRate: number;         // 错误率
  averageDuration: number;   // 平均持续时间（微秒）
  p50Duration: number;       // P50持续时间（微秒）
  p95Duration: number;       // P95持续时间（微秒）
  p99Duration: number;       // P99持续时间（微秒）
}
```

### OperationStatisticsResponse
操作统计信息响应

```typescript
interface OperationStatisticsResponse {
  serviceName: string;       // 服务名称
  operationName: string;     // 操作名称
  totalSpans: number;        // 总跨度数
  successSpans: number;      // 成功跨度数
  errorSpans: number;        // 错误跨度数
  timeoutSpans: number;      // 超时跨度数
  successRate: number;       // 成功率
  errorRate: number;         // 错误率
  averageDuration: number;   // 平均持续时间（微秒）
  p50Duration: number;       // P50持续时间（微秒）
  p95Duration: number;       // P95持续时间（微秒）
  p99Duration: number;       // P99持续时间（微秒）
}
```

## 时序数据对象

### TimeSeriesPoint
时序数据点

```typescript
interface TimeSeriesPoint {
  timestamp: number;         // 时间戳（微秒）
  value: number;             // 数值
}
```

### TimeSeriesResponse
时序数据响应

```typescript
interface TimeSeriesResponse {
  metricName: string;        // 指标名称
  points: TimeSeriesPoint[]; // 数据点列表
}
```

## 服务拓扑对象

### ServiceDependencyResponse
服务依赖关系响应

```typescript
interface ServiceDependencyResponse {
  source: string;            // 源服务
  target: string;            // 目标服务
  callCount: number;         // 调用次数
  errorCount: number;        // 错误次数
  successRate: number;       // 成功率
  avgDuration: number;       // 平均持续时间（微秒）
}
```

### ServiceTopologyResponse
服务拓扑响应

```typescript
interface ServiceTopologyResponse {
  services: string[];        // 服务列表
  dependencies: ServiceDependencyResponse[]; // 依赖关系列表
}
```

## 健康检查对象

### HealthResponse
健康检查响应

```typescript
interface HealthResponse {
  status: string;            // 状态
  version: string;           // 版本
  timestamp: number;         // 时间戳
  database: string;          // 数据库状态
  redis: string;             // Redis状态
}
```

## 查询参数对象

### QueryTraceRequest
查询追踪请求参数

```typescript
interface QueryTraceRequest {
  traceId?: string;          // 追踪ID（可选）
  serviceName?: string;      // 服务名称（可选）
  operationName?: string;    // 操作名称（可选）
  status?: TraceStatus;      // 状态（可选）
  startTimeFrom?: number;    // 开始时间（可选）
  startTimeTo?: number;      // 结束时间（可选）
  durationFrom?: number;     // 最小持续时间（可选）
  durationTo?: number;       // 最大持续时间（可选）
  page?: number;             // 页码（可选）
  pageSize?: number;         // 每页大小（可选）
  sortBy?: 'start_time' | 'duration' | 'created_at'; // 排序字段（可选）
  sortOrder?: 'asc' | 'desc'; // 排序方向（可选）
}
```

### GetStatisticsRequest
获取统计信息请求参数

```typescript
interface GetStatisticsRequest {
  serviceName?: string;      // 服务名称（可选）
  startTimeFrom: number;     // 开始时间（必需）
  startTimeTo: number;       // 结束时间（必需）
  groupBy?: 'service' | 'hour' | 'day'; // 分组方式（可选）
}
```

## 前端展示相关对象

### TraceListItem
追踪列表项（用于前端展示）

```typescript
interface TraceListItem extends Trace {
  // 前端展示相关字段
  displayStartTime: string;  // 格式化的开始时间
  displayDuration: string;   // 格式化的持续时间
  statusColor: string;       // 状态对应的颜色
  serviceColor: string;      // 服务对应的颜色
}
```

### ChartDataPoint
图表数据点

```typescript
interface ChartDataPoint {
  name: string;              // 名称（时间或服务名）
  value: number;             // 数值
  color?: string;            // 颜色（可选）
}
```

### ServiceColorMap
服务颜色映射

```typescript
interface ServiceColorMap {
  [serviceName: string]: string; // 服务名称到颜色的映射
}
```

### DurationColorMap
持续时间颜色映射

```typescript
interface DurationColorMap {
  [duration: number]: string; // 持续时间到颜色的映射
}
```

## 工具类型

### ApiResponse
API响应类型

```typescript
type ApiResponse<T> = StandardResponse<T>;
```

### PaginatedResponse
分页响应类型

```typescript
type PaginatedResponse<T> = StandardResponse<{
  data: T[];
  total: number;
  page: number;
  pageSize: number;
}>;
```

### OptionalFields
可选字段类型

```typescript
type OptionalFields<T, K extends keyof T> = Omit<T, K> & Partial<Pick<T, K>>;
```
