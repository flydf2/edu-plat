<template>
  <div class="application-detail-container">
    <h1>申请详情</h1>
    
    <!-- 申请基本信息 -->
    <el-card class="application-info-card">
      <template #header>
        <div class="application-header">
          <h3>申请信息</h3>
          <el-tag :type="getStatusType(application.status)">
            {{ application.status }}
          </el-tag>
        </div>
      </template>
      
      <el-row :gutter="20">
        <el-col :span="12">
          <el-descriptions :column="1">
            <el-descriptions-item label="申请ID">{{ application.id }}</el-descriptions-item>
            <el-descriptions-item label="申请人姓名">{{ application.applicantName }}</el-descriptions-item>
            <el-descriptions-item label="申请人邮箱">{{ application.applicantEmail }}</el-descriptions-item>
            <el-descriptions-item label="申请人电话">{{ application.applicantPhone || '-' }}</el-descriptions-item>
          </el-descriptions>
        </el-col>
        <el-col :span="12">
          <el-descriptions :column="1">
            <el-descriptions-item label="任务名称">{{ application.taskTitle }}</el-descriptions-item>
            <el-descriptions-item label="申请日期">{{ application.applicationDate }}</el-descriptions-item>
            <el-descriptions-item label="处理日期">{{ application.processDate || '-' }}</el-descriptions-item>
            <el-descriptions-item label="申请消息">{{ application.message || '-' }}</el-descriptions-item>
            <el-descriptions-item label="价格报价">{{ application.priceOffer ? '¥' + application.priceOffer : '-' }}</el-descriptions-item>
          </el-descriptions>
        </el-col>
      </el-row>
      
      <div class="application-actions" v-if="application.status === 'pending'">
        <el-button type="success" @click="handleApprove">批准申请</el-button>
        <el-button type="danger" @click="handleReject">拒绝申请</el-button>
      </div>
    </el-card>
    
    <!-- 任务详情 -->
    <el-card class="task-info-card">
      <template #header>
        <h3>任务详情</h3>
      </template>
      <el-descriptions :column="1">
        <el-descriptions-item label="任务标题">{{ task.title }}</el-descriptions-item>
        <el-descriptions-item label="任务类型">{{ task.task_type }}</el-descriptions-item>
        <el-descriptions-item label="任务描述">{{ task.description }}</el-descriptions-item>
        <el-descriptions-item label="任务要求">{{ task.requirements }}</el-descriptions-item>
        <el-descriptions-item label="科目">{{ task.subject }}</el-descriptions-item>
        <el-descriptions-item label="年级">{{ task.grade }}</el-descriptions-item>
        <el-descriptions-item label="价格">{{ task.price ? '¥' + task.price.amount + '/' + task.price.unit : '-' }}</el-descriptions-item>
      </el-descriptions>
    </el-card>
    
    <!-- 申请人信息 -->
    <el-card class="applicant-info-card">
      <template #header>
        <h3>申请人信息 ({{ task.task_type }})</h3>
      </template>
      <el-descriptions :column="1">
        <el-descriptions-item label="姓名">{{ applicant.name }}</el-descriptions-item>
        <el-descriptions-item label="邮箱">{{ applicant.email }}</el-descriptions-item>
        <el-descriptions-item label="电话">{{ applicant.phone || '-' }}</el-descriptions-item>
      </el-descriptions>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { applicationApi } from '../../api/application'
import { userAPI } from '../../api/user'

const route = useRoute()

// 申请数据
const application = reactive({
  id: route.params.id as string,
  applicantName: '',
  applicantEmail: '',
  applicantPhone: '',
  taskTitle: '',
  applicationDate: '',
  processDate: '',
  status: 'pending',
  message: '',
  priceOffer: 0
})

// 任务数据
const task = reactive({
  id: '',
  title: '',
  task_type: '',
  description: '',
  requirements: '',
  subject: '',
  grade: '',
  price: {
    amount: 0,
    unit: ''
  }
})

// 申请人数据
const applicant = reactive({
  id: '',
  name: '',
  email: '',
  phone: ''
})

const loading = reactive({
  detail: false,
  handle: false
})

