import type { TraceStatus } from '@/types';

// 预定义的颜色调色板
const SERVICE_COLORS = [
  '#1890ff', '#52c41a', '#faad14', '#f5222d', '#722ed1',
  '#13c2c2', '#eb2f96', '#fa8c16', '#a0d911', '#2f54eb',
  '#fa541c', '#fa7d19', '#faad14', '#a0d911', '#52c41a',
  '#13c2c2', '#1890ff', '#722ed1', '#eb2f96', '#fa8c16'
];

const STATUS_COLORS: Record<TraceStatus, string> = {
  running: '#1890ff',   // 蓝色 - 运行中
  success: '#52c41a',   // 绿色 - 成功
  error: '#f5222d',     // 红色 - 错误
  timeout: '#fa8c16'    // 橙色 - 超时
};

const DURATION_COLORS = {
  fast: '#52c41a',      // 绿色 - 快速 (< 100ms)
  normal: '#1890ff',    // 蓝色 - 正常 (100ms - 1s)
  slow: '#faad14',      // 黄色 - 慢 (1s - 5s)
  verySlow: '#fa8c16',  // 橙色 - 很慢 (5s - 10s)
  timeout: '#f5222d'    // 红色 - 超时 (> 10s)
};

/**
 * 获取服务对应的颜色
 */
export function getServiceColor(serviceName: string): string {
  // 使用服务名称的哈希值来确定颜色
  let hash = 0;
  for (let i = 0; i < serviceName.length; i++) {
    const char = serviceName.charCodeAt(i);
    hash = ((hash << 5) - hash) + char;
    hash = hash & hash; // 转换为32位整数
  }
  
  const index = Math.abs(hash) % SERVICE_COLORS.length;
  return SERVICE_COLORS[index];
}

/**
 * 获取状态对应的颜色
 */
export function getStatusColor(status: TraceStatus): string {
  return STATUS_COLORS[status] || '#d9d9d9';
}

/**
 * 获取持续时间对应的颜色
 */
export function getDurationColor(duration: number): string {
  const durationMs = duration / 1000; // 转换为毫秒
  
  if (durationMs < 100) {
    return DURATION_COLORS.fast;
  } else if (durationMs < 1000) {
    return DURATION_COLORS.normal;
  } else if (durationMs < 5000) {
    return DURATION_COLORS.slow;
  } else if (durationMs < 10000) {
    return DURATION_COLORS.verySlow;
  } else {
    return DURATION_COLORS.timeout;
  }
}

/**
 * 获取服务颜色映射
 */
export function getServiceColorMap(services: string[]): Record<string, string> {
  const colorMap: Record<string, string> = {};
  
  services.forEach(service => {
    colorMap[service] = getServiceColor(service);
  });
  
  return colorMap;
}

/**
 * 生成渐变色
 */
export function generateGradientColors(baseColor: string, count: number): string[] {
  const colors: string[] = [];
  
  for (let i = 0; i < count; i++) {
    const alpha = 0.3 + (0.7 * i / (count - 1));
    colors.push(hexToRgba(baseColor, alpha));
  }
  
  return colors;
}

/**
 * 十六进制颜色转换为RGBA
 */
export function hexToRgba(hex: string, alpha: number): string {
  const r = parseInt(hex.slice(1, 3), 16);
  const g = parseInt(hex.slice(3, 5), 16);
  const b = parseInt(hex.slice(5, 7), 16);
  
  return `rgba(${r}, ${g}, ${b}, ${alpha})`;
}

/**
 * 获取对比色（用于文字）
 */
export function getContrastColor(backgroundColor: string): string {
  // 简单的对比色计算
  const hex = backgroundColor.replace('#', '');
  const r = parseInt(hex.substr(0, 2), 16);
  const g = parseInt(hex.substr(2, 2), 16);
  const b = parseInt(hex.substr(4, 2), 16);
  
  const brightness = (r * 299 + g * 587 + b * 114) / 1000;
  
  return brightness > 128 ? '#000000' : '#ffffff';
}

/**
 * 获取图表主题色
 */
export function getChartThemeColors(): string[] {
  return [
    '#1890ff', '#52c41a', '#faad14', '#f5222d', '#722ed1',
    '#13c2c2', '#eb2f96', '#fa8c16', '#a0d911', '#2f54eb'
  ];
}

/**
 * 获取状态标签样式
 */
export function getStatusTagStyle(status: TraceStatus) {
  const color = getStatusColor(status);
  
  return {
    backgroundColor: hexToRgba(color, 0.1),
    color: color,
    borderColor: color
  };
}

/**
 * 获取服务标签样式
 */
export function getServiceTagStyle(serviceName: string) {
  const color = getServiceColor(serviceName);
  
  return {
    backgroundColor: hexToRgba(color, 0.1),
    color: color,
    borderColor: color
  };
}

/**
 * 获取持续时间标签样式
 */
export function getDurationTagStyle(duration: number) {
  const color = getDurationColor(duration);
  
  return {
    backgroundColor: hexToRgba(color, 0.1),
    color: color,
    borderColor: color
  };
}
