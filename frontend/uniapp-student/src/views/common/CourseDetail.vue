<template>
  <div class="course-detail">
    <div v-if="loading" class="loading-state">
      <p>加载中...</p>
    </div>
    <div v-else-if="error" class="error-state">
      <p>{{ error }}</p>
      <button class="btn btn-primary" @click="fetchCourseDetail">重新加载</button>
    </div>
    <div v-else>
      <div class="course-header">
        <div class="course-image">
          <img :src="course.cover_image" alt="课程封面">
        </div>
        <div class="course-info">
          <h1 class="course-title">{{ course.title }}</h1>
          <div class="course-meta">
            <span class="course-level">{{ course.level }}</span>
            <span class="course-duration">{{ course.duration }}小时</span>
            <span class="course-students">{{ course.student_count || 0 }}人学习</span>
          </div>
          <div class="course-price">
            <span class="current-price">¥{{ course.price }}</span>
            <span v-if="course.original_price" class="original-price">¥{{ course.original_price }}</span>
          </div>
          <div class="course-stats">
            <span class="enrolled-count">{{ course.student_count || 0 }}人学习</span>
            <span class="rating">{{ course.rating }}⭐</span>
            <span class="collect-count">{{ collectCount }}人收藏</span>
          </div>
          <div class="course-actions">
            <button class="btn btn-primary" @click="enrollCourse" :disabled="enrollLoading || isEnrolled">
              {{ isEnrolled ? '已报名' : enrollLoading ? '报名中...' : '立即报名' }}
            </button>
            <button class="btn btn-default" @click="toggleCollect" :disabled="collectLoading">
              {{ collectLoading ? '处理中...' : isCollected ? '已收藏' : '加入收藏' }}
            </button>
          </div>
        </div>
      </div>
      <div class="course-content">
        <div class="tabs">
          <div class="tab" :class="{ active: activeTab === 'description' }" @click="activeTab = 'description'">课程介绍</div>
          <div class="tab" :class="{ active: activeTab === 'outline' }" @click="activeTab = 'outline'">课程大纲</div>
          <div class="tab" :class="{ active: activeTab === 'reviews' }" @click="activeTab = 'reviews'">学员评价</div>
        </div>
        <div class="tab-content">
          <div v-if="activeTab === 'description'" class="description">
            <h2>课程介绍</h2>
            <p>{{ course.description }}</p>
          </div>
          <div v-if="activeTab === 'outline'" class="outline">
            <h2>课程大纲</h2>
            <div v-if="loadingChapters" class="loading-state">
              <p>加载课程大纲中...</p>
            </div>
            <div v-else-if="errorChapters" class="error-state">
              <p>{{ errorChapters }}</p>
              <button class="btn btn-primary" @click="fetchCourseChapters">重新加载</button>
            </div>
            <div v-else class="chapter-list">
              <div v-for="chapter in chapters" :key="chapter.id" class="chapter">
                <div class="chapter-title">{{ chapter.title }}</div>
                <div class="lesson-list">
                  <div v-for="lesson in chapter.lessons" :key="lesson.id" class="lesson">
                    <span class="lesson-name">{{ lesson.title }}</span>
                    <span class="lesson-duration">{{ lesson.duration }}分钟</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
          <div v-if="activeTab === 'reviews'" class="reviews">
            <h2>学员评价</h2>
            
            <!-- 评论表单 -->
            <div class="comment-form">
              <h3>发表评论</h3>
              <form @submit.prevent="submitComment">
                <div class="form-item">
                  <label class="form-label">评分</label>
                  <div class="rating-stars">
                    <span 
                      v-for="star in 5" 
                      :key="star"
                      class="star" 
                      :class="{ active: star <= commentForm.rating }"
                      @click="commentForm.rating = star"
                    >★</span>
                  </div>
                </div>
                <div class="form-item">
                  <label for="comment-content" class="form-label">评论内容</label>
                  <textarea 
                    id="comment-content" 
                    v-model="commentForm.content" 
                    class="form-textarea" 
                    placeholder="请输入评论内容"
                    rows="4"
                    required
                  ></textarea>
                </div>
                <div class="form-actions">
                  <button type="submit" class="btn btn-primary" :disabled="commentSubmitting">
                    {{ commentSubmitting ? '提交中...' : '提交评论' }}
                  </button>
                </div>
              </form>
            </div>
            
            <!-- 评论列表 -->
            <div v-if="loadingReviews" class="loading-state">
              <p>加载评价中...</p>
            </div>
            <div v-else-if="errorReviews" class="error-state">
              <p>{{ errorReviews }}</p>
              <button class="btn btn-primary" @click="fetchCourseReviews">重新加载</button>
            </div>
            <div v-else class="review-list">
              <div v-for="review in reviews" :key="review.id" class="review">
                <div class="review-header">
                  <div class="user-avatar">
                    <img :src="review.user_avatar || 'https://via.placeholder.com/32'" alt="用户头像">
                  </div>
                  <div class="review-info">
                    <span class="user-name">{{ review.user_name || '匿名用户' }}</span>
                    <span class="review-rating">{{ '⭐'.repeat(review.rating || 0) }}</span>
                    <span class="review-time">{{ review.created_at || '' }}</span>
                  </div>
                </div>
                <div class="review-content">{{ review.content || '' }}</div>
              </div>
              <div v-if="reviews.length === 0" class="empty-state">
                <p>暂无评价</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { courseApi } from '../../api/course'
