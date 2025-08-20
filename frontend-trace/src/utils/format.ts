import type { Trace, Span, TraceListItem } from '@/types';
import { formatMicroTime, formatDuration } from './time';
import { getServiceColor, getStatusColor, getDurationColor } from './color';

/**
 * 格式化追踪列表项
 */
export function formatTraceListItem(trace: Trace): TraceListItem {
  return {
    ...trace,
    displayStartTime: formatMicroTime(trace.startTime),
    displayDuration: formatDuration(trace.duration),
    statusColor: getStatusColor(trace.status),
    serviceColor: getServiceColor(trace.serviceName)
  };
}

/**
 * 格式化追踪列表
 */
export function formatTraceList(traces: Trace[]): TraceListItem[] {
  return traces.map(formatTraceListItem);
}

/**
 * 格式化数字（添加千分位分隔符）
 */
export function formatNumber(num: number): string {
  return num.toLocaleString('zh-CN');
}

/**
 * 格式化百分比
 */
export function formatPercentage(value: number, decimals = 2): string {
  return `${(value * 100).toFixed(decimals)}%`;
}

/**
 * 格式化文件大小
 */
export function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 B';
  
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

/**
 * 格式化JSON数据
 */
export function formatJson(data: any, indent = 2): string {
  try {
    return JSON.stringify(data, null, indent);
  } catch (error) {
    return 'Invalid JSON';
  }
}

/**
 * 截断长文本
 */
export function truncateText(text: string, maxLength: number, suffix = '...'): string {
  if (text.length <= maxLength) {
    return text;
  }
  return text.substring(0, maxLength) + suffix;
}

/**
 * 格式化标签数据
 */
export function formatTags(tags: Record<string, any> | undefined): string {
  if (!tags || Object.keys(tags).length === 0) {
    return '无标签';
  }
  
  return Object.entries(tags)
    .map(([key, value]) => `${key}: ${value}`)
    .join(', ');
}

/**
 * 格式化错误信息
 */
export function formatErrorMessage(error: any): string {
  if (typeof error === 'string') {
    return error;
  }
  
  if (error?.message) {
    return error.message;
  }
  
  if (error?.detail) {
    return error.detail;
  }
  
  return '未知错误';
}

/**
 * 格式化API响应
 */
export function formatApiResponse<T>(response: any): T | null {
  if (response?.code === 200 && response?.data !== null) {
    return response.data;
  }
  
  return null;
}

/**
 * 格式化分页数据
 */
export function formatPaginationData<T>(response: any): {
  data: T[];
  total: number;
  page: number;
  pageSize: number;
} | null {
  const data = formatApiResponse<{
    traces?: T[];
    data?: T[];
    total: number;
    page: number;
    pageSize: number;
  }>(response);
  
  if (!data) return null;
  
  return {
    data: data.traces || data.data || [],
    total: data.total || 0,
    page: data.page || 1,
    pageSize: data.pageSize || 20
  };
}

/**
 * 格式化图表数据
 */
export function formatChartData(
  data: Array<{ name: string; value: number }>,
  maxItems = 10
): Array<{ name: string; value: number; color?: string }> {
  // 按值排序
  const sortedData = [...data].sort((a, b) => b.value - a.value);
  
  // 限制显示数量
  const limitedData = sortedData.slice(0, maxItems);
  
  // 如果有其他数据，合并为"其他"项
  if (sortedData.length > maxItems) {
    const otherValue = sortedData
      .slice(maxItems)
      .reduce((sum, item) => sum + item.value, 0);
    
    limitedData.push({
      name: '其他',
      value: otherValue
    });
  }
  
  return limitedData;
}

/**
 * 格式化时间序列数据
 */
export function formatTimeSeriesData(
  points: Array<{ timestamp: number; value: number }>,
  format = 'MM-DD HH:mm'
): Array<{ name: string; value: number }> {
  return points.map(point => ({
    name: formatMicroTime(point.timestamp, format),
    value: point.value
  }));
}

/**
 * 格式化服务统计图表数据
 */
export function formatServiceStatisticsData(
  services: Array<{ serviceName: string; totalSpans: number }>
): Array<{ name: string; value: number; color?: string }> {
  return services.map(service => ({
    name: service.serviceName,
    value: service.totalSpans,
    color: getServiceColor(service.serviceName)
  }));
}

/**
 * 格式化状态统计图表数据
 */
export function formatStatusStatisticsData(
  statistics: {
    successTraces: number;
    errorTraces: number;
    timeoutTraces: number;
    runningTraces?: number;
  }
): Array<{ name: string; value: number; color?: string }> {
  const data = [
    { name: '成功', value: statistics.successTraces, color: '#52c41a' },
    { name: '错误', value: statistics.errorTraces, color: '#f5222d' },
    { name: '超时', value: statistics.timeoutTraces, color: '#fa8c16' }
  ];
  
  if (statistics.runningTraces) {
    data.push({ name: '运行中', value: statistics.runningTraces, color: '#1890ff' });
  }
  
  return data.filter(item => item.value > 0);
}

/**
 * 格式化持续时间分布数据
 */
export function formatDurationDistributionData(
  traces: Trace[]
): Array<{ name: string; value: number; color?: string }> {
  const distribution = {
    '0-100ms': 0,
    '100ms-1s': 0,
    '1s-5s': 0,
    '5s-10s': 0,
    '>10s': 0
  };
  
  traces.forEach(trace => {
    const durationMs = trace.duration / 1000;
    
    if (durationMs < 100) {
      distribution['0-100ms']++;
    } else if (durationMs < 1000) {
      distribution['100ms-1s']++;
    } else if (durationMs < 5000) {
      distribution['1s-5s']++;
    } else if (durationMs < 10000) {
      distribution['5s-10s']++;
    } else {
      distribution['>10s']++;
    }
  });
  
  return Object.entries(distribution).map(([name, value]) => ({
    name,
    value,
    color: getDurationColor(name === '0-100ms' ? 50000 : 
                          name === '100ms-1s' ? 500000 : 
                          name === '1s-5s' ? 3000000 : 
                          name === '5s-10s' ? 7500000 : 15000000)
  }));
}
