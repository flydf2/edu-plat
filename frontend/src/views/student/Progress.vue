<template>
  <div class="student-progress">
    <!-- 头部信息 -->
    <div class="progress-header">
      <h2>学习进度</h2>
      <p class="subtitle">跟踪您的学习成果和进度</p>
    </div>

    <!-- 总体进度统计 -->
    <div class="progress-stats">
      <div class="stat-card">
        <div class="stat-icon">
          <el-icon><Reading /></el-icon>
        </div>
        <div class="stat-content">
          <h3>总课程数</h3>
          <span class="stat-number">{{ totalCourses }}</span>
        </div>
      </div>
      
      <div class="stat-card">
        <div class="stat-icon">
          <el-icon><Check /></el-icon>
        </div>
        <div class="stat-content">
          <h3>已完成</h3>
          <span class="stat-number">{{ completedCourses }}</span>
        </div>
      </div>
      
      <div class="stat-card">
        <div class="stat-icon">
          <el-icon><Clock /></el-icon>
        </div>
        <div class="stat-content">
          <h3>学习时长</h3>
          <span class="stat-number">{{ totalHours }}h</span>
        </div>
      </div>
      
      <div class="stat-card">
        <div class="stat-icon">
          <el-icon><Trophy /></el-icon>
        </div>
        <div class="stat-content">
          <h3>平均分数</h3>
          <span class="stat-number">{{ averageScore }}</span>
        </div>
      </div>
    </div>

    <!-- 进度图表 -->
    <div class="progress-charts">
      <el-card class="chart-card">
        <template #header>
          <span>学习进度趋势</span>
        </template>
        <div class="chart-container" ref="chartRef"></div>
      </el-card>
    </div>

    <!-- 课程进度列表 -->
    <div class="course-progress-list">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>课程学习进度</span>
            <el-select v-model="filterStatus" placeholder="筛选状态" size="small">
              <el-option label="全部" value="all" />
              <el-option label="学习中" value="learning" />
              <el-option label="已完成" value="completed" />
              <el-option label="未开始" value="not_started" />
            </el-select>
          </div>
        </template>
        
        <div class="course-list">
          <div 
            v-for="course in filteredCourses" 
            :key="course.id" 
            class="course-item"
          >
            <div class="course-info">
              <img :src="course.cover" :alt="course.title" class="course-cover" />
              <div class="course-details">
                <h4>{{ course.title }}</h4>
                <p>教师：{{ course.teacher }}</p>
                <div class="course-meta">
                  <span>总课时：{{ course.totalLessons }}</span>
                  <span>已学习：{{ course.completedLessons }}</span>
                </div>
              </div>
            </div>
            
            <div class="progress-info">
              <div class="progress-bar-container">
                <el-progress 
                  :percentage="course.progress" 
                  :color="getProgressColor(course.progress)"
                  :stroke-width="8"
                />
              </div>
              <div class="progress-stats-mini">
                <span>进度：{{ course.progress }}%</span>
                <span>学习时长：{{ course.studyHours }}h</span>
                <span v-if="course.lastScore">最近得分：{{ course.lastScore }}</span>
              </div>
              <div class="course-actions">
                <el-button 
                  size="small" 
                  type="primary" 
                  @click="continueLearning(course.id)"
                >
                  {{ course.progress === 0 ? '开始学习' : '继续学习' }}
                </el-button>
                <el-button 
                  size="small" 
                  @click="viewDetails(course.id)"
                >
                  查看详情
                </el-button>
              </div>
            </div>
          </div>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
// 修复: 移除可能的修饰符错误
import { ref, computed, onMounted, nextTick, watch } from 'vue'
// 修复: 移除可能的修饰符错误
import { useRouter } from 'vue-router'
import { Reading, Check, Clock, Trophy } from '@element-plus/icons-vue'
import * as echarts from 'echarts'

declare interface Course {
  id: number
  title: string
  teacher: string
  cover: string
  totalLessons: number
  completedLessons: number
  progress: number
  studyHours: number
  lastScore: number | null
  status: 'learning' | 'completed' | 'not_started'
}

declare interface ProgressData {
  date: string
  hours: number
  courses: number
  lessons: number
}

const router = useRouter()
const filterStatus = ref('all')
const chartRef = ref<HTMLDivElement | null>(null)
const chartInstance = ref<echarts.ECharts | null>(null)

