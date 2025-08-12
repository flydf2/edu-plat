<template>
  <div class="teacher-student-detail">
    <div class="back-button">
      <el-button @click="goBack" icon="ArrowLeft">返回学生列表</el-button>
    </div>

    <div v-if="student" class="page-content">
      <div class="page-header">
        <h1>学生详情</h1>
      </div>

      <!-- 学生基本信息 -->
      <el-card class="student-info-card">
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
      </el-card>

      <!-- 学习统计 -->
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

      <!-- 学习进度 -->
      <el-card class="learning-progress-card">
        <template #header>
          <div class="card-header">
            <span>学习进度</span>
          </div>
        </template>

        <div class="progress-chart">
          <el-progress :percentage="overallProgress" stroke-width="24" text-inside />
          <div class="progress-text">{{ overallProgress }}% 完成</div>
        </div>

        <div class="course-list">
          <div v-for="course in student.courses" :key="course.id" class="course-item">
            <div class="course-info">
              <h3>{{ course.name }}</h3>
              <div class="course-meta">{{ course.enrollDate }} 报名</div>
            </div>
            <div class="course-progress">
              <el-progress :percentage="course.progress" stroke-width="16" text-inside :status="getProgressStatus(course.progress)" />
            </div>
          </div>
        </div>
      </el-card>

      <!-- 学习记录 -->
      <el-card class="learning-records-card">
        <template #header>
          <div class="card-header">
            <span>最近学习记录</span>
          </div>
        </template>

        <el-table :data="learningRecords" style="width: 100%" border>
          <el-table-column prop="courseName" label="课程名称" width="200" />
          <el-table-column prop="lessonName" label="课时名称" width="250" />
          <el-table-column prop="progress" label="进度" width="100">
            <template #default="scope">
              <el-progress :percentage="scope.row.progress" stroke-width="8" text-inside />
            </template>
          </el-table-column>
          <el-table-column prop="lastStudyTime" label="最近学习时间" width="180" />
          <el-table-column prop="studyDuration" label="学习时长" width="100" />
        </el-table>
      </el-card>
    </div>

    <!-- 加载状态 -->
    <div v-else class="loading-container">
      <el-skeleton :rows="10" animated />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { userAPI } from '@/api/user'
import { enrollmentAPI } from '@/api/enrollment'
import { courseAPI } from '@/api/course'
import { messageAPI } from '@/api/message'

// 定义接口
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

interface CourseProgress {
  id: number
  name: string
  progress: number
  enrollDate: string
}

interface LearningRecord {
  courseName: string
  lessonName: string
  progress: number
  lastStudyTime: string
  studyDuration: string
}

interface LearningStats {
  enrolledCourses: number
  learningHours: number
  completedCourses: number
  averageScore: number
}

// 响应式数据
const route = useRoute()
const router = useRouter()
const student = ref<Student | null>(null)
const learningRecords = ref<LearningRecord[]>([])
const overallProgress = ref(0)
const learningStats = ref<LearningStats>({
  enrolledCourses: 0,
  learningHours: 0,
  completedCourses: 0,
  averageScore: 0
})
const loading = ref(true)
const error = ref('')

