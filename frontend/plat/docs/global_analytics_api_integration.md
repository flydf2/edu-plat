# Analytics 页面 API 集成说明

## 概述
本文档记录了 `/System/Volumes/Data/webcode/service-edt-plat/frontend/src/views/teacher/Analytics.vue` 文件中去除测试数据并集成真实 API 的修改过程。

## 修改内容
1. **移除测试数据**：删除了 `fetchAnalyticsData` 函数中的 `mockResponse` 对象及所有模拟数据
2. **集成真实 API**：使用 `courseAPI.getAnalyticsData` 调用真实接口获取数据
3. **数据处理**：将 API 返回的数据应用到统计卡片、图表和表格组件中

## 代码实现
### API 调用部分
```javascript
// 获取课程分析数据
const fetchAnalyticsData = async () => {
  try {
    // 调用真实API
    const response = await courseAPI.getAnalyticsData({ timeRange: timeRange.value })

    // 更新统计数据
    stats.value = response.stats

    // 更新学生活跃度数据
    studentActivity.value = response.studentActivity

    // 更新图表
    updateProgressChart(response.progressData)
    updateRatingChart(response.ratingData)
  } catch (error) {
    console.error('获取分析数据失败:', error)
    // 可以添加错误提示给用户
    ElMessage.error('获取分析数据失败，请稍后重试')
  }
}
```

### 接口参数
- `timeRange`: 时间范围筛选参数，可选值为 '7d'（近7天）、'30d'（近30天）、'term'（本学期）

### 响应数据结构
```typescript
interface AnalyticsResponse {
  stats: {
    totalStudents: number;          // 总学生数
    studentChange: number;          // 学生数变化百分比
    averageCompletionRate: number;  // 平均完成率
    completionChange: number;       // 完成率变化百分比
    averageRating: number;          // 平均评分
    ratingChange: number;           // 评分变化
    activityRate: number;           // 活跃度
    activityChange: number;         // 活跃度变化百分比
  };
  progressData: Array<{
    date: string;                   // 日期
    completion: number;             // 完成率
  }>;
  ratingData: Array<{
    name: string;                   // 评分等级
    value: number;                  // 数量
  }>;
  studentActivity: Array<{
    rank: number;                   // 排名
    name: string;                   // 学生姓名
    id: string;                     // 学号
    progress: number;               // 完成进度
    activity: number;               // 活跃度
    lastActive: string;             // 最后活跃时间
  }>;
}
```

## 错误处理
添加了基本的错误捕获和控制台日志记录。在实际应用中，可以进一步完善错误处理机制，例如：
1. 添加加载状态指示器
2. 当 API 调用失败时显示友好的错误信息
3. 实现数据缓存或重试机制

## 后续优化建议
1. 添加数据加载状态和骨架屏
2. 实现请求超时处理
3. 增加数据缓存策略，减少重复请求
4. 优化图表渲染性能，特别是在数据量较大时
5. 添加更多的筛选条件和数据维度