<template>
  <div class="dashboard">
    <h1>学生中心</h1>
    
    <!-- 欢迎信息 -->
    <div class="welcome-card card">
      <div class="welcome-content">
        <div class="welcome-text">
          <h2>欢迎回来，{{ userName }}！</h2>
          <p>今天是 {{ today }}，祝您学习愉快！</p>
        </div>
        <div class="user-avatar">
          <img :src="userAvatar" alt="用户头像">
        </div>
      </div>
    </div>

    <!-- 统计信息 -->
    <div class="stats-grid">
      <div class="stat-card card">
        <div class="stat-icon">📚</div>
        <div class="stat-info">
          <div class="stat-value">{{ courseCount }}</div>
          <div class="stat-label">我的课程</div>
        </div>
      </div>
      <div class="stat-card card">
        <div class="stat-icon">✏️</div>
        <div class="stat-info">
          <div class="stat-value">{{ taskCount }}</div>
          <div class="stat-label">我的任务</div>
        </div>
      </div>
      <div class="stat-card card">
        <div class="stat-icon">📋</div>
        <div class="stat-info">
          <div class="stat-value">{{ orderCount }}</div>
          <div class="stat-label">我的订单</div>
        </div>
      </div>
      <div class="stat-card card">
        <div class="stat-icon">💬</div>
        <div class="stat-info">
          <div class="stat-value">{{ messageCount }}</div>
          <div class="stat-label">未读消息</div>
        </div>
      </div>
    </div>

    <!-- 最近活动 -->
    <div class="recent-activity card">
      <h3>最近活动</h3>
      <div v-if="recentActivities.length > 0" class="activity-list">
        <div v-for="activity in recentActivities" :key="activity.id" class="activity-item">
          <div class="activity-icon">{{ activity.icon }}</div>
          <div class="activity-content">
            <div class="activity-title">{{ activity.title }}</div>
            <div class="activity-time">{{ activity.time }}</div>
          </div>
        </div>
      </div>
      <div v-else class="empty-state">
        <p>暂无最近活动</p>
      </div>
    </div>

    <!-- 推荐课程 -->
    <div class="recommended-courses card">
      <h3>推荐课程</h3>
      <div v-if="recommendedCourses.length > 0" class="course-list">
        <div v-for="course in recommendedCourses" :key="course.id" class="course-item">
          <div class="course-image">
            <img :src="course.cover_image" alt="课程封面">
          </div>
          <div class="course-info">
            <h4 class="course-title">{{ course.title }}</h4>
            <div class="course-meta">
              <span class="course-price">¥{{ course.price }}</span>
              <span class="course-rating">{{ course.rating }}⭐</span>
              <span class="course-students">{{ course.student_count || 0 }}人学习</span>
            </div>
            <button class="btn btn-primary btn-sm" @click="goToCourseDetail(course.id)">查看详情</button>
          </div>
        </div>
      </div>
      <div v-else class="empty-state">
        <p>暂无推荐课程</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '../../store/modules/user'
import { courseApi } from '../../api/course'
import dayjs from 'dayjs'

const router = useRouter()
const userStore = useUserStore()

// 数据类型定义
interface Activity {
  id: number
  icon: string
  title: string
  time: string
}

import type { Course } from '../../api/course'

// 数据状态
const loading = ref(false)
const error = ref('')
const courseCount = ref(0)
const taskCount = ref(0)
const orderCount = ref(0)
const messageCount = ref(0)

const recentActivities = ref<Activity[]>([])
const recommendedCourses = ref<Course[]>([])

const userName = computed(() => {
  return userStore.getUserInfo?.name || '同学'
})

const userAvatar = computed(() => {
  return userStore.getUserInfo?.avatar || 'https://via.placeholder.com/80'
})

const today = computed(() => {
  return dayjs().format('YYYY年MM月DD日')
})

const goToCourseDetail = (courseId: number) => {
  router.push(`/course/detail/${courseId}`)
}

// 获取统计信息
const fetchStats = async () => {
  try {
    // 这里可以调用获取统计信息的API
    // 暂时使用模拟数据，后续替换为真实API
    courseCount.value = 5
    taskCount.value = 3
    orderCount.value = 2
    messageCount.value = 4
  } catch (err) {
    console.error('获取统计信息失败:', err)
  }
}

// 获取最近活动
const fetchRecentActivities = async () => {
  try {
    // 这里可以调用获取最近活动的API
    // 暂时使用模拟数据，后续替换为真实API
    recentActivities.value = [
      { id: 1, icon: '📚', title: '完成了课程《高等数学》的第三章学习', time: '2小时前' },
      { id: 2, icon: '✏️', title: '提交了任务《编程作业》', time: '昨天' },
      { id: 3, icon: '📋', title: '购买了课程《英语听力》', time: '3天前' },
      { id: 4, icon: '💬', title: '收到了老师的消息', time: '5天前' }
    ]
  } catch (err) {
    console.error('获取最近活动失败:', err)
  }
}

