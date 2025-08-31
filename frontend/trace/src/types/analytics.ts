// 统计分析相关类型定义

// 获取统计信息请求参数
export interface GetStatisticsRequest {
  serviceName?: string;
  startTimeFrom: number;
  startTimeTo: number;
  groupBy?: 'service' | 'hour' | 'day';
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
