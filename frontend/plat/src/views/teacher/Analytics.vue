<template>
  <div class="teacher-analytics">
    <div class="page-header">
      <h2>课程分析</h2>
      <p class="subtitle">深入了解您的课程数据和学生表现</p>
    </div>

    <div class="analytics-content">
      <!-- 统计卡片区域 -->
      <div class="stats-cards">
        <el-card class="stat-card" v-loading="loading">
          <div class="stat-content">
            <p class="stat-label">总学生数</p>
            <h3 class="stat-value">{{ stats.totalStudents }}</h3>
            <p class="stat-change" :class="{ 'positive': stats.studentChange > 0, 'negative': stats.studentChange < 0 }">
              {{ stats.studentChange > 0 ? '+' : '' }}{{ stats.studentChange }}% 较上周
            </p>
          </div>
          <el-icon class="stat-icon"><User /></el-icon>
        </el-card>

        <el-card class="stat-card" v-loading="loading">
          <div class="stat-content">
            <p class="stat-label">平均完成率</p>
            <h3 class="stat-value">{{ stats.averageCompletionRate }}%</h3>
            <p class="stat-change" :class="{ 'positive': stats.completionChange > 0, 'negative': stats.completionChange < 0 }">
              {{ stats.completionChange > 0 ? '+' : '' }}{{ stats.completionChange }}% 较上周
            </p>
          </div>
          <el-icon class="stat-icon"><Check /></el-icon>
        </el-card>

        <el-card class="stat-card" v-loading="loading">
          <div class="stat-content">
            <p class="stat-label">平均评分</p>
            <h3 class="stat-value">{{ stats.averageRating }}/5</h3>
            <p class="stat-change" :class="{ 'positive': stats.ratingChange > 0, 'negative': stats.ratingChange < 0 }">
              {{ stats.ratingChange > 0 ? '+' : '' }}{{ stats.ratingChange }} 较上周
            </p>
          </div>
          <el-icon class="stat-icon"><Star /></el-icon>
        </el-card>

        <el-card class="stat-card" v-loading="loading">
          <div class="stat-content">
            <p class="stat-label">活跃度</p>
            <h3 class="stat-value">{{ stats.activityRate }}%</h3>
            <p class="stat-change" :class="{ 'positive': stats.activityChange > 0, 'negative': stats.activityChange < 0 }">
              {{ stats.activityChange > 0 ? '+' : '' }}{{ stats.activityChange }}% 较上周
            </p>
          </div>
          <el-icon class="stat-icon"><Zap /></el-icon>
        </el-card>
      </div>

      <!-- 图表区域 -->
      <div class="chart-container">
        <el-card class="chart-card" v-loading="loading">
          <div class="card-header">
            <h3>学生学习进度趋势</h3>
            <div class="header-controls">
              <el-select v-model="timeRange" placeholder="选择时间范围" size="small" @change="handleTimeRangeChange">
                <el-option label="近7天" value="7d"></el-option>
                <el-option label="近30天" value="30d"></el-option>
                <el-option label="本学期" value="term"></el-option>
              </el-select>
              <el-button 
                type="primary" 
                size="small" 
                :loading="refreshing"
                @click="refreshData"
              >
                <el-icon><Refresh /></el-icon>
                刷新
              </el-button>
            </div>
          </div>
          <div ref="progressChart" class="chart"></div>
        </el-card>

        <el-card class="chart-card" v-loading="loading">
          <div class="card-header">
            <h3>评分分布</h3>
          </div>
          <div ref="ratingChart" class="chart"></div>
        </el-card>
      </div>

      <!-- 学生活跃度表格 -->
      <el-card class="table-card" v-loading="loading">
        <div class="card-header">
          <h3>学生活跃度排行</h3>
          <span class="student-count">共 {{ studentActivity.length }} 名学生</span>
        </div>
        
        <!-- 空数据状态 -->
        <div v-if="!loading && studentActivity.length === 0" class="empty-state">
          <el-empty description="暂无学生数据" :image-size="100">
            <el-button type="primary" @click="refreshData">刷新数据</el-button>
          </el-empty>
        </div>

        <!-- 学生数据表格 -->
        <el-table 
          v-else-if="studentActivity.length > 0"
          :data="studentActivity" 
          style="width: 100%"
          :row-class-name="getRowClassName"
        >
          <el-table-column prop="rank" label="排名" width="80">
            <template #default="scope">
              <div class="rank-badge" :class="getRankClass(scope.row.rank)">
                {{ scope.row.rank }}
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="name" label="学生姓名" width="180">
            <template #default="scope">
              <div class="student-info">
                <el-avatar :size="32" class="student-avatar">
                  {{ scope.row.name.charAt(0) }}
                </el-avatar>
                <span class="student-name">{{ scope.row.name }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="id" label="学号" width="180"></el-table-column>
          <el-table-column prop="progress" label="完成进度" width="180">
            <template #default="scope">
              <el-progress 
                :percentage="scope.row.progress" 
                :format="(percentage) => `${percentage}%`"
                :color="getProgressColor(scope.row.progress)"
              ></el-progress>
            </template>
          </el-table-column>
          <el-table-column prop="activity" label="活跃度" width="180">
            <template #default="scope">
              <el-tag 
                :type="getActivityTagType(scope.row.activity)"
                size="small"
              >
                {{ scope.row.activity }}%
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="lastActive" label="最后活跃时间">
            <template #default="scope">
              <span class="last-active">{{ formatLastActive(scope.row.lastActive) }}</span>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </div>

    <!-- 错误提示 -->
    <el-dialog
      v-model="showError"
      title="数据加载失败"
      width="400px"
      :show-close="false"
    >
      <div class="error-content">
        <el-icon class="error-icon"><Warning /></el-icon>
        <p>{{ errorMessage }}</p>
      </div>
      <template #footer>
        <el-button @click="showError = false">关闭</el-button>
        <el-button type="primary" @click="retryLoad">重试</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch } from 'vue'
