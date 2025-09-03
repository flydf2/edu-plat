# 前端Dashboard页面数据加载修复

## 问题概述

在学生仪表板(Dashboard.vue)页面中存在以下问题：

1. 多个API文件(user.ts、course.ts、enrollment.ts)缺少axios的导入语句
2. course.ts中的baseURL错误地指向了auth服务的URL
3. Dashboard.vue中使用了多个分散的API调用来加载数据，导致代码冗余且难以维护
4. 缺少统一的dashboardAPI模块来管理仪表板数据加载
5. 当后端API服务不可用时，页面无法显示任何数据

## 修复方案

### 1. 修复API文件中的axios导入

为user.ts、course.ts和enrollment.ts文件添加axios导入语句：

```typescript
import axios from 'axios'
// 其他导入...
```

### 2. 修正course.ts中的baseURL设置

将course.ts中的baseURL从auth服务的URL修改为course服务的URL：

```typescript
const courseRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_COURSE_API || 'http://localhost:8082/api/v1',
  timeout: 8000,
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  }
})
```

### 3. 创建新的dashboardAPI模块

创建了一个新的dashboard.ts文件，提供统一的数据加载接口：

```typescript
import axios from 'axios'
import { ElMessage } from 'element-plus'
import { getToken } from '@/utils/auth'

// 创建仪表板服务专用axios实例
const dashboardRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_DASHBOARD_API || 'http://localhost:8084/api/v1',
  timeout: 8000,
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  }
})

// 接口定义
// ...

export const dashboardAPI = {
  // 获取学生仪表板数据
  getStudentDashboardData: () => {
    return dashboardRequest<{
      username: string
      stats: DashboardStats
      upcoming_classes: UpcomingClass[]
      course_progress: CourseProgress[]
    }>({
      url: '/api/v1/student/dashboard',
      method: 'get'
    })
  },

  // 获取教师仪表板数据
  getTeacherDashboardData: () => {
    // ...
  }
}
```

### 4. 修改Dashboard.vue使用统一的API

更新了Dashboard.vue文件，使其使用新创建的dashboardAPI来加载数据：

```typescript
import { dashboardAPI } from '@/api/dashboard'
import type { DashboardStats, UpcomingClass, CourseProgress } from '@/api/dashboard'

// ...

const loadDashboardData = async () => {
  try {
    // 使用统一的dashboardAPI加载所有仪表板数据
    const result = await dashboardAPI.getStudentDashboardData()
    stats.value = result.stats
    username.value = result.username
    upcomingClasses.value = result.upcoming_classes
    progressCourses.value = result.course_progress
  } catch (error) {
    ElMessage.error('加载仪表板数据失败')
    console.error('加载仪表板数据失败:', error)
  }
}
```

### 5. 添加Mock数据支持

在dashboard.ts中添加了mock数据支持，当API服务不可用时会返回示例数据：

```typescript
// 请求已发送但未收到响应 - 返回mock数据
console.log('API服务不可用，使用mock数据')
errorMessage = 'API服务暂不可用，显示示例数据'
ElMessage.warning(errorMessage)

// 检查请求URL，返回对应mock数据
const requestUrl = error.config.url
if (requestUrl?.includes('/student/dashboard')) {
  // 学生仪表板mock数据
  return {
    username: '张三',
    stats: {
      enrolledCourses: 3,
      learningHours: 12,
      completedLessons: 8,
      averageScore: 85,
      upcomingClassesCount: 2,
      progressRate: 65
    },
    upcoming_classes: [
      // ...示例数据
    ],
    course_progress: [
      // ...示例数据
    ]
  }
}
```

## 修复后的改进

1. 统一了仪表板数据加载逻辑，提高了代码的可维护性
2. 添加了mock数据支持，确保在API服务不可用时页面仍能显示示例数据
3. 修复了axios导入问题，确保API调用正常工作
4. 修正了course服务的baseURL，确保请求发送到正确的服务

这些修改确保了Dashboard页面能够正常加载和显示数据，提升了用户体验。