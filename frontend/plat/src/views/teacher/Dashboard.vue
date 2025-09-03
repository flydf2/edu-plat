<template>
  <div class="teacher-dashboard-page">
    <div class="container">
      <!-- 页面头部 -->
      <div class="page-header">
        <div class="header-content">
          <div class="header-left">
            <h1>教师仪表板</h1>
            <p>管理您的课程和学生</p>
          </div>
          <button
            class="refresh-button"
            @click="refreshDashboard"
            :disabled="isRefreshing"
          >
            <el-icon v-if="!isRefreshing"><Refresh /></el-icon>
            <el-icon v-else><Loading /></el-icon>
            {{ isRefreshing ? '刷新中...' : '刷新数据' }}
          </button>
        </div>
      </div>

      <!-- 统计概览 -->
      <div class="stats-overview">
        <el-card
          v-for="(stat, index) in dashboardStats"
          :key="index"
          class="stat-card"
          :class="stat.type"
        >
          <div class="stat-content">
            <div class="stat-icon">
              <el-icon :size="24">
                <component :is="stat.icon" />
              </el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">
                {{ stat.prefix || '' }}{{ stat.value }}{{ stat.suffix || '' }}
              </div>
              <div class="stat-label">{{ stat.label }}</div>
            </div>
          </div>
        </el-card>
        
        <!-- 教学全流程快速访问卡片 -->
        <el-card class="workflow-card" @click="goToWorkflow">
          <div class="workflow-content">
            <div class="workflow-icon">🚀</div>
            <div class="workflow-info">
              <div class="workflow-title">教学全流程</div>
              <div class="workflow-desc">管理教学全流程</div>
              <el-button type="primary" size="small">进入流程</el-button>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 主要内容区域 -->
      <div class="dashboard-content">
        <!-- 课程表现图表 -->
        <div class="course-performance">
          <el-card title="课程表现" class="performance-card">
            <div class="chart-header">
              <span class="chart-title">学生数量与评分趋势</span>
              <el-button 
                type="text" 
                size="small" 
                @click="toggleChartView"
              >
                {{ chartView === 'bar' ? '切换为折线图' : '切换为柱状图' }}
              </el-button>
            </div>
            <div class="chart-container" @click="handleChartClick">
              <v-chart 
                :height="300" 
                :option="chartOption" 
                :loading="chartLoading"
              />
            </div>
          </el-card>
        </div>

        <!-- 最近报名学生 -->
        <div class="recent-students">
          <el-card title="最近报名学生" class="students-card">
            <div class="students-header">
              <span class="students-count">共 {{ recentStudents.length }} 名学生</span>
              <el-button 
                type="text" 
                size="small" 
                @click="viewAllStudents"
              >
                查看全部
              </el-button>
            </div>
            <el-table
              :data="recentStudents"
              border
              style="width: 100%"
              class="students-table"
              :loading="studentsLoading"
              empty-text="暂无学生报名"
            >
              <el-table-column prop="name" label="学生姓名" width="120">
                <template #default="scope">
                  <div class="student-info">
                    <el-avatar 
                      :size="32" 
                      :src="scope.row.avatar" 
                      :alt="scope.row.name"
                    />
                    <span class="student-name">{{ scope.row.name }}</span>
                  </div>
                </template>
              </el-table-column>
              <el-table-column prop="courseName" label="课程名称" width="180" />
              <el-table-column prop="enrollDate" label="报名日期" width="120">
                <template #default="scope">
                  {{ formatDate(scope.row.enrollDate) }}
                </template>
              </el-table-column>
              <el-table-column prop="progress" label="学习进度" width="120">
                <template #default="scope">
                  <el-progress 
                    :percentage="scope.row.progress" 
                    :stroke-width="8"
                    :color="getProgressColor(scope.row.progress)"
                  />
                </template>
              </el-table-column>
              <el-table-column label="操作" width="100" fixed="right">
                <template #default="scope">
                  <el-button type="primary" size="small" @click="viewStudentDetail(scope.row.id)">
                    详情
                  </el-button>
                </template>
              </el-table-column>
            </el-table>
          </el-card>
        </div>
      </div>

      <!-- 待办任务 -->
      <div class="upcoming-tasks">
        <el-card title="待办任务" class="tasks-card">
          <div class="task-header">
            <div class="task-filter-container">
              <el-radio-group v-model="taskFilter" size="small">
                <el-radio label="all">全部任务</el-radio>
                <el-radio label="pending">待处理</el-radio>
                <el-radio label="completed">已完成</el-radio>
              </el-radio-group>
            </div>
            <div class="task-count">
              共 {{ filteredTasks.length }} 个任务
            </div>
          </div>
          
          <el-timeline v-loading="tasksLoading">
            <el-timeline-item
              v-for="(task, index) in filteredTasks"
              :key="task.id"
              :timestamp="formatDate(task.dueDate)"
              :icon="getTaskIcon(task.type)"
              :type="task.completed ? 'success' : 'primary'"
            >
              <div class="task-content" :class="{ completed: task.completed }">
                <h4 class="task-title">{{ task.title }}</h4>
                <p class="task-description">{{ task.description }}</p>
                <div class="task-meta">
                  <el-tag :type="getTaskTypeColor(task.type)" size="small">
                    {{ getTaskTypeName(task.type) }}
                  </el-tag>
                  <span class="task-status" :class="task.completed ? 'completed' : 'pending'">
                    {{ task.completed ? '已完成' : '待处理' }}
                  </span>
                </div>
                <div class="task-actions">
                  <el-button
                    v-if="!task.completed"
                    type="primary"
                    size="small"
                    @click="markAsCompleted(task.id)"
                  >
                    标记完成
                  </el-button>
                  <el-button
                    v-if="task.completed"
                    type="success"
                    size="small"
                    disabled
                  >
                    已完成
                  </el-button>
                </div>
              </div>
            </el-timeline-item>
          </el-timeline>
          
          <div v-if="filteredTasks.length === 0" class="empty-tasks">
            <el-empty description="暂无待办任务" />
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { 
  Calendar, 
  Clock, 
  Check, 
  Warning, 
  Refresh, 
  Loading, 
  User, 
  Document, 
  Star, 
  Money 
} from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import VChart from 'vue-echarts'
import 'echarts'
import { userAPI } from '@/api/user'
import { courseAPI } from '@/api/course'
import { enrollmentAPI } from '@/api/enrollment'
import type { Course } from '@/api/course'
import type { StudentCourseInfo } from '@/api/enrollment'
import type { StudentInfo } from '@/api/user'
import { taskAPI, TaskStatus } from '@/api/task'