import * as echarts from 'echarts'
import { courseAPI } from '@/api/course'
import { ElMessage } from 'element-plus'
import { User, Check, Star, Refresh, Warning } from '@element-plus/icons-vue'

// 时间范围选择
const timeRange = ref('7d')

// 统计数据
const stats = ref({
  totalStudents: 0,
  studentChange: 0,
  averageCompletionRate: 0,
  completionChange: 0,
  averageRating: 0,
  ratingChange: 0,
  activityRate: 0,
  activityChange: 0
})

// 学生活跃度数据
const studentActivity = ref([])

// 图表实例
let progressChart = null
let ratingChart = null

// 加载状态
const loading = ref(true)
const refreshing = ref(false)

// 错误提示
const showError = ref(false)
const errorMessage = ref('')

// 获取课程分析数据
const fetchAnalyticsData = async () => {
  loading.value = true
  try {
    // 调用真实API
    const response = await courseAPI.getAnalyticsData({ timeRange: timeRange.value })

    // 更新统计数据
    stats.value = response.data.stats

    // 更新学生活跃度数据
    studentActivity.value = response.data.studentActivity

    // 更新图表
    updateProgressChart(response.data.progressData)
    updateRatingChart(response.data.ratingData)

    // 清除错误状态
    showError.value = false
    errorMessage.value = ''
  } catch (error) {
    console.error('获取分析数据失败:', error)
    errorMessage.value = '无法加载课程分析数据。请稍后再试。'
    showError.value = true
    ElMessage.error('获取分析数据失败，请稍后重试')
  } finally {
    loading.value = false
  }
}

// 刷新数据
const refreshData = async () => {
  refreshing.value = true
  try {
    await fetchAnalyticsData()
    ElMessage.success('数据刷新成功')
  } catch (error) {
    console.error('刷新数据失败:', error)
  } finally {
    refreshing.value = false
  }
}

// 处理时间范围变化
const handleTimeRangeChange = () => {
  refreshData()
}

// 重试加载
const retryLoad = () => {
  showError.value = false
  refreshData()
}

// 初始化进度趋势图表
const initProgressChart = () => {
  const chartDom = document.querySelector('.chart-container .chart-card:first-child .chart')
  if (chartDom) {
    progressChart = echarts.init(chartDom)
  }
}

// 初始化评分分布图表
const initRatingChart = () => {
  const chartDom = document.querySelector('.chart-container .chart-card:last-child .chart')
  if (chartDom) {
    ratingChart = echarts.init(chartDom)
  }
}

// 更新进度趋势图表
const updateProgressChart = (data) => {
  if (!progressChart || !data || data.length === 0) return

  const option = {
    tooltip: {
      trigger: 'axis',
      formatter: '{b}: {c}%'
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      data: data.map(item => item.date)
    },
    yAxis: {
      type: 'value',
      max: 100,
      axisLabel: {
        formatter: '{value}%'
      }
    },
    series: [
      {
        name: '完成率',
        data: data.map(item => item.completion),
        type: 'line',
        smooth: true,
        lineStyle: {
          width: 3
        },
        itemStyle: {
          color: '#409EFF'
        },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            {
              offset: 0,
              color: 'rgba(64, 158, 255, 0.5)'
            },
            {
              offset: 1,
              color: 'rgba(64, 158, 255, 0.1)'
            }
          ])
        }
      }
    ]
  }

  progressChart.setOption(option)
}

