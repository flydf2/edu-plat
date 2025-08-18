<template>
  <div class="admin-finance">
    <h2>支付付款管理</h2>
    
    <!-- 支付付款概览 -->
    <div class="finance-overview">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>支付付款概览</span>
          </div>
        </template>
        <div class="overview-stats">
          <div class="stat-item">
            <div class="stat-value">¥{{ totalIncome.toLocaleString() }}</div>
            <div class="stat-label">总收入</div>
          </div>
          <div class="stat-item">
            <div class="stat-value">{{ totalTransactions }}</div>
            <div class="stat-label">总交易数</div>
          </div>
          <div class="stat-item">
            <div class="stat-value">{{ completedTransactions }}</div>
            <div class="stat-label">已完成交易</div>
          </div>
          <div class="stat-item">
            <div class="stat-value">{{ successRate }}%</div>
            <div class="stat-label">交易成功率</div>
          </div>
        </div>
      </el-card>
    </div>

    <!-- 收入趋势图表 -->
    <div class="revenue-chart">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>收入趋势</span>
            <el-select v-model="chartPeriod" class="period-select" placeholder="选择时间段">
              <el-option label="本周" value="week"></el-option>
              <el-option label="本月" value="month"></el-option>
              <el-option label="本年" value="year"></el-option>
            </el-select>
          </div>
        </template>
        <div id="revenueChart" style="height: 300px;"></div>
      </el-card>
    </div>

    <!-- 交易记录表格 -->
    <div class="transaction-records">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>交易记录</span>
          </div>
        </template>
        <div class="search-filter">
          <el-input v-model="searchKeyword" placeholder="搜索交易ID/用户" style="width: 300px;"></el-input>
          <el-select v-model="transactionStatus" placeholder="交易状态">
            <el-option label="全部" value=""></el-option>
            <el-option v-for="status in transactionStatusOptions" :key="status.value" :label="status.label" :value="status.value"></el-option>
          </el-select>
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
          />
        </div>
        <el-table v-loading="loadingTransactions" :data="transactionsData" style="width: 100%;">
          <el-table-column prop="id" label="交易ID" width="100"></el-table-column>
          <el-table-column prop="task.title" label="任务名称"></el-table-column>
          <el-table-column prop="teacher.name" label="教师" width="120"></el-table-column>
          <el-table-column prop="student.name" label="学生" width="120"></el-table-column>
          <el-table-column prop="price.amount" label="金额" width="100" align="right">
            <template #default="scope">¥{{ scope.row.price.amount }}</template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <span :class="getStatusClass(scope.row.status)">{{ getStatusText(scope.row.status) }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="创建时间" width="180"></el-table-column>
          <el-table-column label="操作" width="100" fixed="right">
            <template #default="scope">
              <el-button type="text" @click="viewTransactionDetail(scope.row.id)">查看</el-button>
            </template>
          </el-table-column>
        </el-table>
        <div class="pagination-container">
          <el-pagination
            v-model:current-page="transactionPage.current"
            v-model:page-size="transactionPage.size"
            :page-sizes="[10, 20, 50, 100]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="transactionTotal"
            @size-change="handleTransactionSizeChange"
            @current-change="handleTransactionCurrentChange"
          />
        </div>
      </el-card>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { ElMessage } from 'element-plus'
import { transactionAPI, TransactionStatus, Period } from '@/api/transaction'
import { orderAPI, OrderStatus } from '@/api/order'
import type { Transaction, TransactionStats } from '@/api/transaction'
import * as echarts from 'echarts'

// 支付付款统计数据
const totalIncome = ref(0)
const totalTransactions = ref(0)
const completedTransactions = ref(0)
const successRate = ref(0)

// 图表数据和配置
const chartPeriod = ref<'week' | 'month' | 'year'>('month')
const revenueChart = ref<any>(null)

// 交易记录数据
const transactionsData = ref<Transaction[]>([])
const transactionTotal = ref(0)
const transactionPage = ref<{ current: number; size: number }>({ current: 1, size: 10 })
const loadingTransactions = ref(false)
const searchKeyword = ref('')
const transactionStatus = ref('')
const dateRange = ref<string[]>([])

// 交易状态选项
const transactionStatusOptions = ref([
  { label: '已确认', value: TransactionStatus.CONFIRMED },
  { label: '面试待确认', value: TransactionStatus.INTERVIEW_PENDING },
  { label: '面试已完成', value: TransactionStatus.INTERVIEW_COMPLETED },
  { label: '进行中', value: TransactionStatus.IN_PROGRESS },
  { label: '已完成', value: TransactionStatus.COMPLETED },
  { label: '已取消', value: TransactionStatus.CANCELLED }
])

// 初始化图表
function initChart() {
  if (revenueChart.value) {
    revenueChart.value.dispose()
  }
  const chartDom = document.getElementById('revenueChart')
  if (chartDom) {
    revenueChart.value = echarts.init(chartDom)
    updateChartData()
  }
}

