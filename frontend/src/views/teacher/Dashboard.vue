<template>
  <div class="teacher-dashboard-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>教师仪表板</h1>
          <button
            class="refresh-button"
            @click="refreshDashboard"
            :loading="isRefreshing"
          >
            <el-icon v-if="!isRefreshing"><Refresh /></el-icon>
            <el-icon v-else><Loading /></el-icon>
            {{ isRefreshing ? '刷新中...' : '刷新数据' }}
          </button>
        </div>
        <p>管理您的课程和学生</p>
      </div>

      <div class="stats-overview">
        <el-statistic
          v-for="(stat, index) in dashboardStats"
          :key="index"
          :value="stat.value"
          :precision="stat.precision || 0"
          :prefix="stat.prefix || ''"
          :suffix="stat.suffix || ''"
          class="stat-card"
        >
          <template #label>
            <span class="stat-label">{{ stat.label }}</span>
          </template>
        </el-statistic>
        
        <!-- 教学全流程快速访问卡片 -->
        <div class="workflow-card" @click="goToWorkflow">
          <div class="workflow-icon">🚀</div>
          <div class="workflow-content">
            <div class="workflow-title">教学全流程</div>
            <div class="workflow-desc">管理教学全流程</div>
            <el-button type="primary" size="small">进入流程</el-button>
          </div>
        </div>
      </div>

      <div class="dashboard-content">
        <div class="course-performance">
          <el-card title="课程表现" class="performance-card">
            <div class="chart-container" @click="handleChartClick">
              <v-chart :height="300" :option="chartOption" />
            </div>
          </el-card>
        </div>

        <div class="recent-students">
          <el-card title="最近报名学生" class="students-card">
            <el-table
              :data="recentStudents"
              border
              style="width: 100%"
              class="students-table"
            >
              <el-table-column prop="name" label="学生姓名" width="150" />
              <el-table-column prop="courseName" label="课程名称" width="200" />
              <el-table-column prop="enrollDate" label="报名日期" width="180" />
              <el-table-column prop="progress" label="学习进度" width="120" :formatter="formatProgress" />
              <el-table-column label="查看详情" width="100" fixed="right">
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

      <div class="upcoming-tasks">
        <el-card title="待办任务" class="tasks-card">
          <div class="task-filter-container">
            <el-radio-group v-model="taskFilter" size="small">
              <el-radio label="all">全部任务</el-radio>
              <el-radio label="pending">待处理</el-radio>
              <el-radio label="completed">已完成</el-radio>
            </el-radio-group>
          </div>
          <el-timeline>
            <el-timeline-item
              v-for="(task, index) in filteredTasks"
              :key="index"
              :timestamp="task.time"
              :icon="task.icon"
            >
              <div class="task-content">
                <h4 class="task-title">{{ task.title }}</h4>
                <p class="task-description">{{ task.description }}</p>
                <div class="task-actions">
                  <el-button
                    v-if="!task.completed"
                    type="primary"
                    size="small"
                    @click="markAsCompleted(index)"
                  >
                    标记完成
                  </el-button>
                  <span v-else class="completed-tag">已完成</span>
                </div>
              </div>
            </el-timeline-item>
          </el-timeline>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { Calendar, Clock, Check, Warning, Refresh, Loading, Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import VChart from 'vue-echarts'
import 'echarts'
import { userAPI } from '@/api/user'
import { courseAPI } from '@/api/course'
import { enrollmentAPI } from '@/api/enrollment'
import type { Course } from '@/api/course'
import type { StudentCourseInfo } from '@/api/enrollment'

// 扩展Course接口，添加students属性
declare module '@/api/course' {
  interface Course {
    students?: number
  }
}
import type { StudentInfo } from '@/api/user'

// 状态定义
const isRefreshing = ref(false)
const searchQuery = ref('')
const taskFilter = ref('all') // all, completed, pending

// 常量定义
const DEFAULT_COURSE_RATING = 4.5 // 课程默认评分（临时解决方案）
const DEFAULT_STUDENT_AVATAR = 'https://picsum.photos/id/1005/100/100' // 默认学生头像（临时解决方案，建议替换为项目内的图片资源）

// 处理图表点击事件
const handleChartClick = (params: any) => {
  if (params && params.dataIndex !== undefined) {
    const course = courseData.value[params.dataIndex]
    if (course) {
      // 这里需要根据课程名称查找对应的课程ID
      const courseId = courses.value.find(c => c.title === course.name)?.id
      if (courseId) {
        viewCourseDetail(courseId)
      }
    }
  }
}

// 定义图表选项
const chartOption = {
  tooltip: {},
  legend: {},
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
    type: 'value'
  }, {
    type: 'value',
    orientation: 'right',
    domain: [0, 5]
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
    smooth: true
  }]
}

declare interface DashboardStat {
  label: string
  value: number
  prefix?: string
  suffix?: string
  precision?: number
}

declare interface CourseData {
  name: string
  students: number
  rating: number
}

declare interface RecentStudent {
  id: number
  name: string
  avatar: string
  courseName: string
  enrollDate: string
  progress: number
}

declare interface UpcomingTask {
  title: string
  description: string
  time: string
  icon: any
  completed: boolean
}

const router = useRouter()
const dashboardStats = ref<DashboardStat[]>([])
const courses = ref<Course[]>([])
const courseData = ref<CourseData[]>([])
const recentStudents = ref<RecentStudent[]>([])
const upcomingTasks = ref<UpcomingTask[]>([])

