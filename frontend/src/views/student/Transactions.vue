<template>
  <div class="student-transactions-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>我的交易</h1>
        </div>
        <p>管理您的家教交易和课程安排</p>
      </div>

      <div class="transactions-filter-container">
        <el-card class="filter-card">
          <div class="search-form">
            <el-input
              v-model="searchQuery"
              placeholder="搜索交易ID或课程名称"
              class="search-input"
              :prefix-icon="Search"
            />
            <el-select
              v-model="statusFilter"
              placeholder="交易状态"
              class="status-select"
            >
              <el-option label="全部" value=""></el-option>
              <el-option label="进行中" value="in_progress"></el-option>
              <el-option label="待确认" value="pending_confirmation"></el-option>
              <el-option label="已完成" value="completed"></el-option>
              <el-option label="已取消" value="cancelled"></el-option>
            </el-select>
            <el-date-picker
              v-model="dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              class="date-range-picker"
            />
            <el-button type="primary" @click="searchTransactions">搜索</el-button>
            <el-button @click="resetFilters">重置</el-button>
          </div>
        </el-card>
      </div>

      <div class="transaction-stats-container">
        <div class="stats-grid">
          <el-statistic
            :value="totalTransactions"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">总交易数</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="activeTransactions"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">进行中交易</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="pendingTransactions"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">待确认完成</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="totalSpent"
            prefix="¥"
            :precision="2"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">累计消费</span>
            </template>
          </el-statistic>
        </div>
      </div>

      <div class="transactions-container">
        <el-card class="transactions-card">
          <template #header>
            <div class="card-header">
              <span>交易列表</span>
              <el-button type="text" @click="refreshTransactions" :loading="isRefreshing">
                <el-icon><Refresh /></el-icon> 刷新
              </el-button>
            </div>
          </template>

          <!-- 加载状态 -->
          <div v-if="loading" class="loading-container">
            <el-loading :fullscreen="false" />
            <p>加载中...</p>
          </div>

          <!-- 空状态 -->
          <div v-else-if="transactions.length === 0" class="empty-state">
            <el-empty description="暂无交易记录" />
            <el-button type="primary" @click="goToRequirements" style="margin-top: 20px;">发布家教需求</el-button>
          </div>

          <!-- 交易列表 -->
          <div v-else class="transactions-table-container">
            <el-table
              :data="transactions"
              style="width: 100%"
              border
              size="medium"
              :row-class-name="tableRowClassName"
            >
              <el-table-column prop="transaction_id" label="交易ID" width="140" />
              <el-table-column prop="task_title" label="课程名称" min-width="200" />
              <el-table-column prop="teacher_name" label="教师姓名" width="100" />
              <el-table-column prop="total_amount" label="总金额" width="100" :formatter="formatCurrency" />
              <el-table-column prop="status" label="状态" width="100" :formatter="formatStatus" />
              <el-table-column prop="start_date" label="开始日期" width="120" :formatter="formatDate" />
              <el-table-column prop="end_date" label="结束日期" width="120" :formatter="formatDate" />
              <el-table-column label="操作" width="180" fixed="right">
                <template #default="scope">
                  <div class="action-buttons">
                    <el-button type="primary" size="small" @click="viewTransactionDetail(scope.row.id)">详情</el-button>
                    <el-button type="success" size="small" @click="confirmCompletion(scope.row.id)" v-if="canConfirmCompletion(scope.row)">确认完成</el-button>
                    <el-button type="danger" size="small" @click="cancelTransaction(scope.row.id)" v-if="canCancelTransaction(scope.row)">取消交易</el-button>
                    <el-button type="default" size="small" @click="contactTeacher(scope.row.teacher_id)" v-if="canContactTeacher(scope.row)">联系教师</el-button>
                  </div>
                </template>
              </el-table-column>
            </el-table>

            <!-- 分页 -->
            <div class="pagination-container">
              <el-pagination
                v-model:current-page="currentPage"
                v-model:page-size="pageSize"
                :page-sizes="[10, 20, 50, 100]"
                layout="total, sizes, prev, pager, next, jumper"
                :total="totalCount"
                @size-change="handleSizeChange"
                @current-change="handleCurrentChange"
              />
            </div>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Refresh, Edit, Delete, CheckCircle, CloseCircle } from '@element-plus/icons-vue'
import { transactionAPI } from '@/api/transaction'
import { TransactionStatus } from '@/api/transaction'
import type { Transaction } from '@/api/transaction'

const router = useRouter()

// 状态定义
const loading = ref(false)
const isRefreshing = ref(false)
const transactions = ref<Transaction[]>([])
const totalCount = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

// 搜索和筛选条件
const searchQuery = ref('')
const statusFilter = ref('')
const dateRange = ref<[string, string] | null>(null)

// 统计数据
const totalTransactions = ref(0)
const activeTransactions = ref(0)
const pendingTransactions = ref(0)
const totalSpent = ref(0)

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
  return '¥' + amount.toFixed(2)
}