// 模拟数据
const courses = ref<Course[]>([
  {
    id: 1,
    title: '高中数学进阶',
    teacher: '李老师',
    cover: '/images/course1.jpg',
    totalLessons: 20,
    completedLessons: 15,
    progress: 75,
    studyHours: 30,
    lastScore: 85,
    status: 'learning'
  },
  {
    id: 2,
    title: '物理力学基础',
    teacher: '王老师',
    cover: '/images/course2.jpg',
    totalLessons: 16,
    completedLessons: 16,
    progress: 100,
    studyHours: 25,
    lastScore: 92,
    status: 'completed'
  },
  {
    id: 3,
    title: '英语语法精讲',
    teacher: '张老师',
    cover: '/images/course3.jpg',
    totalLessons: 12,
    completedLessons: 0,
    progress: 0,
    studyHours: 0,
    lastScore: null,
    status: 'not_started'
  }
])

// 生成学习趋势数据
const generateProgressData = (): ProgressData[] => {
  const data: ProgressData[] = []
  const today = new Date()

  for (let i = 7; i >= 0; i--) {
    const date = new Date(today)
    date.setDate(today.getDate() - i)
    const dateStr = `${date.getMonth() + 1}/${date.getDate()}`

    // 随机生成学习数据
    const hours = Math.random() * 5
    const courses = Math.floor(Math.random() * 3)
    const lessons = Math.floor(Math.random() * 5)

    data.push({
      date: dateStr,
      hours: parseFloat(hours.toFixed(1)),
      courses,
      lessons
    })
  }

  return data
}

const progressData = ref<ProgressData[]>(generateProgressData())

// 计算属性
const totalCourses = computed(() => courses.value.length)
const completedCourses = computed(() => 
  courses.value.filter(course => course.progress === 100).length
)
const totalHours = computed(() => 
  courses.value.reduce((total, course) => total + course.studyHours, 0)
)
const averageScore = computed(() => {
  const coursesWithScore = courses.value.filter(course => course.lastScore)
  if (coursesWithScore.length === 0) return 0
  const totalScore = coursesWithScore.reduce((total, course) => total + (course.lastScore || 0), 0)
  return Math.round(totalScore / coursesWithScore.length)
})

const filteredCourses = computed(() => {
  if (filterStatus.value === 'all') return courses.value
  return courses.value.filter(course => course.status === filterStatus.value)
})

// 方法
const getProgressColor = (progress: number) => {
  if (progress === 0) return '#909399'
  if (progress < 30) return '#F56C6C'
  if (progress < 70) return '#E6A23C'
  if (progress < 100) return '#409EFF'
  return '#67C23A'
}

const continueLearning = (courseId: number) => {
  router.push(`/student/courses/${courseId}`)
}

const viewDetails = (courseId: number) => {
  router.push(`/student/courses/${courseId}`)
}

// 初始化图表
const initChart = () => {
  if (!chartRef.value) return

  // 销毁已存在的图表实例
  if (chartInstance.value) {
    chartInstance.value.dispose()
  }

  // 创建新的图表实例
  chartInstance.value = echarts.init(chartRef.value)

  // 配置图表选项
  const option = {
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'cross',
        label: {
          backgroundColor: '#6a7985'
        }
      }
    },
    legend: {
      data: ['学习时长(小时)', '完成课程数', '完成课时数'],
      top: 0
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    xAxis: [
      {
        type: 'category',
        boundaryGap: false,
        data: progressData.value.map(item => item.date)
      }
    ],
    yAxis: [
      {
        type: 'value',
        name: '时长(小时)',
        position: 'left',
        axisLabel: {
          formatter: '{value}'
        }
      },
      {
        type: 'value',
        name: '数量',
        position: 'right',
        axisLabel: {
          formatter: '{value}'
        }
      }
    ],
    series: [
      {
        name: '学习时长(小时)',
        type: 'line',
        stack: 'Total',
        areaStyle: {},
        emphasis: {
          focus: 'series'
        },
        data: progressData.value.map(item => item.hours),
        smooth: true
      },
      {
        name: '完成课程数',
        type: 'line',
        yAxisIndex: 1,
        data: progressData.value.map(item => item.courses),
        smooth: true
      },
      {
        name: '完成课时数',
        type: 'line',
        yAxisIndex: 1,
        data: progressData.value.map(item => item.lessons),
        smooth: true
      }
    ]
  }

  // 设置图表选项
  chartInstance.value.setOption(option)
}

