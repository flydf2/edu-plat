<template>
  <div class="student-dashboard">
    <div class="container">
      <div class="dashboard-header">
        <h1>学生仪表板</h1>
        <p>欢迎回来，{{ username }}！</p>
      </div>

      <div class="dashboard-stats">
        <div class="stat-card">
          <div class="stat-icon"><el-icon size="24"><Reading /></el-icon></div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.enrolledCourses }}</div>
            <div class="stat-label">已报名课程</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon"><el-icon size="24"><Clock /></el-icon></div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.learningHours }}</div>
            <div class="stat-label">学习时长(小时)</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon"><el-icon size="24"><Check /></el-icon></div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.completedLessons }}</div>
            <div class="stat-label">已完成课时</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon"><el-icon size="24"><Star /></el-icon></div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.averageScore }}</div>
            <div class="stat-label">平均成绩</div>
          </div>
        </div>
      </div>

      <div class="dashboard-content">
        <div class="upcoming-courses">
          <h2>近期课程</h2>
          <el-table :data="upcomingClasses" stripe style="width: 100%">
            <el-table-column prop="courseName" label="课程名称" width="200"></el-table-column>
            <el-table-column prop="teacherName" label="教师" width="150"></el-table-column>
            <el-table-column prop="date" label="日期"></el-table-column>
            <el-table-column prop="time" label="时间"></el-table-column>
            <el-table-column label="操作" width="120" fixed="right">
              <template #default="scope">
                <el-button type="primary" size="small" @click="joinClass(scope.row.id)">进入课堂</el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>

        <div class="learning-progress">
          <h2>学习进度</h2>
          <el-card shadow="hover" v-for="course in progressCourses" :key="course.id" class="progress-card">
            <div class="course-info">
              <div class="course-title">{{ course.name }}</div>
              <div class="course-teacher">{{ course.teacher }}</div>
            </div>
            <div class="progress-bar">
              <el-progress :percentage="course.progress" status="success"></el-progress>
              <div class="progress-text">{{ course.progress }}%</div>
            </div>
            <div class="course-actions">
              <el-button type="primary" size="small" @click="continueLearning(course.id)">继续学习</el-button>
            </div>
          </el-card>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuthStore } from '@/store/modules/auth'
import { Reading, Clock, Check, Star } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { userAPI } from '@/api/user'
import { courseAPI } from '@/api/course'
import { enrollmentAPI } from '@/api/enrollment'

declare interface DashboardStats {
  enrolledCourses: number
  learningHours: number
  completedLessons: number
  averageScore: number
}

declare interface UpcomingClass {
  id: number
  courseName: string
  teacherName: string
  date: string
  time: string
}

declare interface CourseProgress {
  id: number
  name: string
  teacher: string
  progress: number
}

const authStore = useAuthStore()
const username = ref('')
const stats = ref<DashboardStats>({
  enrolledCourses: 0,
  learningHours: 0,
  completedLessons: 0,
  averageScore: 0
})
const upcomingClasses = ref<UpcomingClass[]>([])
const progressCourses = ref<CourseProgress[]>([])

// 加载仪表板数据
const loadDashboardData = async () => {
  try {
    // 获取用户信息
    const userInfoResponse = await userAPI.getUserProfile()
    const userInfo = userInfoResponse.data
    username.value = userInfo.real_name || userInfo.username
    const userId = userInfo.id

    // 获取学习统计数据
    const statsResponse = await userAPI.getLearningStats(userId)
    const statsData = statsResponse.data

    // 获取平均成绩
    const scoreResponse = await userAPI.getStudentAverageScore(userId)
    const scoreData = scoreResponse.data

    stats.value = {
      enrolledCourses: statsData.enrolled_courses,
      learningHours: statsData.learning_hours,
      completedLessons: statsData.completed_courses,
      averageScore: scoreData.average_score
    }

    // 获取近期课程数据
    const upcomingResponse = await enrollmentAPI.getStudentEnrollments(userId)
    const upcomingData = upcomingResponse.data.list
    upcomingClasses.value = upcomingData.map((item: any) => ({
      id: item.id,
      courseName: item.course.title,
      teacherName: item.course.teacher_id,
      date: item.expires_at	,
      time: `${item.course.start_date	}-${item.course.end_date}`
    }))

    // 获取课程进度数据
    const progressResponse = await courseAPI.getCourseProgress(userId)
    const progressData = progressResponse.data.list
    progressCourses.value = progressData.map((item: any) => ({
      id: item.course_id,
      name: item.course_name,
      teacher: item.teacher_name,
      progress: item.progress
    }))
  } catch (error) {
    ElMessage.error('加载仪表板数据失败')
    console.error('加载仪表板数据失败:', error)
  }
}

// 加入课堂
const joinClass = (classId: number) => {
  ElMessage.success(`加入课程 ID: ${classId}`)
  // 实际应用中，这里应该跳转到课堂页面
}

// 继续学习
const continueLearning = (courseId: number) => {
  ElMessage.success(`继续学习课程 ID: ${courseId}`)
  // 实际应用中，这里应该跳转到课程学习页面
}

// 页面加载时获取数据
onMounted(() => {
  loadDashboardData()
})
</script>

<style lang="scss" scoped>
.student-dashboard {
  min-height: 100vh;
  background-color: #f5f7fa;
  padding: 20px 0;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.dashboard-header {
  margin-bottom: 30px;

  h1 {
    font-size: 2rem;
    color: #303133;
    margin-bottom: 10px;
  }

  p {
    font-size: 1.1rem;
    color: #606266;
  }
}

.dashboard-stats {
  display: flex;
  gap: 20px;
  margin-bottom: 30px;
}

.stat-card {
  flex: 1;
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  display: flex;
  align-items: center;
  gap: 15px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  transition: transform 0.3s ease, box-shadow 0.3s ease;

  &:hover {
    transform: translateY(-5px);
    box-shadow: 0 10px 20px rgba(0, 0, 0, 0.05);
  }

  .stat-icon {
    color: #409eff;
    font-size: 1.5rem;
  }

  .stat-content {
    flex: 1;
  }

  .stat-number {
    font-size: 1.8rem;
    font-weight: 700;
    color: #303133;
    margin-bottom: 5px;
  }

  .stat-label {
    font-size: 0.9rem;
    color: #606266;
  }
}

.dashboard-content {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 30px;
}

.upcoming-courses,
.learning-progress {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
}

.upcoming-courses h2,
.learning-progress h2 {
  font-size: 1.3rem;
  color: #303133;
  margin-bottom: 20px;
  padding-bottom: 10px;
  border-bottom: 1px solid #f0f0f0;
}

.progress-card {
  margin-bottom: 15px;

  &:last-child {
    margin-bottom: 0;
  }

  .course-info {
    display: flex;
    justify-content: space-between;
    margin-bottom: 15px;

    .course-title {
      font-size: 1.1rem;
      font-weight: 500;
      color: #303133;
    }

    .course-teacher {
      font-size: 0.9rem;
      color: #606266;
    }
  }

  .progress-bar {
    display: flex;
    align-items: center;
    margin-bottom: 15px;

    .progress-text {
      margin-left: 10px;
      font-size: 0.9rem;
      color: #606266;
    }
  }

  .course-actions {
    text-align: right;
  }
}

@media (max-width: 992px) {
  .dashboard-content {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 768px) {
  .dashboard-stats {
    flex-direction: column;
  }
}
</style>