import type { Course, Chapter } from '../../api/course'
import { collectApi } from '../../api/collect'
import { orderApi } from '../../api/order'
import { enrollmentApi } from '../../api/enrollment'
import { commentAPI } from '../../api/comment'
import type { Comment } from '../../api/comment'

const route = useRoute()
const router = useRouter()
const activeTab = ref('description')

// 报名状态
const enrollLoading = ref(false)
const isEnrolled = ref(false)

// 数据状态
const loading = ref(false)
const error = ref('')
const course = ref<Course>({
  id: 0,
  title: '',
  description: '',
  price: 0,
  original_price: 0,
  teacher_id: 0,
  cover_image: '',
  status: '',
  category_id: 0,
  tags: [],
  created_at: '',
  updated_at: '',
  student_count: 0,
  rating: 0,
  duration: 0,
  level: '',
  start_date: '',
  end_date: '',
  CreatedAt: '',
  DeletedAt: '',
  ID: 0,
  UpdatedAt: '',
  deleted_at: ''
})

// 章节数据
const chapters = ref<Chapter[]>([])
const loadingChapters = ref(false)
const errorChapters = ref('')

// 评价数据
const reviews = ref<Comment[]>([])
const loadingReviews = ref(false)
const errorReviews = ref('')

// 评论表单数据
const commentForm = ref({
  content: '',
  rating: 5
})
const commentSubmitting = ref(false)

// 收藏数据
const isCollected = ref(false)
const collectCount = ref(0)
const collectLoading = ref(false)

// 获取课程详情
const fetchCourseDetail = async () => {
  loading.value = true
  error.value = ''
  try {
    const courseId = Number(route.params.id)
    if (!courseId) {
      throw new Error('课程ID无效')
    }
    const response = await courseApi.getCourseDetail(courseId)
    if (response && response.data) {
      course.value = response.data
    }
  } catch (err) {
    console.error('获取课程详情失败:', err)
    error.value = '获取课程详情失败'
    // 使用备用数据
    course.value = {
      id: 1,
      title: '人工智能基础',
      description: '本课程介绍人工智能的基本概念、发展历史、核心技术和应用领域，包括机器学习、深度学习、自然语言处理等内容。通过本课程的学习，学生将对人工智能有一个全面的了解，并能够应用基本的AI技术解决实际问题。',
      price: 199,
      original_price: 299,
      teacher_id: 1,
      cover_image: 'https://via.placeholder.com/600x300',
      status: 'published',
      category_id: 1,
      tags: ['AI', '基础'],
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      student_count: 1200,
      rating: 4.8,
      duration: 40,
      level: '中级',
      start_date: new Date().toISOString(),
      end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
      CreatedAt: new Date().toISOString(),
      DeletedAt: '',
      ID: 1,
      UpdatedAt: new Date().toISOString(),
      deleted_at: ''
    }
  } finally {
    loading.value = false
  }
}