// 处理窗口大小变化
const handleResize = () => {
  if (chartInstance.value) {
    chartInstance.value.resize()
  }
}

// 监听窗口大小变化
watch(
  () => window.innerWidth,
  () => {
    handleResize()
  }
)

// 页面加载时初始化图表
onMounted(() => {
  nextTick(() => {
    initChart()
    window.addEventListener('resize', handleResize)
  })
})

// 组件卸载时清理
onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  if (chartInstance.value) {
    chartInstance.value.dispose()
    chartInstance.value = null
  }
})

// 重新生成数据
const refreshData = () => {
  progressData.value = generateProgressData()
  if (chartInstance.value) {
    chartInstance.value.setOption({
      xAxis: [
        {
          data: progressData.value.map(item => item.date)
        }
      ],
      series: [
        {
          data: progressData.value.map(item => item.hours)
        },
        {
          data: progressData.value.map(item => item.courses)
        },
        {
          data: progressData.value.map(item => item.lessons)
        }
      ]
    })
  }
}

// 定期刷新数据（模拟实时更新）
const intervalId = setInterval(() => {
  refreshData()
}, 5000)

// 清理定时器
onUnmounted(() => {
  clearInterval(intervalId)
})
</script>

<script>
import { onUnmounted } from 'vue'

export default {
  name: 'StudentProgress',
  components: {
    Reading,
    Check,
    Clock,
    Trophy
  }
}
</script>

<style scoped>
.student-progress {
  padding: 20px;
}

.progress-header {
  margin-bottom: 30px;
}

.progress-header h2 {
  margin: 0 0 8px 0;
  color: #303133;
  font-size: 24px;
}

.subtitle {
  margin: 0;
  color: #909399;
  font-size: 14px;
}

.progress-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.stat-card {
  display: flex;
  align-items: center;
  padding: 20px;
  background: white;
  border-radius: 8px;
  border: 1px solid #EBEEF5;
  box-shadow: 0 2px 4px rgba(0,0,0,0.04);
}

.stat-icon {
  margin-right: 15px;
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: #F0F9FF;
  color: #409EFF;
}

.stat-content h3 {
  margin: 0 0 5px 0;
  font-size: 14px;
  color: #909399;
  font-weight: normal;
}

.stat-number {
  font-size: 24px;
  font-weight: bold;
  color: #303133;
}

.progress-charts {
  margin-bottom: 30px;
}

.chart-card {
  min-height: 300px;
}

.chart-container {
  height: 250px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #909399;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.course-list {
  space-y: 15px;
}

.course-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px;
  border: 1px solid #EBEEF5;
  border-radius: 8px;
  margin-bottom: 15px;
  transition: all 0.3s;
}

.course-item:hover {
  border-color: #409EFF;
  box-shadow: 0 4px 8px rgba(64, 158, 255, 0.1);
}

.course-info {
  display: flex;
  align-items: center;
  flex: 1;
}

.course-cover {
  width: 60px;
  height: 60px;
  border-radius: 8px;
  object-fit: cover;
  margin-right: 15px;
}

.course-details h4 {
  margin: 0 0 5px 0;
  color: #303133;
  font-size: 16px;
}

.course-details p {
  margin: 0 0 8px 0;
  color: #909399;
  font-size: 14px;
}

.course-meta {
  display: flex;
  gap: 15px;
  font-size: 12px;
  color: #C0C4CC;
}

.progress-info {
  flex: 1;
  max-width: 400px;
  margin-left: 20px;
}

.progress-bar-container {
  margin-bottom: 10px;
}

.progress-stats-mini {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: #909399;
  margin-bottom: 15px;
}

.course-actions {
  display: flex;
  gap: 10px;
}

@media (max-width: 768px) {
  .course-item {
    flex-direction: column;
    text-align: center;
  }
  
  .progress-info {
    margin-left: 0;
    margin-top: 15px;
    max-width: none;
  }
  
  .progress-stats-mini {
    flex-direction: column;
    text-align: center;
    gap: 5px;
  }
}
</style>