// 状态定义
const isRefreshing = ref(false)
const chartLoading = ref(false)
const studentsLoading = ref(false)
const tasksLoading = ref(false)
const taskFilter = ref('all') // all, completed, pending
const chartView = ref<'bar' | 'line'>('bar')

// 常量定义
const DEFAULT_COURSE_RATING = 4.5
const DEFAULT_STUDENT_AVATAR = '/default-avatar.svg'

// 接口定义
interface DashboardStat {
  label: string
  value: number
  prefix?: string
  suffix?: string
  precision?: number
  type: 'primary' | 'success' | 'warning' | 'info'
  icon: any
}

interface CourseData {
  name: string
  students: number
  rating: number
}

interface RecentStudent {
  id: number
  name: string
  avatar: string
  courseName: string
  enrollDate: string
  progress: number
}

interface UpcomingTask {
  id: number
  title: string
  description: string
  type: string
  dueDate: string
  completed: boolean
}

const router = useRouter()
const dashboardStats = ref<DashboardStat[]>([])
const courses = ref<Course[]>([])
const courseData = ref<CourseData[]>([])
const recentStudents = ref<RecentStudent[]>([])
const upcomingTasks = ref<UpcomingTask[]>([])

// 图表配置
const chartOption = reactive({
  tooltip: {
    trigger: 'axis',
    axisPointer: {
      type: 'cross'
    }
  },
  legend: {
    data: ['学生数量', '评分']
  },
  grid: {
    left: '3%',
    right: '4%',
    bottom: '15%',
    containLabel: true
  },
  xAxis: [{
    type: 'category',
    data: [] as string[],
    axisLabel: {
      interval: 0,
      rotate: 30
    }
  }],
  yAxis: [{
    type: 'value',
    name: '学生数量',
    position: 'left'
  }, {
    type: 'value',
    name: '评分',
    min: 0,
    max: 5,
    position: 'right'
  }],
  series: [{
    name: '学生数量',
    type: 'bar',
    data: [] as number[],
    itemStyle: {
      color: '#409eff'
    }
  }, {
    name: '评分',
    type: 'line',
    yAxisIndex: 1,
    data: [] as number[],
    lineStyle: {
      color: '#f56c6c',
      width: 2
    },
    smooth: true,
    symbol: 'circle',
    symbolSize: 6
  }]
})

