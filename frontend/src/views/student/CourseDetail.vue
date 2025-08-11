<template>
  <div class="course-detail-page">
    <div class="container">
      <div class="back-button">
        <el-button @click="goBack" plain><el-icon><ArrowLeft /></el-icon> 返回列表</el-button>
      </div>

      <div class="course-header">
        <div class="course-cover">
          <img :src="course.image" alt="课程封面" class="cover-image" />
        </div>
        <div class="course-basic-info">
          <div class="course-category">{{ getCategoryName(course.category) }}</div>
          <h1 class="course-title">{{ course.title }}</h1>
          <div class="course-teacher">
            <img :src="course.teacherAvatar" alt="教师头像" class="teacher-avatar" />
            <div class="teacher-info">
              <div class="teacher-name">{{ course.teacherName }}</div>
              <div class="teacher-title">{{ course.teacherTitle }}</div>
            </div>
          </div>
          <div class="course-rating">
            <el-rate
              v-model="course.rating"
              disabled
              show-score
              score-template="{{ course.rating }}"
            ></el-rate>
            <span class="review-count">({{ course.reviewCount }}条评价)</span>
            <span class="student-count"><el-icon size="14"><User /></el-icon> {{ course.studentCount }}人已报名</span>
          </div>
          <div class="course-price">
            {{ course.price === 0 ? '免费' : '￥' + course.price }}
            <span v-if="course.originalPrice && course.originalPrice > course.price" class="original-price">￥{{ course.originalPrice }}</span>
          </div>
          <div class="course-actions">
            <el-button type="primary" size="large" @click="enrollCourse" v-if="!isEnrolled">立即报名</el-button>
            <el-button type="success" size="large" disabled v-else>已报名</el-button>
            <el-button plain size="large" @click="addToFavorite"><el-icon><Star /></el-icon> 收藏</el-button>
          </div>
        </div>
      </div>

      <div class="course-tabs">
        <el-tabs v-model="activeTab" type="border-card">
          <el-tab-pane label="课程介绍">
            <div class="course-description" v-html="course.description"></div>
          </el-tab-pane>
          <el-tab-pane label="课程大纲">
            <div class="course-outline">
              <el-collapse v-model="activeSection">
                <el-collapse-item
                  v-for="(section, index) in course.outline"
                  :key="index"
                  :title="section.title"
                >
                  <div class="section-content">
                    <div
                      v-for="(lesson, lessonIndex) in section.lessons"
                      :key="lessonIndex"
                      class="lesson-item"
                    >
                      <div class="lesson-info">
                        <span class="lesson-title">{{ lesson.title }}</span>
                        <span class="lesson-duration">{{ lesson.duration }}</span>
                      </div>
                    </div>
                  </div>
                </el-collapse-item>
              </el-collapse>
            </div>
          </el-tab-pane>
          <el-tab-pane label="课程评价">
            <div class="course-reviews">
              <div class="review-filter">
                <el-select v-model="reviewFilter" placeholder="筛选评价">
                  <el-option label="全部评价" value="all"></el-option>
                  <el-option label="好评" value="positive"></el-option>
                  <el-option label="中评" value="neutral"></el-option>
                  <el-option label="差评" value="negative"></el-option>
                </el-select>
              </div>
              <div class="review-list">
                <div
                  v-for="(review, index) in course.reviews"
                  :key="index"
                  class="review-item"
                >
                  <div class="reviewer-info">
                    <img :src="review.userAvatar" alt="用户头像" class="reviewer-avatar" />
                    <div class="reviewer-name">{{ review.userName }}</div>
                  </div>
                  <div class="review-rating">
                    <el-rate
                      v-model="review.rating"
                      disabled
                      show-score
                      score-template="{{ review.rating }}"
                    ></el-rate>
                  </div>
                  <div class="review-date">{{ formatDate(review.createdAt) }}</div>
                  <div class="review-content">{{ review.content }}</div>
                </div>
              </div>
              <div class="pagination-container">
                <el-pagination
                  v-model:current-page="reviewPagination.currentPage"
                  v-model:page-size="reviewPagination.pageSize"
                  :page-sizes="[5, 10, 20]"
                  layout="total, sizes, prev, pager, next, jumper"
                  :total="course.reviews.length"
                  @size-change="handleReviewSizeChange"
                  @current-change="handleReviewCurrentChange"
                />
              </div>
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, reactive } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ArrowLeft, User, Star } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { courseAPI } from '@/api/course'
import { userAPI } from '@/api/user'

