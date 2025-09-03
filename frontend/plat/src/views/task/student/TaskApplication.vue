<template>
  <div class="task-application-container">
    <!-- 流程步骤指示器 -->
    <el-card class="process-steps-card">
      <el-steps :active="currentStep" finish-status="success" align-center>
        <el-step title="浏览任务" description="查看教师发布的任务详情" />
        <el-step title="填写申请" description="填写申请信息和联系方式" />
        <el-step title="提交申请" description="提交申请等待教师回复" />
        <el-step title="等待回复" description="教师审核申请并回复" />
        <el-step title="确认合作" description="双方确认合作意向" />
        <el-step title="开始上课" description="按约定时间开始教学" />
      </el-steps>
      <div class="step-description">
        <p>当前步骤：<strong>{{ getCurrentStepDescription() }}</strong></p>
      </div>
    </el-card>

    <el-card>
      <template #header>
        <div class="card-header">
          <h2>报名教师任务</h2>
          <el-button @click="goBack" type="primary">返回</el-button>
        </div>
      </template>

      <!-- 任务信息展示 -->
      <div class="task-info" v-if="task">
        <h3>任务详情</h3>
        <el-descriptions :column="2" border>
          <el-descriptions-item label="任务标题">{{ task.title }}</el-descriptions-item>
          <el-descriptions-item label="学科">{{ task.subject }}</el-descriptions-item>
          <el-descriptions-item label="年级">{{ task.grade }}</el-descriptions-item>
          <el-descriptions-item label="价格">{{ task.price.amount }}元/{{ task.price.unit === 'per_hour' ? '小时' : '次' }}</el-descriptions-item>
          <el-descriptions-item label="学生数量">{{ task.student_count }}人</el-descriptions-item>
          <el-descriptions-item label="任务状态">
            <el-tag :type="getStatusType(task.status)">{{ getStatusText(task.status) }}</el-tag>
          </el-descriptions-item>
        </el-descriptions>
        
        <div class="task-description">
          <h4>任务描述</h4>
          <p>{{ task.description }}</p>
        </div>

        <div class="task-requirements">
          <h4>学习要求</h4>
          <p>{{ task.requirements }}</p>
        </div>
      </div>

      <!-- 申请表单 -->
      <div class="application-form">
        <h3>申请信息</h3>
        <el-form :model="applicationForm" :rules="rules" ref="applicationFormRef" label-width="120px">
          <el-form-item label="申请留言" prop="message">
            <el-input
              v-model="applicationForm.message"
              type="textarea"
              :rows="4"
              placeholder="请详细描述您的学习需求、期望和目标..."
            />
          </el-form-item>
          
          <el-form-item label="价格报价" prop="price_offer">
            <el-input-number
              v-model="applicationForm.price_offer"
              :min="0"
              :precision="2"
              placeholder="可选：如果您有价格建议，请填写"
            />
            <span class="unit">元/{{ task?.price.unit === 'per_hour' ? '小时' : '次' }}</span>
          </el-form-item>

          <el-form-item label="联系方式" prop="contact_method">
            <el-radio-group v-model="applicationForm.contact_method">
              <el-radio label="message">站内消息</el-radio>
              <el-radio label="phone">电话联系</el-radio>
              <el-radio label="wechat">微信联系</el-radio>
            </el-radio-group>
          </el-form-item>

          <el-form-item label="期望上课时间">
            <el-date-picker
              v-model="applicationForm.preferred_time"
              type="datetime"
              placeholder="选择期望的上课时间"
              format="YYYY-MM-DD HH:mm"
              value-format="YYYY-MM-DD HH:mm:ss"
            />
          </el-form-item>

          <el-form-item>
            <el-button type="primary" @click="submitApplication" :loading="submitting">
              提交申请
            </el-button>
            <el-button @click="resetForm">重置</el-button>
          </el-form-item>
        </el-form>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { taskAPI } from '@/api/task'
import { applicationAPI } from '@/api/application'
import type { Task } from '@/api/task'