// 处理图表点击事件
const handleChartClick = (params: any) => {
  if (params && params.dataIndex !== undefined) {
    const course = courseData.value[params.dataIndex]
    if (course) {
      const courseId = courses.value.find(c => c.title === course.name)?.id
      if (courseId) {
        viewCourseDetail(courseId)
      }
    }
  }
}

// 切换图表视图
const toggleChartView = () => {
  chartView.value = chartView.value === 'bar' ? 'line' : 'bar'
  updateChartSeries()
}

// 更新图表系列
const updateChartSeries = () => {
  if (chartView.value === 'bar') {
    chartOption.series[0].type = 'bar'
  } else {
    chartOption.series[0].type = 'line'
  }
}

// 格式化日期
const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleDateString('zh-CN')
}

// 获取进度条颜色
const getProgressColor = (progress: number) => {
  if (progress >= 80) return '#67c23a'
  if (progress >= 60) return '#e6a23c'
  if (progress >= 40) return '#f56c6c'
  return '#909399'
}

// 获取任务类型颜色
const getTaskTypeColor = (type: string) => {
  switch (type) {
    case 'assignment': return 'primary'
    case 'exam': return 'warning'
    case 'meeting': return 'success'
    case 'one_on_one': return 'success'
    case 'small_group': return 'primary'
    case 'large_lecture': return 'warning'
    default: return 'info'
  }
}

// 获取任务类型名称
const getTaskTypeName = (type: string) => {
  switch (type) {
    case 'assignment': return '作业'
    case 'exam': return '考试'
    case 'meeting': return '会议'
    case 'one_on_one': return '一对一辅导'
    case 'small_group': return '小班教学'
    case 'large_lecture': return '大班讲座'
    default: return '其他'
  }
}

// 获取任务图标
const getTaskIcon = (type: string) => {
  switch (type) {
    case 'assignment': return Clock
    case 'exam': return Calendar
    case 'meeting': return Warning
    case 'one_on_one': return Check
    case 'small_group': return Check
    case 'large_lecture': return Check
    default: return Check
  }
}

// 过滤任务
const filteredTasks = computed(() => {
  if (taskFilter.value === 'all') {
    return upcomingTasks.value
  } else if (taskFilter.value === 'pending') {
    return upcomingTasks.value.filter(task => !task.completed)
  } else if (taskFilter.value === 'completed') {
    return upcomingTasks.value.filter(task => task.completed)
  }
  return upcomingTasks.value
})

// 查看学生详情
const viewStudentDetail = (studentId: number) => {
  router.push(`/teacher/students/${studentId}`)
}

// 查看全部学生
const viewAllStudents = () => {
  router.push('/teacher/students')
}

// 跳转到教学全流程
const goToWorkflow = () => {
  router.push('/teacher/workflow')
}

// 刷新仪表板数据
const refreshDashboard = async () => {
  isRefreshing.value = true
  try {
    await loadDashboardData()
    ElMessage.success('数据刷新成功')
  } catch (error) {
    ElMessage.error('数据刷新失败')
    console.error('数据刷新失败:', error)
  } finally {
    isRefreshing.value = false
  }
}