// 常量定义
const DEFAULT_STUDENT_AVATAR = 'https://picsum.photos/id/1005/100/100' // 默认头像（临时解决方案，建议替换为项目内的图片资源）

declare interface Course {
  id: number
  title: string
  category: string
  image: string
  price: number
  originalPrice?: number
  teacherName: string
  teacherAvatar: string
  teacherTitle: string
  rating: number
  reviewCount: number
  studentCount: number
  description: string
  outline: CourseSection[]
  reviews: CourseReview[]
}

declare interface CourseSection {
  title: string
  lessons: CourseLesson[]
}

declare interface CourseLesson {
  title: string
  duration: string
}

declare interface CourseReview {
  id: number
  userId: number
  userName: string
  userAvatar: string
  rating: number
  content: string
  createdAt: string
}

declare interface Pagination {
  currentPage: number
  pageSize: number
}

const router = useRouter()
const route = useRoute()
const course = ref<Course>({
  id: 0,
  title: '',
  category: '',
  image: '',
  price: 0,
  teacherName: '',
  teacherAvatar: '',
  teacherTitle: '',
  rating: 0,
  reviewCount: 0,
  studentCount: 0,
  description: '',
  outline: [],
  reviews: []
})
const activeTab = ref('0')
const activeSection = ref<string[]>([])
const reviewFilter = ref('all')
const reviewPagination = reactive<Pagination>({
  currentPage: 1,
  pageSize: 10
})
const isEnrolled = ref(false)

// 分类名称映射
const categoryMap: Record<string, string> = {
  'math': '数学',
  'english': '英语',
  'programming': '编程',
  'physics': '物理',
  'chemistry': '化学'
}

// 获取分类名称
const getCategoryName = (category: string) => {
  return categoryMap[category] || category
}

// 格式化日期
const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleDateString()
}

// 返回列表
const goBack = () => {
  router.go(-1)
}

// 报名课程
const enrollCourse = () => {
  ElMessage.success('报名成功！')
  isEnrolled.value = true
}

// 添加收藏
const addToFavorite = () => {
  ElMessage.success('收藏成功！')
}

// 评价分页大小变化
const handleReviewSizeChange = (size: number) => {
  reviewPagination.pageSize = size
}

// 评价当前页码变化
const handleReviewCurrentChange = (current: number) => {
  reviewPagination.currentPage = current
}

// 加载课程详情
const loadCourseDetail = async () => {
  try {
    const courseId = Number(route.params.id)
    // 调用API获取课程详情
    const courseDetail = await courseAPI.getCourseDetail(courseId)
    course.value = courseDetail

    // 获取用户报名状态
    await checkEnrollmentStatus(courseId)

    // 获取教师信息
    if (courseDetail.teacherId) {
      try {
        const teacherInfo = await userAPI.getTeacherInfo(courseDetail.teacherId)
        course.value.teacherName = teacherInfo.name
        course.value.teacherAvatar = teacherInfo.avatar
        course.value.teacherTitle = teacherInfo.title
      } catch (error) {
        console.error('获取教师信息失败:', error)
        // 使用默认值
        course.value.teacherName = '未知教师'
        course.value.teacherAvatar = DEFAULT_STUDENT_AVATAR
        course.value.teacherTitle = '教师'
      }
    }
  } catch (error) {
    ElMessage.error('获取课程详情失败')
    console.error('加载课程详情失败:', error)
  }
}

