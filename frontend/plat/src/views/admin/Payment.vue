<template>
  <div class="admin-finance">
    <div class="page-header">
      <h2>支付付款管理</h2>
    </div>
    
    <!-- 支付付款概览 -->
    <div class="finance-overview">
      <el-card shadow="hover">
        <template #header>
          <div class="card-header">
            <span class="card-title">支付付款概览</span>
          </div>
        </template>
        <div class="overview-stats">
          <div class="stat-item">
            <div class="stat-icon">
              <el-icon><Money /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">¥{{ totalIncome.toLocaleString() }}</div>
              <div class="stat-label">总收入</div>
            </div>
          </div>
          <div class="stat-item">
            <div class="stat-icon">
              <el-icon><List /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ totalTransactions }}</div>
              <div class="stat-label">总交易数</div>
            </div>
          </div>
          <div class="stat-item">
            <div class="stat-icon">
              <el-icon><Check /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ completedTransactions }}</div>
              <div class="stat-label">已完成交易</div>
            </div>
          </div>
          <div class="stat-item">
            <div class="stat-icon">
              <el-icon><TrendCharts /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ successRate }}%</div>
              <div class="stat-label">交易成功率</div>
            </div>
          </div>
        </div>
      </el-card>
    </div>

    <!-- 收入趋势图表 -->
    <div class="revenue-chart">
      <el-card shadow="hover">
        <template #header>
          <div class="card-header">
            <span class="card-title">收入趋势</span>
            <el-select v-model="chartPeriod" class="period-select" placeholder="选择时间段">
              <el-option label="本周" value="week"></el-option>
              <el-option label="本月" value="month"></el-option>
              <el-option label="本年" value="year"></el-option>
            </el-select>
          </div>
        </template>
        <div id="revenueChart" style="height: 350px;"></div>
      </el-card>
    </div>

    <!-- 交易记录表格 -->
    <div class="transaction-records">
      <el-card shadow="hover">
        <template #header>
          <div class="card-header">
            <span class="card-title">交易记录</span>
          </div>
        </template>
        <div class="search-filter">
          <el-input v-model="searchKeyword" placeholder="搜索支付ID/用户" class="search-input"></el-input>
          <el-select v-model="paymentStatus" placeholder="支付状态" class="status-select">
            <el-option v-for="status in paymentStatusOptions" :key="status.value" :label="status.label" :value="status.value"></el-option>
          </el-select>
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            class="date-picker"
          />
          <el-button type="primary" @click="fetchPayments" class="search-button">
            <el-icon><Search /></el-icon> 搜索
          </el-button>
        </div>
        <el-table v-loading="loadingPayments" :data="paymentsData" style="width: 100%;" stripe>
          <el-table-column prop="id" label="支付ID" width="120"></el-table-column>
          <el-table-column prop="order_id" label="订单ID" width="120"></el-table-column>
          <el-table-column prop="user_id" label="用户ID" width="120"></el-table-column>
          <el-table-column prop="amount" label="金额" width="120" align="right">
            <template #default="scope">¥{{ scope.row.amount }}</template>
          </el-table-column>
          <el-table-column prop="channel" label="支付渠道" width="120">
            <template #default="scope">
              {{ getChannelText(scope.row.channel) }}
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="120">
            <template #default="scope">
              <el-tag :type="getStatusType(scope.row.status)">{{ getStatusText(scope.row.status) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="创建时间" width="200"></el-table-column>
          <el-table-column label="操作" width="100" fixed="right">
            <template #default="scope">
              <el-button type="primary" size="small" @click="viewPaymentDetail(scope.row.id)">
                <el-icon><View /></el-icon> 查看
              </el-button>
            </template>
          </el-table-column>
        </el-table>
        <div class="pagination-container">
          <el-pagination
            v-model:current-page="paymentPage.current"
            v-model:page-size="paymentPage.size"
            :page-sizes="[10, 20, 50, 100]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="paymentTotal"
            @size-change="handlePaymentSizeChange"
            @current-change="handlePaymentCurrentChange"
          />
        </div>
      </el-card>
    </div>

    <!-- 支付详情对话框 -->
    <el-dialog
      v-model="dialogVisible"
      title="支付详情"
      width="800px"
      :close-on-click-modal="false"
    >
      <div v-if="loadingDetail" class="loading-container">
        <el-skeleton :rows="10" animated />
      </div>
      <div v-else-if="paymentDetail" class="payment-detail">
        <el-row :gutter="20">
          <el-col :span="12">
            <h3>基本信息</h3>
            <el-descriptions :column="1" border>
              <el-descriptions-item label="支付ID">{{ paymentDetail.id }}</el-descriptions-item>
              <el-descriptions-item label="订单ID">{{ paymentDetail.order_id }}</el-descriptions-item>
              <el-descriptions-item label="用户ID">{{ paymentDetail.user_id }}</el-descriptions-item>
              <el-descriptions-item label="金额">¥{{ paymentDetail.amount }}</el-descriptions-item>
              <el-descriptions-item label="支付渠道">{{ getChannelText(paymentDetail.channel) }}</el-descriptions-item>
              <el-descriptions-item label="支付状态">
                <el-tag :type="getStatusType(paymentDetail.status)">{{ getStatusText(paymentDetail.status) }}</el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="创建时间">{{ paymentDetail.created_at }}</el-descriptions-item>
            </el-descriptions>
          </el-col>
          <el-col :span="12">
            <h3>支付详情</h3>
            <el-descriptions :column="1" border>
              <el-descriptions-item label="交易ID">{{ paymentDetail.transaction_id }}</el-descriptions-item>
              <el-descriptions-item label="渠道交易号">{{ paymentDetail.channel_trade_no }}</el-descriptions-item>
              <el-descriptions-item label="支付时间">{{ paymentDetail.payment_time || '无' }}</el-descriptions-item>
              <el-descriptions-item label="退款金额">¥{{ paymentDetail.refund_amount }}</el-descriptions-item>
              <el-descriptions-item label="更新时间">{{ paymentDetail.updated_at }}</el-descriptions-item>
            </el-descriptions>
          </el-col>
        </el-row>
      </div>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">关闭</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { ElMessage } from 'element-plus'
import { paymentAdminAPI, PaymentStatus, PaymentChannel, Period } from '@/api/payment-admin'
import type { Payment } from '@/api/payment-admin'
import * as echarts from 'echarts'
import { Money, List, Check, TrendCharts, Search, View } from '@element-plus/icons-vue'

// 支付统计数据
const totalIncome = ref(0)
const totalTransactions = ref(0)
const completedTransactions = ref(0)
const successRate = ref(0)

// 图表数据和配置
const chartPeriod = ref<'week' | 'month' | 'year'>('month')
const revenueChart = ref<any>(null)

// 支付记录数据
const paymentsData = ref<Payment[]>([])
const paymentTotal = ref(0)
const paymentPage = ref<{ current: number; size: number }>({ current: 1, size: 10 })
const loadingPayments = ref(false)
const searchKeyword = ref('')
const paymentStatus = ref('')
const dateRange = ref<string[]>([])

// 支付详情数据
const dialogVisible = ref(false)
const paymentDetail = ref<Payment | null>(null)
const loadingDetail = ref(false)

// 支付状态选项
const paymentStatusOptions = ref([
  { label: '全部', value: '' },
  { label: '待支付', value: PaymentStatus.PENDING },
  { label: '已支付', value: PaymentStatus.PAID },
  { label: '已完成', value: PaymentStatus.COMPLETED },
  { label: '失败', value: PaymentStatus.FAILED },
  { label: '已退款', value: PaymentStatus.REFUNDED }
])

// 支付渠道选项
const paymentChannelOptions = ref([
  { label: '全部', value: '' },
  { label: '微信', value: PaymentChannel.WECHAT },
  { label: '支付宝', value: PaymentChannel.ALIPAY },
  { label: '银行卡', value: PaymentChannel.CARD },
  { label: '线下支付', value: PaymentChannel.OFFLINE }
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
    // 使用支付数据生成图表数据
    // 按日期分组计算收入
    const dateMap = new Map<string, number>()
    
    // 生成最近30天的日期
    const days = 30
    const labels = []
    const data = []
    
    const today = new Date()
    for (let i = days - 1; i >= 0; i--) {
      const date = new Date(today)
      date.setDate(today.getDate() - i)
      const dateStr = `${date.getMonth() + 1}/${date.getDate()}`
      labels.push(dateStr)
      dateMap.set(dateStr, 0)
    }
    
    // 遍历支付数据，按日期累加金额
    paymentsData.value.forEach(payment => {
      if (payment.status === PaymentStatus.PAID || payment.status === PaymentStatus.COMPLETED) {
        const paymentDate = new Date(payment.created_at)
        const dateStr = `${paymentDate.getMonth() + 1}/${paymentDate.getDate()}`
        if (dateMap.has(dateStr)) {
          dateMap.set(dateStr, dateMap.get(dateStr)! + payment.amount)
        }
      }
    })
    
    // 生成数据数组
    labels.forEach(label => {
      data.push(dateMap.get(label) || 0)
    })
    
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
          areaStyle: {
            color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
              {
                offset: 0,
                color: 'rgba(24, 144, 255, 0.5)'
              },
              {
                offset: 1,
                color: 'rgba(24, 144, 255, 0.1)'
              }
            ])
          },
          lineStyle: {
            color: '#1890ff'
          },
          itemStyle: {
            color: '#1890ff'
          },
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
    // 由于 API 没有直接提供统计数据，我们从支付列表中计算
    const res = await paymentAdminAPI.getPayments({ page: 1, page_size: 100 })
    console.log('Finance overview API response:', res)
    const payments = res.data.list
    
    totalTransactions.value = payments.length
    completedTransactions.value = payments.filter(p => p.status === PaymentStatus.PAID || p.status === PaymentStatus.COMPLETED).length
    totalIncome.value = payments
      .filter(p => p.status === PaymentStatus.PAID || p.status === PaymentStatus.COMPLETED)
      .reduce((sum, p) => sum + p.amount, 0)
    successRate.value = totalTransactions.value > 0 
      ? Math.round((completedTransactions.value / totalTransactions.value) * 100) 
      : 0
  } catch (error) {
    console.error('Error fetching finance overview:', error)
    ElMessage.error('获取支付付款概览数据失败')
  }
}

