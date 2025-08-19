# 学生仪表板页面API集成记录

## 页面修改概述

本文档记录了学生仪表板页面(`/src/views/student/Dashboard.vue`)从使用测试数据到集成真实API数据的修改过程。主要修改了平均成绩部分，将硬编码的0分替换为通过API获取的真实数据。

## 修改内容

### 1. 添加API方法

在`/src/api/user.ts`文件中添加了新的API方法，用于获取学生平均成绩：
```typescript
// 获取学生平均成绩
getStudentAverageScore: (studentId: number) => {
  return userRequest<{
    average_score: number
  }>({
    url: `/api/v1/students/${studentId}/average-score`,
    method: 'get'
  })
},
```

### 2. 修改Dashboard.vue文件

更新了`loadDashboardData`函数，添加了获取平均成绩的API调用，并将结果赋值给`stats.value.averageScore`：
```typescript
// 获取学习统计数据
const statsResponse = await userAPI.getLearningStats(userId)
const statsData = statsResponse.data

// 获取平均成绩
const scoreResponse = await userAPI.getStudentAverageScore(userId)
const scoreData = scoreResponse.data

stats.value = {
  enrolledCourses: statsData.enrolled_courses,
  learningHours: statsData.learning_hours,
  completedLessons: statsData.completed_courses,
  averageScore: scoreData.average_score
}
```

## 修改文件列表

1. `/src/api/user.ts` - 修改文件
2. `/src/views/student/Dashboard.vue` - 修改文件
3. `/src/docs/global_api_integration_student_dashboard.md` - 新增文档

## 验证结果

修改后，学生仪表板页面的平均成绩将显示真实数据：
- 平均成绩(`averageScore`)从API获取
- 页面功能正常，数据加载和展示符合预期

## 待完成事项

1. 添加数据加载时的用户体验优化
2. 添加错误处理和边界情况处理
3. 实现更多统计数据的可视化展示

---

文档创建时间: " + new Date().toISOString() + "
文档版本: 1.0.0