// 检查报名状态
const checkEnrollmentStatus = async (courseId: number) => {
  try {
    const result = await userAPI.checkEnrollment(courseId)
    isEnrolled.value = result.enrolled
  } catch (error) {
    console.error('检查报名状态失败:', error)
    isEnrolled.value = false
  }
}

// 初始加载
onMounted(() => {
  loadCourseDetail()
})
</script>

<style lang="scss" scoped>
.course-detail-page {
  min-height: 100vh;
  background-color: #f5f7fa;
  padding: 20px 0;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.back-button {
  margin-bottom: 20px;
}

.course-header {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 30px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
}

.course-cover {
  flex: 0 0 400px;
  max-width: 100%;

  .cover-image {
    width: 100%;
    height: auto;
    border-radius: 8px;
  }
}

.course-basic-info {
  flex: 1;
  min-width: 300px;
}

.course-category {
  display: inline-block;
  background-color: #f0f9ff;
  color: #409eff;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 0.8rem;
  margin-bottom: 10px;
}

.course-title {
  font-size: 1.5rem;
  font-weight: 600;
  color: #303133;
  margin-bottom: 15px;
}

.course-teacher {
  display: flex;
  align-items: center;
  margin-bottom: 15px;

  .teacher-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    margin-right: 10px;
  }

  .teacher-info {
    .teacher-name {
      font-size: 1rem;
      font-weight: 500;
      color: #303133;
    }

    .teacher-title {
      font-size: 0.8rem;
      color: #606266;
    }
  }
}

.course-rating {
  display: flex;
  align-items: center;
  margin-bottom: 15px;

  .review-count,
  .student-count {
    font-size: 0.8rem;
    color: #909399;
    margin-left: 10px;
  }
}

.course-price {
  font-size: 1.8rem;
  font-weight: 600;
  color: #f56c6c;
  margin-bottom: 20px;
  display: flex;
  align-items: center;

  .original-price {
    font-size: 1rem;
    color: #909399;
    text-decoration: line-through;
    margin-left: 10px;
  }
}

.course-actions {
  display: flex;
  gap: 10px;
}

.course-tabs {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  margin-bottom: 30px;
}

.course-description {
  padding: 20px;
  line-height: 1.6;
  color: #303133;

  p {
    margin-bottom: 15px;
  }
}

.course-outline {
  padding: 20px;
}

.section-content {
  padding: 10px 0;
}

.lesson-item {
  padding: 10px 0;
  border-bottom: 1px dashed #ebeef5;

  &:last-child {
    border-bottom: none;
  }

  .lesson-info {
    display: flex;
    justify-content: space-between;
    align-items: center;

    .lesson-title {
      color: #303133;
    }

    .lesson-duration {
      font-size: 0.8rem;
      color: #909399;
    }
  }
}

.course-reviews {
  padding: 20px;
}

.review-filter {
  margin-bottom: 20px;
}

.review-list {
  margin-bottom: 20px;
}

.review-item {
  padding: 15px 0;
  border-bottom: 1px dashed #ebeef5;

  &:last-child {
    border-bottom: none;
  }

  .reviewer-info {
    display: flex;
    align-items: center;
    margin-bottom: 10px;

    .reviewer-avatar {
      width: 36px;
      height: 36px;
      border-radius: 50%;
      margin-right: 10px;
    }

    .reviewer-name {
      font-size: 0.9rem;
      font-weight: 500;
      color: #303133;
    }
  }

  .review-rating {
    margin-bottom: 10px;
  }

  .review-date {
    font-size: 0.8rem;
    color: #909399;
    margin-bottom: 10px;
  }

  .review-content {
    color: #303133;
    line-height: 1.6;
  }
}

.pagination-container {
  text-align: center;
}

@media (max-width: 768px) {
  .course-header {
    flex-direction: column;
  }

  .course-cover {
    flex: 0 0 auto;
  }

  .course-actions {
    flex-direction: column;
  }
}
</style>