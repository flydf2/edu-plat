<template>
  <div class="income-statistics-container">
    <div class="analytics-header">
      <h1>收入统计</h1>
      <div class="analytics-actions">
        <el-button type="primary" @click="exportReport">
          <el-icon><Download /></el-icon> 导出报告
        </el-button>
      </div>
    </div>
    
    <!-- 筛选器 -->
    <el-card class="filter-card" hoverable>
      <div class="filter-content">
        <el-row :gutter="20">
          <el-col :xs="24" :sm="12" :md="8" :lg="8" :xl="8">
            <el-select v-model="timeFilter" placeholder="选择时间范围" size="large">
              <el-option label="近7天" value="7d" />
              <el-option label="近30天" value="30d" />
              <el-option label="近90天" value="90d" />
              <el-option label="今年" value="year" />
              <el-option label="自定义" value="custom" />
            </el-select>
          </el-col>
          <el-col :xs="24" :sm="12" :md="8" :lg="8" :xl="8" v-if="timeFilter === 'custom'">
            <el-date-picker
              v-model="dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              placeholder="选择日期范围"
              size="large"
            />
          </el-col>
          <el-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8" style="display: flex; align-items: flex-end;">
            <el-button type="primary" size="large" @click="handleFilter" style="width: 100%;">
              <el-icon><Search /></el-icon> 查询
            </el-button>
          </el-col>
        </el-row>
      </div>
    </el-card>
    
    <!-- 收入概览 -->
    <el-row :gutter="20" class="stats-row">
      <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
        <el-card class="stats-card" hoverable>
          <div class="stats-content">
            <div class="stats-icon income-icon">
              <el-icon><Money /></el-icon>
            </div>
            <div class="stats-info">
              <div class="stats-number">¥{{ stats.totalIncome }}</div>
              <div class="stats-label">总收入</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
        <el-card class="stats-card" hoverable>
          <div class="stats-content">
            <div class="stats-icon daily-icon">
              <el-icon><Calendar /></el-icon>
            </div>
            <div class="stats-info">
              <div class="stats-number">¥{{ stats.avgDailyIncome }}</div>
              <div class="stats-label">日均收入</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
        <el-card class="stats-card" hoverable>
          <div class="stats-content">
            <div class="stats-icon order-icon">
              <el-icon><ShoppingCart /></el-icon>
            </div>
            <div class="stats-info">
              <div class="stats-number">{{ stats.orderCount }}</div>
              <div class="stats-label">订单数</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
        <el-card class="stats-card" hoverable>
          <div class="stats-content">
            <div class="stats-icon growth-icon">
              <el-icon><TrendCharts /></el-icon>
            </div>
            <div class="stats-info">
              <div class="stats-number">{{ stats.incomeGrowth }}%</div>
              <div class="stats-label">收入增长率</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
    
    <!-- 收入趋势图表 -->
    <el-card class="chart-card" hoverable>
      <template #header>
        <h3>收入趋势</h3>
      </template>
      <div class="chart-container">
        <div class="mock-chart line">
          <div class="chart-line">
            <div v-for="(item, index) in incomeTrendData" :key="index" class="chart-point" :style="{ left: `${index * 8.33}%`, bottom: `${item.value * 100}%` }">
              <div class="point-tooltip">{{ item.name }}: ¥{{ item.value }}</div>
            </div>
          </div>
        </div>
      </div>
    </el-card>
    
    <!-- 收入来源分析 -->
    <el-row :gutter="20" class="charts-row">
      <el-col :xs="24" :sm="24" :md="12" :lg="12" :xl="12">
        <el-card class="chart-card" hoverable>
          <template #header>
            <h3>收入来源分布</h3>
          </template>
          <div class="chart-container">
            <div class="mock-chart pie">
              <div class="pie-chart">
                <div v-for="(item, index) in incomeSourceData" :key="index" class="pie-slice" :style="{ transform: `rotate(${item.angle}deg)`, clipPath: `polygon(50% 50%, 50% 0%, ${item.x}% ${item.y}%)` }">
                  <div class="slice-label">{{ item.name }}: {{ item.percentage }}%</div>
                </div>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
      
      <!-- 课程收入排行 -->
      <el-col :xs="24" :sm="24" :md="12" :lg="12" :xl="12">
        <el-card class="chart-card" hoverable>
          <template #header>
            <h3>课程收入排行</h3>
          </template>
          <div class="chart-container">
            <div class="mock-chart bar horizontal">
              <div v-for="(item, index) in courseIncomeData" :key="index" class="chart-bar horizontal">
                <div class="bar-label">{{ item.name }}</div>
                <div class="bar-fill" :style="{ width: `${(item.value / maxCourseIncome) * 100}%` }">
                  <div class="bar-value">¥{{ item.value }}</div>
                </div>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
    
    <!-- 收入明细卡片布局 -->
    <el-card class="performance-card" hoverable>
      <template #header>
        <div class="card-header">
          <h3>收入明细</h3>
          <el-button type="primary" size="small" @click="viewAllIncome">
            查看全部收入
          </el-button>
        </div>
      </template>
      <div class="card-list">
        <el-card v-for="(item, index) in incomeDetails" :key="index" class="income-detail-card" hoverable>
          <div class="income-detail-content">
            <div class="income-header">
              <div class="income-course">{{ item.course }}</div>
              <el-tag :type="item.status === 'completed' ? 'success' : 'info'" size="small">{{ item.status === 'completed' ? '已完成' : '处理中' }}</el-tag>
            </div>
            <div class="income-info">
              <div class="info-row">
                <span class="info-label">日期：</span>
                <span class="info-value">{{ item.date }}</span>
              </div>
              <div class="info-row">
                <span class="info-label">订单号：</span>
                <span class="info-value">{{ item.orderId }}</span>
              </div>
              <div class="info-row">
                <span class="info-label">金额：</span>
                <span class="info-value amount">¥{{ item.amount }}</span>
              </div>
            </div>
          </div>
        </el-card>
      </div>
      
      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { Download, Search, Money, Calendar, ShoppingCart, TrendCharts } from '@element-plus/icons-vue'

