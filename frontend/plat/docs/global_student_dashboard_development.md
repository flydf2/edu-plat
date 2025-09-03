# 学生仪表板页面开发文档

## 页面概述
学生仪表板是学生用户登录系统后的首页，提供学习统计、近期课程和学习进度等核心信息的集中展示，帮助学生快速了解自己的学习状态和规划学习计划。

## 功能特点
1. **用户欢迎区域**：显示欢迎信息和当前登录用户名
2. **学习统计卡片**：展示已报名课程、学习时长、已完成课时和平均成绩四个核心指标
3. **近期课程表格**：展示即将开始的课程，支持查看课程详情和进入课堂
4. **学习进度卡片**：展示各课程的完成进度，支持继续学习功能
5. **响应式设计**：适配不同屏幕尺寸的设备

## 技术实现
- **前端框架**：Vue 3 Composition API
- **编程语言**：TypeScript
- **UI组件库**：Element Plus
- **状态管理**：Pinia
- **API集成**：通过userAPI和courseAPI获取数据

## 代码结构
```vue
<template>
  <!-- 页面模板结构 -->
</template>

<script setup lang="ts">
  // 导入依赖
  // 定义类型
  // 声明响应式变量
  // 实现数据加载和业务逻辑
</script>

<style lang="scss" scoped>
  // 页面样式
</style>
```

## 核心功能实现
### 1. 数据加载
```typescript
const loadDashboardData = async () => {
  try {
    // 获取用户信息
    const userInfoResponse = await userAPI.getUserProfile()
    const userInfo = userInfoResponse.data
    username.value = userInfo.real_name || userInfo.username
    const userId = userInfo.id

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

    // 获取近期课程数据
    const upcomingResponse = await courseAPI.getUpcomingClasses(userId)
    const upcomingData = upcomingResponse.data
    upcomingClasses.value = upcomingData.map((item: any) => ({
      id: item.id,
      courseName: item.course_name,
      teacherName: item.teacher_name,
      date: item.date,
      time: `${item.start_time}-${item.end_time}`
    }))

    // 获取课程进度数据
    const progressResponse = await courseAPI.getCourseProgress(userId)
    const progressData = progressResponse.data
    progressCourses.value = progressData.map((item: any) => ({
      id: item.course_id,
      name: item.course_name,
      teacher: item.teacher_name,
      progress: item.progress
    }))
  } catch (error) {
    ElMessage.error('加载仪表板数据失败')
    console.error('加载仪表板数据失败:', error)
  }
}
```

### 2. 类型定义
```typescript
declare interface DashboardStats {
  enrolledCourses: number
  learningHours: number
  completedLessons: number
  averageScore: number
}

declare interface UpcomingClass {
  id: number
  courseName: string
  teacherName: string
  date: string
  time: string
}

declare interface CourseProgress {
  id: number
  name: string
  teacher: string
  progress: number
}
```

### 3. 页面交互
```typescript
// 加入课堂
const joinClass = (classId: number) => {
  ElMessage.success(`加入课程 ID: ${classId}`)
  // 实际应用中，这里应该跳转到课堂页面
}

// 继续学习
const continueLearning = (courseId: number) => {
  ElMessage.success(`继续学习课程 ID: ${courseId}`)
  // 实际应用中，这里应该跳转到课程学习页面
}
```

## 数据结构
### API响应数据结构
1. **学习统计数据**
```json
{
  "enrolled_courses": 5,
  "learning_hours": 42.5,
  "completed_courses": 12
}
```

2. **平均成绩数据**
```json
{
  "average_score": 85.6
}
```

3. **近期课程数据**
```json
[
  {
    "id": 1,
    "course_name": "高等数学",
    "teacher_name": "张教授",
    "date": "2023-11-15",
    "start_time": "09:00",
    "end_time": "11:30"
  }
]
```

4. **课程进度数据**
```json
[
  {
    "course_id": 1,
    "course_name": "高等数学",
    "teacher_name": "张教授",
    "progress": 75
  }
]
```

## 后续优化建议
1. 添加数据筛选功能，允许按时间范围筛选统计数据
2. 实现图表可视化，展示学习趋势和成绩分布
3. 增加课程搜索和分类功能
4. 优化移动端体验，添加手势操作支持
5. 实现数据缓存，减少API请求
6. 添加通知中心，提醒课程开始和作业截止

## 已知问题
1. 暂无已知问题

## 版本历史
- 2023-11-10: 初始开发完成
- 2023-11-12: 优化响应式布局
- 2023-11-15: 添加API集成和数据加载功能