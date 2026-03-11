<template>
  <div class="interview-detail-container">
    <h1>面试详情</h1>
    
    <!-- 面试基本信息 -->
    <el-card class="interview-info-card">
      <template #header>
        <div class="interview-header">
          <h3>面试信息</h3>
          <el-tag :type="getStatusType(interview.status)">
            {{ interview.status }}
          </el-tag>
        </div>
      </template>
      
      <el-row :gutter="20">
        <el-col :span="12">
          <el-descriptions :column="1">
            <el-descriptions-item label="面试ID">{{ interview.id }}</el-descriptions-item>
            <el-descriptions-item label="学生姓名">{{ interview.studentName }}</el-descriptions-item>
            <el-descriptions-item label="学生邮箱">{{ interview.studentEmail }}</el-descriptions-item>
            <el-descriptions-item label="学生电话">{{ interview.studentPhone || '-' }}</el-descriptions-item>
            <el-descriptions-item label="任务名称">{{ interview.taskTitle }}</el-descriptions-item>
          </el-descriptions>
        </el-col>
        <el-col :span="12">
          <el-descriptions :column="1">
            <el-descriptions-item label="面试时间">{{ interview.interviewTime }}</el-descriptions-item>
            <el-descriptions-item label="面试地点">{{ interview.interviewLocation || '-' }}</el-descriptions-item>
            <el-descriptions-item label="面试方式">{{ interview.interviewMethod || '-' }}</el-descriptions-item>
            <el-descriptions-item label="创建时间">{{ interview.createTime }}</el-descriptions-item>
            <el-descriptions-item label="备注">{{ interview.remark || '-' }}</el-descriptions-item>
          </el-descriptions>
        </el-col>
      </el-row>
    </el-card>
    
    <!-- 学生信息 -->
    <el-card class="student-info-card">
      <template #header>
        <h3>学生信息</h3>
      </template>
      <el-descriptions :column="1">
        <el-descriptions-item label="姓名">{{ student.name }}</el-descriptions-item>
        <el-descriptions-item label="邮箱">{{ student.email }}</el-descriptions-item>
        <el-descriptions-item label="电话">{{ student.phone || '-' }}</el-descriptions-item>
        <el-descriptions-item label="专业">{{ student.major || '-' }}</el-descriptions-item>
        <el-descriptions-item label="年级">{{ student.grade || '-' }}</el-descriptions-item>
        <el-descriptions-item label="学习成绩">{{ student.gpa || '-' }}</el-descriptions-item>
      </el-descriptions>
    </el-card>
    
    <!-- 任务详情 -->
    <el-card class="task-info-card">
      <template #header>
        <h3>任务详情</h3>
      </template>
      <el-descriptions :column="1">
        <el-descriptions-item label="任务名称">{{ task.title }}</el-descriptions-item>
        <el-descriptions-item label="任务描述">{{ task.description }}</el-descriptions-item>
        <el-descriptions-item label="任务难度">
          <el-tag :type="task.difficulty === 'high' ? 'danger' : task.difficulty === 'medium' ? 'warning' : 'info'">
            {{ task.difficulty }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="奖励金额">¥{{ task.reward }}</el-descriptions-item>
        <el-descriptions-item label="截止日期">{{ task.deadline }}</el-descriptions-item>
      </el-descriptions>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { interviewApi } from '../../api/interview'

const route = useRoute()

// 面试数据
const interview = reactive({
  id: route.params.id as string,
  studentName: '',
  studentEmail: '',
  studentPhone: '',
  taskTitle: '',
  interviewTime: '',
  interviewLocation: '',
  interviewMethod: '',
  createTime: '',
  status: '',
  remark: ''
})

// 学生数据
const student = reactive({
  id: '',
  name: '',
  email: '',
  phone: '',
  major: '',
  grade: '',
  gpa: ''
})

// 任务数据
const task = reactive({
  id: '',
  title: '',
  description: '',
  difficulty: 'medium',
  reward: 0,
  deadline: ''
})

// 加载状态
const loading = reactive({
  detail: false
})

// 获取状态对应的标签类型
const getStatusType = (status: string) => {
  switch (status) {
    case 'pending': return 'info'
    case 'scheduled': return 'success'
    case 'completed': return 'warning'
    case 'cancelled': return 'danger'
    default: return 'info'
  }
}

// 加载面试详情
const loadInterviewDetail = async () => {
  const interviewId = route.params.id as string
  if (!interviewId) return
  
  loading.detail = true
  try {
    const response = await interviewApi.getInterviewDetail(interviewId)
    const data = response.data
    
    // 更新面试数据
    interview.id = data.id.toString()
    interview.studentName = '未知学生' // API响应中没有学生姓名，需要从其他接口获取
    interview.studentEmail = '未知邮箱' // API响应中没有学生邮箱，需要从其他接口获取
    interview.studentPhone = ''
    interview.taskTitle = '未知任务' // API响应中没有任务信息，需要从其他接口获取
    interview.interviewTime = data.scheduled_at
    interview.interviewLocation = data.location || ''
    interview.interviewMethod = data.type || ''
    interview.createTime = data.created_at
    interview.status = data.status
    interview.remark = data.notes || ''
    
    // 更新学生数据
    student.name = '未知学生' // API响应中没有学生姓名，需要从其他接口获取
    student.email = '未知邮箱' // API响应中没有学生邮箱，需要从其他接口获取
    student.phone = ''
    
    // 更新任务数据
    task.title = data.task?.title || '未知任务'
    task.description = data.task?.description || ''
    task.difficulty = data.task?.level || 'medium'
    task.reward = data.task?.price?.amount || 0
    task.deadline = data.task?.schedule?.end_date || ''
  } catch (error: any) {
    ElMessage.error(error.message || '获取面试详情失败')
    console.error('获取面试详情失败:', error)
  } finally {
    loading.detail = false
  }
}

// 组件挂载时加载数据
onMounted(async () => {
  await loadInterviewDetail()
})
</script>

<style scoped>
.interview-detail-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.interview-detail-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.interview-info-card,
.student-info-card,
.task-info-card {
  margin-bottom: 30px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.interview-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.interview-header h3 {
  margin: 0;
  color: #303133;
}

.student-info-card h3,
.task-info-card h3 {
  margin: 0;
  color: #303133;
}
</style>