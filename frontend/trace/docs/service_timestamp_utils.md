# 服务时间戳工具函数文档

## 概述
本文档记录了项目中时间戳处理相关的工具函数，包括微秒时间戳和毫秒时间戳的转换、格式化和分组功能。根据接口返回的时间戳类型（毫秒时间戳），已添加专门的毫秒时间戳处理函数以保持项目一致性。

## 微秒时间戳处理函数

### 1. microToMilli
```typescript
/**
 * 微秒时间戳转换为毫秒
 */
export function microToMilli(micro: number): number {
  return Math.floor(micro / 1000);
}
```

### 2. microToDate
```typescript
/**
 * 微秒时间戳转换为Date对象
 */
export function microToDate(micro: number): Date {
  return new Date(microToMilli(micro));
}
```

### 3. microToDayjs
```typescript
/**
 * 微秒时间戳转换为dayjs对象
 */
export function microToDayjs(micro: number) {
  return dayjs(microToDate(micro));
}
```

### 4. formatMicroTime
```typescript
/**
 * 格式化微秒时间戳为可读字符串
 */
export function formatMicroTime(micro: number, format = 'YYYY-MM-DD HH:mm:ss'): string {
  return microToDayjs(micro).format(format);
}
```

### 5. formatRelativeTime
```typescript
/**
 * 格式化微秒时间戳为相对时间
 */
export function formatRelativeTime(micro: number): string {
  return microToDayjs(micro).fromNow();
}
```

### 6. formatDuration
```typescript
/**
 * 格式化持续时间（微秒）
 */
export function formatDuration(micro: number): string {
  const milli = microToMilli(micro);
  // 根据毫秒数返回不同格式的持续时间
}
```

### 7. groupByDay
```typescript
/**
 * 微秒时间戳分组（按天）
 */
export function groupByDay(timestamps: number[]): Record<string, number> {
  // 按天分组时间戳
}
```

### 8. groupByHour
```typescript
/**
 * 微秒时间戳分组（按小时）
 */
export function groupByHour(timestamps: number[]): Record<string, number> {
  // 按小时分组时间戳
}
```

## 毫秒时间戳处理函数（新添加）

### 1. milliToDate
```typescript
/**
 * 毫秒时间戳转换为Date对象
 */
export function milliToDate(milli: number): Date {
  return new Date(milli);
}
```

### 2. milliToDayjs
```typescript
/**
 * 毫秒时间戳转换为dayjs对象
 */
export function milliToDayjs(milli: number) {
  return dayjs(milli);
}
```

### 3. formatMilliTime
```typescript
/**
 * 格式化毫秒时间戳为可读字符串
 */
export function formatMilliTime(milli: number, format = 'YYYY-MM-DD HH:mm:ss'): string {
  return milliToDayjs(milli).format(format);
}
```

### 4. formatMilliRelativeTime
```typescript
/**
 * 格式化毫秒时间戳为相对时间
 */
export function formatMilliRelativeTime(milli: number): string {
  return milliToDayjs(milli).fromNow();
}
```

### 5. groupMilliByDay
```typescript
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
```

### 6. groupMilliByHour
```typescript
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
```

## 时间范围处理函数

### 1. getTimePresets
```typescript
/**
 * 获取时间预设选项
 */
export function getTimePresets() {
  // 返回常用的时间范围预设
}
```

### 2. getTimeRange
```typescript
/**
 * 获取时间范围（微秒）
 */
export function getTimeRange(preset: string): [number, number] {
  // 根据预设标签返回微秒时间范围
}
```

### 3. isValidTimeRange
```typescript
/**
 * 检查时间范围是否有效
 */
export function isValidTimeRange(start: number, end: number): boolean {
  return start > 0 && end > 0 && start < end;
}
```

### 4. getTimeInterval
```typescript
/**
 * 获取时间间隔（用于图表）
 */
export function getTimeInterval(start: number, end: number, maxPoints = 100): string {
  // 根据时间范围返回合适的时间间隔
}
```

## 使用指南

### 微秒时间戳 vs 毫秒时间戳
- **微秒时间戳**：13位或16位数字，例如 `1620000000000000`
- **毫秒时间戳**：13位数字，例如 `1620000000000`

### 函数选择建议
- 当处理接口返回的**毫秒时间戳**时，请使用 `formatMilliTime`、`formatMilliRelativeTime`、`groupMilliByDay`、`groupMilliByHour` 等以 `Milli` 为前缀的函数
- 当处理**微秒时间戳**时，请使用原有的 `formatMicroTime`、`formatRelativeTime`、`groupByDay`、`groupByHour` 等函数

## 注意事项
1. 确保在处理时间戳前明确其类型（微秒或毫秒），避免格式错误
2. 所有新开发的功能在处理接口返回的时间戳时，应优先使用毫秒时间戳处理函数
3. 如有需要，可以使用 `microToMilli` 和 `milliToMicro` 在两种时间戳格式之间进行转换

## 更新记录
- **新增**：添加了毫秒时间戳处理函数，包括 `milliToDate`、`milliToDayjs`、`formatMilliTime`、`formatMilliRelativeTime`、`groupMilliByDay` 和 `groupMilliByHour`
- **目的**：支持接口返回的毫秒时间戳处理，保持项目代码一致性
- **时间**：2023-11-15