// 筛选器数据
const timeFilter = ref('30d')
const dateRange = ref([])
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(100)
const loading = ref(false)

// 统计数据
const stats = reactive({
  totalIncome: 0,
  avgDailyIncome: 0,
  orderCount: 0,
  incomeGrowth: 0
})

// 收入趋势数据
const incomeTrendData = reactive([
  { name: '1月', value: 0.3 },
  { name: '2月', value: 0.5 },
  { name: '3月', value: 0.4 },
  { name: '4月', value: 0.7 },
  { name: '5月', value: 0.8 },
  { name: '6月', value: 1.0 },
  { name: '7月', value: 0.9 },
  { name: '8月', value: 1.1 },
  { name: '9月', value: 1.2 },
  { name: '10月', value: 1.3 },
  { name: '11月', value: 1.2 },
  { name: '12月', value: 1.4 }
])

// 收入来源数据
const incomeSourceData = reactive([
  { name: '课程销售', value: 65, percentage: 65, angle: 0, x: 100, y: 0 },
  { name: '一对一辅导', value: 20, percentage: 20, angle: 234, x: 100, y: 100 },
  { name: '咨询服务', value: 10, percentage: 10, angle: 306, x: 0, y: 100 },
  { name: '其他', value: 5, percentage: 5, angle: 342, x: 0, y: 0 }
])

// 课程收入数据
const courseIncomeData = reactive([
  { name: 'Vue 3 实战', value: 47044 },
  { name: 'TypeScript 入门', value: 46666 },
  { name: 'Node.js 高级', value: 35678 },
  { name: 'React 基础', value: 34567 }
])

// 收入明细数据
const incomeDetails = reactive([
  { date: '2026-02-28', course: 'Vue 3 实战', orderId: 'ORD-20260228-001', amount: 299, status: 'completed' },
  { date: '2026-02-27', course: 'TypeScript 入门', orderId: 'ORD-20260227-001', amount: 199, status: 'completed' },
  { date: '2026-02-26', course: 'Node.js 高级', orderId: 'ORD-20260226-001', amount: 399, status: 'completed' },
  { date: '2026-02-25', course: 'React 基础', orderId: 'ORD-20260225-001', amount: 199, status: 'processing' }
])

// 计算最大课程收入
const maxCourseIncome = computed(() => {
  return Math.max(...courseIncomeData.map(item => item.value))
})

// 加载数据
const loadData = async () => {
  loading.value = true
  try {
    // 使用模拟数据
    stats.totalIncome = 150000
    stats.orderCount = 500
    stats.incomeGrowth = 12.5
    stats.avgDailyIncome = stats.totalIncome / 30
    
    // 模拟收入明细数据
    incomeDetails.length = 0
    const mockEarnings = [
      { date: '2026-02-28', course: 'Vue 3 实战', orderId: 'ORD-20260228-001', amount: 299, status: 'completed' },
      { date: '2026-02-27', course: 'TypeScript 入门', orderId: 'ORD-20260227-001', amount: 199, status: 'completed' },
      { date: '2026-02-26', course: 'Node.js 高级', orderId: 'ORD-20260226-001', amount: 399, status: 'completed' },
      { date: '2026-02-25', course: 'React 基础', orderId: 'ORD-20260225-001', amount: 199, status: 'processing' }
    ]
    mockEarnings.forEach((earning: any) => {
      incomeDetails.push(earning)
    })
  } catch (error) {
    console.error('Failed to load income statistics data:', error)
  } finally {
    loading.value = false
  }
}

// 处理筛选
const handleFilter = async () => {
  // 实际项目中这里会调用 API 获取筛选后的数据
  console.log('Filtering with:', timeFilter.value, dateRange.value)
  await loadData()
}

// 导出报告
const exportReport = () => {
  // 实际项目中这里会调用 API 导出报告
  console.log('Exporting report')
}