// 获取支付记录列表
async function fetchPayments() {
  try {
    loadingPayments.value = true
    const params = {
      page: paymentPage.value.current,
      page_size: paymentPage.value.size
    }
    
    const res = await paymentAdminAPI.getPayments(params)
    console.log('Payment API response:', res)
    paymentsData.value = res.data.list
    paymentTotal.value = res.data.total
    
    // 更新图表数据
    updateChartData()
  } catch (error) {
    console.error('Error fetching payments:', error)
    ElMessage.error('获取支付记录失败')
  } finally {
    loadingPayments.value = false
  }
}

// 查看支付详情
async function viewPaymentDetail(id: number) {
  try {
    loadingDetail.value = true
    dialogVisible.value = true
    
    const res = await paymentAdminAPI.getPaymentDetail(id)
    console.log('Payment detail API response:', res)
    paymentDetail.value = res.data
  } catch (error) {
    console.error('Error fetching payment detail:', error)
    ElMessage.error('获取支付详情失败')
  } finally {
    loadingDetail.value = false
  }
}

// 处理分页大小变化
function handlePaymentSizeChange(size: number) {
  paymentPage.value.size = size
  fetchPayments()
}

// 处理分页当前页变化
function handlePaymentCurrentChange(current: number) {
  paymentPage.value.current = current
  fetchPayments()
}