// 获取课程章节
const fetchCourseChapters = async () => {
  loadingChapters.value = true
  errorChapters.value = ''
  try {
    const courseId = Number(route.params.id)
    if (!courseId) {
      throw new Error('课程ID无效')
    }
    const response = await courseApi.getCourseChapters(courseId)
    if (response && response.data) {
      chapters.value = response.data
    }
  } catch (err) {
    console.error('获取课程章节失败:', err)
    errorChapters.value = '获取课程章节失败'
    // 使用备用数据
    chapters.value = [
      {
        id: 1,
        course_id: 1,
        title: '第一章：人工智能概述',
        description: '人工智能的基本概念和发展历史',
        sort_order: 1,
        level: 'beginner',
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        lessons: [
          {
            id: 1,
            chapter_id: 1,
            title: '1.1 什么是人工智能',
            description: '人工智能的定义和基本概念',
            duration: 45,
            type: 'video',
            is_free: true,
            sort_order: 1,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          },
          {
            id: 2,
            chapter_id: 1,
            title: '1.2 人工智能的发展历史',
            description: '从图灵测试到深度学习',
            duration: 60,
            type: 'video',
            is_free: true,
            sort_order: 2,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          },
          {
            id: 3,
            chapter_id: 1,
            title: '1.3 人工智能的应用领域',
            description: 'AI在各个行业的应用',
            duration: 45,
            type: 'video',
            is_free: true,
            sort_order: 3,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          }
        ]
      },
      {
        id: 2,
        course_id: 1,
        title: '第二章：机器学习基础',
        description: '机器学习的基本原理和算法',
        sort_order: 2,
        level: 'intermediate',
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        lessons: [
          {
            id: 4,
            chapter_id: 2,
            title: '2.1 机器学习概述',
            description: '机器学习的定义和分类',
            duration: 60,
            type: 'video',
            is_free: false,
            sort_order: 1,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          },
          {
            id: 5,
            chapter_id: 2,
            title: '2.2 监督学习',
            description: '回归和分类算法',
            duration: 90,
            type: 'video',
            is_free: false,
            sort_order: 2,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          },
          {
            id: 6,
            chapter_id: 2,
            title: '2.3 无监督学习',
            description: '聚类和降维算法',
            duration: 60,
            type: 'video',
            is_free: false,
            sort_order: 3,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          }
        ]
      }
    ]
  } finally {
    loadingChapters.value = false
  }
}

// 获取课程评价
const fetchCourseReviews = async () => {
  loadingReviews.value = true
  errorReviews.value = ''
  try {
    const courseId = Number(route.params.id)
    if (!courseId) {
      throw new Error('课程ID无效')
    }
    const response = await commentAPI.getCourseCommentsWithReplies(courseId, {
      page: 1,
      pageSize: 10
    })
    if (response && response.data) {
      reviews.value = response.data.list
    }
  } catch (err) {
    console.error('获取课程评价失败:', err)
    errorReviews.value = '获取课程评价失败'
    // 使用备用数据
    reviews.value = [
      {
        id: 1,
        course_id: 1,
        user_id: 1,
        content: '课程内容非常丰富，老师讲解清晰，收获很大！',
        rating: 5,
        created_at: '2024-11-01',
        updated_at: '2024-11-01',
        user_name: '学生A',
        user_avatar: 'https://via.placeholder.com/32',
        parent_id: 0
      },
      {
        id: 2,
        course_id: 1,
        user_id: 2,
        content: '课程质量不错，希望能有更多的实战案例。',
        rating: 4,
        created_at: '2024-10-15',
        updated_at: '2024-10-15',
        user_name: '学生B',
        user_avatar: 'https://via.placeholder.com/32',
        parent_id: 0
      }
    ]
  } finally {
    loadingReviews.value = false
  }
}

// 提交评论
const submitComment = async () => {
  try {
    commentSubmitting.value = true
    const courseId = Number(route.params.id)
    if (!courseId) {
      throw new Error('课程ID无效')
    }
    await commentAPI.createUniversalComment({
      object_type: 'course',
      object_id: courseId,
      course_id: courseId,
      content: commentForm.value.content,
      rating: commentForm.value.rating
    })
    // 清空表单
    commentForm.value.content = ''
    commentForm.value.rating = 5
    // 重新获取评论
    fetchCourseReviews()
  } catch (error) {
    console.error('提交评论失败:', error)
  } finally {
    commentSubmitting.value = false
  }
}