const route = useRoute()
const router = useRouter()

// 当前步骤（1-6）
const currentStep = ref(2)

// 任务信息
const task = ref<Task | null>(null)
const loading = ref(false)
const submitting = ref(false)

// 申请表单
const applicationForm = reactive({
  message: '',
  price_offer: undefined as number | undefined,
  contact_method: 'message',
  preferred_time: ''
})

// 表单验证规则
const rules = {
  message: [
    { required: true, message: '请填写申请留言', trigger: 'blur' },
    { min: 10, message: '留言至少10个字符', trigger: 'blur' }
  ],
  contact_method: [
    { required: true, message: '请选择联系方式', trigger: 'change' }
  ]
}

// 获取当前步骤描述
const getCurrentStepDescription = () => {
  const descriptions = [
    '浏览任务',
    '填写申请',
    '提交申请',
    '等待回复',
    '确认合作',
    '开始上课'
  ]
  return descriptions[currentStep.value - 1] || ''
}

// 获取任务详情
const fetchTaskDetail = async () => {
  const taskId = route.params.id
  if (!taskId) return
  
  loading.value = true
  try {
    const response = await taskAPI.getTaskDetail(Number(taskId))
    task.value = response.data
  } catch (error) {
    ElMessage.error('获取任务详情失败')
    console.error('获取任务详情失败:', error)
  } finally {
    loading.value = false
  }
}

// 提交申请
const submitApplication = async () => {
  if (!task.value) return
  
  try {
    await applicationAPI.createApplication({
      task_id: task.value.id,
      message: applicationForm.message,
      price_offer: applicationForm.price_offer
    })
    
    // 更新步骤到第3步
    currentStep.value = 3
    
    ElMessage.success('申请提交成功！')
    ElMessageBox.alert(
      '您的申请已提交，教师会在24小时内回复。请保持联系方式畅通。',
      '申请成功',
      {
        confirmButtonText: '确定',
        callback: () => {
          router.push('/student/applications')
        }
      }
    )
  } catch (error) {
    ElMessage.error('申请提交失败，请重试')
    console.error('提交申请失败:', error)
  }
}

// 重置表单
const resetForm = () => {
  applicationForm.message = ''
  applicationForm.price_offer = undefined
  applicationForm.contact_method = 'message'
  applicationForm.preferred_time = ''
}

// 返回上一页
const goBack = () => {
  router.go(-1)
}

// 状态格式化
const getStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    active: '招募中',
    paused: '已暂停',
    completed: '已完成',
    cancelled: '已取消'
  }
  return statusMap[status] || status
}

const getStatusType = (status: string) => {
  const typeMap: Record<string, string> = {
    active: 'success',
    paused: 'warning',
    completed: 'info',
    cancelled: 'danger'
  }
  return typeMap[status] || 'default'
}

onMounted(() => {
  fetchTaskDetail()
})
</script>

<style scoped>
.task-application-container {
  padding: 20px;
  max-width: 800px;
  margin: 0 auto;
}

.process-steps-card {
  margin-bottom: 20px;
}

.step-description {
  text-align: center;
  margin-top: 15px;
  padding: 10px;
  background-color: #f0f9ff;
  border-radius: 6px;
  border: 1px solid #bae6fd;
}

.step-description p {
  margin: 0;
  color: #0369a1;
  font-size: 14px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.task-info {
  margin-bottom: 30px;
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
}

.task-description,
.task-requirements {
  margin-top: 20px;
}

.task-description h4,
.task-requirements h4 {
  margin-bottom: 10px;
  color: #333;
}

.application-form {
  margin-top: 30px;
}

.unit {
  margin-left: 10px;
  color: #666;
}

.el-descriptions {
  margin-bottom: 20px;
}

/* 步骤指示器样式优化 */
:deep(.el-steps) {
  margin-bottom: 0;
}

:deep(.el-step__title) {
  font-size: 14px;
  font-weight: 500;
}

:deep(.el-step__description) {
  font-size: 12px;
  color: #666;
}
</style>
