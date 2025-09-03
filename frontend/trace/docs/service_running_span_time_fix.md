# 运行中Span的时间显示问题修复

## 问题概述

在TraceDetail组件和SpanTree组件中，当span处于运行中状态时（`status: "running"`），API返回的数据中`endTime`和`duration`字段值为0。目前的时间格式化逻辑无法正确处理这种特殊情况，会导致时间显示异常。

## 原因分析

API返回的运行中span数据格式如下：
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "spanId": "de16d737690ef96e",
      "traceId": "cf070bd251b7b69d50c44238f1cb7eac",
      "serviceName": "test-service-5",
      "operationName": "test-operation-5",
      "startTime": 1755695907338725,
      "endTime": 0,
      "duration": 0,
      "status": "running",
      "tags": {
        "index": 5,
        "test": true
      },
      "createdAt": 1755695907,
      "updatedAt": 1755695907
    }
  ],
  "timestamp": 1755697661
}
```

当`endTime`为0时，直接使用`formatTime`或`formatMicroTime`函数会显示错误的时间（通常是1970年1月1日）。
当`duration`为0时，直接使用`formatDuration`或`formatMicroDuration`函数会显示"0ms"或类似的不准确信息。

## 修复方案

为了解决这个问题，我们在时间格式化函数中添加了对0值的特殊处理逻辑，当检测到0值时，直接返回"运行中"文本，而不是尝试格式化时间戳。

### 具体修改

1. 在`TreeNode.vue`组件中修改了`formatDuration`和`formatTime`函数：
   ```typescript
   const formatDuration = (duration: number) => {
     // 对于运行中状态的span，duration为0
     if (duration === 0) {
       return '运行中';
     }
     
     // 原有逻辑...
   };
   
   const formatTime = (timestamp: number) => {
     // 对于运行中状态的span，endTime为0
     if (timestamp === 0) {
       return '运行中';
     }
     
     // 原有逻辑...
   };
   ```

2. 在`TraceDetail.vue`组件中修改了`formatTime`和`formatDuration`函数：
   ```typescript
   const formatTime = (timestamp: number) => {
     // API返回的是微秒级时间戳，对于运行中状态的span，endTime为0
     if (timestamp === 0) {
       return '运行中';
     }
     
     return formatMicroTime(timestamp, 'YYYY-MM-DD HH:mm:ss.SSS');
   };
   
   const formatDuration = (duration: number) => {
     // API返回的duration是微秒，对于运行中状态的span，duration为0
     if (duration === 0) {
       return '运行中';
     }
     
     return formatMicroDuration(duration);
   };
   ```

## 验证结果

执行`npm run build`命令验证修改是否成功，构建过程没有出现任何编译错误，构建成功完成（退出码为0）。

## 后续建议

1. 考虑在`src/utils/time.ts`中添加专门处理运行中状态的时间格式化工具函数，以便在整个应用中统一使用。
2. 建议在API文档中明确说明运行中span的特殊数据格式，以便前端开发人员了解并正确处理。

- **时间**：2023-11-15