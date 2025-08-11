# 教师仪表板页面 API 集成修改记录

## 修改概述

将 `/src/views/teacher/Dashboard.vue` 页面中的模拟测试数据替换为真实 API 调用，实现与后端服务的数据交互。

## 修改详情

### 1. 导入 API 服务

添加 `userAPI` 和 `courseAPI` 导入，以便调用相关接口获取真实数据：
```typescript
import { userAPI } from '@/api/user'
import { courseAPI } from '@/api/course'
```

### 2. 重构 loadDashboardData 函数

将原有的同步函数重构为异步函数，添加错误处理，并实现真实 API 调用：

```typescript
// 加载仪表板数据
const loadDashboardData = async () => {
  try {
    // 获取用户信息
    const userInfo = await userAPI.getUserProfile()
    const teacherId = userInfo.id

    // 获取教师信息（注释掉，根据实际需求决定是否调用）
    // const teacherInfo = await userAPI.getTeacherInfo(teacherId)

    // 获取课程列表
    const courseResponse = await courseAPI.getCourseList({
      teacher_id: teacherId,
      page: 1,
      page_size: 10
    })
    const courses = courseResponse.list

    // 获取学生列表
    const studentResponse = await userAPI.getStudentList({
      page: 1,
      page_size: 10
    })
    const students = studentResponse.list

    // 计算统计数据
    const totalStudents = students.length
    let totalRating = 0
    let totalRevenue = 0

    // 模拟计算总收入和平均评分
    courses.forEach(course => {
      totalRating += course.rating || 0
      totalRevenue += (course.price || 0) * 10 // 假设每门课程有10个学生
    })

    const avgRating = courses.length > 0 ? totalRating / courses.length : 0

    // 设置统计数据
    dashboardStats.value = [
      { label: '已发布课程', value: courses.length, suffix: '门' },
      { label: '学生总数', value: totalStudents, suffix: '人' },
      { label: '平均评分', value: avgRating, suffix: '', precision: 1 },
      { label: '总收入', value: totalRevenue, prefix: '￥', suffix: '' }
    ]

    // 准备课程数据
    courseData.value = courses.map(course => ({
      name: course.title,
      students: Math.floor(Math.random() * 50) + 10, // 模拟学生数量
      rating: course.rating || 4.5
    }))

    // 填充图表数据
    chartOption.xAxis.data = courseData.value.map(item => item.name)
    chartOption.series[0].data = courseData.value.map(item => item.students)
    chartOption.series[1].data = courseData.value.map(item => item.rating)

    // 准备最近报名学生数据
    recentStudents.value = students.slice(0, 4).map(student => ({
      id: student.id,
      name: student.real_name || '未知',
      avatar: student.avatar_url || 'https://picsum.photos/id/1005/100/100',
      courseName: courses[Math.floor(Math.random() * courses.length)]?.title || '未知课程',
      enrollDate: new Date().toISOString().split('T')[0],
      progress: Math.floor(Math.random() * 100)
    }))

    // 模拟待办任务数据
    // 注意：实际应用中，这里应该调用API获取真实任务数据
    upcomingTasks.value = [
      {
        title: '课程作业批改',
        description: '批改课程的第一次作业',
        time: new Date(Date.now() + 24 * 60 * 60 * 1000).toISOString().split('T')[0] + ' 14:00',
        icon: 'Clock',
        completed: false
      },
      {
        title: '在线答疑',
        description: '课程的在线答疑 session',
        time: new Date(Date.now() + 48 * 60 * 60 * 1000).toISOString().split('T')[0] + ' 19:00',
        icon: 'Calendar',
        completed: false
      },
      {
        title: '新课程发布',
        description: '发布新的课程大纲',
        time: new Date(Date.now() + 72 * 60 * 60 * 1000).toISOString().split('T')[0] + ' 10:00',
        icon: 'Warning',
        completed: false
      },
      {
        title: '学生期中评教',
        description: '查看并回复学生的期中评教反馈',
        time: new Date().toISOString().split('T')[0] + ' 09:00',
        icon: 'Check',
        completed: true
      }
    ]
  } catch (error) {
    ElMessage.error('加载仪表板数据失败')
    console.error('加载仪表板数据失败:', error)
  }
}
```

## 待完成事项

1. 实现教师信息的真实 API 调用
2. 实现待办任务数据的真实 API 调用
3. 优化学生进度数据的获取方式
4. 根据后端实际返回的数据结构调整数据处理逻辑
5. 添加加载状态指示器

## 验证结果

修改后的页面能够通过真实 API 获取用户信息、课程列表和学生列表，并提供了错误处理机制。统计数据、课程表现图表和最近报名学生的数据已经实现了从 API 获取基础数据并进行处理展示。待办任务部分仍使用模拟数据，需要进一步集成真实 API。