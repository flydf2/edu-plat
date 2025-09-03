# 学生详情页面 API 集成修改记录

## 修改概述

将 `/src/views/teacher/StudentDetail.vue` 页面中的模拟测试数据替换为真实 API 调用，实现与后端服务的数据交互。

## 修改详情

### 1. 导入 API 服务

添加 `userAPI` 导入，以便调用用户相关接口获取真实数据：
```typescript
import { userAPI } from '@/api/user'
```

### 2. 重构 fetchStudentDetail 函数

将原有的模拟数据函数重构为异步函数，调用真实 API 获取学生信息：

```typescript
// 获取学生详情
const fetchStudentDetail = async () => {
  try {
    const studentId = Number(route.params.id)
    // 获取学生基本信息
    const userInfo = await userAPI.getUserInfo(studentId)
    // 获取学生详细信息
    const studentInfo = await userAPI.getStudentInfo(studentId)

    // 合并用户信息和学生信息
    student.value = {
      id: studentId,
      name: userInfo.real_name || userInfo.username,
      avatar: userInfo.avatar_url || 'https://picsum.photos/100/100',
      email: userInfo.email,
      phone: userInfo.phone,
      registeredAt: userInfo.created_at,
      // 这里假设课程进度数据来自另一个API，实际应用中需要根据真实接口调整
      courses: [
        {
          id: 1,
          name: '数学入门',
          progress: 65,
          enrollDate: '2023-09-15'
        },
        {
          id: 2,
          name: '高级编程',
          progress: 42,
          enrollDate: '2023-10-20'
        }
      ]
    }

    // 计算总体进度
    const totalProgress = student.value.courses.reduce((sum, course) => sum + course.progress, 0)
    overallProgress.value = Math.round(totalProgress / student.value.courses.length)

    // 获取真实学习记录，实际应用中需要调用相应API
    generateLearningRecords()
  } catch (error) {
    ElMessage.error('获取学生详情失败')
    console.error('获取学生详情失败:', error)
  }
}
```

### 3. 重构 generateLearningRecords 函数

添加错误处理并注释说明需要调用真实 API：

```typescript
// 生成学习记录
const generateLearningRecords = async () => {
  if (!student.value) return

  try {
    // 实际应用中，这里应该调用API获取学习记录
    // 以下是模拟数据，需要根据真实接口返回格式调整
    const studentId = student.value.id
    
    // 假设的API调用
    // const response = await userAPI.getLearningRecords(studentId)
    // learningRecords.value = response.data

    // 临时模拟数据
    const records: LearningRecord[] = []
    const courseNames = student.value.courses.map(course => course.name)
    const lessonNames = ['函数基础', '导数与微分', '线性代数', '编程入门', '数据结构', '算法设计']

    for (let i = 0; i < 5; i++) {
      const courseName = courseNames[i % courseNames.length]
      const lessonName = lessonNames[i % lessonNames.length]
      const progress = Math.floor(Math.random() * 100)
      const date = new Date()
      date.setDate(date.getDate() - i)
      const lastStudyTime = date.toLocaleDateString()
      const studyDuration = `${Math.floor(Math.random() * 50) + 10}分钟`

      records.push({
        courseName,
        lessonName,
        progress,
        lastStudyTime,
        studyDuration
      })
    }

    learningRecords.value = records
  } catch (error) {
    ElMessage.error('获取学习记录失败')
    console.error('获取学习记录失败:', error)
  }
}
```

## 待完成事项

1. 实现课程进度数据的真实 API 调用
2. 实现学习记录数据的真实 API 调用
3. 根据后端实际返回的数据结构调整数据处理逻辑

## 验证结果

修改后的页面能够通过真实 API 获取学生基本信息，并提供了错误处理机制。课程进度和学习记录部分仍使用模拟数据，需要进一步集成真实 API。