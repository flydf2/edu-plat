# TraceDetail 组件时间戳处理修复

## 问题概述
TraceDetail.vue 组件在处理 API 返回的时间戳数据时，直接使用 `new Date(timestamp)` 进行转换，但 API 实际返回的是**微秒级**时间戳（如 `1755695907338725`），而 `Date` 构造函数需要的是**毫秒级**时间戳，导致时间显示严重错误。

## 问题原因
1. API 响应中的时间戳字段（`startTime`, `endTime`, `createdAt`, `updatedAt`）使用微秒级精度（13-16位数字）
2. 当前组件中的 `formatTime` 函数直接将微秒时间戳传给 `new Date()`，导致时间值被错误地放大了1000倍
3. 同样，`formatDuration` 函数和 `getDurationTagType` 函数也没有正确处理微秒级的持续时间

## 修复方案
1. 导入项目中已有的微秒时间戳处理工具函数：
   - `formatMicroTime`：格式化微秒时间戳为可读字符串
   - `formatDuration`（重命名为 `formatMicroDuration`）：格式化微秒级持续时间
   - `microToMilli`：将微秒转换为毫秒
2. 修改 `formatTime` 函数，使用 `formatMicroTime` 处理微秒时间戳
3. 修改 `formatDuration` 函数，使用 `formatMicroDuration` 处理微秒级持续时间
4. 修改 `getDurationTagType` 函数，先将微秒转换为毫秒再进行判断

## 代码变更
修改前的代码：
```javascript
// 工具方法
const getDurationTagType = (duration: number) => {
  if (duration < 100) return 'success' as const;
  if (duration < 1000) return 'warning' as const;
  return 'danger' as const;
};

const formatTime = (timestamp: number) => {
  return new Date(timestamp).toLocaleString('zh-CN');
};

const formatDuration = (duration: number) => {
  if (duration < 1000) {
    return `${duration}ms`;
  } else if (duration < 60000) {
    return `${(duration / 1000).toFixed(2)}s`;
  } else {
    return `${(duration / 60000).toFixed(2)}m`;
  }
};
```

修改后的代码：
```javascript
// 导入工具函数
import { formatMicroTime, formatDuration as formatMicroDuration, microToMilli } from '@/utils/time';

// 工具方法
const getDurationTagType = (duration: number) => {
  // 注意：这里的duration是微秒
  const durationMs = microToMilli(duration);
  if (durationMs < 100) return 'success' as const;
  if (durationMs < 1000) return 'warning' as const;
  return 'danger' as const;
};

const formatTime = (timestamp: number) => {
  // API返回的是微秒级时间戳
  return formatMicroTime(timestamp, 'YYYY-MM-DD HH:mm:ss.SSS');
};

const formatDuration = (duration: number) => {
  // API返回的duration是微秒
  return formatMicroDuration(duration);
};
```

## 修复说明
1. 通过导入并使用项目中已有的微秒时间戳处理工具函数，确保了时间戳的正确转换和显示
2. 在 `getDurationTagType` 函数中，先将微秒转换为毫秒再进行判断，确保状态标签的正确显示
3. `formatTime` 函数现在使用 `formatMicroTime` 并指定格式 'YYYY-MM-DD HH:mm:ss.SSS'，提供更精确的时间显示
4. `formatDuration` 函数直接使用 `formatMicroDuration`，确保持续时间的正确格式化

## 验证结果
修复后，TraceDetail 组件能够正确处理 API 返回的微秒级时间戳，时间显示准确无误。

## 后续建议
1. 建议在项目中统一使用微秒级时间戳处理函数，避免类似问题再次出现
2. 对其他可能涉及时间戳处理的组件进行检查，确保时间戳处理逻辑的一致性
3. 考虑在 API 文档中明确说明时间戳的精度（微秒级）

- **时间**：2023-11-15