const formatStatus = (status: string) => {
  const statusMap: Record<string, { text: string, color: string }> = {
    'in_progress': { text: '进行中', color: '#67c23a' },
    'pending_confirmation': { text: '待确认', color: '#e6a23c' },
    'completed': { text: '已完成', color: '#409eff' },
    'cancelled': { text: '已取消', color: '#f56c6c' }
  }
  const statusInfo = statusMap[status] || { text: status, color: '#909399' }
  return `<span style="color: ${statusInfo.color};">${statusInfo.text}</span>`
}

// 判断是否可以确认完成
const canConfirmCompletion = (transaction: Transaction) => {
  // 待确认状态可以确认完成
  return transaction.status === 'pending_confirmation'
}

// 判断是否可以取消交易
const canCancelTransaction = (transaction: Transaction) => {
  // 进行中状态可以取消
  return transaction.status === 'in_progress'
}

// 判断是否可以联系教师
const canContactTeacher = (transaction: Transaction) => {
  // 进行中和待确认状态可以联系教师
  return transaction.status === 'in_progress' || transaction.status === 'pending_confirmation'
}

// 表格行样式
const tableRowClassName = ({ row }: { row: Transaction }) => {
  switch (row.status) {
    case 'in_progress':
      return 'row-in-progress'
    case 'pending_confirmation':
      return 'row-pending'
    case 'completed':
      return 'row-completed'
    case 'cancelled':
      return 'row-cancelled'
    default:
      return ''
  }
}

// 映射API状态到前端展示状态
const mapTransactionStatus = (status: TransactionStatus): string => {
  const statusMap: Record<TransactionStatus, string> = {
    [TransactionStatus.CONFIRMED]: 'in_progress',
    [TransactionStatus.INTERVIEW_PENDING]: 'in_progress',
    [TransactionStatus.INTERVIEW_COMPLETED]: 'pending_confirmation',
    [TransactionStatus.IN_PROGRESS]: 'in_progress',
    [TransactionStatus.COMPLETED]: 'completed',
    [TransactionStatus.CANCELLED]: 'cancelled'
  }
  return statusMap[status] || 'in_progress'
}

// 更新统计数据
const updateStats = () => {
  // 总交易数
  totalTransactions.value = transactions.value.length  
  
  // 进行中交易数
  activeTransactions.value = transactions.value.filter(t => t.status === 'in_progress').length  
  
  // 待确认完成交易数
  pendingTransactions.value = transactions.value.filter(t => t.status === 'pending_confirmation').length  
  
  // 累计消费金额
  totalSpent.value = transactions.value
    .filter(t => t.status === 'completed')
    .reduce((sum, transaction) => sum + (transaction.total_amount || 0), 0)
}

// 搜索交易
const searchTransactions = () => {
  currentPage.value = 1
  fetchTransactions(1, pageSize.value)
}

// 重置筛选条件
const resetFilters = () => {
  searchQuery.value = ''
  statusFilter.value = ''
  dateRange.value = null
  currentPage.value = 1
  fetchTransactions(1, pageSize.value)
}

// 刷新交易列表
const refreshTransactions = () => {
  fetchTransactions(currentPage.value, pageSize.value, true)
}

// 更新获取交易列表方法以处理搜索和筛选条件
const fetchTransactions = async (page: number = 1, size: number = 10, refresh: boolean = false) => {
  try {
    if (refresh) {
      isRefreshing.value = true
    } else {
      loading.value = true
    }

    // 将页面状态映射到API的TransactionStatus枚举
    let apiStatus: TransactionStatus | undefined
    if (statusFilter.value === 'in_progress') {
      apiStatus = TransactionStatus.IN_PROGRESS
    } else if (statusFilter.value === 'pending_confirmation') {
      apiStatus = TransactionStatus.INTERVIEW_COMPLETED
    } else if (statusFilter.value === 'completed') {
      apiStatus = TransactionStatus.COMPLETED
    } else if (statusFilter.value === 'cancelled') {
      apiStatus = TransactionStatus.CANCELLED
    }

    const params = {
      page,
      pageSize: size,
      status: apiStatus,
      role: 'student', // 学生角色
      search: searchQuery.value,
      startDate: dateRange.value?.[0],
      endDate: dateRange.value?.[1]
    }

    const response = await transactionAPI.getMyTransactions(params)
    // 转换交易数据以适应表格展示
    transactions.value = response.data.list.map(transaction => ({
      ...transaction,
      transaction_id: `TX${transaction.id}`,
      task_title: transaction.task?.title || '未知课程',
      teacher_name: transaction.teacher?.name || '未知教师',
      teacher_id: transaction.teacher?.id || 0,
      total_amount: transaction.price?.amount || 0,
      status: mapTransactionStatus(transaction.status),
      start_date: transaction.schedule?.start_time || '',
      end_date: transaction.schedule?.end_time || ''
    }))
    totalCount.value = response.data.total
    
    // 更新统计数据
    updateStats()
  } catch (error: any) {
    ElMessage.error('获取交易列表失败：' + (error.message || '未知错误'))
  } finally {
    loading.value = false
    isRefreshing.value = false
  }
}

