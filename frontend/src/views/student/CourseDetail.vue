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
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ArrowLeft, User, Star } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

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
const loadCourseDetail = () => {
  const courseId = Number(route.params.id)
  // 实际应用中，这里应该调用API获取课程详情
  // 模拟数据
  course.value = {
    id: courseId,
    title: courseId === 1 ? '高等数学基础' : 'Python编程入门',
    category: courseId === 1 ? 'math' : 'programming',
    image: courseId === 1 ? 'https://picsum.photos/id/1/800/400' : 'https://picsum.photos/id/48/800/400',
    price: courseId === 1 ? 299 : 499,
    originalPrice: courseId === 1 ? 399 : 599,
    teacherName: courseId === 1 ? '李老师' : '张老师',
    teacherAvatar: courseId === 1 ? 'https://picsum.photos/id/1005/100/100' : 'https://picsum.photos/id/1012/100/100',
    teacherTitle: courseId === 1 ? '数学教授' : '高级软件工程师',
    rating: courseId === 1 ? 4.8 : 4.9,
    reviewCount: courseId === 1 ? 120 : 156,
    studentCount: courseId === 1 ? 356 : 421,
    description: `<p>本课程${courseId === 1 ? '系统讲解高等数学的基础知识，包括极限、导数、积分等内容。' : '从零基础开始讲解Python编程，包括语法基础、数据结构、函数、面向对象编程等内容。'}</p><p>通过本课程的学习，学生将${courseId === 1 ? '掌握高等数学的基本概念和解题方法，为后续学习打下坚实基础。' : '掌握Python编程的核心技能，能够独立开发简单的Python应用程序。'}</p><p>课程适合${courseId === 1 ? '大学一年级学生或需要复习高等数学的学习者。' : '零基础的编程爱好者或需要学习Python的职场人士。'}</p>`,
    outline: [
      {
        title: courseId === 1 ? '第1章：函数与极限' : '第1章：Python基础',
        lessons: [
          { title: courseId === 1 ? '1.1 函数的概念与性质' : '1.1 Python简介与环境搭建', duration: '45分钟' },
          { title: courseId === 1 ? '1.2 数列的极限' : '1.2 变量与数据类型', duration: '30分钟' },
          { title: courseId === 1 ? '1.3 函数的极限' : '1.3 运算符与表达式', duration: '35分钟' },
          { title: courseId === 1 ? '1.4 无穷小与无穷大' : '1.4 控制流语句', duration: '50分钟' }
        ]
      },
      {
        title: courseId === 1 ? '第2章：导数与微分' : '第2章：函数与模块',
        lessons: [
          { title: courseId === 1 ? '2.1 导数的概念' : '2.1 函数定义与调用', duration: '40分钟' },
          { title: courseId === 1 ? '2.2 导数的计算法则' : '2.2 函数参数与返回值', duration: '45分钟' },
          { title: courseId === 1 ? '2.3 高阶导数' : '2.3 模块与包', duration: '35分钟' },
          { title: courseId === 1 ? '2.4 微分' : '2.4 异常处理', duration: '30分钟' }
        ]
      }
    ],
    reviews: [
      {
        id: 1,
        userId: 1001,
        userName: '张三',
        userAvatar: 'https://picsum.photos/id/1027/100/100',
        rating: 5,
        content: courseId === 1 ? '老师讲解非常清晰，例题丰富，对我的学习帮助很大。' : '课程内容通俗易懂，非常适合零基础学习，推荐！',
        createdAt: '2023-05-15T10:30:00Z'
      },
      {
        id: 2,
        userId: 1002,
        userName: '李四',
        userAvatar: 'https://picsum.photos/id/1025/100/100',
        rating: 4,
        content: courseId === 1 ? '课程内容很全面，但有些地方讲解可以再详细一些。' : '老师讲得很好，但希望能增加更多的实战案例。',
        createdAt: '2023-05-20T14:15:00Z'
      },
      {
        id: 3,
        userId: 1003,
        userName: '王五',
        userAvatar: 'https://picsum.photos/id/1066/100/100',
        rating: 5,
        content: courseId === 1 ? '非常棒的课程，帮助我顺利通过了考试，感谢老师！' : '学习完这门课程后，我成功找到了Python相关的工作，非常感谢！',
        createdAt: '2023-06-02T09:45:00Z'
      }
    ]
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