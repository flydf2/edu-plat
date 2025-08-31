<template>
  <div class="transaction-control-container">
    <!-- 流程步骤指示器 -->
    <el-card class="process-steps-card">
      <el-steps :active="currentStep" finish-status="success" align-center>
        <el-step title="发布任务" description="教师发布教学任务" />
        <el-step title="接收申请" description="学生提交申请" />
        <el-step title="审核申请" description="教师审核学生申请" />
        <el-step title="确认合作" description="双方确认合作意向" />
        <el-step title="开始上课" description="按约定时间教学" />
        <el-step title="完成课程" description="教师确认课程完成" />
        <el-step title="资金结算" description="系统处理交易结算" />
      </el-steps>
      <div class="step-description">
        <p>当前步骤：<strong>{{ getCurrentStepDescription() }}</strong></p>
        <p class="step-tip">{{ getStepTip() }}</p>
      </div>
    </el-card>

    <el-card>
      <template #header>
        <div class="card-header">
          <h2>交易状态控制</h2>
          <el-button @click="refreshData" type="primary" :loading="loading">
            <el-icon><Refresh /></el-icon> 刷新
          </el-button>
        </div>
      </template>

      <!-- 状态概览 -->
      <div class="status-overview">
        <el-row :gutter="20">
          <el-col :span="6">
            <el-card class="status-card" :body-style="{ padding: '20px' }">
              <div class="status-content">
                <div class="status-icon active">
                  <el-icon><Check /></el-icon>
                </div>
                <div class="status-info">
                  <div class="status-number">{{ stats.activeTasks }}</div>
                  <div class="status-label">进行中任务</div>
                </div>
              </div>
            </el-card>
          </el-col>
          <el-col :span="6">
            <el-card class="status-card" :body-style="{ padding: '20px' }">
              <div class="status-content">
                <div class="status-icon pending">
                  <el-icon><Clock /></el-icon>
                </div>
                <div class="status-info">
                  <div class="status-number">{{ stats.pendingTransactions }}</div>
                  <div class="status-label">待完成交易</div>
                </div>
              </div>
            </el-card>
          </el-col>
          <el-col :span="6">
            <el-card class="status-card" :body-style="{ padding: '20px' }">
              <div class="status-content">
                <div class="status-icon warning">
                  <el-icon><Warning /></el-icon>
                </div>
                <div class="status-info">
                  <div class="status-number">{{ stats.overdueTransactions }}</div>
                  <div class="status-label">逾期交易</div>
                </div>
              </div>
            </el-card>
          </el-col>
          <el-col :span="6">
            <el-card class="status-card" :body-style="{ padding: '20px' }">
              <div class="status-content">
                <div class="status-icon completed">
                  <el-icon><SuccessFilled /></el-icon>
                </div>
                <div class="status-info">
                  <div class="status-number">{{ stats.completedTransactions }}</div>
                  <div class="status-label">已完成交易</div>
                </div>
              </div>
            </el-card>
          </el-col>
        </el-row>
      </div>

      <!-- 限制状态提示 -->
      <div class="restriction-alert" v-if="hasRestrictions">
        <el-alert
          title="当前存在限制"
          type="warning"
          :closable="false"
          show-icon
        >
          <template #default>
            <p>由于存在未完成的交易，系统已限制以下操作：</p>
            <ul>
              <li v-if="restrictions.canPublishTask === false">❌ 发布新任务</li>
              <li v-if="restrictions.canAcceptOrder === false">❌ 接受新订单</li>
              <li v-if="restrictions.canWithdrawFunds === false">❌ 提现资金</li>
            </ul>
            <p>请先完成现有交易后再进行相关操作。</p>
          </template>
        </el-alert>
      </div>

      <!-- 交易列表 -->
      <div class="transaction-list">
        <h3>未完成交易列表</h3>
        <el-table :data="transactions" v-loading="loading" style="width: 100%">
          <el-table-column prop="id" label="交易ID" width="100" />
          <el-table-column prop="task.title" label="任务标题" min-width="200" />
          <el-table-column prop="student.nickname" label="学生" width="120" />
          <el-table-column prop="start_time" label="开始时间" width="180" />
          <el-table-column prop="duration" label="时长" width="100">
            <template #default="scope">
              {{ scope.row.duration }}分钟
            </template>
          </el-table-column>
          <el-table-column prop="amount" label="金额" width="100">
            <template #default="scope">
              ¥{{ scope.row.amount }}
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="120">
            <template #default="scope">
              <el-tag :type="getStatusType(scope.row.status)">
                {{ getStatusText(scope.row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="200" fixed="right">
            <template #default="scope">
              <el-button 
                size="small" 
                type="primary"
                @click="completeTransaction(scope.row.id)"
                v-if="scope.row.status === 'in_progress'"
              >
                完成课程
              </el-button>
              <el-button 
                size="small" 
                @click="viewDetail(scope.row.id)"
              >
                查看详情
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <!-- 操作建议 -->
      <div class="action-suggestions">
        <h3>操作建议</h3>
        <el-card class="suggestion-card">
          <div class="suggestion-item">
            <el-icon class="suggestion-icon"><InfoFilled /></el-icon>
            <div class="suggestion-content">
              <h4>及时完成交易</h4>
              <p>建议在课程结束后24小时内完成交易确认，避免影响后续操作。</p>
            </div>
          </div>
          <div class="suggestion-item">
            <el-icon class="suggestion-icon"><Clock /></el-icon>
            <div class="suggestion-content">
              <h4>合理安排时间</h4>
              <p>避免同时进行过多交易，建议控制在3-5个活跃交易以内。</p>
            </div>
          </div>
          <div class="suggestion-item">
            <el-icon class="suggestion-icon"><Message /></el-icon>
            <div class="suggestion-content">
              <h4>保持沟通</h4>
              <p>与学生保持良好沟通，确保课程质量和交易顺利进行。</p>
            </div>
          </div>
        </el-card>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Refresh, Check, Clock, Warning, SuccessFilled, InfoFilled, Message } from '@element-plus/icons-vue'

const router = useRouter()

// 当前步骤（1-7）
const currentStep = ref(5)

// 加载状态
const loading = ref(false)

// 统计数据
const stats = reactive({
  activeTasks: 0,
  pendingTransactions: 0,
  overdueTransactions: 0,
  completedTransactions: 0
})

// 交易列表
const transactions = ref<any[]>([])

// 限制状态
const restrictions = reactive({
  canPublishTask: true,
  canAcceptOrder: true,
  canWithdrawFunds: true
})

// 计算是否有限制
const hasRestrictions = computed(() => {
  return !restrictions.canPublishTask || 
         !restrictions.canAcceptOrder || 
         !restrictions.canWithdrawFunds
})

// 获取当前步骤描述
const getCurrentStepDescription = () => {
  const descriptions = [
    '发布任务',
    '接收申请',
    '审核申请',
    '确认合作',
    '开始上课',
    '完成课程',
    '资金结算'
  ]
  return descriptions[currentStep.value - 1] || ''
}

// 获取步骤提示
const getStepTip = () => {
  const tips = [
    '发布教学任务，等待学生申请',
    '查看学生提交的申请信息',
    '仔细审核学生资质和需求',
    '与学生确认合作细节和时间',
    '按约定时间开始教学活动',
    '课程结束后及时确认完成',
    '系统自动处理资金结算'
  ]
  return tips[currentStep.value - 1] || ''
}

// 获取数据
const fetchData = async () => {
  loading.value = true
  try {
    // 这里应该调用实际的API
    // const response = await transactionAPI.getTransactionControlData()
    
    // 模拟数据
    stats.activeTasks = 2
    stats.pendingTransactions = 3
    stats.overdueTransactions = 1
    stats.completedTransactions = 15
    
    transactions.value = [
      {
        id: 1,
        task: { title: '高中数学辅导' },
        student: { nickname: '张同学' },
        start_time: '2024-12-30 14:00',
        duration: 120,
        amount: 200,
        status: 'in_progress'
      },
      {
        id: 2,
        task: { title: '英语口语练习' },
        student: { nickname: '李同学' },
        start_time: '2024-12-30 16:00',
        duration: 90,
        amount: 150,
        status: 'pending'
      }
    ]
    
    // 检查限制状态
    checkRestrictions()
    
    // 根据交易状态更新当前步骤
    updateCurrentStep()
  } catch (error) {
    ElMessage.error('获取数据失败')
    console.error('获取数据失败:', error)
  } finally {
    loading.value = false
  }
}

// 更新当前步骤
const updateCurrentStep = () => {
  const hasActiveTransactions = transactions.value.some(t => t.status === 'in_progress')
  const hasPendingTransactions = transactions.value.some(t => t.status === 'pending')
  
  if (hasActiveTransactions) {
    currentStep.value = 5 // 开始上课
  } else if (hasPendingTransactions) {
    currentStep.value = 4 // 确认合作
  } else if (stats.activeTasks > 0) {
    currentStep.value = 3 // 审核申请
  } else {
    currentStep.value = 1 // 发布任务
  }
}

// 检查限制状态
const checkRestrictions = () => {
  // 根据未完成交易数量判断限制
  const unfinishedCount = transactions.value.filter(t => 
    t.status === 'pending' || t.status === 'in_progress'
  ).length
  
  restrictions.canPublishTask = unfinishedCount < 5
  restrictions.canAcceptOrder = unfinishedCount < 3
  restrictions.canWithdrawFunds = unfinishedCount === 0
}

// 完成交易
const completeTransaction = (transactionId: number) => {
  router.push(`/teacher/transaction-complete/${transactionId}`)
}

// 查看详情
const viewDetail = (transactionId: number) => {
  router.push(`/teacher/transactions/${transactionId}`)
}

// 刷新数据
const refreshData = () => {
  fetchData()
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

onMounted(() => {
  fetchData()
})
</script>

<style scoped>
.transaction-control-container {
  padding: 20px;
}

.process-steps-card {
  margin-bottom: 20px;
}

.step-description {
  text-align: center;
  margin-top: 15px;
  padding: 15px;
  background-color: #f0f9ff;
  border-radius: 6px;
  border: 1px solid #bae6fd;
}

.step-description p {
  margin: 0 0 8px 0;
  color: #0369a1;
  font-size: 14px;
}

.step-description p:last-child {
  margin-bottom: 0;
}

.step-tip {
  color: #059669 !important;
  font-style: italic;
  font-size: 13px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.status-overview {
  margin-bottom: 30px;
}

.status-card {
  text-align: center;
}

.status-content {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 15px;
}

.status-icon {
  width: 50px;
  height: 50px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  color: white;
}

.status-icon.active {
  background-color: #67c23a;
}

.status-icon.pending {
  background-color: #e6a23c;
}

.status-icon.warning {
  background-color: #f56c6c;
}

.status-icon.completed {
  background-color: #409eff;
}

.status-info {
  text-align: left;
}

.status-number {
  font-size: 24px;
  font-weight: bold;
  margin-bottom: 5px;
}

.status-label {
  color: #666;
  font-size: 14px;
}

.restriction-alert {
  margin-bottom: 30px;
}

.restriction-alert ul {
  margin: 10px 0;
  padding-left: 20px;
}

.transaction-list {
  margin-bottom: 30px;
}

.transaction-list h3 {
  margin-bottom: 20px;
}

.action-suggestions h3 {
  margin-bottom: 20px;
}

.suggestion-card {
  background-color: #f8f9fa;
}

.suggestion-item {
  display: flex;
  align-items: flex-start;
  gap: 15px;
  margin-bottom: 20px;
}

.suggestion-item:last-child {
  margin-bottom: 0;
}

.suggestion-icon {
  font-size: 20px;
  color: #409eff;
  margin-top: 2px;
}

.suggestion-content h4 {
  margin: 0 0 8px 0;
  color: #333;
}

.suggestion-content p {
  margin: 0;
  color: #666;
  line-height: 1.5;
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