// 检查收藏状态
const checkCollectStatus = async () => {
  try {
    const courseId = Number(route.params.id)
    if (!courseId) {
      return
    }
    const response = await collectApi.checkCollectStatus(courseId, 'course')
    if (response && response.data) {
      isCollected.value = response.data.is_collected
      collectCount.value = response.data.count
    }
  } catch (err) {
    console.error('检查收藏状态失败:', err)
  }
}

// 切换收藏状态
const toggleCollect = async () => {
  collectLoading.value = true
  try {
    const courseId = Number(route.params.id)
    if (!courseId) {
      throw new Error('课程ID无效')
    }
    if (isCollected.value) {
      // 取消收藏
      const response = await collectApi.deleteCollect(courseId, 'course')
      if (response && response.data) {
        isCollected.value = false
        collectCount.value--
      }
    } else {
      // 添加收藏
      const response = await collectApi.createCollect({
        content_id: courseId,
        content_type: 'course'
      })
      if (response && response.data) {
        isCollected.value = true
        collectCount.value++
      }
    }
  } catch (err) {
    console.error('切换收藏状态失败:', err)
  } finally {
    collectLoading.value = false
  }
}

// 检查报名状态
const checkEnrollStatus = async () => {
  try {
    const courseId = Number(route.params.id)
    if (!courseId) {
      return
    }
    
    // 方法1：直接调用报名状态检查接口
    try {
      const enrollResponse = await enrollmentApi.checkEnrollment(courseId)
      if (enrollResponse && enrollResponse.data) {
        isEnrolled.value = enrollResponse.data.enrolled
        return
      }
    } catch (enrollError) {
      console.error('直接检查报名状态失败，使用备用方法:', enrollError)
    }
    
    // 方法2：获取用户的订单列表，检查是否有该课程的订单（备用方法）
    const response = await orderApi.getOrderList({
      page: 1,
      pageSize: 100,
      type: 'course',
      status: 'paid'
    })
    
    if (response && response.data) {
      const orders = response.data.list
      isEnrolled.value = orders.some(order => order.courseId === courseId)
    }
  } catch (err) {
    console.error('检查报名状态失败:', err)
  }
}

// 课程报名
const enrollCourse = async () => {
  enrollLoading.value = true
  try {
    const courseId = Number(route.params.id)
    if (!courseId) {
      throw new Error('课程ID无效')
    }
    
    // 创建订单
    const response = await orderApi.createOrder({
      type: 'course',
      course_id: courseId,
      course_name: course.value.title,
      teacher_id: course.value.teacher_id,
      teacher_name: '未知教师', // 这里需要从课程详情中获取教师名称
      price: course.value.price,
      quantity: 1,
      payment_method: 'alipay' // 默认使用支付宝支付
    })
    
    if (response) {
      // 跳转到支付页面或订单详情页面
      // 这里简化处理，直接跳转到订单列表
      router.push('/student/orders')
    }
  } catch (err: any) {
    console.error('课程报名失败:', err)
    // 显示详细的错误信息
    if (err.response) {
      console.error('响应错误:', err.response.data)
    } else if (err.request) {
      console.error('请求错误:', err.request)
    }
  } finally {
    enrollLoading.value = false
  }
}

onMounted(() => {
  fetchCourseDetail()
  fetchCourseChapters()
  fetchCourseReviews()
  checkCollectStatus()
  checkEnrollStatus()
})
</script>

<style scoped>
.course-detail {
  background-color: #f5f5f5;
  min-height: 100vh;
}

.course-header {
  background-color: #fff;
  padding: 20px;
  margin-bottom: 20px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
}

.course-image {
  width: 100%;
  max-height: 300px;
  overflow: hidden;
  margin-bottom: 20px;
  border-radius: 8px;
}

.course-image img {
  width: 100%;
  height: auto;
  object-fit: cover;
}

.course-title {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 12px;
}

.course-meta {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}

.course-level,
.course-duration,
.course-students {
  padding: 2px 8px;
  background-color: #f5f7fa;
  border-radius: 10px;
  font-size: 12px;
  color: #606266;
}

.course-price {
  display: flex;
  align-items: baseline;
  gap: 8px;
  margin-bottom: 20px;
}

.current-price {
  font-size: 24px;
  font-weight: 600;
  color: #f56c6c;
}

