# 学生详情页面开发文档

## 功能概述
学生详情页面(`StudentDetail.vue`)是教师查看学生详细信息的核心页面，展示学生基本信息、学习统计、课程进度和学习记录，并提供消息发送功能。

## 页面结构
页面主要包含以下部分：
1. 返回按钮
2. 学生基本信息卡片
3. 学习统计卡片
4. 学习进度卡片
5. 最近学习记录表格
6. 加载状态显示

## 技术实现

### 1. 数据获取与API集成
```typescript
// 1. 获取学生基本信息
const userInfoResponse = await userAPI.getUserInfo(studentId)
const userInfo = userInfoResponse.data

// 2. 获取学生详细信息
const studentInfoResponse = await userAPI.getStudentInfo(studentId)
const studentInfo = studentInfoResponse.data

// 3. 获取学生报名的课程
const enrollmentsResponse = await enrollmentAPI.getStudentEnrollments(studentId)
const enrollments = enrollmentsResponse.list

// 4. 获取课程详情
const coursePromises = enrollments.map(async (enrollment) => {
  const courseResponse = await courseAPI.getCourseDetail(enrollment.course_id)
  return {
    id: enrollment.course_id,
    name: courseResponse.data.title,
    progress: enrollment.progress,
    enrollDate: enrollment.enroll_date.split('T')[0]
  }
})
const courses = await Promise.all(coursePromises)

// 5. 获取学习统计
const learningStatsResponse = await userAPI.getLearningStats(studentId)
const averageScoreResponse = await userAPI.getStudentAverageScore(studentId)
```

### 2. 核心功能实现

#### 学生基本信息展示
```vue
<div class="student-basic-info">
  <div class="avatar-container">
    <img :src="student.avatar || 'https://picsum.photos/100/100'" alt="学生头像" class="student-avatar" />
  </div>
  <div class="info-container">
    <h2>{{ student.name }}</h2>
    <div class="info-item"><span class="label">学生ID:</span> {{ student.id }}</div>
    <div class="info-item"><span class="label">邮箱:</span> {{ student.email }}</div>
    <div class="info-item"><span class="label">电话:</span> {{ student.phone || '未提供' }}</div>
    <div class="info-item"><span class="label">注册时间:</span> {{ formatDate(student.registeredAt) }}</div>
    <div class="info-item"><span class="label">性别:</span> {{ student.gender === 1 ? '男' : student.gender === 0 ? '女' : '未设置' }}</div>
    <div class="info-item"><span class="label">生日:</span> {{ student.birthDate || '未设置' }}</div>
    <div class="info-item"><span class="label">年级:</span> {{ student.grade || '未设置' }}</div>
    <div class="info-item"><span class="label">学习目标:</span> {{ student.learningGoals || '未设置' }}</div>
  </div>
  <div class="action-buttons">
    <el-button type="primary" @click="sendMessage">发送消息</el-button>
  </div>
</div>
```

#### 学习统计卡片
```vue
<el-card class="learning-stats-card">
  <template #header>
    <div class="card-header">
      <span>学习统计</span>
    </div>
  </template>

  <div class="stats-container">
    <div class="stat-item">
      <div class="stat-label">已报名课程</div>
      <div class="stat-value">{{ learningStats.enrolledCourses }}</div>
    </div>
    <div class="stat-item">
      <div class="stat-label">学习时长</div>
      <div class="stat-value">{{ learningStats.learningHours }} 小时</div>
    </div>
    <div class="stat-item">
      <div class="stat-label">已完成课程</div>
      <div class="stat-value">{{ learningStats.completedCourses }}</div>
    </div>
    <div class="stat-item">
      <div class="stat-label">平均成绩</div>
      <div class="stat-value">{{ learningStats.averageScore }} 分</div>
    </div>
  </div>
</el-card>
```

#### 发送消息功能
```typescript
const sendMessage = () => {
  if (!student.value) return

  ElMessageBox.prompt('请输入消息内容:', `发送消息给 ${student.value.name}`, {
    confirmButtonText: '发送',
    cancelButtonText: '取消',
    inputType: 'textarea'
  }).then(async ({ value }) => {
    try {
      // 调用发送消息API
      await messageAPI.sendMessage({
        recipientId: student.value!.id,
        content: value
      })
      ElMessage.success('消息发送成功')
    } catch (error) {
      ElMessage.error('消息发送失败')
      console.error('发送消息失败:', error)
    }
  }).catch(() => {
    // 用户取消操作
  })
}
```

### 3. 响应式设计
```scss
@media (max-width: 768px) {
  .student-basic-info {
    flex-direction: column;
    align-items: flex-start;
  }

  .action-buttons {
    margin-left: 0;
    margin-top: 20px;
  }

  .course-item {
    flex-direction: column;
    align-items: flex-start;
  }

  .course-progress {
    width: 100%;
    margin-top: 10px;
  }
}
```

## 类型定义
```typescript
// 学生信息接口
interface Student {
  id: number
  name: string
  avatar: string
  email: string
  phone?: string
  registeredAt: string
  gender?: number
  birthDate?: string
  grade?: string
  learningGoals?: string
  courses: CourseProgress[]
}

// 课程进度接口
interface CourseProgress {
  id: number
  name: string
  progress: number
  enrollDate: string
}

// 学习记录接口
interface LearningRecord {
  courseName: string
  lessonName: string
  progress: number
  lastStudyTime: string
  studyDuration: string
}

// 学习统计接口
interface LearningStats {
  enrolledCourses: number
  learningHours: number
  completedCourses: number
  averageScore: number
}
```

## 错误处理
```typescript
const fetchStudentDetail = async () => {
  try {
    loading.value = true
    error.value = ''
    // ... 数据获取代码 ...
  } catch (err) {
    error.value = '获取学生详情失败'
    console.error('获取学生详情失败:', err)
    ElMessage.error('获取学生详情失败: ' + (err instanceof Error ? err.message : String(err)))
  } finally {
    loading.value = false
  }
}
```

## 优化方向
1. 添加数据缓存，减少重复API调用
2. 实现学习记录的真实API集成
3. 添加课程详情跳转功能
4. 优化加载状态和骨架屏
5. 添加更多学习分析图表
6. 实现批量消息发送功能

## 完成状态
- [x] 学生基本信息展示
- [x] 学习统计卡片实现
- [x] 课程进度展示
- [x] 学习记录表格
- [x] 发送消息功能
- [x] 响应式布局
- [ ] 学习记录API集成
- [ ] 高级数据分析功能