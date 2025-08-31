<template>
  <div class="transaction-complete-container">
    <!-- 流程步骤指示器 -->
    <el-card class="process-steps-card">
      <el-steps :active="currentStep" finish-status="success" align-center>
        <el-step title="接受订单" description="教师接受学生申请" />
        <el-step title="确认时间" description="双方确认上课时间" />
        <el-step title="开始上课" description="按约定时间开始教学" />
        <el-step title="学生签到" description="学生确认上课开始" />
        <el-step title="课程进行" description="正常进行教学活动" />
        <el-step title="完成确认" description="教师输入验证码完成" />
        <el-step title="交易结算" description="系统自动处理资金" />
      </el-steps>
      <div class="step-description">
        <p>当前步骤：<strong>{{ getCurrentStepDescription() }}</strong></p>
      </div>
    </el-card>

    <el-card>
      <template #header>
        <div class="card-header">
          <h2>课程完成确认</h2>
          <el-button @click="goBack" type="primary">返回</el-button>
        </div>
      </template>

      <!-- 交易信息 -->
      <div class="transaction-info" v-if="transaction">
        <h3>交易详情</h3>
        <el-descriptions :column="2" border>
          <el-descriptions-item label="交易ID">{{ transaction.id }}</el-descriptions-item>
          <el-descriptions-item label="任务标题">{{ transaction.task?.title }}</el-descriptions-item>
          <el-descriptions-item label="学生姓名">{{ transaction.student?.nickname || transaction.student?.username }}</el-descriptions-item>
          <el-descriptions-item label="课程时长">{{ transaction.duration }}分钟</el-descriptions-item>
          <el-descriptions-item label="课程金额">{{ transaction.amount }}元</el-descriptions-item>
          <el-descriptions-item label="交易状态">
            <el-tag :type="getStatusType(transaction.status)">{{ getStatusText(transaction.status) }}</el-tag>
          </el-descriptions-item>
        </el-descriptions>
      </div>

      <!-- 验证码确认 -->
      <div class="verification-section" v-if="transaction?.status === 'in_progress'">
        <h3>课程完成验证</h3>
        <el-alert
          title="重要提示"
          type="warning"
          :closable="false"
          show-icon
        >
          <p>请向学生获取验证码，输入后确认课程完成。验证码由学生在上课结束后生成。</p>
        </el-alert>

        <el-form :model="verificationForm" :rules="rules" ref="verificationFormRef" label-width="120px" class="verification-form">
          <el-form-item label="验证码" prop="verification_code">
            <el-input
              v-model="verificationForm.verification_code"
              placeholder="请输入学生提供的验证码"
              maxlength="6"
              show-word-limit
              style="width: 200px"
            />
          </el-form-item>

          <el-form-item label="课程总结" prop="summary">
            <el-input
              v-model="verificationForm.summary"
              type="textarea"
              :rows="4"
              placeholder="请简要总结本次课程内容、学生表现等..."
            />
          </el-form-item>

          <el-form-item label="下次建议" prop="next_advice">
            <el-input
              v-model="verificationForm.next_advice"
              type="textarea"
              :rows="3"
              placeholder="请提供下次课程的建议和改进方向..."
            />
          </el-form-item>

          <el-form-item>
            <el-button type="success" @click="confirmComplete" :loading="submitting">
              确认完成课程
            </el-button>
            <el-button @click="resetForm">重置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 已完成状态 -->
      <div class="completed-section" v-else-if="transaction?.status === 'completed'">
        <el-result
          icon="success"
          title="课程已完成"
          sub-title="本次交易已成功完成，资金将按平台规则结算"
        >
          <template #extra>
            <el-button type="primary" @click="viewTransactionDetail">查看详情</el-button>
            <el-button @click="goBack">返回列表</el-button>
          </template>
        </el-result>
      </div>

      <!-- 其他状态 -->
      <div class="other-status" v-else>
        <el-result
          icon="info"
          title="交易状态异常"
          :sub-title="getStatusMessage(transaction?.status)"
        >
          <template #extra>
            <el-button @click="goBack">返回</el-button>
          </template>
        </el-result>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'

