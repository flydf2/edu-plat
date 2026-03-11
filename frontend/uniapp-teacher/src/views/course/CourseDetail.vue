<template>
  <div class="course-detail-container">
    <h1>课程详情</h1>
    
    <el-card class="course-info-card">
      <el-row :gutter="20">
        <el-col :span="8">
          <el-image :src="course.coverImage" fit="cover" class="course-cover" />
        </el-col>
        <el-col :span="16">
          <h2>{{ course.title }}</h2>
          <div class="course-meta">
            <el-tag>{{ course.category }}</el-tag>
            <el-tag type="info">{{ course.level }}</el-tag>
            <el-tag type="success">{{ course.duration }}</el-tag>
          </div>
          <div class="course-stats">
            <span class="stat-item">学生数: {{ course.students }}</span>
            <span class="stat-item">评分: {{ course.rating }}</span>
            <span class="stat-item">价格: ¥{{ course.price }}</span>
          </div>
          <el-button type="primary" @click="navigateTo(`/teacher/courses/${course.id}/edit`)" style="margin-top: 20px;">
            编辑课程
          </el-button>
        </el-col>
      </el-row>
    </el-card>
    
    <el-card class="course-content-card">
      <template #header>
        <h3>课程内容</h3>
      </template>
      <div class="course-content">
        {{ course.content }}
      </div>
    </el-card>
    
    <el-card class="course-analytics-card">
      <template #header>
        <h3>课程分析</h3>
      </template>
      <div class="analytics-container">
        <el-row :gutter="20">
          <el-col :span="8">
            <div class="analytics-item">
              <div class="analytics-number">{{ analytics.enrollmentRate }}%</div>
              <div class="analytics-label">报名率</div>
            </div>
          </el-col>
          <el-col :span="8">
            <div class="analytics-item">
              <div class="analytics-number">{{ analytics.completionRate }}%</div>
              <div class="analytics-label">完成率</div>
            </div>
          </el-col>
          <el-col :span="8">
            <div class="analytics-item">
              <div class="analytics-number">{{ analytics.averageScore }}</div>
              <div class="analytics-label">平均分数</div>
            </div>
          </el-col>
        </el-row>
        
        <div class="chart-container">
          <h4>学生参与度趋势</h4>
          <!-- 模拟图表 -->
          <div class="mock-chart">
            <div v-for="(item, index) in chartData" :key="index" class="chart-bar" :style="{ height: `${item.value * 100}%` }">
              <div class="bar-label">{{ item.name }}</div>
            </div>
          </div>
        </div>
      </div>
    </el-card>
    
    <el-card class="course-students-card">
      <template #header>
        <h3>课程学生</h3>
      </template>
      <div class="students-list">
        <div v-for="student in courseStudents" :key="student.id" class="student-card">
          <div class="student-card-header">
            <div class="student-name">{{ student.name }}</div>
            <div class="student-email">{{ student.email }}</div>
          </div>
          <div class="student-info">
            <div class="info-item">
              <span class="info-label">报名日期：</span>
              <span class="info-value">{{ student.enrollDate }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">学习进度：</span>
              <div class="progress-container">
                <el-progress :percentage="student.progress" :format="() => `${student.progress}%`" />
              </div>
            </div>
          </div>
          <div class="student-actions">
            <el-button type="primary" size="small" @click="navigateTo(`/teacher/students/${student.id}`)">
              查看
            </el-button>
          </div>
        </div>
        
        <!-- 空状态 -->
        <el-empty v-if="courseStudents.length === 0" description="暂无学生" />
      </div>
    </el-card>
    
    <!-- 课程评论 -->
    <el-card class="course-reviews-card">
      <template #header>
        <h3>课程评论</h3>
      </template>
      <div class="reviews-list">
        <div v-for="review in courseReviews" :key="review.id" class="review-card">
          <div class="review-header">
            <div class="review-user">
              <span class="user-name">{{ review.student.name }}</span>
              <el-rate v-model="review.rating" disabled :max="5" />
            </div>
            <div class="review-date">{{ review.createdAt }}</div>
          </div>
          <div class="review-content">
            {{ review.content }}
          </div>
          <div class="review-actions">
            <el-button size="small" @click="replyToReview(review.id)">回复</el-button>
            <el-button size="small" type="danger" @click="deleteReview(review.id)">删除</el-button>
          </div>
        </div>
        
        <!-- 空状态 -->
        <el-empty v-if="courseReviews.length === 0" description="暂无评论" />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { courseAPI } from '../../api/course'

const router = useRouter()
const route = useRoute()

// 课程数据
const course = reactive({
  id: '',
  title: '',
  description: '',
  price: 0,
  category: '',
  level: '',
  duration: '',
  coverImage: '',
  content: '',
  students: 0,
  rating: 0
})

// 课程分析数据
const analytics = reactive({
  enrollmentRate: 85,
  completionRate: 65,
  averageScore: 88
})

// 图表数据
const chartData = reactive([
  { name: '第1周', value: 0.8 },
  { name: '第2周', value: 0.7 },
  { name: '第3周', value: 0.6 },
  { name: '第4周', value: 0.9 },
  { name: '第5周', value: 0.8 },
  { name: '第6周', value: 0.7 }
])

// 课程学生数据
const courseStudents = reactive<any[]>([])

// 课程评论数据
const courseReviews = reactive<any[]>([])

// 加载状态
const loading = reactive({
  course: false,
  students: false,
  reviews: false
})

// 加载课程数据
const loadCourseDetail = async () => {
  const courseId = route.params.id as string
  if (!courseId) return
  
  loading.course = true
  try {
    const response = await courseAPI.getCourseDetail(courseId)
    const courseData = response.data
    
    // 更新课程数据
    course.id = courseData.id.toString()
    course.title = courseData.title
    course.description = courseData.description
    course.price = courseData.price
    course.category = '前端' // API响应中没有分类，需要从其他接口获取
    course.level = courseData.level
    course.duration = `${courseData.duration}小时`
    course.coverImage = courseData.cover_image
    course.content = courseData.detail || courseData.description
    course.students = courseData.student_count || 0
    course.rating = courseData.rating || 0
  } catch (error: any) {
    ElMessage.error(error.message || '获取课程详情失败')
    console.error('获取课程详情失败:', error)
  } finally {
    loading.course = false
  }
}

// 加载课程学生数据
const loadCourseStudents = async () => {
  const courseId = route.params.id as string
  if (!courseId) return
  
  loading.students = true
  try {
    const response = await courseAPI.getCourseStudents(courseId)
    const studentsData = response.data?.list || []
    
    // 清空现有数据
    courseStudents.length = 0
    
    // 添加新数据
    studentsData.forEach((student: any) => {
      courseStudents.push({
        id: student.id,
        name: student.real_name || student.name || '未知学生',
        email: student.email || '未知邮箱',
        enrollDate: student.created_at || '',
        progress: student.progress || 0
      })
    })
  } catch (error: any) {
    ElMessage.error(error.message || '获取课程学生失败')
    console.error('获取课程学生失败:', error)
  } finally {
    loading.students = false
  }
}

// 加载课程评论数据
const loadCourseReviews = async () => {
  const courseId = route.params.id as string
  if (!courseId) return
  
  loading.reviews = true
  try {
    const response = await courseAPI.getCourseReviews(courseId)
    const reviewsData = response.data || []
    
    // 清空现有数据
    courseReviews.length = 0
    
    // 添加新数据
    reviewsData.forEach((review: any) => {
      courseReviews.push({
        id: review.id,
        student: review.student || { name: '未知学生' },
        rating: review.rating || 0,
        content: review.content || '',
        createdAt: review.createdAt || review.created_at || ''
      })
    })
  } catch (error: any) {
    ElMessage.error(error.message || '获取课程评论失败')
    console.error('获取课程评论失败:', error)
  } finally {
    loading.reviews = false
  }
}

// 回复评论
const replyToReview = (_reviewId: string) => {
  // 实际项目中可以打开回复对话框
  ElMessage.info('回复评论功能开发中')
}

// 删除评论
const deleteReview = (_reviewId: string) => {
  // 实际项目中可以调用删除评论的 API
  ElMessage.info('删除评论功能开发中')
}

// 加载课程数据
onMounted(async () => {
  await loadCourseDetail()
  await loadCourseStudents()
  await loadCourseReviews()
})

// 导航到指定页面
const navigateTo = (path: string) => {
  router.push(path)
}
</script>

<style scoped>
.course-detail-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.course-detail-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.course-info-card,
.course-content-card,
.course-analytics-card,
.course-students-card {
  margin-bottom: 30px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.course-cover {
  width: 100%;
  height: 200px;
  border-radius: 8px;
}

.course-meta {
  margin: 15px 0;
}

.course-meta .el-tag {
  margin-right: 10px;
}

.course-stats {
  margin: 15px 0;
}

.stat-item {
  margin-right: 20px;
  font-size: 14px;
  color: #606266;
}

.course-content {
  line-height: 1.6;
  color: #303133;
}

.analytics-container {
  padding: 20px 0;
}

.analytics-item {
  text-align: center;
  padding: 20px;
  background-color: #f9f9f9;
  border-radius: 8px;
}

.analytics-number {
  font-size: 24px;
  font-weight: bold;
  color: #409eff;
  margin-bottom: 8px;
}

.analytics-label {
  font-size: 14px;
  color: #606266;
}

.chart-container {
  margin-top: 30px;
}

.chart-container h4 {
  margin-bottom: 20px;
  color: #303133;
}

.mock-chart {
  display: flex;
  align-items: flex-end;
  justify-content: space-around;
  height: 200px;
  padding: 20px;
  background-color: #f9f9f9;
  border-radius: 4px;
}

.chart-bar {
  width: 40px;
  background-color: #409eff;
  margin: 0 5px;
  border-radius: 4px 4px 0 0;
  position: relative;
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

/* 学生卡片样式 */
.students-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
}

.student-card {
  background-color: #f9f9f9;
  border-radius: 8px;
  padding: 20px;
  transition: all 0.3s ease;
  border: 1px solid #ebeef5;
}

.student-card:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  transform: translateY(-2px);
}

.student-card-header {
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #ebeef5;
}

.student-name {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 5px;
}

.student-email {
  font-size: 14px;
  color: #606266;
}

.student-info {
  margin-bottom: 15px;
}

.info-item {
  margin-bottom: 10px;
}

.info-label {
  font-size: 14px;
  color: #606266;
  margin-right: 10px;
}

.info-value {
  font-size: 14px;
  color: #303133;
}

.progress-container {
  margin-top: 5px;
}

.student-actions {
  display: flex;
  justify-content: flex-end;
}

/* 响应式设计 */
@media screen and (max-width: 768px) {
  .students-list {
    grid-template-columns: 1fr;
  }
  
  .student-card {
    padding: 15px;
  }
  
  .student-card-header {
    margin-bottom: 10px;
  }
  
  .student-name {
    font-size: 14px;
  }
  
  .student-email {
    font-size: 12px;
  }
  
  .info-item {
    margin-bottom: 8px;
  }
  
  .info-label {
    font-size: 12px;
  }
  
  .info-value {
    font-size: 12px;
  }
  
  .student-actions .el-button {
    font-size: 12px;
    padding: 4px 8px;
  }
}

/* 评论卡片样式 */
.reviews-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(400px, 1fr));
  gap: 20px;
}

.review-card {
  background-color: #f9f9f9;
  border-radius: 8px;
  padding: 20px;
  transition: all 0.3s ease;
  border: 1px solid #ebeef5;
}

.review-card:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  transform: translateY(-2px);
}

.review-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #ebeef5;
}

.review-user {
  display: flex;
  align-items: center;
  gap: 10px;
}

.user-name {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.review-date {
  font-size: 12px;
  color: #909399;
}

.review-content {
  margin-bottom: 15px;
  line-height: 1.6;
  color: #303133;
}

.review-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.review-actions .el-button {
  font-size: 12px;
  padding: 4px 8px;
}

/* 响应式设计 */
@media screen and (max-width: 768px) {
  .reviews-list {
    grid-template-columns: 1fr;
  }
  
  .review-card {
    padding: 15px;
  }
  
  .review-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .user-name {
    font-size: 14px;
  }
  
  .review-content {
    font-size: 14px;
  }
  
  .review-actions {
    justify-content: flex-start;
  }
  
  .review-actions .el-button {
    font-size: 12px;
    padding: 4px 8px;
  }
}
</style>