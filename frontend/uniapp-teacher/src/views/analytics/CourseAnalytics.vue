<template>
  <div class="course-analytics-container">
    <div class="analytics-header">
      <h1>课程分析</h1>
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
            <el-select v-model="courseFilter" placeholder="选择课程" size="large">
              <el-option label="全部课程" value="" />
              <el-option label="Vue 3 实战" value="1" />
              <el-option label="TypeScript 入门" value="2" />
              <el-option label="Node.js 高级" value="3" />
              <el-option label="React 基础" value="4" />
            </el-select>
          </el-col>
          <el-col :xs="24" :sm="12" :md="8" :lg="8" :xl="8">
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
    
    <!-- 统计概览 -->
    <el-row :gutter="20" class="stats-row">
      <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
        <el-card class="stats-card" hoverable>
          <div class="stats-content">
            <div class="stats-icon students-icon">
              <el-icon><User /></el-icon>
            </div>
            <div class="stats-info">
              <div class="stats-number">{{ stats.totalStudents }}</div>
              <div class="stats-label">总学生数</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
        <el-card class="stats-card" hoverable>
          <div class="stats-content">
            <div class="stats-icon enrollments-icon">
              <el-icon><Ticket /></el-icon>
            </div>
            <div class="stats-info">
              <div class="stats-number">{{ stats.totalEnrollments }}</div>
              <div class="stats-label">总报名数</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
        <el-card class="stats-card" hoverable>
          <div class="stats-content">
            <div class="stats-icon completion-icon">
              <el-icon><Check /></el-icon>
            </div>
            <div class="stats-info">
              <div class="stats-number">{{ stats.averageCompletion }}</div>
              <div class="stats-label">平均完成率</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
        <el-card class="stats-card" hoverable>
          <div class="stats-content">
            <div class="stats-icon rating-icon">
              <el-icon><Star /></el-icon>
            </div>
            <div class="stats-info">
              <div class="stats-number">{{ stats.averageRating }}</div>
              <div class="stats-label">平均评分</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
    
    <!-- 图表区域 -->
    <el-row :gutter="20" class="charts-row">
      <!-- 学生数量趋势 -->
      <el-col :xs="24" :sm="24" :md="12" :lg="12" :xl="12">
        <el-card class="chart-card" hoverable>
          <template #header>
            <div class="chart-header">
              <h3>学生数量趋势</h3>
              <el-select v-model="trendPeriod" size="small" placeholder="选择周期">
                <el-option label="近6个月" value="6months" />
                <el-option label="近12个月" value="12months" />
              </el-select>
            </div>
          </template>
          <div class="chart-container">
            <div class="mock-chart line">
              <div class="chart-line">
                <div v-for="(item, index) in studentTrendData" :key="index" class="chart-point" :style="{ left: `${index * 16.67}%`, bottom: `${item.value * 100}%` }">
                  <div class="point-tooltip">{{ item.name }}: {{ item.value }}</div>
                </div>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
      
      <!-- 课程完成率 -->
      <el-col :xs="24" :sm="24" :md="12" :lg="12" :xl="12">
        <el-card class="chart-card" hoverable>
          <template #header>
            <h3>课程完成率</h3>
          </template>
          <div class="chart-container">
            <div class="mock-chart bar">
              <div v-for="(item, index) in completionRateData" :key="index" class="chart-bar" :style="{ height: `${item.value * 100}%` }">
                <div class="bar-label">{{ item.name }}</div>
                <div class="bar-value">{{ item.value * 100 }}%</div>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
    
    <!-- 课程表现卡片布局 -->
    <el-card class="performance-card" hoverable>
      <template #header>
        <div class="card-header">
          <h3>课程表现详情</h3>
          <el-button type="primary" size="small" @click="viewAllCourses">
            查看全部课程
          </el-button>
        </div>
      </template>
      <div class="card-list">
        <el-card v-for="course in coursePerformance" :key="course.course" class="course-performance-card" hoverable>
          <div class="course-performance-content">
            <div class="course-header">
              <h4>{{ course.course }}</h4>
              <el-tag type="success" size="small">{{ course.rating }}分</el-tag>
            </div>
            <div class="course-stats">
              <div class="stat-item">
                <span class="stat-label">学生数</span>
                <span class="stat-value">{{ course.students }}</span>
              </div>
              <div class="stat-item">
                <span class="stat-label">报名数</span>
                <span class="stat-value">{{ course.enrollments }}</span>
              </div>
              <div class="stat-item">
                <span class="stat-label">收入</span>
                <span class="stat-value">¥{{ course.revenue }}</span>
              </div>
            </div>
            <div class="course-completion">
              <div class="completion-header">
                <span class="completion-label">完成率</span>
                <span class="completion-value">{{ (course.completionRate * 100).toFixed(1) }}%</span>
              </div>
              <el-progress :percentage="course.completionRate * 100" :format="() => ''" />
            </div>
          </div>
        </el-card>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Download, Search, User, Ticket, Check, Star } from '@element-plus/icons-vue'
import { courseAPI } from '../../api/course'

// 筛选器数据
const courseFilter = ref('')
const dateRange = ref([])
const trendPeriod = ref('6months')
const loading = ref(false)

// 统计数据
const stats = reactive({
  totalStudents: 0,
  totalEnrollments: 0,
  averageCompletion: '0%',
  averageRating: 0
})

// 学生数量趋势数据
const studentTrendData = reactive([
  { name: '1月', value: 0.3 },
  { name: '2月', value: 0.5 },
  { name: '3月', value: 0.4 },
  { name: '4月', value: 0.7 },
  { name: '5月', value: 0.8 },
  { name: '6月', value: 1.0 }
])

