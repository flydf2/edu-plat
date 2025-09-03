// 基础响应结构
export interface StandardResponse<T = any> {
  code: number;
  message: string;
  data: T | null;
  detail?: string;
}

// 追踪状态枚举
export type TraceStatus = 'running' | 'success' | 'error' | 'timeout';

// 追踪信息
export interface Trace {
  traceId: string;
  rootSpanId: string;
  serviceName: string;
  operationName: string;
  startTime: number;
  endTime: number;
  duration: number;
  status: TraceStatus;
  errorMessage?: string;
  tags?: Record<string, any>;
  createdAt: number;
  updatedAt: number;
}

// 跨度信息
export interface Span {
  spanId: string;
  traceId: string;
  parentSpanId?: string;
  serviceName: string;
  operationName: string;
  startTime: number;
  endTime: number;
  duration: number;
  status: TraceStatus;
  errorMessage?: string;
  tags?: Record<string, any>;
  logs?: Record<string, any>;
  createdAt: number;
  updatedAt: number;
}

// 跨度事件
export interface SpanEvent {
  id: number;
  spanId: string;
  traceId: string;
  eventTime: number;
  eventName: string;
  eventData?: Record<string, any>;
  createdAt: number;
}

// 跨度树节点
export interface SpanTreeNode {
  span: Span;
  children?: SpanTreeNode[];
}

// 追踪详细信息响应
export interface TraceDetailResponse {
  trace: Trace;
  spans: Span[];
  tree: SpanTreeNode;
}

// 追踪列表响应
export interface TraceListResponse {
  traces: Trace[];
  total: number;
  page: number;
  pageSize: number;
}

// 统计信息响应
export interface StatisticsResponse {
  totalTraces: number;
  successTraces: number;
  errorTraces: number;
  timeoutTraces: number;
  successRate: number;
  errorRate: number;
  averageDuration: number;
  p50Duration: number;
  p95Duration: number;
  p99Duration: number;
}

// 服务统计信息响应
export interface ServiceStatisticsResponse {
  serviceName: string;
  totalSpans: number;
  successSpans: number;
  errorSpans: number;
  timeoutSpans: number;
  successRate: number;
  errorRate: number;
  averageDuration: number;
  p50Duration: number;
  p95Duration: number;
  p99Duration: number;
}

// 操作统计信息响应
export interface OperationStatisticsResponse {
  serviceName: string;
  operationName: string;
  totalSpans: number;
  successSpans: number;
  errorSpans: number;
  timeoutSpans: number;
  successRate: number;
  errorRate: number;
  averageDuration: number;
  p50Duration: number;
  p95Duration: number;
  p99Duration: number;
}

// 时序数据点
export interface TimeSeriesPoint {
  timestamp: number;
  value: number;
}

// 时序数据响应
export interface TimeSeriesResponse {
  metricName: string;
  points: TimeSeriesPoint[];
}

// 服务依赖关系响应
export interface ServiceDependencyResponse {
  source: string;
  target: string;
  callCount: number;
  errorCount: number;
  successRate: number;
  avgDuration: number;
}

// 服务拓扑响应
export interface ServiceTopologyResponse {
  services: string[];
  dependencies: ServiceDependencyResponse[];
}

// 健康检查响应
export interface HealthResponse {
  status: string;
  version: string;
  timestamp: number;
  database: string;
  redis: string;
}

// 查询追踪请求参数
export interface QueryTraceRequest {
  // 快速搜索
  quickSearch?: string;
  
  // 基础搜索条件
  traceId?: string;
  serviceName?: string;
  operationName?: string;
  status?: TraceStatus;
  
  // 时间范围
  startTimeFrom?: number;
  startTimeTo?: number;
  
  // 持续时间范围
  durationFrom?: number;
  durationTo?: number;
  
  // 标签搜索
  tags?: Record<string, string>;
  
  // 分页
  page?: number;
  pageSize?: number;
  
  // 排序
  sortBy?: 'start_time' | 'duration' | 'created_at' | 'service_name';
  sortOrder?: 'asc' | 'desc';
}

// 获取统计信息请求参数
export interface GetStatisticsRequest {
  serviceName?: string;
  startTimeFrom: number;
  startTimeTo: number;
  groupBy?: 'service' | 'hour' | 'day';
}

// 重新导出以确保类型可用
export type { GetStatisticsRequest as GetStatisticsRequestType };

// 前端展示相关对象

// 追踪列表项（用于前端展示）
export interface TraceListItem extends Trace {
  displayStartTime: string;
  displayDuration: string;
  statusColor: string;
  serviceColor: string;
}

// 图表数据点
export interface ChartDataPoint {
  name: string;
  value: number;
  color?: string;
}

// 服务颜色映射
export interface ServiceColorMap {
  [serviceName: string]: string;
}

// 持续时间颜色映射
export interface DurationColorMap {
  [duration: number]: string;
}

// 时间预设
export interface TimePreset {
  label: string;
  value: [number, number];
}

// API响应类型
export type ApiResponse<T> = StandardResponse<T>;

// 分页响应类型
export type PaginatedResponse<T> = StandardResponse<{
  data: T[];
  total: number;
  page: number;
  pageSize: number;
}>;

// 可选字段类型
export type OptionalFields<T, K extends keyof T> = Omit<T, K> & Partial<Pick<T, K>>;