// 更新图表数据
async function updateChartData() {
  try {
    // 模拟图表数据（实际项目中应该从API获取）
    const days = 30
    const labels = []
    const data = []
    
    const today = new Date()
    for (let i = days - 1; i >= 0; i--) {
      const date = new Date(today)
      date.setDate(today.getDate() - i)
      labels.push(`${date.getMonth() + 1}/${date.getDate()}`)
      data.push(Math.floor(Math.random() * 10000) + 1000)
    }
    
    const option = {
      tooltip: {
        trigger: 'axis',
        formatter: '{b}: ¥{c}'
      },
      grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true
      },
      xAxis: {
        type: 'category',
        boundaryGap: false,
        data: labels,
        axisLabel: {
          interval: Math.floor(labels.length / 7)
        }
      },
      yAxis: {
        type: 'value',
        axisLabel: {
          formatter: '¥{value}'
        }
      },
      series: [
        {
          name: '收入',
          type: 'line',
          stack: 'Total',
          data: data,
          areaStyle: {},
          emphasis: {
            focus: 'series'
          }
        }
      ]
    }
    
    if (revenueChart.value) {
      revenueChart.value.setOption(option)
    }
  } catch (error) {
    ElMessage.error('获取图表数据失败')
  }
}

// 获取支付付款概览数据
async function fetchFinanceOverview() {
  try {
    const res = await transactionAPI.getTransactionStats({})
    totalIncome.value = res.data.total_income
    totalTransactions.value = res.data.total_transactions
    completedTransactions.value = res.data.completed_transactions
    successRate.value = Math.round(res.data.success_rate * 100)
  } catch (error) {
    ElMessage.error('获取支付付款概览数据失败')
  }
}

// 获取交易记录列表
async function fetchTransactions() {
  try {
    loadingTransactions.value = true
    const params = {
      page: transactionPage.current,
      pageSize: transactionPage.size,
      status: transactionStatus.value as TransactionStatus | undefined,
      // 可以在这里添加日期范围和搜索关键词的参数
    }
    
    const res = await transactionAPI.getMyTransactions(params)
    transactionsData.value = res.data.list
    transactionTotal.value = res.data.total
  } catch (error) {
    ElMessage.error('获取交易记录失败')
  } finally {
    loadingTransactions.value = false
  }
}

// 查看交易详情
function viewTransactionDetail(id: number) {
  // 这里可以跳转到交易详情页面
  console.log('查看交易详情:', id)
  ElMessage.info('交易详情功能待实现')
}

// 处理分页大小变化
function handleTransactionSizeChange(size: number) {
  transactionPage.size = size
  fetchTransactions()
}

// 处理分页当前页变化
function handleTransactionCurrentChange(current: number) {
  transactionPage.current = current
  fetchTransactions()
}

// 获取状态文本
function getStatusText(status: string) {
  const statusMap: Record<string, string> = {
    [TransactionStatus.CONFIRMED]: '已确认',
    [TransactionStatus.INTERVIEW_PENDING]: '面试待确认',
    [TransactionStatus.INTERVIEW_COMPLETED]: '面试已完成',
    [TransactionStatus.IN_PROGRESS]: '进行中',
    [TransactionStatus.COMPLETED]: '已完成',
    [TransactionStatus.CANCELLED]: '已取消'
  }
  return statusMap[status] || status
}

// 获取状态样式类名
function getStatusClass(status: string) {
  const statusClassMap: Record<string, string> = {
    [TransactionStatus.CONFIRMED]: 'status-confirmed',
    [TransactionStatus.INTERVIEW_PENDING]: 'status-pending',
    [TransactionStatus.INTERVIEW_COMPLETED]: 'status-interview-completed',
    [TransactionStatus.IN_PROGRESS]: 'status-in-progress',
    [TransactionStatus.COMPLETED]: 'status-completed',
    [TransactionStatus.CANCELLED]: 'status-cancelled'
  }
  return statusClassMap[status] || ''
}

// 监听图表周期变化
chartPeriod.value = Period.MONTH

// 初始化数据
onMounted(() => {
  fetchFinanceOverview()
  fetchTransactions()
  initChart()
  
  // 监听窗口大小变化，重新渲染图表
  window.addEventListener('resize', () => {
    if (revenueChart.value) {
      revenueChart.value.resize()
    }
  })
})

// 清理图表资源
onBeforeUnmount(() => {
  if (revenueChart.value) {
    revenueChart.value.dispose()
    revenueChart.value = null
  }
})
</script>

<style scoped>
.admin-finance {
  padding: 20px;
}

.finance-overview,
.revenue-chart,
.transaction-records {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.overview-stats {
  display: flex;
  flex-wrap: wrap;
}

.stat-item {
  flex: 1;
  min-width: 150px;
  text-align: center;
  padding: 20px;
  border-right: 1px solid #f0f0f0;
}

.stat-item:last-child {
  border-right: none;
}

.stat-value {
  font-size: 24px;
  font-weight: bold;
  color: #1890ff;
  margin-bottom: 5px;
}

.stat-label {
  font-size: 14px;
  color: #606266;
}

.search-filter {
  display: flex;
  gap: 16px;
  margin-bottom: 16px;
  align-items: center;
}

.pagination-container {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}

/* 交易状态样式 */
.status-confirmed {
  color: #52c41a;
}

.status-pending {
  color: #faad14;
}

.status-interview-completed {
  color: #1890ff;
}

.status-in-progress {
  color: #722ed1;
}

.status-completed {
  color: #52c41a;
}

.status-cancelled {
  color: #ff4d4f;
}

.period-select {
  width: 120px;
}
</style>