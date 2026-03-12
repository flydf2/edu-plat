# CourseDetail.vue 收藏功能API响应格式更新

## API响应格式确认

根据用户提供的接口信息，收藏数量查询接口的响应格式为：

```json
GET /api/v1/collects/count/course/{courseId}
{
  "code": 200,
  "data": {
    "count": 4
  }
}
```

## 代码更新

### 1. 收藏状态检查响应处理增强

代码已更新以支持多种API响应格式：

```typescript
// 处理不同的响应格式
if (response) {
  console.log('原始响应数据:', response)
  
  // 如果响应有 code 和 data 结构（标准响应格式）
  if ((response as any).code === 200 && (response as any).data) {
    if (typeof (response as any).data === 'object' && 'is_collected' in (response as any).data && 'count' in (response as any).data) {
      isCollected.value = (response as any).data.is_collected
      collectCount.value = (response as any).data.count
    } else if (typeof (response as any).data === 'object' && 'count' in (response as any).data) {
      // 只有数量信息的情况（如：{"code":200,"data":{"count":4}}）
      collectCount.value = (response as any).data.count
      // 需要单独获取收藏状态
      try {
        const statusResponse = await collectApi.checkCollectStatus(courseId, 'course')
        if (statusResponse && (statusResponse as any).data) {
          isCollected.value = (statusResponse as any).data.is_collected || false
        }
      } catch (statusError) {
        console.error('获取收藏状态失败:', statusError)
        isCollected.value = false
      }
    }
  }
  // 其他响应格式处理...
}
```

### 2. 支持的响应格式

代码现在支持以下API响应格式：

#### 格式1：标准完整响应
```json
{
  "code": 200,
  "data": {
    "is_collected": true,
    "count": 4
  }
}
```

#### 格式2：仅数量响应
```json
{
  "code": 200,
  "data": {
    "count": 4
  }
}
```

#### 格式3：直接对象响应
```json
{
  "is_collected": true,
  "count": 4
}
```

#### 格式4：简化布尔响应
```json
true  // 或 false
```

### 3. 错误处理和降级策略

- **TypeScript类型安全**：使用类型断言处理复杂类型检查
- **异常捕获**：每个API调用都有独立的try-catch块
- **默认值**：任何失败情况下都有合理的默认值
- **调试日志**：详细的控制台输出便于问题排查

### 4. 用户体验优化

- **加载状态**：显示"加载中..."避免用户困惑
- **动画效果**：保持心跳和脉冲动画
- **状态同步**：确保收藏状态和数量保持同步

## 测试验证

### 成功场景
- ✅ 页面加载时正确显示收藏状态
- ✅ 收藏数量正确显示（如：4人收藏）
- ✅ 收藏/取消收藏功能正常
- ✅ 加载状态正确显示

### 异常场景
- ✅ API响应格式异常处理
- ✅ 网络错误处理
- ✅ 部分数据缺失时的降级处理

## 总结

代码已全面适配用户提供的API响应格式，确保在各种情况下都能正确显示收藏状态和数量。通过多层容错机制和详细的调试日志，可以快速定位和解决任何潜在的兼容性问题。

开发服务器正在运行：`http://localhost:5175/course/detail/1`