// 查看课程详情
const viewCourseDetail = (courseId: number) => {
  router.push(`/teacher/courses/${courseId}`)
}

// 标记任务完成
const markAsCompleted = async (taskId: number) => {
  try {
    // 调用API更新任务状态
    await taskAPI.changeTaskStatus(taskId, {
      status: TaskStatus.COMPLETED
    })
    
    // 更新本地状态
    const taskIndex = upcomingTasks.value.findIndex(t => t.id === taskId)
    if (taskIndex !== -1) {
      upcomingTasks.value[taskIndex].completed = true
      ElMessage.success('任务已标记为完成')
    }
  } catch (error) {
    ElMessage.error('更新任务状态失败')
    console.error('更新任务状态失败:', error)
  }
}

// 加载仪表板数据
const loadDashboardData = async () => {
  try {
    // 获取用户信息
    const userInfoResponse = await userAPI.getUserProfile()
    const userInfo = userInfoResponse.data
    const teacherId = userInfo.id

    // 获取课程列表
    const courseResponse = await courseAPI.getCourseList({ 
      teacher_id: teacherId, 
      page: 1, 
      pageSize: 10 
    })
    courses.value = courseResponse.data.list

    // 获取学生列表
    const studentResponse = await userAPI.getStudentList({
      page: 1,
      pageSize: 10
    })
    const students = studentResponse.data.list

    // 计算统计数据
    const totalStudents = students.length
    let totalRating = 0

    // 获取教师收入
    try {
      const revenueResponse = await courseAPI.getTeacherRevenue(teacherId)
      const revenueData = revenueResponse.data
      const totalRevenue = revenueData.total_revenue

      // 计算平均评分
      courses.value.forEach((course: Course) => {
        totalRating += course.rating || DEFAULT_COURSE_RATING
      })

      const avgRating = courses.value.length > 0 ? totalRating / courses.value.length : DEFAULT_COURSE_RATING

      // 设置统计数据
      dashboardStats.value = [
        { 
          label: '已发布课程', 
          value: courses.value.length, 
          suffix: '门', 
          type: 'primary',
          icon: Document
        },
        { 
          label: '学生总数', 
          value: totalStudents, 
          suffix: '人', 
          type: 'success',
          icon: User
        },
        { 
          label: '平均评分', 
          value: avgRating, 
          suffix: '', 
          precision: 1, 
          type: 'warning',
          icon: Star
        },
        { 
          label: '总收入', 
          value: totalRevenue, 
          prefix: '￥', 
          suffix: '', 
          type: 'info',
          icon: Money
        }
      ]
    } catch (error) {
      console.error('获取收入数据失败:', error)
      // 设置默认统计数据
      dashboardStats.value = [
        { 
          label: '已发布课程', 
          value: courses.value.length, 
          suffix: '门', 
          type: 'primary',
          icon: Document
        },
        { 
          label: '学生总数', 
          value: totalStudents, 
          suffix: '人', 
          type: 'success',
          icon: User
        },
        { 
          label: '平均评分', 
          value: DEFAULT_COURSE_RATING, 
          suffix: '', 
          precision: 1, 
          type: 'warning',
          icon: Star
        },
        { 
          label: '总收入', 
          value: 0, 
          prefix: '￥', 
          suffix: '', 
          type: 'info',
          icon: Money
        }
      ]
    }

    // 准备课程数据
    courseData.value = courses.value.map((course: Course) => ({
      name: course.title,
      students: course.student_count || 0,
      rating: course.rating || DEFAULT_COURSE_RATING
    }))

    // 填充图表数据
    chartOption.xAxis[0].data = courseData.value.map(item => item.name)
    chartOption.series[0].data = courseData.value.map(item => item.students)
    chartOption.series[1].data = courseData.value.map(item => item.rating)

    // 获取教师的学生报名信息
    try {
      const enrollmentResponse = await enrollmentAPI.getTeacherStudentEnrollments(teacherId, {
        page: 1,
        pageSize: 4
      })
      const enrollments = enrollmentResponse.data.list

      // 准备最近报名学生数据
      recentStudents.value = enrollments.map((enrollment: StudentCourseInfo) => ({
        id: enrollment.user_id,
        name: students.find(s => s.id === enrollment.user_id)?.real_name || '未知',
        avatar: students.find(s => s.id === enrollment.user_id)?.avatar_url || DEFAULT_STUDENT_AVATAR,
        courseName: enrollment.course_name,
        enrollDate: enrollment.enroll_date,
        progress: enrollment.progress
      }))
    } catch (error) {
      console.error('获取学生报名信息失败:', error)
      recentStudents.value = []
    }

    // 获取教师待办任务
    try {
      const tasksResponse = await taskAPI.getMyTasks({
        page: 1,
        pageSize: 10
      })
      const tasksData = tasksResponse.data.list

      // 准备待办任务数据
      upcomingTasks.value = tasksData.map((task: any) => ({
        id: task.id,
        title: task.title,
        description: task.description,
        type: task.task_type,
        dueDate: task.schedule?.end_date || task.schedule?.start_date,
        completed: task.status === 'completed'
      }))
    } catch (error) {
      console.error('获取任务数据失败:', error)
      upcomingTasks.value = []
    }
  } catch (error) {
    ElMessage.error('加载仪表板数据失败')
    console.error('加载仪表板数据失败:', error)
  }
}