// 获取推荐课程
const fetchRecommendedCourses = async () => {
  try {
    const response = await courseApi.getCourseList({ page: 1, pageSize: 2, keyword: '' })
    if (response && response.data) {
      recommendedCourses.value = response.data.list || []
    }
  } catch (err) {
    console.error('获取推荐课程失败:', err)
    // 使用备用数据
    recommendedCourses.value = [
      {
        id: 1,
        title: '人工智能基础',
        description: '人工智能入门课程，介绍AI的基本概念和应用',
        cover_image: 'https://via.placeholder.com/120x80',
        price: 199,
        rating: 4.8,
        student_count: 1200,
        duration: 40,
        level: '中级',
        status: 'published',
        category_id: 1,
        tags: ['AI', '基础'],
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        CreatedAt: new Date().toISOString(),
        DeletedAt: '',
        ID: 1,
        UpdatedAt: new Date().toISOString(),
        deleted_at: '',
        start_date: new Date().toISOString(),
        end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
        teacher_id: 1,
        original_price: 299
      },
      {
        id: 2,
        title: '数据分析与可视化',
        description: '学习数据分析的基本方法和可视化技术',
        cover_image: 'https://via.placeholder.com/120x80',
        price: 299,
        rating: 4.9,
        student_count: 800,
        duration: 50,
        level: '高级',
        status: 'published',
        category_id: 2,
        tags: ['数据分析', '可视化'],
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        CreatedAt: new Date().toISOString(),
        DeletedAt: '',
        ID: 2,
        UpdatedAt: new Date().toISOString(),
        deleted_at: '',
        start_date: new Date().toISOString(),
        end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
        teacher_id: 2,
        original_price: 399
      }
    ]
  }
}

onMounted(async () => {
  loading.value = true
  try {
    await Promise.all([
      fetchStats(),
      fetchRecentActivities(),
      fetchRecommendedCourses()
    ])
  } catch (err) {
    error.value = '数据加载失败'
    console.error('Dashboard数据加载失败:', err)
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.dashboard {
  padding: 20px 0;
}

.dashboard h1 {
  margin-bottom: 20px;
  color: #303133;
}

/* 欢迎卡片 */
.welcome-card {
  margin-bottom: 20px;
}

.welcome-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.welcome-text h2 {
  margin: 0 0 10px 0;
  font-size: 20px;
  color: #303133;
}

.welcome-text p {
  margin: 0;
  color: #606266;
  font-size: 14px;
}

.user-avatar {
  width: 80px;
  height: 80px;
  border-radius: 50%;
  overflow: hidden;
}

.user-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

/* 统计信息 */
.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
  margin-bottom: 20px;
}

.stat-card {
  display: flex;
  align-items: center;
  padding: 20px;
}

.stat-icon {
  font-size: 32px;
  margin-right: 16px;
  width: 48px;
  text-align: center;
}

.stat-info {
  flex: 1;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 4px;
}

.stat-label {
  font-size: 14px;
  color: #606266;
}

/* 最近活动 */
.recent-activity {
  margin-bottom: 20px;
}

.recent-activity h3 {
  margin-bottom: 16px;
  color: #303133;
}

.activity-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.activity-item {
  display: flex;
  align-items: center;
  padding: 12px;
  background-color: #f9f9f9;
  border-radius: 4px;
}

.activity-icon {
  font-size: 20px;
  margin-right: 12px;
  width: 32px;
  text-align: center;
}

.activity-content {
  flex: 1;
}

.activity-title {
  font-size: 14px;
  color: #303133;
  margin-bottom: 4px;
}

.activity-time {
  font-size: 12px;
  color: #909399;
}

/* 推荐课程 */
.recommended-courses h3 {
  margin-bottom: 16px;
  color: #303133;
}

.course-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.course-item {
  display: flex;
  padding: 16px;
  background-color: #f9f9f9;
  border-radius: 4px;
}

.course-image {
  width: 120px;
  height: 80px;
  margin-right: 16px;
  border-radius: 4px;
  overflow: hidden;
  flex-shrink: 0;
}

.course-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.course-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}

.course-title {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 8px;
}

.course-teacher {
  font-size: 14px;
  color: #606266;
  margin-bottom: 8px;
}

.course-meta {
  display: flex;
  gap: 12px;
  margin-bottom: 12px;
  font-size: 12px;
}

.course-price {
  color: #f56c6c;
  font-weight: 500;
}

.course-rating {
  color: #e6a23c;
}

.course-students {
  color: #909399;
}

.btn-sm {
  padding: 6px 12px;
  font-size: 12px;
  align-self: flex-start;
}

/* 空状态 */
.empty-state {
  padding: 40px 20px;
  text-align: center;
  color: #909399;
  font-size: 14px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .stats-grid {
    grid-template-columns: repeat(2, 1fr);
  }
  
  .welcome-content {
    flex-direction: column;
    align-items: flex-start;
    gap: 16px;
  }
  
  .course-item {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }
  
  .course-image {
    width: 100%;
    height: 120px;
    margin-right: 0;
  }
}
</style>