// 更新评分分布图表
const updateRatingChart = (data) => {
  if (!ratingChart || !data || data.length === 0) return

  const option = {
    tooltip: {
      trigger: 'item',
      formatter: '{a} <br/>{b}: {c} ({d}%)'
    },
    legend: {
      bottom: '0%',
      left: 'center'
    },
    series: [
      {
        name: '评分分布',
        type: 'pie',
        radius: ['40%', '70%'],
        avoidLabelOverlap: false,
        itemStyle: {
          borderRadius: 10,
          borderColor: '#fff',
          borderWidth: 2
        },
        label: {
          show: false,
          position: 'center'
        },
        emphasis: {
          label: {
            show: true,
            fontSize: '18',
            fontWeight: 'bold'
          }
        },
        labelLine: {
          show: false
        },
        data: data
      }
    ]
  }

  ratingChart.setOption(option)
}

// 窗口大小变化时重置图表
const handleResize = () => {
  if (progressChart) progressChart.resize()
  if (ratingChart) ratingChart.resize()
}

// 获取行类名
const getRowClassName = ({ row }) => {
  if (row.rank === 1) {
    return 'first-rank'
  } else if (row.rank === 2) {
    return 'second-rank'
  } else if (row.rank === 3) {
    return 'third-rank'
  }
  return ''
}

// 获取排名颜色
const getRankClass = (rank) => {
  if (rank === 1) {
    return 'gold'
  } else if (rank === 2) {
    return 'silver'
  } else if (rank === 3) {
    return 'bronze'
  }
  return ''
}

// 获取进度条颜色
const getProgressColor = (percentage) => {
  if (percentage >= 90) {
    return '#67C23A' // 绿色
  } else if (percentage >= 70) {
    return '#E6A23C' // 橙色
  } else if (percentage >= 50) {
    return '#F56C6C' // 红色
  }
  return '#606266' // 灰色
}

// 获取活跃度标签类型
const getActivityTagType = (activity) => {
  if (activity > 70) {
    return 'success'
  } else if (activity > 40) {
    return 'warning'
  } else {
    return 'danger'
  }
}

// 格式化最后活跃时间
const formatLastActive = (timestamp) => {
  if (!timestamp) return '未知'
  const date = new Date(timestamp)
  const now = new Date()
  const diffInSeconds = (now - date) / 1000

  if (diffInSeconds < 60) {
    return `${Math.floor(diffInSeconds)}秒前`
  } else if (diffInSeconds < 3600) {
    return `${Math.floor(diffInSeconds / 60)}分钟前`
  } else if (diffInSeconds < 86400) {
    return `${Math.floor(diffInSeconds / 3600)}小时前`
  } else {
    return `${Math.floor(diffInSeconds / 86400)}天前`
  }
}

// 挂载时初始化
onMounted(() => {
  initProgressChart()
  initRatingChart()
  fetchAnalyticsData()
  window.addEventListener('resize', handleResize)
})

// 卸载时清理
onUnmounted(() => {
  if (progressChart) progressChart.dispose()
  if (ratingChart) ratingChart.dispose()
  window.removeEventListener('resize', handleResize)
})

// 监听时间范围变化
watch(timeRange, () => {
  refreshData()
})
</script>

<style scoped>
.teacher-analytics {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.page-header {
  margin-bottom: 30px;
  text-align: center;
}

.page-header h2 {
  margin: 0 0 8px 0;
  color: #303133;
  font-size: 28px;
  font-weight: 600;
}

.subtitle {
  margin: 0;
  color: #909399;
  font-size: 16px;
}

.stats-cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.stat-card {
  position: relative;
  overflow: hidden;
  border-radius: 12px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.stat-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.15);
}

.stat-content {
  padding: 20px;
}

.stat-label {
  margin: 0;
  color: #909399;
  font-size: 14px;
  font-weight: 500;
}

.stat-value {
  margin: 12px 0;
  color: #303133;
  font-size: 32px;
  font-weight: 700;
  line-height: 1;
}

.stat-change {
  margin: 0;
  font-size: 13px;
  font-weight: 500;
}

.positive {
  color: #67C23A;
}

.negative {
  color: #F56C6C;
}

