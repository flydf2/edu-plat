import dayjs from 'dayjs';
import 'dayjs/locale/zh-cn';
import relativeTime from 'dayjs/plugin/relativeTime';

// 应用插件
dayjs.extend(relativeTime);

// 设置中文语言
dayjs.locale('zh-cn');

/**
 * 微秒时间戳转换为毫秒
 */
export function microToMilli(micro: number): number {
  return Math.floor(micro / 1000);
}

/**
 * 毫秒时间戳转换为微秒
 */
export function milliToMicro(milli: number): number {
  return milli * 1000;
}

/**
 * 微秒时间戳转换为Date对象
 */
export function microToDate(micro: number): Date {
  return new Date(microToMilli(micro));
}

/**
 * 微秒时间戳转换为dayjs对象
 */
export function microToDayjs(micro: number) {
  return dayjs(microToDate(micro));
}

/**
 * 格式化微秒时间戳为可读字符串
 */
export function formatMicroTime(micro: number, format = 'YYYY-MM-DD HH:mm:ss'): string {
  return microToDayjs(micro).format(format);
}

/**
 * 格式化微秒时间戳为相对时间
 */
export function formatRelativeTime(micro: number): string {
  return microToDayjs(micro).fromNow();
}

/**
 * 格式化持续时间（微秒）
 */
export function formatDuration(micro: number): string {
  const milli = microToMilli(micro);
  
  if (milli < 1000) {
    return `${milli}ms`;
  }
  
  if (milli < 60000) {
    return `${(milli / 1000).toFixed(2)}s`;
  }
  
  if (milli < 3600000) {
    const minutes = Math.floor(milli / 60000);
    const seconds = Math.floor((milli % 60000) / 1000);
    return `${minutes}m ${seconds}s`;
  }
  
  const hours = Math.floor(milli / 3600000);
  const minutes = Math.floor((milli % 3600000) / 60000);
  return `${hours}h ${minutes}m`;
}

/**
 * 获取时间预设选项
 */
export function getTimePresets() {
  const now = dayjs();
  
  return [
    {
      label: '最近1小时',
      value: [now.subtract(1, 'hour').valueOf(), now.valueOf()] as [number, number]
    },
    {
      label: '最近6小时',
      value: [now.subtract(6, 'hours').valueOf(), now.valueOf()] as [number, number]
    },
    {
      label: '最近24小时',
      value: [now.subtract(24, 'hours').valueOf(), now.valueOf()] as [number, number]
    },
    {
      label: '最近7天',
      value: [now.subtract(7, 'days').valueOf(), now.valueOf()] as [number, number]
    },
    {
      label: '最近30天',
      value: [now.subtract(30, 'days').valueOf(), now.valueOf()] as [number, number]
    },
    {
      label: '今天',
      value: [now.startOf('day').valueOf(), now.endOf('day').valueOf()] as [number, number]
    },
    {
      label: '昨天',
      value: [
        now.subtract(1, 'day').startOf('day').valueOf(),
        now.subtract(1, 'day').endOf('day').valueOf()
      ] as [number, number]
    },
    {
      label: '本周',
      value: [now.startOf('week').valueOf(), now.endOf('week').valueOf()] as [number, number]
    },
    {
      label: '本月',
      value: [now.startOf('month').valueOf(), now.endOf('month').valueOf()] as [number, number]
    }
  ];
}

/**
 * 获取时间范围（微秒）
 */
export function getTimeRange(preset: string): [number, number] {
  const presets = getTimePresets();
  const found = presets.find(p => p.label === preset);
  
  if (found) {
    return [milliToMicro(found.value[0]), milliToMicro(found.value[1])];
  }
  
  // 默认返回最近24小时
  const now = dayjs();
  return [
    milliToMicro(now.subtract(24, 'hours').valueOf()),
    milliToMicro(now.valueOf())
  ];
}

/**
 * 检查时间范围是否有效
 */
export function isValidTimeRange(start: number, end: number): boolean {
  return start > 0 && end > 0 && start < end;
}

/**
 * 获取时间间隔（用于图表）
 */
export function getTimeInterval(start: number, end: number, maxPoints = 100): string {
  const duration = end - start;
  const durationMs = microToMilli(duration);
  
  if (durationMs <= 3600000) { // 1小时内
    return '1m';
  } else if (durationMs <= 86400000) { // 24小时内
    return '1h';
  } else if (durationMs <= 604800000) { // 7天内
    return '1d';
  } else {
    return '1d';
  }
}

/**
 * 时间戳分组（按天）
 */
export function groupByDay(timestamps: number[]): Record<string, number> {
  const groups: Record<string, number> = {};
  
  timestamps.forEach(timestamp => {
    const date = formatMicroTime(timestamp, 'YYYY-MM-DD');
    groups[date] = (groups[date] || 0) + 1;
  });
  
  return groups;
}

/**
 * 时间戳分组（按小时）
 */
export function groupByHour(timestamps: number[]): Record<string, number> {
  const groups: Record<string, number> = {};
  
  timestamps.forEach(timestamp => {
    const date = formatMicroTime(timestamp, 'YYYY-MM-DD HH:00');
    groups[date] = (groups[date] || 0) + 1;
  });
  
  return groups;
}

/**
 * 毫秒时间戳转换为Date对象
 */
export function milliToDate(milli: number): Date {
  return new Date(milli);
}

/**
 * 毫秒时间戳转换为dayjs对象
 */
export function milliToDayjs(milli: number) {
  return dayjs(milli);
}

/**
 * 格式化毫秒时间戳为可读字符串
 */
export function formatMilliTime(milli: number, format = 'YYYY-MM-DD HH:mm:ss'): string {
  return milliToDayjs(milli).format(format);
}

/**
 * 格式化毫秒时间戳为相对时间
 */
export function formatMilliRelativeTime(milli: number): string {
  return milliToDayjs(milli).fromNow();
}

/**
 * 毫秒时间戳分组（按天）
 */
export function groupMilliByDay(timestamps: number[]): Record<string, number> {
  const groups: Record<string, number> = {};
  
  timestamps.forEach(timestamp => {
    const date = formatMilliTime(timestamp, 'YYYY-MM-DD');
    groups[date] = (groups[date] || 0) + 1;
  });
  
  return groups;
}

/**
 * 毫秒时间戳分组（按小时）
 */
export function groupMilliByHour(timestamps: number[]): Record<string, number> {
  const groups: Record<string, number> = {};
  
  timestamps.forEach(timestamp => {
    const date = formatMilliTime(timestamp, 'YYYY-MM-DD HH:00');
    groups[date] = (groups[date] || 0) + 1;
  });
  
  return groups;
}