// 初始加载
onMounted(() => {
  loadDashboardData()
})
</script>

<style lang="scss" scoped>
.teacher-dashboard-page {
  min-height: 100vh;
  background-color: #f5f7fa;
  padding: 20px 0;
}

.container {
  max-width: 1400px;
  margin: 0 auto;
  padding: 0 20px;
}

.page-header {
  margin-bottom: 30px;

  .header-content {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
  }

  .header-left {
    h1 {
      font-size: 2.2rem;
      color: #303133;
      margin-bottom: 8px;
      font-weight: 600;
    }

    p {
      font-size: 1.1rem;
      color: #606266;
      margin: 0;
    }
  }

  .refresh-button {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 10px 16px;
    background: linear-gradient(135deg, #409eff 0%, #66b1ff 100%);
    color: white;
    border: none;
    border-radius: 8px;
    cursor: pointer;
    font-size: 0.9rem;
    font-weight: 500;
    transition: all 0.3s ease;
    box-shadow: 0 2px 8px rgba(64, 158, 255, 0.3);

    &:hover {
      transform: translateY(-2px);
      box-shadow: 0 4px 12px rgba(64, 158, 255, 0.4);
    }

    &:disabled {
      background: #a0cfff;
      cursor: not-allowed;
      transform: none;
      box-shadow: none;
    }
  }
}

.stats-overview {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.stat-card {
  border: none;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  transition: all 0.3s ease;
  overflow: hidden;

  &:hover {
    transform: translateY(-4px);
    box-shadow: 0 8px 30px rgba(0, 0, 0, 0.12);
  }

  &.primary {
    border-left: 4px solid #409eff;
  }

  &.success {
    border-left: 4px solid #67c23a;
  }

  &.warning {
    border-left: 4px solid #e6a23c;
  }

  &.info {
    border-left: 4px solid #909399;
  }

  .stat-content {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 20px;

    .stat-icon {
      width: 48px;
      height: 48px;
      border-radius: 12px;
      display: flex;
      align-items: center;
      justify-content: center;
      color: white;
      font-size: 20px;

      .primary & {
        background: linear-gradient(135deg, #409eff 0%, #66b1ff 100%);
      }

      .success & {
        background: linear-gradient(135deg, #67c23a 0%, #85ce61 100%);
      }

      .warning & {
        background: linear-gradient(135deg, #e6a23c 0%, #f0a65a 100%);
      }

      .info & {
        background: linear-gradient(135deg, #909399 0%, #a6a9ad 100%);
      }
    }

    .stat-info {
      flex: 1;

      .stat-value {
        font-size: 1.8rem;
        font-weight: 600;
        color: #303133;
        margin-bottom: 4px;
      }

      .stat-label {
        font-size: 0.9rem;
        color: #606266;
      }
    }
  }
}

.workflow-card {
  border: none;
  border-radius: 12px;
  background: linear-gradient(135deg, #52c41a 0%, #389e0d 100%);
  color: white;
  cursor: pointer;
  transition: all 0.3s ease;
  overflow: hidden;

  &:hover {
    transform: translateY(-4px);
    box-shadow: 0 8px 30px rgba(82, 196, 26, 0.3);
  }

  .workflow-content {
    display: flex;
    align-items: center;
    gap: 20px;
    padding: 24px;

    .workflow-icon {
      font-size: 2.5rem;
    }

    .workflow-info {
      flex: 1;

      .workflow-title {
        font-size: 1.3rem;
        font-weight: 600;
        margin-bottom: 6px;
      }

      .workflow-desc {
        font-size: 0.9rem;
        opacity: 0.9;
        margin-bottom: 12px;
      }
    }
  }
}

.dashboard-content {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  margin-bottom: 30px;
}

.course-performance,
.recent-students {
  min-width: 0;
}

.performance-card,
.students-card,
.tasks-card {
  border: none;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  height: 100%;

  :deep(.el-card__header) {
    border-bottom: 1px solid #ebeef5;
    padding: 20px 20px 16px;
  }

  :deep(.el-card__body) {
    padding: 20px;
  }
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;

  .chart-title {
    font-size: 1rem;
    font-weight: 500;
    color: #303133;
  }
}

.chart-container {
  width: 100%;
  height: 300px;
}

.students-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;

  .students-count {
    font-size: 0.9rem;
    color: #606266;
  }
}

.students-table {
  .student-info {
    display: flex;
    align-items: center;
    gap: 8px;

    .student-name {
      font-weight: 500;
    }
  }

  :deep(.el-table__header-wrapper) {
    background-color: #f5f7fa;
  }
}

.upcoming-tasks {
  margin-bottom: 30px;

  .task-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 16px;
  }

  .task-filter-container {
    display: flex;
    gap: 16px;
  }

  .task-count {
    font-size: 0.9rem;
    color: #606266;
  }
}

.task-content {
  background-color: #f8f9fa;
  padding: 16px;
  border-radius: 8px;
  border-left: 4px solid #409eff;
  transition: all 0.3s ease;

  &:hover {
    background-color: #f0f9ff;
    transform: translateX(4px);
  }

  &.completed {
    border-left-color: #67c23a;
    background-color: #f0f9ff;
    opacity: 0.8;
  }

  .task-title {
    font-size: 1rem;
    font-weight: 500;
    color: #303133;
    margin-bottom: 8px;
  }

  .task-description {
    font-size: 0.9rem;
    color: #606266;
    margin-bottom: 12px;
    line-height: 1.4;
  }

  .task-meta {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12px;
  }

  .task-status {
    font-size: 0.8rem;
    padding: 2px 8px;
    border-radius: 12px;

    &.completed {
      color: #67c23a;
      background-color: #f0f9ff;
    }

    &.pending {
      color: #e6a23c;
      background-color: #fdf6ec;
    }
  }

  .task-actions {
    display: flex;
    justify-content: flex-end;
  }
}

.empty-tasks {
  padding: 40px 0;
  text-align: center;
}

@media (max-width: 1200px) {
  .dashboard-content {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 768px) {
  .container {
    padding: 0 16px;
  }

  .stats-overview {
    grid-template-columns: 1fr;
  }

  .page-header {
    .header-content {
      flex-direction: column;
      gap: 16px;
      align-items: stretch;
    }

    .header-left {
      h1 {
        font-size: 1.8rem;
      }
    }
  }

  .stat-card {
    .stat-content {
      padding: 16px;

      .stat-icon {
        width: 40px;
        height: 40px;
        font-size: 18px;
      }

      .stat-info {
        .stat-value {
          font-size: 1.5rem;
        }
      }
    }
  }

  .workflow-card {
    .workflow-content {
      padding: 20px;
      flex-direction: column;
      text-align: center;

      .workflow-icon {
        font-size: 2rem;
      }
    }
  }
}
</style>