// 获取学生详情
const fetchStudentDetail = async () => {
  try {
    loading.value = true
    error.value = ''

    const studentId = Number(route.params.id)
    if (isNaN(studentId)) {
      throw new Error('无效的学生ID')
    }

    // 1. 获取学生基本信息
    const userInfoResponse = await userAPI.getUserInfo(studentId)
    const userInfo = userInfoResponse.data

    // 2. 获取学生详细信息
    const studentInfoResponse = await userAPI.getStudentInfo(studentId)
    const studentInfo = studentInfoResponse.data

    // 3. 获取学生报名的课程
    const enrollmentsResponse = await enrollmentAPI.getStudentEnrollments(studentId)
    const enrollments = enrollmentsResponse.data.list

    // 4. 获取课程详情和计算进度
    const coursePromises = enrollments.map(async (enrollment) => {
      return {
        id: enrollment.course_id,
        name: enrollment.course.title || '未知课程',  
        teacher: enrollment.course.teacher_name || '未知教师',
        progress: enrollment.progress,
        enrollDate: enrollment.expires_at.split('T')[0]
      }
    })

    const courses = await Promise.all(coursePromises)

    // 5. 获取学习统计
    const learningStatsResponse = await userAPI.getLearningStats(studentId)
    const averageScoreResponse = await userAPI.getStudentAverageScore(studentId)

    // 合并数据
    student.value = {
      id: studentId,
      name: userInfo.real_name || userInfo.username || '未知',
      avatar: userInfo.avatar_url || 'https://picsum.photos/100/100',
      email: userInfo.email || '未知',
      phone: userInfo.phone || '未提供',
      registeredAt: userInfo.created_at,
      gender: userInfo.gender,
      birthDate: userInfo.birth_date,
      grade: studentInfo.grade,
      learningGoals: studentInfo.learning_goals,
      courses
    }

    // 更新学习统计
    learningStats.value = {
      enrolledCourses: learningStatsResponse.data.enrolled_courses,
      learningHours: learningStatsResponse.data.learning_hours,
      completedCourses: learningStatsResponse.data.completed_courses,
      averageScore: Math.round(averageScoreResponse.data.average_score || 0)
    }

    // 计算总体进度
    const totalProgress = courses.reduce((sum, course) => sum + course.progress, 0)
    overallProgress.value = courses.length > 0 ? Math.round(totalProgress / courses.length) : 0

    // 获取学习记录
    await fetchLearningRecords(studentId)
  } catch (err) {
    error.value = '获取学生详情失败'
    console.error('获取学生详情失败:', err)
    ElMessage.error('获取学生详情失败: ' + (err instanceof Error ? err.message : String(err)))
  } finally {
    loading.value = false
  }
}

// 获取学习记录
const fetchLearningRecords = async (studentId: number) => {
  try {
    // 实际项目中应该有获取学习记录的API
    // 这里模拟API调用
    const records: LearningRecord[] = []

    if (student.value?.courses.length) {
      // 为了演示，我们从已有的课程中生成一些模拟学习记录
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
    }

    learningRecords.value = records
  } catch (error) {
    ElMessage.error('获取学习记录失败')
    console.error('获取学习记录失败:', error)
  }
}

// 返回学生列表
const goBack = () => {
  router.push('/teacher/student-management')
}

// 发送消息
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

// 获取进度状态
const getProgressStatus = (progress: number) => {
  if (progress < 30) return 'exception'
  if (progress < 70) return 'warning'
  return 'success'
}

// 格式化日期
const formatDate = (dateStr: string) => {
  if (!dateStr) return '未知'
  return new Date(dateStr).toLocaleDateString()
}

// 初始加载
onMounted(() => {
  fetchStudentDetail()
})
</script>

<style scss>
.teacher-student-detail {
  padding: 20px;
}

.back-button {
  margin-bottom: 20px;
}

.page-header {
  margin-bottom: 20px;
}

.student-info-card {
  margin-bottom: 20px;
}

.student-basic-info {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
}

.avatar-container {
  margin-right: 20px;
}

.student-avatar {
  width: 100px;
  height: 100px;
  border-radius: 50%;
  object-fit: cover;
}

.info-container {
  flex: 1;
  min-width: 300px;
}

.info-item {
  margin-bottom: 10px;
}

.label {
  font-weight: bold;
  margin-right: 10px;
}

.action-buttons {
  margin-left: auto;
}

.learning-progress-card,
.learning-records-card,
.learning-stats-card {
  margin-bottom: 20px;
}

.progress-chart {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin-bottom: 20px;
}

.progress-text {
  margin-top: 10px;
  font-size: 18px;
  font-weight: bold;
}

.course-list {
  margin-top: 20px;
}

.course-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
  padding-bottom: 15px;
  border-bottom: 1px solid #eee;
}

.course-info {
  flex: 1;
}

.course-meta {
  color: #666;
  font-size: 14px;
}

.course-progress {
  width: 200px;
}

.stats-container {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
}

.stat-item {
  text-align: center;
  padding: 15px;
  flex: 1;
  min-width: 150px;
}

.stat-label {
  font-size: 14px;
  color: #666;
  margin-bottom: 5px;
}

.stat-value {
  font-size: 24px;
  font-weight: bold;
  color: #333;
}

.loading-container {
  margin-top: 20px;
}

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
</style>