const route = useRoute()
const router = useRouter()

// 当前步骤（1-7）
const currentStep = ref(6)

// 交易信息
const transaction = ref<any>(null)
const loading = ref(false)
const submitting = ref(false)

// 验证表单
const verificationForm = reactive({
  verification_code: '',
  summary: '',
  next_advice: ''
})

// 表单验证规则
const rules = {
  verification_code: [
    { required: true, message: '请输入验证码', trigger: 'blur' },
    { min: 6, max: 6, message: '验证码为6位数字', trigger: 'blur' },
    { pattern: /^\d{6}$/, message: '验证码只能包含数字', trigger: 'blur' }
  ],
  summary: [
    { required: true, message: '请填写课程总结', trigger: 'blur' },
    { min: 10, message: '课程总结至少10个字符', trigger: 'blur' }
  ]
}

// 获取当前步骤描述
const getCurrentStepDescription = () => {
  const descriptions = [
    '接受订单',
    '确认时间',
    '开始上课',
    '学生签到',
    '课程进行',
    '完成确认',
    '交易结算'
  ]
  return descriptions[currentStep.value - 1] || ''
}

// 获取交易详情
const fetchTransactionDetail = async () => {
  const transactionId = route.params.id
  if (!transactionId) return
  
  loading.value = true
  try {
    // 这里应该调用实际的API
    // const response = await transactionAPI.getTransactionDetail(Number(transactionId))
    // transaction.value = response.data
    
    // 模拟数据
    transaction.value = {
      id: transactionId,
      status: 'in_progress',
      duration: 120,
      amount: 200,
      task: {
        title: '高中数学辅导'
      },
      student: {
        nickname: '张同学',
        username: 'student001'
      }
    }
  } catch (error) {
    ElMessage.error('获取交易详情失败')
    console.error('获取交易详情失败:', error)
  } finally {
    loading.value = false
  }
}

// 确认完成课程
const confirmComplete = async () => {
  if (!transaction.value) return
  
  try {
    // 这里应该调用实际的API
    // await transactionAPI.completeTransaction(transaction.value.id, verificationForm)
    
    // 更新步骤到第7步
    currentStep.value = 7
    
    ElMessage.success('课程完成确认成功！')
    ElMessageBox.alert(
      '课程已完成，系统将自动处理资金结算。感谢您的教学服务！',
      '确认成功',
      {
        confirmButtonText: '确定',
        callback: () => {
          // 刷新交易状态
          transaction.value.status = 'completed'
        }
      }
    )
  } catch (error) {
    ElMessage.error('确认失败，请重试')
    console.error('确认失败:', error)
  }
}

// 重置表单
const resetForm = () => {
  verificationForm.verification_code = ''
  verificationForm.summary = ''
  verificationForm.next_advice = ''
}

// 查看交易详情
const viewTransactionDetail = () => {
  // 跳转到交易详情页
  router.push(`/teacher/transactions/${transaction.value.id}`)
}

// 返回上一页
const goBack = () => {
  router.go(-1)
}

// 状态格式化
const getStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    pending: '待开始',
    in_progress: '进行中',
    completed: '已完成',
    cancelled: '已取消'
  }
  return statusMap[status] || status
}

const getStatusType = (status: string) => {
  const typeMap: Record<string, string> = {
    pending: 'info',
    in_progress: 'warning',
    completed: 'success',
    cancelled: 'danger'
  }
  return typeMap[status] || 'default'
}

const getStatusMessage = (status: string) => {
  const messageMap: Record<string, string> = {
    pending: '课程尚未开始，请等待学生签到',
    cancelled: '交易已取消，无法进行操作',
    completed: '课程已完成，无需额外操作'
  }
  return messageMap[status] || '当前状态不支持此操作'
}

onMounted(() => {
  fetchTransactionDetail()
})
</script>

<style scoped>
.transaction-complete-container {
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

.transaction-info {
  margin-bottom: 30px;
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
}

.verification-section {
  margin-top: 30px;
}

.verification-form {
  margin-top: 20px;
}

.completed-section,
.other-status {
  margin-top: 30px;
  text-align: center;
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