.stat-icon {
  position: absolute;
  top: 20px;
  right: 20px;
  color: #E4E7ED;
  font-size: 32px;
  opacity: 0.6;
}

.chart-container {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(400px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.chart-card {
  border-radius: 12px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding: 0 20px;
  border-bottom: 1px solid #f0f0f0;
  padding-bottom: 16px;
}

.card-header h3 {
  margin: 0;
  color: #303133;
  font-size: 18px;
  font-weight: 600;
}

.header-controls {
  display: flex;
  gap: 12px;
  align-items: center;
}

.chart {
  width: 100%;
  height: 350px;
  padding: 0 20px 20px;
}

.table-card {
  border-radius: 12px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

.empty-state {
  padding: 60px 20px;
  text-align: center;
}

.student-count {
  margin-left: 10px;
  font-size: 14px;
  color: #909399;
  font-weight: 500;
}

.rank-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  font-weight: 700;
  color: #fff;
  font-size: 14px;
  text-align: center;
}

.rank-badge.gold {
  background: linear-gradient(135deg, #FFD700, #FFA500);
  box-shadow: 0 2px 8px rgba(255, 215, 0, 0.3);
}

.rank-badge.silver {
  background: linear-gradient(135deg, #C0C0C0, #A9A9A9);
  box-shadow: 0 2px 8px rgba(192, 192, 192, 0.3);
}

.rank-badge.bronze {
  background: linear-gradient(135deg, #CD7F32, #B8860B);
  box-shadow: 0 2px 8px rgba(205, 127, 50, 0.3);
}

.student-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.student-avatar {
  background: linear-gradient(135deg, #409EFF, #67C23A);
  color: #fff;
  font-weight: 600;
}

.student-name {
  font-weight: 600;
  color: #303133;
}

.last-active {
  font-size: 12px;
  color: #909399;
  font-weight: 500;
}

.error-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
  text-align: center;
}

.error-icon {
  color: #F56C6C;
  font-size: 48px;
}

.error-content p {
  margin: 0;
  color: #606266;
  font-size: 16px;
  line-height: 1.6;
}

/* 排名行样式 */
.first-rank {
  background: linear-gradient(90deg, rgba(255, 215, 0, 0.05), rgba(255, 215, 0, 0.02));
}

.second-rank {
  background: linear-gradient(90deg, rgba(192, 192, 192, 0.05), rgba(192, 192, 192, 0.02));
}

.third-rank {
  background: linear-gradient(90deg, rgba(205, 127, 50, 0.05), rgba(205, 127, 50, 0.02));
}

/* 响应式设计 */
@media (max-width: 768px) {
  .teacher-analytics {
    padding: 16px;
  }
  
  .page-header h2 {
    font-size: 24px;
  }
  
  .stats-cards {
    grid-template-columns: 1fr;
    gap: 16px;
  }
  
  .chart-container {
    grid-template-columns: 1fr;
    gap: 16px;
  }
  
  .chart {
    height: 300px;
  }
  
  .card-header {
    flex-direction: column;
    gap: 12px;
    align-items: flex-start;
  }
  
  .header-controls {
    width: 100%;
    justify-content: space-between;
  }
  
  .stat-value {
    font-size: 28px;
  }
  
  .stat-icon {
    font-size: 28px;
  }
}

@media (max-width: 480px) {
  .teacher-analytics {
    padding: 12px;
  }
  
  .page-header h2 {
    font-size: 22px;
  }
  
  .subtitle {
    font-size: 14px;
  }
  
  .stat-content {
    padding: 16px;
  }
  
  .stat-value {
    font-size: 24px;
  }
  
  .chart {
    height: 250px;
    padding: 0 16px 16px;
  }
  
  .card-header {
    padding: 0 16px 12px;
  }
  
  .card-header h3 {
    font-size: 16px;
  }
}

/* 加载动画 */
.el-loading-mask {
  border-radius: 12px;
}

/* 表格样式优化 */
.el-table {
  border-radius: 8px;
  overflow: hidden;
}

.el-table th {
  background-color: #fafafa;
  font-weight: 600;
  color: #303133;
}

.el-table td {
  padding: 16px 0;
}

/* 进度条样式 */
.el-progress-bar__outer {
  border-radius: 10px;
}

.el-progress-bar__inner {
  border-radius: 10px;
}

/* 标签样式 */
.el-tag {
  border-radius: 6px;
  font-weight: 500;
}

/* 按钮样式 */
.el-button {
  border-radius: 8px;
  font-weight: 500;
}

/* 选择器样式 */
.el-select {
  border-radius: 8px;
}
</style>