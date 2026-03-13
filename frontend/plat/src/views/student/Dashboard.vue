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
import { dashboardAPI } from '@/api/dashboard'
import type { DashboardStats, UpcomingClass, CourseProgress } from '@/api/dashboard'

const authStore = useAuthStore()
const username = ref('')
const stats = ref<DashboardStats>({
  enrolledCourses: 0,
  learningHours: 0,
  completedLessons: 0,
  averageScore: 0,
  upcomingClassesCount: 0,
  progressRate: 0
})
const upcomingClasses = ref<UpcomingClass[]>([])
const progressCourses = ref<CourseProgress[]>([])

// 加载仪表板数据
const loadDashboardData = async () => {
  try {
    // 使用统一的dashboardAPI加载所有仪表板数据
    const response = await dashboardAPI.getStudentDashboardData()
    console.info(response)
    const result = (response as any).data || response
    console.info(result)
    

    // 转换stats数据结构，处理字段命名差异
    stats.value = {
      enrolledCourses: result.stats?.enrolled_courses || 0,
      learningHours: result.stats?.learning_hours || 0,
      completedLessons: result.stats?.completed_courses || 0,
      averageScore: 0, // 后端未提供
      upcomingClassesCount: 0, // 后端未提供
      progressRate: 0 // 后端未提供
    }
    
    username.value = result.username
    // 处理upcoming_classes为null的情况，转换为空数组
    upcomingClasses.value = Array.isArray(result.upcoming_classes) ? result.upcoming_classes : []
    // 转换course_progress数据结构，处理字段命名差异
    progressCourses.value = (result.course_progress || []).map(course => ({
      id: course.id,
      name: course.name || '未知课程',
      teacher: course.teacher || '未知教师',
      progress: course.progress || 0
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