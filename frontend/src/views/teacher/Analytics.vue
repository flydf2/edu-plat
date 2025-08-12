<template>
  <div class="teacher-analytics">
    <div class="page-header">
      <h2>课程分析</h2>
      <p class="subtitle">深入了解您的课程数据和学生表现</p>
    </div>

    <div class="analytics-content">
      <!-- 统计卡片区域 -->
      <div class="stats-cards">
        <el-card class="stat-card">
          <div class="stat-content">
            <p class="stat-label">总学生数</p>
            <h3 class="stat-value">{{ stats.totalStudents }}</h3>
            <p class="stat-change" :class="{ 'positive': stats.studentChange > 0, 'negative': stats.studentChange < 0 }">{{ stats.studentChange > 0 ? '+' : '' }}{{ stats.studentChange }}% 较上周</p>
          </div>
          <el-icon class="stat-icon"><User /></el-icon>
        </el-card>

        <el-card class="stat-card">
          <div class="stat-content">
            <p class="stat-label">平均完成率</p>
            <h3 class="stat-value">{{ stats.averageCompletionRate }}%</h3>
            <p class="stat-change" :class="{ 'positive': stats.completionChange > 0, 'negative': stats.completionChange < 0 }">{{ stats.completionChange > 0 ? '+' : '' }}{{ stats.completionChange }}% 较上周</p>
          </div>
          <el-icon class="stat-icon"><Check /></el-icon>
        </el-card>

        <el-card class="stat-card">
          <div class="stat-content">
            <p class="stat-label">平均评分</p>
            <h3 class="stat-value">{{ stats.averageRating }}/5</h3>
            <p class="stat-change" :class="{ 'positive': stats.ratingChange > 0, 'negative': stats.ratingChange < 0 }">{{ stats.ratingChange > 0 ? '+' : '' }}{{ stats.ratingChange }} 较上周</p>
          </div>
          <el-icon class="stat-icon"><Star /></el-icon>
        </el-card>

        <el-card class="stat-card">
          <div class="stat-content">
            <p class="stat-label">活跃度</p>
            <h3 class="stat-value">{{ stats.activityRate }}%</h3>
            <p class="stat-change" :class="{ 'positive': stats.activityChange > 0, 'negative': stats.activityChange < 0 }">{{ stats.activityChange > 0 ? '+' : '' }}{{ stats.activityChange }}% 较上周</p>
          </div>
          <el-icon class="stat-icon"><Zap /></el-icon>
        </el-card>
      </div>

      <!-- 图表区域 -->
      <div class="chart-container">
        <el-card class="chart-card">
          <div class="card-header">
            <h3>学生学习进度趋势</h3>
            <el-select v-model="timeRange" placeholder="选择时间范围" size="small">
              <el-option label="近7天" value="7d"></el-option>
              <el-option label="近30天" value="30d"></el-option>
              <el-option label="本学期" value="term"></el-option>
            </el-select>
          </div>
          <div ref="progressChart" class="chart"></div>
        </el-card>

        <el-card class="chart-card">
          <div class="card-header">
            <h3>评分分布</h3>
          </div>
          <div ref="ratingChart" class="chart"></div>
        </el-card>
      </div>

      <!-- 学生活跃度表格 -->
      <el-card class="table-card">
        <div class="card-header">
          <h3>学生活跃度排行</h3>
        </div>
        <el-table :data="studentActivity" style="width: 100%">
          <el-table-column prop="rank" label="排名" width="80"></el-table-column>
          <el-table-column prop="name" label="学生姓名" width="180"></el-table-column>
          <el-table-column prop="id" label="学号" width="180"></el-table-column>
          <el-table-column prop="progress" label="完成进度" width="180">
            <template #default="scope">
              <el-progress :percentage="scope.row.progress" :format="(percentage) => `${percentage}%`" /></el-progress>
            </template>
          </el-table-column>
          <el-table-column prop="activity" label="活跃度" width="180">
            <template #default="scope">
              <el-tag :type="scope.row.activity > 70 ? 'success' : scope.row.activity > 40 ? 'warning' : 'danger'">
                {{ scope.row.activity }}%
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="lastActive" label="最后活跃时间"></el-table-column>
        </el-table>
      </el-card>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, computed } from 'vue'
import { User, Check, Star, Zap, DataAnalysis } from '@element-plus/icons-vue'
import * as echarts from 'echarts'
import { courseAPI } from '@/api/course'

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

// 获取课程分析数据
const fetchAnalyticsData = async () => {
  try {
    // 调用真实API
    const response = await courseAPI.getAnalyticsData({ timeRange: timeRange.value })

    // 更新统计数据
    stats.value = response.stats

    // 更新学生活跃度数据
    studentActivity.value = response.studentActivity

    // 更新图表
    updateProgressChart(response.progressData)
    updateRatingChart(response.ratingData)
  } catch (error) {
    console.error('获取分析数据失败:', error)
  }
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
  if (!progressChart) return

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
  if (!ratingChart) return

  const option = {
    tooltip: {
      trigger: 'item'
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
  fetchAnalyticsData()
})

// 导入watch
import { watch } from 'vue'
</script>

<style scoped>
.teacher-analytics {
  padding: 20px;
}

.page-header {
  margin-bottom: 30px;
}

.page-header h2 {
  margin: 0 0 8px 0;
  color: #303133;
  font-size: 24px;
}

.subtitle {
  margin: 0;
  color: #909399;
  font-size: 14px;
}

.stats-cards {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  margin-bottom: 30px;
}

.stat-card {
  flex: 1;
  min-width: 240px;
  position: relative;
  overflow: hidden;
}

.stat-content {
  padding: 16px;
}

.stat-label {
  margin: 0;
  color: #909399;
  font-size: 14px;
}

.stat-value {
  margin: 8px 0;
  color: #303133;
  font-size: 24px;
  font-weight: bold;
}

.stat-change {
  margin: 0;
  font-size: 12px;
}

.positive {
  color: #67C23A;
}

.negative {
  color: #F56C6C;
}

.stat-icon {
  position: absolute;
  top: 16px;
  right: 16px;
  color: #E4E7ED;
  font-size: 24px;
}

.chart-container {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  margin-bottom: 30px;
}

.chart-card {
  flex: 1;
  min-width: 300px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  padding: 0 16px;
}

.card-header h3 {
  margin: 0;
  color: #303133;
  font-size: 16px;
}

.chart {
  width: 100%;
  height: 300px;
}

.table-card {
  overflow-x: auto;
}

.placeholder-content {
  text-align: center;
  padding: 60px 20px;
  color: #909399;
}

.placeholder-content h3 {
  margin: 20px 0 10px 0;
  color: #606266;
}

.placeholder-content p {
  margin: 0;
  line-height: 1.6;
}
</style>