// 课程完成率数据
const completionRateData = reactive([
  { name: 'Vue 3 实战', value: 0.85 },
  { name: 'TypeScript 入门', value: 0.72 },
  { name: 'Node.js 高级', value: 0.65 },
  { name: 'React 基础', value: 0.78 }
])

// 课程表现数据
const coursePerformance = reactive([
  { course: 'Vue 3 实战', students: 156, enrollments: 189, completionRate: 0.85, rating: 4.8, revenue: 47044 },
  { course: 'TypeScript 入门', students: 234, enrollments: 289, completionRate: 0.72, rating: 4.6, revenue: 46666 },
  { course: 'Node.js 高级', students: 89, enrollments: 102, completionRate: 0.65, rating: 4.9, revenue: 35678 },
  { course: 'React 基础', students: 178, enrollments: 212, completionRate: 0.78, rating: 4.7, revenue: 34567 }
])

// 加载数据
const loadData = async () => {
  loading.value = true
  try {
    // 获取课程列表
    const coursesResponse = await courseAPI.getCourses({ page: 1, pageSize: 100 })
    const courses = coursesResponse.data.list
    
    // 计算统计数据
    let totalStudents = 0
    let totalEnrollments = 0
    let totalRating = 0
    let courseCount = 0
    
    courses.forEach(course => {
      totalStudents += course.student_count || 0
      totalEnrollments += course.student_count || 0
      totalRating += course.rating || 0
      courseCount++
    })
    
    stats.totalStudents = totalStudents
    stats.totalEnrollments = totalEnrollments
    stats.averageRating = courseCount > 0 ? totalRating / courseCount : 0
    stats.averageCompletion = '68.5%' // 暂时使用模拟数据
    
    // 获取课程表现数据
    // 这里可以根据需要调用更多API获取详细数据
  } catch (error) {
    console.error('Failed to load course analytics data:', error)
  } finally {
    loading.value = false
  }
}

// 处理筛选
const handleFilter = async () => {
  // 实际项目中这里会调用 API 获取筛选后的数据
  console.log('Filtering with:', courseFilter.value, dateRange.value)
  await loadData()
}

// 导出报告
const exportReport = () => {
  // 实际项目中这里会调用 API 导出报告
  console.log('Exporting report')
}

// 查看全部课程
const viewAllCourses = () => {
  // 实际项目中这里会导航到全部课程页面
  console.log('Viewing all courses')
}

// 页面加载时获取数据
onMounted(() => {
  loadData()
})
</script>

<style scoped>
.course-analytics-container {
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
  transition: all 0.3s ease;
}

.stats-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 16px 0 rgba(0, 0, 0, 0.12);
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

.students-icon {
  background-color: #f6ffed;
  color: #52c41a;
}

.enrollments-icon {
  background-color: #e6f7ff;
  color: #1890ff;
}

.completion-icon {
  background-color: #fff7e6;
  color: #fa8c16;
}

.rating-icon {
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

.charts-row {
  margin-bottom: 30px;
}

.chart-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.chart-card:hover {
  box-shadow: 0 4px 16px 0 rgba(0, 0, 0, 0.12);
}

.chart-card h3 {
  margin: 0;
  color: #303133;
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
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

.mock-chart.bar {
  display: flex;
  align-items: flex-end;
  justify-content: space-around;
}

.chart-bar {
  width: 80px;
  background-color: #409eff;
  margin: 0 10px;
  border-radius: 4px 4px 0 0;
  position: relative;
  transition: height 0.3s ease;
}

.chart-bar:hover {
  background-color: #1890ff;
}

.bar-label {
  position: absolute;
  bottom: -25px;
  left: 0;
  right: 0;
  text-align: center;
  font-size: 12px;
  color: #606266;
}

.bar-value {
  position: absolute;
  top: -20px;
  left: 0;
  right: 0;
  text-align: center;
  font-size: 12px;
  color: #606266;
}

.performance-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  margin-bottom: 30px;
  transition: all 0.3s ease;
}

.performance-card:hover {
  box-shadow: 0 4px 16px 0 rgba(0, 0, 0, 0.12);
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

.course-performance-card {
  border-radius: 8px;
  box-shadow: 0 2px 8px 0 rgba(0, 0, 0, 0.08);
  transition: all 0.3s ease;
  overflow: hidden;
}

.course-performance-card:hover {
  box-shadow: 0 4px 16px 0 rgba(0, 0, 0, 0.12);
  transform: translateY(-2px);
}

.course-performance-content {
  padding: 20px;
}

.course-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.course-header h4 {
  margin: 0;
  color: #303133;
  font-size: 16px;
  font-weight: bold;
}

.course-stats {
  display: flex;
  justify-content: space-between;
  margin-bottom: 20px;
  flex-wrap: wrap;
  gap: 10px;
}

.stat-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  min-width: 80px;
}

.stat-item .stat-label {
  font-size: 12px;
  color: #606266;
  margin-bottom: 5px;
}

.stat-item .stat-value {
  font-size: 16px;
  font-weight: bold;
  color: #409eff;
}

.course-completion {
  margin-top: 15px;
}

.completion-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.completion-label {
  font-size: 14px;
  color: #606266;
}

.completion-value {
  font-size: 14px;
  font-weight: bold;
  color: #409eff;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .course-analytics-container {
    padding: 15px;
  }
  
  .analytics-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .card-list {
    grid-template-columns: 1fr;
  }
  
  .course-stats {
    justify-content: space-around;
  }
  
  .chart-container {
    height: 250px;
  }
  
  .chart-bar {
    width: 60px;
    margin: 0 5px;
  }
  
  .bar-label {
    font-size: 10px;
  }
  
  .stats-number {
    font-size: 24px;
  }
  
  .stats-label {
    font-size: 12px;
  }
}
</style>