.original-price {
  font-size: 16px;
  color: #909399;
  text-decoration: line-through;
}

.course-stats {
  display: flex;
  gap: 16px;
  margin-bottom: 16px;
  font-size: 14px;
  color: #606266;
}

.collect-count {
  color: #606266;
  font-size: 14px;
}

.loading-state,
.error-state,
.empty-state {
  padding: 60px 20px;
  text-align: center;
  font-size: 14px;
}

.loading-state {
  color: #606266;
}

.error-state {
  color: #f56c6c;
}

.empty-state {
  color: #909399;
}

.course-actions {
  display: flex;
  gap: 12px;
}

.btn {
  flex: 1;
  padding: 12px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 16px;
  font-weight: 500;
  transition: all 0.3s ease;
}

.btn-primary {
  background-color: #409eff;
  color: #fff;
}

.btn-primary:hover {
  background-color: #66b1ff;
}

.btn-default {
  background-color: #f5f7fa;
  color: #606266;
  border: 1px solid #dcdfe6;
}

.btn-default:hover {
  background-color: #e4e7ed;
}

.course-content {
  background-color: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  margin: 0 20px 20px;
}

.tabs {
  display: flex;
  border-bottom: 1px solid #ebeef5;
  margin-bottom: 20px;
}

.tab {
  padding: 12px 20px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  color: #606266;
  border-bottom: 2px solid transparent;
  transition: all 0.3s ease;
}

.tab:hover {
  color: #409eff;
}

.tab.active {
  color: #409eff;
  border-bottom-color: #409eff;
}

.tab-content h2 {
  font-size: 18px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 16px;
}

.description p {
  font-size: 14px;
  color: #606266;
  line-height: 1.5;
}

.chapter-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.chapter {
  border: 1px solid #ebeef5;
  border-radius: 4px;
  overflow: hidden;
}

.chapter-title {
  padding: 12px 16px;
  background-color: #f5f7fa;
  font-size: 16px;
  font-weight: 500;
  color: #303133;
}

.lesson-list {
  padding: 12px 16px;
}

.lesson {
  display: flex;
  justify-content: space-between;
  padding: 8px 0;
  border-bottom: 1px solid #f0f0f0;
}

.lesson:last-child {
  border-bottom: none;
}

.lesson-name {
  font-size: 14px;
  color: #303133;
}

.lesson-duration {
  font-size: 12px;
  color: #909399;
}

.review-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.review {
  border-bottom: 1px solid #f0f0f0;
  padding-bottom: 16px;
}

.review:last-child {
  border-bottom: none;
}

.review-header {
  display: flex;
  align-items: center;
  margin-bottom: 8px;
}

.user-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  margin-right: 12px;
}

.review-info {
  flex: 1;
}

.user-name {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
  margin-right: 12px;
}

.review-rating {
  font-size: 12px;
  color: #e6a23c;
  margin-right: 12px;
}

.review-time {
  font-size: 12px;
  color: #909399;
}

.review-content {
  font-size: 14px;
  color: #606266;
  line-height: 1.5;
}

/* 评论表单样式 */
.comment-form {
  background-color: #f5f7fa;
  padding: 20px;
  border-radius: 8px;
  margin-bottom: 20px;
}

.comment-form h3 {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
  margin: 0 0 16px 0;
}

.form-item {
  margin-bottom: 16px;
}

.form-label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
  color: #606266;
  font-size: 14px;
}

.rating-stars {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
}

.star {
  font-size: 24px;
  color: #dcdfe6;
  cursor: pointer;
  transition: color 0.3s ease;
}

.star.active {
  color: #e6a23c;
}

.form-textarea {
  width: 100%;
  padding: 12px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  resize: vertical;
  font-family: inherit;
}

.form-textarea:focus {
  outline: none;
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.2);
}

.form-actions {
  margin-top: 20px;
}

@media (max-width: 768px) {
  .course-header {
    padding: 12px;
  }
  
  .course-title {
    font-size: 20px;
  }
  
  .course-content {
    margin: 0 12px 12px;
    padding: 16px;
  }
  
  .course-actions {
    flex-direction: column;
  }
  
  .tabs {
    overflow-x: auto;
  }
  
  .tab {
    white-space: nowrap;
  }
}
</style>
