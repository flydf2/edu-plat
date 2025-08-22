<template>
  <div class="complete-course-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>课程结束确认</h1>
        </div>
        <p>确认课程完成并对学生进行评价</p>
      </div>

      <!-- 加载状态 -->
      <div v-if="loading" class="loading-container">
        <el-loading :fullscreen="false" />
        <p>加载中...</p>
      </div>

      <!-- 错误状态 -->
      <div v-else-if="error" class="error-container">
        <el-alert :message="error" type="error" show-icon />
        <el-button type="primary" @click="fetchTransactionDetail()">重新加载</el-button>
      </div>

      <!-- 内容区域 -->
      <div v-else class="content-container">
        <div class="transaction-info-card">
          <el-card class="info-card">
            <template #header>
              <div class="card-header">
                <span>交易信息</span>
              </div>
            </template>
            <div class="info-grid">
              <div class="info-item">
                <span class="info-label">交易ID：</span>
                <span class="info-value">{{ transaction.id }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">任务标题：</span>
                <span class="info-value">{{ transaction.task_title }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">学生名称：</span>
                <span class="info-value">{{ transaction.student_name }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">教学科目：</span>
                <span class="info-value">{{ formatSubject(transaction.subject) }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">总课时：</span>
                <span class="info-value">{{ transaction.total_hours }} 课时</span>
              </div>
              <div class="info-item">
                <span class="info-label">总金额：</span>
                <span class="info-value price">{{ formatCurrency(transaction.total_amount) }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">开始日期：</span>
                <span class="info-value">{{ formatDate(transaction.start_date) }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">结束日期：</span>
                <span class="info-value">{{ formatDate(transaction.end_date) }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">交易状态：</span>
                <span class="info-value status">{{ formatStatus(transaction.status) }}</span>
              </div>
            </div>
          </el-card>
        </div>

        <div class="completion-form-card">
          <el-card class="form-card">
            <template #header>
              <div class="card-header">
                <span>课程完成确认</span>
              </div>
            </template>
            <el-form
              :model="form"
              ref="formRef"
              label-width="120px"
              :rules="rules"
              class="completion-form"
            >
              <el-form-item label="实际完成课时" prop="actualHours">
                <el-input v-model="form.actualHours" type="number" min="0" placeholder="请输入实际完成的课时数" />
              </el-form-item>
              
              <el-form-item label="课程总结" prop="summary">
                <el-input v-model="form.summary" type="textarea" rows="4" placeholder="请简要总结本次教学的内容和成果" />
              </el-form-item>
              
              <el-form-item label="学生评价" prop="rating">
                <div class="rating-container">
                  <el-rate v-model="form.rating" :max="5" show-score />
                </div>
              </el-form-item>
              
              <el-form-item label="评价内容" prop="comment">
                <el-input v-model="form.comment" type="textarea" rows="4" placeholder="请对学生的学习态度、接受能力等方面进行评价" />
              </el-form-item>
              
              <el-form-item v-if="transaction.status === 'in_progress'">
                <div class="form-actions">
                  <el-button type="primary" @click="handleSubmit" :loading="submitting">确认完成课程</el-button>
                  <el-button @click="router.back()">取消</el-button>
                </div>
              </el-form-item>
              
              <el-form-item v-else>
                <div class="form-actions">
                  <el-button type="primary" @click="router.back()">返回</el-button>
                </div>
              </el-form-item>
            </el-form>
          </el-card>
        </div>

        <div class="notes-section">
          <el-card class="notes-card">
            <template #header>
              <div class="card-header">
                <span>重要提示</span>
              </div>
            </template>
            <el-alert
              title="课程完成确认后，将进入以下流程："
              type="warning"
              show-icon
              :closable="false"
              class="alert-item"
            >
              <ul class="alert-list">
                <li>1. 学生将收到课程完成通知</li>
                <li>2. 系统将开始交易结算流程</li>
                <li>3. 您的评价将对学生产生影响</li>
                <li>4. 完成后将无法修改确认信息</li>
              </ul>
            </el-alert>
          </el-card>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { transactionAPI, TransactionStatus } from '@/api/transaction'
import type { Transaction } from '@/api/transaction'
import type { FormInstance, FormRules } from 'element-plus'

const router = useRouter()
const route = useRoute()
const transactionId = computed(() => route.params.transactionId as string)

// 状态定义
const loading = ref(false)
const submitting = ref(false)
const error = ref('')
const transaction = ref<Transaction | null>(null)
const formRef = ref<FormInstance>()

// 表单数据
const form = ref({
  actualHours: 0,
  summary: '',
  rating: 5,
  comment: ''
})

// 表单验证规则
const rules = ref<FormRules>({
  actualHours: [
    { required: true, message: '请输入实际完成课时', trigger: 'blur' },
    { type: 'number', min: 0, message: '课时数不能为负数', trigger: 'blur' }
  ],
  summary: [
    { required: true, message: '请输入课程总结', trigger: 'blur' },
    { min: 20, message: '课程总结至少20个字符', trigger: 'blur' }
  ],
  rating: [
    { required: true, message: '请对学生进行评价', trigger: 'change' }
  ],
  comment: [
    { required: true, message: '请输入评价内容', trigger: 'blur' },
    { min: 10, message: '评价内容至少10个字符', trigger: 'blur' }
  ]
})

// 格式化函数
const formatDate = (dateString: string) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit'
  }).format(date)
}

const formatCurrency = (amount: number) => {
  return `¥${amount.toFixed(2)}`
}

const formatSubject = (subject: string) => {
  const subjectMap: Record<string, string> = {
    'chinese': '语文',
    'math': '数学',
    'english': '英语',
    'physics': '物理',
    'chemistry': '化学',
    'biology': '生物',
    'history': '历史',
    'geography': '地理',
    'politics': '政治',
    'computer': '计算机',
    'art': '美术',
    'music': '音乐',
    'sports': '体育',
    'other': '其他'
  }
  return subjectMap[subject] || subject
}

const formatStatus = (status: string) => {
  const statusMap: Record<string, { text: string, color: string }> = {
    'pending': { text: '待开始', color: '#e6a23c' },
    'in_progress': { text: '进行中', color: '#67c23a' },
    'awaiting_confirmation': { text: '待确认', color: '#409eff' },
    'completed': { text: '已完成', color: '#909399' },
    'cancelled': { text: '已取消', color: '#f56c6c' }
  }
  const statusInfo = statusMap[status] || { text: status, color: '#909399' }
  return `<span style="color: ${statusInfo.color};">${statusInfo.text}</span>`
}

// 获取交易详情
const fetchTransactionDetail = async () => {
  try {
    loading.value = true
    error.value = ''
    
    const response = await transactionAPI.getTransactionDetail(Number(transactionId.value))
    transaction.value = response
    
    // 初始化表单数据
    form.value.actualHours = response.data.total_hours
  } catch (error: any) {
    error.value = '获取交易详情失败：' + (error.message || '未知错误')
  } finally {
    loading.value = false
  }
}

// 提交表单
const handleSubmit = async () => {
  try {
    // 验证表单
    await formRef.value?.validate()
    
    // 二次确认
    ElMessageBox.confirm(
      '确认完成课程并提交评价？提交后将无法修改。',
      '确认完成',
      {
        confirmButtonText: '确认提交',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
      .then(async () => {
        submitting.value = true
        
        try {
          // 提交完成确认，更新交易状态为已完成
          await transactionAPI.updateTransactionStatus(Number(transactionId.value), {
            status: TransactionStatus.COMPLETED,
            note: `课程已完成，实际课时：${form.value.actualHours}，总结：${form.value.summary}，学生评价：${form.value.rating}分，评价内容：${form.value.comment}`
          })
          
          // 提交学生评价
          await transactionAPI.submitReview(Number(transactionId.value), {
            rating: form.value.rating,
            comment: form.value.comment,
            anonymous: false
          })
          
          ElMessage.success('课程已成功完成')
          
          // 跳转回交易详情页
          router.push(`/teacher/transactions/${transactionId.value}`)
        } catch (error: any) {
          ElMessage.error('提交失败：' + (error.message || '未知错误'))
        } finally {
          submitting.value = false
        }
      })
      .catch(() => {
        // 用户取消操作
      })
  } catch (error) {
    // 表单验证失败或其他错误
  }
}

// 组件挂载时加载数据
onMounted(() => {
  fetchTransactionDetail()
})
</script>

<style scoped lang="scss">
.complete-course-page {
  min-height: 100vh;
  background-color: #f5f7fa;
}

.container {
  max-width: 900px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  margin-bottom: 20px;
  .header-content {
    h1 {
      font-size: 24px;
      font-weight: 600;
      color: #303133;
      margin: 0;
    }
  }
  p {
    font-size: 14px;
    color: #606266;
  }
}

.loading-container,
.error-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px 20px;
  min-height: 300px;
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  p {
    margin-top: 10px;
    color: #909399;
  }
}

.content-container {
  .transaction-info-card,
  .completion-form-card,
  .notes-section {
    margin-bottom: 20px;
  }
  .info-card,
  .form-card,
  .notes-card {
    background-color: white;
    border-radius: 8px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
    .card-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
    }
  }
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 15px;
  padding-top: 10px;
}

.info-item {
  display: flex;
  flex-direction: column;
  .info-label {
    font-size: 12px;
    color: #909399;
    margin-bottom: 4px;
  }
  .info-value {
    font-size: 14px;
    color: #303133;
  }
  .price {
    font-weight: 600;
    color: #e6a23c;
  }
  .status {
    display: inline-block;
  }
}

.completion-form {
  padding: 20px 0;
  .rating-container {
    display: flex;
    align-items: center;
    .el-rate {
      margin-right: 10px;
    }
  }
  .form-actions {
    display: flex;
    gap: 10px;
    justify-content: flex-end;
  }
}

.notes-section {
  .alert-item {
    margin-bottom: 0;
  }
  .alert-list {
    margin-top: 10px;
    padding-left: 20px;
    li {
      margin-bottom: 5px;
    }
  }
}

@media (max-width: 768px) {
  .container {
    padding: 15px;
  }
  .info-grid {
    grid-template-columns: 1fr;
  }
  .form-actions {
    justify-content: center;
  }
}
</style>