// 格式化进度
const formatProgress = (row: RecentStudent) => {
  return row.progress + '%'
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
const markAsCompleted = (index: number) => {
  upcomingTasks.value[index].completed = true
  ElMessage.success('任务已标记为完成')
}

// 加载仪表板数据
  const loadDashboardData = async () => {
    try {
      // 获取用户信息
      const userInfoResponse = await userAPI.getUserProfile()
      const userInfo = userInfoResponse.data
      const teacherId = userInfo.id

      // 获取课程列表
      const courseResponse = await courseAPI.getCourseList({ teacher_id: teacherId, page: 1, pageSize: 10 })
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
      const revenueResponse = await courseAPI.getTeacherRevenue(teacherId)
      const revenueData = revenueResponse.data
      const totalRevenue = revenueData.total_revenue

      // 计算平均评分
      courses.value.forEach((course: Course) => {
        totalRating += course.rating || 0;
      })

      const avgRating = courses.value.length > 0 ? totalRating / courses.value.length : 0

      // 设置统计数据
      dashboardStats.value = [
        { label: '已发布课程', value: courses.length, suffix: '门' },
        { label: '学生总数', value: totalStudents, suffix: '人' },
        { label: '平均评分', value: avgRating, suffix: '', precision: 1 },
        { label: '总收入', value: totalRevenue, prefix: '￥', suffix: '' }
      ]

      // 准备课程数据
      courseData.value = courses.value.map((course: Course) => ({
        name: course.title,
        students: course.students || 0,
        rating: course.rating || DEFAULT_COURSE_RATING
      }))

      // 填充图表数据
      chartOption.xAxis[0].data = courseData.value.map(item => item.name)
      chartOption.series[0].data = courseData.value.map(item => item.students)
      chartOption.series[1].data = courseData.value.map(item => item.rating)

      // 获取教师的学生报名信息
      const enrollmentResponse = await enrollmentAPI.getTeacherStudentEnrollments(teacherId, {
        page: 1,
        pageSize: 4
      })
      const enrollments = enrollmentResponse.data.list

      // 准备最近报名学生数据
      recentStudents.value = enrollments.map((enrollment: StudentCourseInfo) => ({
        id: enrollment.student_id,
        name: students.find(s => s.id === enrollment.student_id)?.real_name || '未知',
        avatar: students.find(s => s.id === enrollment.student_id)?.avatar_url || DEFAULT_STUDENT_AVATAR,
        courseName: enrollment.course_name,
        enrollDate: enrollment.enroll_date,
        progress: enrollment.progress
      }))

      // 获取教师待办任务
      const tasksResponse = await courseAPI.getTeacherTasks(teacherId)
      const tasksData = tasksResponse.data

      // 获取任务图标
      function getTaskIcon(type: string) {
        switch (type) {
          case 'assignment':
            return Clock
          case 'exam':
            return Calendar
          case 'meeting':
            return Warning
          default:
            return Check
        }
      }

      // 准备待办任务数据
      upcomingTasks.value = tasksData.map((task: any) => ({
        title: task.title,
        description: task.description,
        time: task.due_date,
        icon: getTaskIcon(task.type),
        completed: task.status === 'completed'
      }))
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
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.page-header {
  margin-bottom: 30px;

  .header-content {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  h1 {
    font-size: 2rem;
    color: #303133;
    margin-bottom: 10px;
  }

  p {
    font-size: 1.1rem;
    color: #606266;
  }

  .refresh-button {
    display: flex;
    align-items: center;
    gap: 5px;
    padding: 6px 12px;
    background-color: #409eff;
    color: white;
    border: none;
    border-radius: 4px;
    cursor: pointer;
    font-size: 0.9rem;

    &:hover {
      background-color: #66b1ff;
    }

    &:disabled {
      background-color: #a0cfff;
      cursor: not-allowed;
    }
  }
}

.stats-overview {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  margin-bottom: 30px;
}

.stat-card {
  flex: 1;
  min-width: 150px;
  background-color: white;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  text-align: center;

  .stat-label {
    font-size: 0.9rem;
    color: #606266;
  }
}

.workflow-card {
  flex: 1;
  min-width: 200px;
  background: linear-gradient(135deg, #52c41a 0%, #389e0d 100%);
  color: white;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
  display: flex;
  align-items: center;
  gap: 15px;

  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 15px rgba(82, 196, 26, 0.3);
  }

  .workflow-icon {
    font-size: 2rem;
  }

  .workflow-content {
    flex: 1;
    text-align: left;

    .workflow-title {
      font-size: 1.1rem;
      font-weight: bold;
      margin-bottom: 5px;
    }

    .workflow-desc {
      font-size: 0.9rem;
      opacity: 0.9;
      margin-bottom: 10px;
    }
  }
}

.dashboard-content {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  margin-bottom: 30px;
}

.course-performance,
.recent-students {
  flex: 1;
  min-width: 300px;
}

.performance-card,
.students-card,
.tasks-card {
  height: 100%;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
}

.chart-container {
  width: 100%;
  height: 300px;
}

.students-table {
  .el-table__header-wrapper {
    background-color: #f5f7fa;
  }
}

.upcoming-tasks {
  margin-bottom: 30px;

  .task-filter-container {
    margin-bottom: 16px;
    display: flex;
    justify-content: flex-end;
  }
}

.task-content {
  background-color: #f0f9ff;
  padding: 10px 15px;
  border-radius: 8px;

  .task-title {
    font-size: 1rem;
    font-weight: 500;
    color: #303133;
    margin-bottom: 5px;
  }

  .task-description {
    font-size: 0.9rem;
    color: #606266;
    margin-bottom: 10px;
  }

  .task-actions {
    display: flex;
    justify-content: flex-end;

    .completed-tag {
      color: #67c23a;
      font-size: 0.8rem;
    }
  }
}

@media (max-width: 768px) {
  .stats-overview {
    flex-direction: column;
  }

  .stat-card {
    min-width: 100%;
  }

  .dashboard-content {
    flex-direction: column;
  }
}
</style>