// 获取支付状态文本
function getStatusText(status: string) {
  const statusMap: Record<string, string> = {
    [PaymentStatus.PENDING]: '待支付',
    [PaymentStatus.PAID]: '已支付',
    [PaymentStatus.COMPLETED]: '已完成',
    [PaymentStatus.FAILED]: '失败',
    [PaymentStatus.REFUNDED]: '已退款'
  }
  return statusMap[status] || status
}

// 获取支付状态标签类型
function getStatusType(status: string) {
  const statusTypeMap: Record<string, string> = {
    [PaymentStatus.PENDING]: 'warning',
    [PaymentStatus.PAID]: 'success',
    [PaymentStatus.COMPLETED]: 'success',
    [PaymentStatus.FAILED]: 'danger',
    [PaymentStatus.REFUNDED]: 'info'
  }
  return statusTypeMap[status] || 'default'
}

// 获取支付渠道文本
function getChannelText(channel: string) {
  const channelMap: Record<string, string> = {
    [PaymentChannel.WECHAT]: '微信',
    [PaymentChannel.ALIPAY]: '支付宝',
    [PaymentChannel.CARD]: '银行卡',
    [PaymentChannel.OFFLINE]: '线下支付'
  }
  return channelMap[channel] || channel
}

// 监听图表周期变化
chartPeriod.value = Period.MONTH

// 初始化数据
onMounted(() => {
  fetchFinanceOverview()
  fetchPayments()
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
  min-height: 100vh;
  background-color: #f5f7fa;
}

.page-header {
  margin-bottom: 24px;
}

.page-header h2 {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
  margin: 0;
}

.finance-overview,
.revenue-chart,
.transaction-records {
  margin-bottom: 24px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-bottom: 8px;
  border-bottom: 1px solid #f0f0f0;
}

.card-title {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.overview-stats {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  margin-top: 20px;
}

.stat-item {
  flex: 1;
  min-width: 200px;
  display: flex;
  align-items: center;
  padding: 20px;
  background-color: #f9f9f9;
  border-radius: 8px;
  transition: all 0.3s ease;
}

.stat-item:hover {
  transform: translateY(-2px);
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.stat-icon {
  font-size: 24px;
  margin-right: 16px;
  color: #1890ff;
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: rgba(24, 144, 255, 0.1);
  border-radius: 50%;
}

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #1890ff;
  margin-bottom: 4px;
}

.stat-label {
  font-size: 14px;
  color: #606266;
}

.search-filter {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
  align-items: center;
  flex-wrap: wrap;
}

.search-input {
  width: 280px;
}

.status-select {
  width: 150px;
}

.date-picker {
  width: 220px;
}

.search-button {
  white-space: nowrap;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.period-select {
  width: 120px;
}

/* 响应式设计 */
@media screen and (max-width: 768px) {
  .admin-finance {
    padding: 16px;
  }
  
  .overview-stats {
    flex-direction: column;
  }
  
  .stat-item {
    min-width: 100%;
  }
  
  .search-filter {
    flex-direction: column;
    align-items: stretch;
  }
  
  .search-input,
  .status-select,
  .date-picker {
    width: 100%;
  }
  
  .search-button {
    width: 100%;
  }
}

@media screen and (min-width: 769px) and (max-width: 1024px) {
  .overview-stats {
    grid-template-columns: repeat(2, 1fr);
  }
  
  .search-filter {
    flex-wrap: wrap;
  }
}
</style>