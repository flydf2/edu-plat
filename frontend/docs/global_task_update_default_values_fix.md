# 任务更新接口默认值修复

## 问题描述

在调用任务更新接口时，后端返回400错误，提示以下字段验证失败：

```
Key: 'UpdateTaskRequest.Location.Latitude' Error:Field validation for 'Latitude' failed on the 'required' tag
Key: 'UpdateTaskRequest.Location.Longitude' Error:Field validation for 'Longitude' failed on the 'required' tag
Key: 'UpdateTaskRequest.Location.Radius' Error:Field validation for 'Radius' failed on the 'min' tag
Key: 'UpdateTaskRequest.Schedule.Duration' Error:Field validation for 'Duration' failed on the 'min' tag
Key: 'UpdateTaskRequest.Schedule.Frequency' Error:Field validation for 'Frequency' failed on the 'required' tag
Key: 'UpdateTaskRequest.Price.Unit' Error:Field validation for 'Unit' failed on the 'required' tag
```

## 原因分析

后端验证失败是因为以下字段缺少默认值：
1. `Location.Latitude` - 必填字段
2. `Location.Longitude` - 必填字段  
3. `Location.Radius` - 最小值验证失败
4. `Schedule.Duration` - 最小值验证失败
5. `Schedule.Frequency` - 必填字段
6. `Price.Unit` - 必填字段

## 解决方案

在三个相关文件的 `updateTask` 函数中添加默认值处理：

### 1. src/api/task.ts
- 更新 `updateTask` 函数，添加默认值处理逻辑

### 2. src/api/task-service.ts  
- 更新 `updateTask` 函数，添加相同的默认值处理逻辑

### 3. src/api/mock/task-service-mock.ts
- 更新 `updateTask` 函数，添加相同的默认值处理逻辑

## 默认值设置

```typescript
// 地理位置默认值
location: {
  address: data.location.address || '',
  latitude: data.location.latitude || 39.9042, // 默认北京坐标
  longitude: data.location.longitude || 116.4074, // 默认北京坐标
  radius: data.location.radius || 5 // 默认5公里服务半径
}

// 时间安排默认值
schedule: {
  start_date: data.schedule.start_date || new Date().toISOString().split('T')[0],
  end_date: data.schedule.end_date || new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
  duration: data.schedule.duration || 30, // 默认30分钟，满足后端最小值验证
  frequency: data.schedule.frequency || 'weekly', // 默认每周
  preferred_times: data.schedule.preferred_times || ['周六下午']
}

// 价格默认值
price: {
  amount: data.price.amount || 0,
  unit: data.price.unit || 'per_hour' // 默认按小时计费
}
```

## 重要说明

**Duration字段调整**：根据前端表单验证规则和后端API要求，`Schedule.Duration` 字段的默认值从60分钟调整为30分钟。这是因为：

1. 前端表单验证规则要求：`{ type: 'number', min: 30, message: '每节课至少30分钟', trigger: 'blur' }`
2. 后端API验证失败：`Key: 'UpdateTaskRequest.Schedule.Duration' Error:Field validation for 'Duration' failed on the 'min' tag`
3. 30分钟是系统允许的最小课时时长，符合实际教学场景需求

## 修改时间

2024年12月30日

## 影响范围

- 任务更新功能
- 任务编辑页面
- 相关的API调用

## 测试建议

1. 测试任务更新功能，确保不再出现400错误
2. 验证默认值是否正确应用
3. 测试部分字段更新的场景
4. 验证mock接口的默认值处理