// 查看全部收入
const viewAllIncome = () => {
  // 实际项目中这里会导航到全部收入页面
  console.log('Viewing all income')
}

// 分页处理
const handleSizeChange = async (size: number) => {
  pageSize.value = size
  await loadData()
}

const handleCurrentChange = async (current: number) => {
  currentPage.value = current
  await loadData()
}

// 页面加载时获取数据
onMounted(() => {
  loadData()
})
</script>

<style scoped>
.income-statistics-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.analytics-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 30px;
}

.analytics-header h1 {
  margin: 0;
  color: #303133;
}

.analytics-actions {
  display: flex;
  gap: 10px;
}

.filter-card {
  margin-bottom: 30px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.filter-content {
  padding: 20px;
}

.stats-row {
  margin-bottom: 30px;
}

.stats-card {
  height: 120px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.stats-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
}

.stats-icon {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 10px;
  font-size: 20px;
}

.income-icon {
  background-color: #e6f7ff;
  color: #1890ff;
}

.daily-icon {
  background-color: #f6ffed;
  color: #52c41a;
}

.order-icon {
  background-color: #fff7e6;
  color: #fa8c16;
}

.growth-icon {
  background-color: #f9f0ff;
  color: #722ed1;
}

.stats-number {
  font-size: 28px;
  font-weight: bold;
  color: #409eff;
  margin-bottom: 8px;
}

.stats-label {
  font-size: 14px;
  color: #606266;
}

.chart-card {
  margin-bottom: 30px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.chart-card h3 {
  margin: 0;
  color: #303133;
}

.chart-container {
  height: 300px;
  padding: 20px;
  background-color: #f9f9f9;
  border-radius: 4px;
  margin-top: 20px;
  position: relative;
}

.mock-chart {
  width: 100%;
  height: 100%;
  position: relative;
}

.mock-chart.line {
  display: flex;
  align-items: flex-end;
  justify-content: space-around;
}

.chart-line {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  align-items: flex-end;
  justify-content: space-around;
}

.chart-point {
  position: absolute;
  width: 10px;
  height: 10px;
  background-color: #409eff;
  border-radius: 50%;
  cursor: pointer;
  transition: all 0.3s ease;
}

.chart-point:hover {
  transform: scale(1.5);
}

.point-tooltip {
  position: absolute;
  top: -30px;
  left: 50%;
  transform: translateX(-50%);
  background-color: rgba(0, 0, 0, 0.7);
  color: white;
  padding: 5px 10px;
  border-radius: 4px;
  font-size: 12px;
  opacity: 0;
  transition: opacity 0.3s ease;
  white-space: nowrap;
}

.chart-point:hover .point-tooltip {
  opacity: 1;
}

.mock-chart.pie {
  display: flex;
  align-items: center;
  justify-content: center;
}

.pie-chart {
  width: 200px;
  height: 200px;
  border-radius: 50%;
  position: relative;
  overflow: hidden;
}

.pie-slice {
  position: absolute;
  width: 100%;
  height: 100%;
  background-color: #409eff;
  transform-origin: 50% 50%;
}

.slice-label {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  font-size: 12px;
  color: white;
  text-align: center;
}

.mock-chart.bar.horizontal {
  display: flex;
  flex-direction: column;
  justify-content: space-around;
  padding: 20px 0;
}

.chart-bar.horizontal {
  display: flex;
  align-items: center;
  height: 40px;
  margin-bottom: 10px;
}

.chart-bar.horizontal .bar-label {
  width: 120px;
  font-size: 14px;
  color: #606266;
}

.chart-bar.horizontal .bar-fill {
  flex: 1;
  height: 20px;
  background-color: #409eff;
  border-radius: 10px;
  position: relative;
  overflow: hidden;
}

.chart-bar.horizontal .bar-value {
  position: absolute;
  right: 10px;
  top: 50%;
  transform: translateY(-50%);
  font-size: 12px;
  color: white;
  font-weight: bold;
}

.performance-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  margin-bottom: 30px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-header h3 {
  margin: 0;
  color: #303133;
}

.card-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
  margin-top: 20px;
}

.income-detail-card {
  border-radius: 8px;
  box-shadow: 0 2px 8px 0 rgba(0, 0, 0, 0.08);
  transition: all 0.3s ease;
}

.income-detail-card:hover {
  box-shadow: 0 4px 16px 0 rgba(0, 0, 0, 0.12);
  transform: translateY(-2px);
}

.income-detail-content {
  padding: 15px;
}

.income-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.income-course {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
}

.income-info {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.info-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.info-label {
  font-size: 14px;
  color: #606266;
}

.info-value {
  font-size: 14px;
  color: #303133;
  font-weight: 500;
}

.info-value.amount {
  font-size: 16px;
  font-weight: bold;
  color: #409eff;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .analytics-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .card-list {
    grid-template-columns: 1fr;
  }
  
  .info-row {
    flex-direction: column;
    align-items: flex-start;
    gap: 5px;
  }
  
  .chart-container {
    height: 250px;
  }
}
</style>