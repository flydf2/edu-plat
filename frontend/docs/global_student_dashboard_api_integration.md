# 学生仪表板页面 API 集成修改记录

## 修改概述

将 `/src/views/student/Dashboard.vue` 页面中的模拟测试数据替换为真实 API 调用，实现与后端服务的数据交互。

## 修改详情

### 1. 导入 API 服务

添加 `userAPI` 和 `courseAPI` 导入，以便调用相关接口获取真实数据：
```typescript
import { userAPI } from '@/api/user'
import { courseAPI } from '@/api/course'
```

### 2. 重构 loadDashboardData 函数

将原有的模拟数据函数重构为异步函数，添加错误处理，并准备调用真实 API：

```typescript
// 加载仪表板数据
const loadDashboardData = async () => {
  try {
    // 获取用户信息
    const userInfo = await userAPI.getUserProfile()
    username.value = userInfo.real_name || userInfo.username

    // 获取学习统计数据
    // 注意：这里假设了一个可能的API接口，实际应用中需要根据真实接口调整
    // const statsResponse = await userAPI.getLearningStats()
    // stats.value = statsResponse

    // 临时模拟统计数据
    stats.value = {
      enrolledCourses: 3,
      learningHours: 12.5,
      completedLessons: 8,
      averageScore: 92
    }

    // 获取近期课程
    // 注意：这里假设了一个可能的API接口，实际应用中需要根据真实接口调整
    // const upcomingResponse = await courseAPI.getUpcomingClasses()
    // upcomingClasses.value = upcomingResponse

    // 临时模拟近期课程数据
    upcomingClasses.value = [
      {
        id: 1,
        courseName: '高等数学',
        teacherName: '李老师',
        date: '2024-07-15',
        time: '19:00-21:00'
      },
      {
        id: 2,
        courseName: '英语听力',
        teacherName: '王老师',
        date: '2024-07-16',
        time: '14:00-16:00'
      },
      {
        id: 3,
        courseName: '编程基础',
        teacherName: '张老师',
        date: '2024-07-17',
        time: '10:00-12:00'
      }
    ]

    // 获取课程进度
    // 注意：这里假设了一个可能的API接口，实际应用中需要根据真实接口调整
    // const progressResponse = await courseAPI.getCourseProgress()
    // progressCourses.value = progressResponse

    // 临时模拟课程进度数据
    progressCourses.value = [
      {
        id: 101,
        name: '高等数学',
        teacher: '李老师',
        progress: 60
      },
      {
        id: 102,
        name: '英语听力',
        teacher: '王老师',
        progress: 40
      },
      {
        id: 103,
        name: '编程基础',
        teacher: '张老师',
        progress: 80
      }
    ]
  } catch (error) {
    ElMessage.error('加载仪表板数据失败')
    console.error('加载仪表板数据失败:', error)
  }
}
```

## 待完成事项

1. 实现学习统计数据的真实 API 调用
2. 实现近期课程数据的真实 API 调用
3. 实现课程进度数据的真实 API 调用
4. 根据后端实际返回的数据结构调整数据处理逻辑

## 验证结果

修改后的页面能够通过真实 API 获取用户信息，并提供了错误处理机制。学习统计、近期课程和课程进度部分仍使用模拟数据，需要进一步集成真实 API。