// 获取状态对应的标签类型
const getStatusType = (status: string) => {
  switch (status) {
    case 'pending': return 'info'
    case 'accepted': return 'success'
    case 'rejected': return 'danger'
    case 'cancelled': return 'warning'
    default: return 'info'
  }
}

// 获取申请详情
const fetchApplicationDetail = async () => {
  const applicationId = route.params.id as string
  if (!applicationId) return
  
  loading.detail = true
  try {
    const response = await applicationApi.getApplicationDetail(applicationId)
    // 处理不同的响应结构
    const data = response.data || response
    
    // 更新申请数据
    application.id = data.id.toString()
    application.applicantName = '未知用户'
    application.applicantEmail = ''
    application.applicantPhone = ''
    application.taskTitle = data.task?.title || '未知任务'
    application.applicationDate = data.created_at
    application.processDate = data.updated_at
    application.status = data.status
    application.message = data.message
    application.priceOffer = data.price_offer || 0
    
    // 更新任务数据
    if (data.task) {
      task.id = data.task.id.toString()
      task.title = data.task.title
      task.task_type = data.task.task_type || ''
      task.description = data.task.description || ''
      task.requirements = data.task.requirements || ''
      task.subject = data.task.subject || ''
      task.grade = data.task.grade || ''
      task.price = data.task.price || { amount: 0, unit: '' }
    }
    
    // 获取用户信息
    try {
      if (data.applicant_id) {
        // 根据申请人类型获取用户信息
        if (data.applicant_type === 'student') {
          const userResponse = await userAPI.getStudentDetail(data.applicant_id.toString())
          const userData = userResponse.data || userResponse
          applicant.id = userData.id.toString()
          applicant.name = userData.real_name || userData.username || '未知用户'
          applicant.email = userData.email || ''
          applicant.phone = userData.phone || ''
        } else {
          // 对于老师，尝试获取用户信息
          // 由于没有专门的老师信息 API，使用当前用户信息作为替代
          // 实际项目中应该根据 applicant_id 获取对应老师的信息
          applicant.name = '未知老师'
          applicant.email = ''
          applicant.phone = ''
        }
        application.applicantName = applicant.name
        application.applicantEmail = applicant.email
        application.applicantPhone = applicant.phone
      }
    } catch (userError) {
      console.error('获取用户信息失败:', userError)
      // 如果获取用户信息失败，使用默认值
      applicant.name = '未知用户'
      applicant.email = ''
      applicant.phone = ''
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取申请详情失败')
    console.error('获取申请详情失败:', error)
  } finally {
    loading.detail = false
  }
}

// 批准申请
const handleApprove = async () => {
  loading.handle = true
  try {
    // 批准申请
    await applicationApi.handleApplication(application.id, { action: 'accept' })
    
    // 获取当前用户信息（老师ID）
    const userResponse = await userAPI.getCurrentUser()
    const userData = userResponse.data || userResponse
    const teacherId = userData.id
    
    // 获取学生ID
    const studentId = applicant.id
    
    // 添加老师-学生关系
    if (teacherId && studentId) {
      await userAPI.addStudentToTeacher(teacherId, parseInt(studentId))
      ElMessage.success('申请批准成功并建立师生关系')
    } else {
      ElMessage.success('申请批准成功')
    }
    
    // 重新加载数据
    await fetchApplicationDetail()
  } catch (error: any) {
    ElMessage.error(error.message || '批准申请失败')
  } finally {
    loading.handle = false
  }
}

// 拒绝申请
const handleReject = async () => {
  loading.handle = true
  try {
    await applicationApi.handleApplication(application.id, { action: 'reject' })
    ElMessage.success('申请拒绝成功')
    // 重新加载数据
    await fetchApplicationDetail()
  } catch (error: any) {
    ElMessage.error(error.message || '拒绝申请失败')
  } finally {
    loading.handle = false
  }
}

// 组件挂载时加载数据
onMounted(async () => {
  await fetchApplicationDetail()
})
</script>

<style scoped>
.application-detail-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.application-detail-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.application-info-card,
.task-info-card,
.applicant-info-card {
  margin-bottom: 30px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.application-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.application-header h3 {
  margin: 0;
  color: #303133;
}

.task-info-card h3,
.applicant-info-card h3 {
  margin: 0;
  color: #303133;
}

.application-actions {
  margin-top: 20px;
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}
</style>