// 分页处理
const handleSizeChange = (size: number) => {
  pageSize.value = size
  fetchTransactions(1, size)
}

const handleCurrentChange = (current: number) => {
  currentPage.value = current
  fetchTransactions(current, pageSize.value)
}

// 查看交易详情
const viewTransactionDetail = (transactionId: number) => {
  router.push(`/student/transactions/${transactionId}`)
}

// 确认交易完成
const confirmCompletion = async (transactionId: number) => {
  ElMessageBox.confirm(
    '确认课程已完成吗？确认后将无法撤销，并会进行支付处理。',
    '确认完成',
    {
      confirmButtonText: '确认完成',
      cancelButtonText: '取消',
      type: 'success'
    }
  )
    .then(async () => {
      try {
        const transaction = transactions.value.find(t => t.id === transactionId)
        if (transaction) {
          // 使用真实API的updateTransactionStatus方法，将状态更新为已完成
          await transactionAPI.updateTransactionStatus(transactionId, {
            status: TransactionStatus.COMPLETED,
            note: '学生确认课程完成'
          })
          ElMessage.success('交易已完成')
          // 重新加载交易列表
          fetchTransactions(currentPage.value, pageSize.value)
        }
      } catch (error: any) {
        ElMessage.error('确认失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 取消交易
const cancelTransaction = async (transactionId: number) => {
  ElMessageBox.confirm(
    '确定要取消该交易吗？取消后可能会影响您的信用记录。',
    '取消交易',
    {
      confirmButtonText: '确定取消',
      cancelButtonText: '取消',
      type: 'error'
    }
  )
    .then(async () => {
      try {
        ElMessageBox.prompt(
          '请输入取消原因：',
          '取消交易',
          {
            confirmButtonText: '确定',
            cancelButtonText: '取消',
            inputPlaceholder: '请输入取消原因'
          }
        ).then(async ({ value }) => {
          // 使用真实API的cancelTransaction方法，带取消原因参数
          await transactionAPI.cancelTransaction(transactionId, {
            reason: value,
            cancellation_fee: 0 // 假设没有取消费用
          })
          ElMessage.success('交易已取消')
          // 重新加载交易列表
          fetchTransactions(currentPage.value, pageSize.value)
        })
      } catch (error: any) {
        ElMessage.error('取消失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 联系教师
const contactTeacher = (teacherId: number) => {
  ElMessage.info('即将打开与教师的聊天窗口')
  // 这里应该打开与教师的聊天窗口或跳转到聊天页面
  // 例如：router.push(`/chat/${teacherId}`)
}

// 前往需求发布页面
const goToRequirements = () => {
  router.push('/student/requirements/create')
}

// 组件挂载时加载数据
onMounted(() => {
  fetchTransactions()
})
</script>

<style scoped lang="scss">
.student-transactions-page {
  min-height: 100vh;
  background-color: #f5f7fa;
}

.container {
  max-width: 1200px;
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

.transactions-filter-container {
  margin-bottom: 20px;
  .filter-card {
    background-color: white;
    border-radius: 8px;
  }
  .search-form {
    display: flex;
    gap: 15px;
    align-items: center;
    padding: 15px;
    flex-wrap: wrap;
  }
  .search-input {
    width: 300px;
  }
  .status-select {
    width: 180px;
  }
  .date-range-picker {
    width: 280px;
  }
}

.transaction-stats-container {
  margin-bottom: 20px;
  .stats-grid {
    display: flex;
    gap: 20px;
    flex-wrap: wrap;
  }
  .stat-card {
    flex: 1;
    min-width: 200px;
    background-color: white;
    border-radius: 8px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
    .stat-label {
      font-size: 14px;
      color: #606266;
    }
  }
}

.transactions-container {
  .transactions-card {
    background-color: white;
    border-radius: 8px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
    .card-header {
      display: flex;
      align-items: center;
      gap: 10px;
      justify-content: space-between;
      flex-wrap: wrap;
    }
  }
  .loading-container,
  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 60px 20px;
    min-height: 300px;
    p {
      margin-top: 10px;
      color: #909399;
    }
  }
  .transactions-table-container {
    .transactions-table {
      margin-top: 10px;
      .row-in-progress {
        background-color: #f0f9eb;
      }
      .row-pending {
        background-color: #fdf6ec;
      }
      .row-completed {
        background-color: #ecf5ff;
      }
      .row-cancelled {
        background-color: #fef0f0;
        opacity: 0.7;
      }
      .action-buttons {
        display: flex;
        gap: 5px;
        flex-wrap: wrap;
      }
    }
    .pagination-container {
      margin-top: 20px;
      display: flex;
      justify-content: flex-end;
      padding: 10px;
    }
  }
}

@media (max-width: 768px) {
  .search-form {
    flex-direction: column;
    align-items: stretch;
  }
  .search-input,
  .status-select,
  .date-range-picker {
    width: 100%;
  }
  .stats-grid {
    flex-direction: column;
  }
  .card-header {
    flex-direction: column;
    align-items: flex-start !important;
  }
  .transactions-table {
    display: block;
    overflow-x: auto;
  }
}
</style>