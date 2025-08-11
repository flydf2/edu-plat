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
          </div>
          <div class="action-buttons">
            <el-button type="primary" @click="sendMessage">发送消息</el-button>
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
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, User } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { userAPI } from '@/api/user'

declare interface Student {
  id: number
  name: string
  avatar: string
  email: string
  phone?: string
  registeredAt: string
  courses: CourseProgress[]
}

declare interface CourseProgress {
  id: number
  name: string
  progress: number
  enrollDate: string
}

declare interface LearningRecord {
  courseName: string
  lessonName: string
  progress: number
  lastStudyTime: string
  studyDuration: string
}

const route = useRoute()
const router = useRouter()
const student = ref<Student | null>(null)
const learningRecords = ref<LearningRecord[]>([])
const overallProgress = ref(0)

// 获取学生详情
const fetchStudentDetail = async () => {
  try {
    const studentId = Number(route.params.id)
    // 获取学生基本信息
    const userInfoResponse = await userAPI.getUserInfo(studentId)
    const userInfo = userInfoResponse.data

    // 获取学生详细信息
    const studentInfoResponse = await userAPI.getStudentInfo(studentId)
    const studentInfo = studentInfoResponse.data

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

// 返回学生列表
const goBack = () => {
  router.push('/teacher/students')
}

// 发送消息
const sendMessage = () => {
  if (student.value) {
    ElMessage.info(`发送消息给 ${student.value.name}`)
    // 实际应用中，这里应该打开消息发送对话框
  }
}

// 获取进度状态
const getProgressStatus = (progress: number) => {
  if (progress < 30) return 'exception'
  if (progress < 70) return 'warning'
  return 'success'
}

// 格式化日期
const formatDate = (dateStr: string) => {
  return new Date(dateStr).toLocaleDateString()
}

// 初始加载
onMounted(() => {
  fetchStudentDetail()
})
</script>

<style scss