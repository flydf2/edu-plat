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
          <div class="course-tags" v-if="course.tags && course.tags.length > 0">
            <span v-for="tag in course.tags" :key="tag" class="tag">{{ tag }}</span>
          </div>
          <div class="course-meta">
            <span class="course-level">{{ course.level }}</span>
            <span class="course-duration">{{ course.duration }}小时</span>
            <span class="course-students">{{ course.student_count || 0 }}人学习</span>
            <span class="course-status">{{ getStatusText(course.status) }}</span>
          </div>
          <div class="course-price">
            <span class="current-price">¥{{ course.price }}</span>
            <span v-if="course.original_price" class="original-price">¥{{ course.original_price }}</span>
          </div>
          <div class="course-time" v-if="course.start_date || course.end_date">
            <span v-if="course.start_date">开始时间：{{ formatDate(course.start_date) }}</span>
            <span v-if="course.end_date">结束时间：{{ formatDate(course.end_date) }}</span>
          </div>
          <div class="course-teacher" v-if="teacherInfo">
            <img :src="teacherInfo.avatar || 'https://via.placeholder.com/40'" alt="教师头像" class="teacher-avatar">
            <div class="teacher-info">
              <span class="teacher-name">{{ teacherInfo.name || '未知教师' }}</span>
              <span class="teacher-title">{{ teacherInfo.title || '教师' }}</span>
            </div>
          </div>
          <div class="course-stats">
            <span class="enrolled-count">{{ course.student_count || 0 }}人学习</span>
            <span class="like-count" v-if="!likeStatusLoading">
              <span class="like-icon" :class="{ 'liked': isLiked }" @click="toggleLike">👍</span>
              <span class="like-text" :class="{ 'count-changed': likeCountChanged }">{{ likeCount }}人点赞</span>
              <span v-if="likeCount === 0 && !isLiked" class="like-empty">成为第一个点赞的人</span>
            </span>
            <span class="like-count" v-else>
              <span class="like-icon">👍</span>
              <span class="like-text">加载中...</span>
            </span>
            <span class="collect-count" v-if="!collectStatusLoading">
              <span class="collect-icon" :class="{ 'collected': isCollected }">❤️</span>
              <span class="collect-text" :class="{ 'count-changed': countChanged }">{{ collectCount }}人收藏</span>
              <span v-if="collectCount === 0 && !isCollected" class="collect-empty">成为第一个收藏的人</span>
            </span>
            <span class="collect-count" v-else>
              <span class="collect-icon">🤍</span>
              <span class="collect-text">加载中...</span>
            </span>
          </div>
          <div class="course-actions">
            <button 
              class="btn btn-primary" 
              @click="isEnrolled ? goToLearn() : enrollCourse" 
              :disabled="enrollLoading"
            >
              {{ isEnrolled ? '已报名，去学习' : enrollLoading ? '报名中...' : '立即报名' }}
            </button>
            <button class="btn btn-default favorite-btn" @click="toggleCollect" :disabled="collectLoading || collectStatusLoading" :class="{ 'collected': isCollected }">
              <span class="btn-icon">{{ collectStatusLoading ? '⏳' : isCollected ? '❤️' : '🤍' }}</span>
              <span class="btn-text">{{ collectLoading ? '处理中...' : collectStatusLoading ? '加载中...' : isCollected ? '已收藏' : '加入收藏' }}</span>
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
            
            <!-- 课程详情 -->
            <div v-if="course.detail" class="info-section">
              <h3>课程详情</h3>
              <p>{{ course.detail }}</p>
            </div>
            
            <!-- 目标学员 -->
            <div v-if="course.target_students" class="info-section">
              <h3>目标学员</h3>
              <p>{{ course.target_students }}</p>
            </div>
            
            <!-- 课程要求 -->
            <div v-if="course.requirements" class="info-section">
              <h3>课程要求</h3>
              <p>{{ course.requirements }}</p>
            </div>
            
            <!-- 学习目标 -->
            <div v-if="course.learning_objectives" class="info-section">
              <h3>学习目标</h3>
              <p>{{ course.learning_objectives }}</p>
            </div>
            
            <!-- 课程亮点 -->
            <div v-if="course.course_highlights" class="info-section">
              <h3>课程亮点</h3>
              <div v-if="isArray(course.course_highlights)">
                <ul>
                  <li v-for="(highlight, index) in course.course_highlights" :key="index">{{ highlight }}</li>
                </ul>
              </div>
              <p v-else>{{ course.course_highlights }}</p>
            </div>
            
            <!-- 教学方法 -->
            <div v-if="course.teaching_methods" class="info-section">
              <h3>教学方法</h3>
              <div v-if="isArray(course.teaching_methods)">
                <ul>
                  <li v-for="(method, index) in course.teaching_methods" :key="index">{{ method }}</li>
                </ul>
              </div>
              <p v-else>{{ course.teaching_methods }}</p>
            </div>
            
            <!-- 支持服务 -->
            <div v-if="course.support_services" class="info-section">
              <h3>支持服务</h3>
              <div v-if="isArray(course.support_services)">
                <ul>
                  <li v-for="(service, index) in course.support_services" :key="index">{{ service }}</li>
                </ul>
              </div>
              <p v-else>{{ course.support_services }}</p>
            </div>
            
            <!-- 职业前景 -->
            <div v-if="course.career_prospects" class="info-section">
              <h3>职业前景</h3>
              <div v-if="isArray(course.career_prospects)">
                <ul>
                  <li v-for="(prospect, index) in course.career_prospects" :key="index">{{ prospect }}</li>
                </ul>
              </div>
              <p v-else>{{ course.career_prospects }}</p>
            </div>
            
            <!-- 证书 -->
            <div v-if="course.certificate" class="info-section">
              <h3>证书</h3>
              <p>{{ course.certificate }}</p>
            </div>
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
                <div class="chapter-header">
                  <div class="chapter-title">{{ chapter.title }}</div>
                  <div class="chapter-desc" v-if="chapter.description">{{ chapter.description }}</div>
                </div>
                <div class="lesson-list">
                  <div v-for="lesson in chapter.lessons" :key="lesson.id" class="lesson" :class="{ 'is-free': lesson.is_free }">
                    <div class="lesson-main">
                      <span class="lesson-type-icon">{{ getLessonTypeIcon(lesson.type) }}</span>
                      <span class="lesson-name">{{ lesson.title }}</span>
                      <span v-if="lesson.is_free" class="free-badge">免费</span>
                    </div>
                    <div class="lesson-meta">
                      <span class="lesson-duration">{{ formatDuration(lesson.duration) }}</span>
                      <span class="lesson-type">{{ getLessonTypeText(lesson.type) }}</span>
                    </div>
                    <div class="lesson-desc" v-if="lesson.description">{{ lesson.description }}</div>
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
import { ref, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { courseApi } from '../../api/course'
import type { Course, Chapter } from '../../api/course'
import { collectApi } from '../../api/collect'
import { likeApi } from '../../api/like'
import { orderApi, OrderStatus } from '../../api/order'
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
  DeletedAt: null,
  ID: 0,
  UpdatedAt: '',
  deleted_at: null,
  // 新增字段
  detail: '',
  target_students: '',
  requirements: '',
  learning_objectives: '',
  certificate: '',
  course_highlights: [],
  teaching_methods: [],
  support_services: [],
  career_prospects: []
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
const countChanged = ref(false)
const collectStatusLoading = ref(true) // 收藏状态初始加载

// 点赞数据
const isLiked = ref(false)
const likeCount = ref(0)
const likeLoading = ref(false)
const likeCountChanged = ref(false)
const likeStatusLoading = ref(true) // 点赞状态初始加载

// 监听收藏数量变化，添加动画效果
watch(collectCount, (newVal, oldVal) => {
  if (newVal !== oldVal && oldVal !== 0) {
    countChanged.value = true
    setTimeout(() => {
      countChanged.value = false
    }, 600)
  }
})

// 监听点赞数量变化，添加动画效果
watch(likeCount, (newVal, oldVal) => {
  if (newVal !== oldVal && oldVal !== 0) {
    likeCountChanged.value = true
    setTimeout(() => {
      likeCountChanged.value = false
    }, 600)
  }
})

// 教师信息
const teacherInfo = ref<{
  id: number
  name: string
  title: string
  avatar: string
} | null>(null)

// 获取课程状态文本
const getStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    'draft': '草稿',
    'published': '已发布',
    'archived': '已归档',
    'deleted': '已删除'
  }
  return statusMap[status] || status
}

// 格式化日期
const formatDate = (dateStr: string) => {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit'
  })
}

// 判断是否为数组
const isArray = (value: any): boolean => {
  return Array.isArray(value) && value.length > 0
}

// 获取课时类型图标
const getLessonTypeIcon = (type: string) => {
  const iconMap: Record<string, string> = {
    'video': '▶️',
    'document': '📄',
    'quiz': '📝',
    'markdown': '📃'
  }
  return iconMap[type] || '📚'
}

// 获取课时类型文本
const getLessonTypeText = (type: string) => {
  const typeMap: Record<string, string> = {
    'video': '视频',
    'document': '文档',
    'quiz': '测验',
    'markdown': 'Markdown'
  }
  return typeMap[type] || '其他'
}

// 格式化时长
const formatDuration = (seconds: number) => {
  if (!seconds) return '0分钟'
  if (seconds < 60) return `${seconds}秒`
  if (seconds < 3600) return `${Math.floor(seconds / 60)}分钟`
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  return minutes > 0 ? `${hours}小时${minutes}分钟` : `${hours}小时`
}

// 播放视频
const playVideo = (videoUrl: string) => {
  if (videoUrl) {
    window.open(videoUrl, '_blank')
  }
}

// 显示Markdown内容
const showMarkdownContent = (lesson: any) => {
  // 可以在这里实现一个弹窗展示Markdown内容
  console.log('Markdown内容:', lesson.content)
  alert(lesson.content)
}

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
    if (response) {
      // response可能是AxiosResponse或默认对象，需要统一处理
      const courseData = (response as any).data || response
      course.value = courseData
      
      // 获取教师信息
      if (course.value.teacher_id) {
        try {
          // 这里应该调用获取教师信息的API
          // 暂时使用模拟数据
          teacherInfo.value = {
            id: course.value.teacher_id,
            name: '张老师',
            title: '资深讲师',
            avatar: 'https://via.placeholder.com/40'
          }
        } catch (err) {
          console.error('获取教师信息失败:', err)
        }
      }
      
      // 课程详情加载完成后，检查收藏状态和报名状态
      await checkCollectStatus()
      await checkLikeStatus()
      await checkEnrollStatus()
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
      DeletedAt: null,
      ID: 1,
      UpdatedAt: new Date().toISOString(),
      deleted_at: null,
      // 新增字段
      detail: '本课程详细介绍人工智能的核心技术',
      target_students: '对人工智能感兴趣的学生',
      requirements: '具备基础编程知识',
      learning_objectives: '掌握AI基础概念和应用',
      certificate: '结业证书',
      course_highlights: ['实战项目', '专家授课', '在线答疑'],
      teaching_methods: ['视频教学', '案例分析', '实践练习'],
      support_services: ['学习社群', '作业批改', '答疑解惑'],
      career_prospects: ['AI工程师', '数据分析师', '算法工程师']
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
    if (response) {
      // response可能是AxiosResponse或默认对象，需要统一处理
      const courseData = (response as any).data || response
      chapters.value = courseData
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
    const response = await commentAPI.getCourseComments(courseId, {
      page: 1,
      pageSize: 10
    })
    if (response) {
      reviews.value = (response as any).list
    }
  } catch (err: any) {
    console.error('获取课程评价失败:', err)
    
    // 更详细的错误处理
    if (err.response?.status === 500) {
      if (err.response.data?.data?.error === 'record not found') {
        errorReviews.value = '该课程暂无评价数据'
      } else {
        errorReviews.value = '服务器内部错误，请稍后重试'
      }
    } else if (err.response?.status === 404) {
      errorReviews.value = '评价数据不存在'
    } else {
      errorReviews.value = '获取课程评价失败，请检查网络连接'
    }
    
    // 清空评价数据而不是使用备用数据
    reviews.value = []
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
    
    if (!commentForm.value.content.trim()) {
      alert('请输入评论内容')
      return
    }
    
    const response = await commentAPI.createUniversalComment({
      object_type: 'course',
      object_id: courseId,
      course_id: courseId,
      content: commentForm.value.content,
      rating: commentForm.value.rating
    })
    
    if (response) {
        alert('评论提交成功')
      // 清空表单
      commentForm.value.content = ''
      commentForm.value.rating = 5
      // 重新获取评论
      fetchCourseReviews()
    }
  } catch (error: any) {
    console.error('提交评论失败:', error)
    let errorMessage = '提交评论失败，请稍后重试'
    if (error.response?.data?.message) {
      errorMessage = error.response.data.message
    } else if (error.message) {
      errorMessage = error.message
    }
    alert(errorMessage)
  } finally {
    commentSubmitting.value = false
  }
}

// 检查收藏状态
const checkCollectStatus = async () => {
  collectStatusLoading.value = true
  try {
    const courseId = Number(route.params.id)
    if (!courseId) {
      console.warn('课程ID无效，无法检查收藏状态')
      return
    }
    
    console.log('开始检查收藏状态，课程ID:', courseId)
    const response = await collectApi.checkCollectStatus(courseId, 'course')
    // 调试日志
    console.log('收藏状态检查响应:', response)
    
    // 如果响应有 code 和 data 结构（标准响应格式）
    isCollected.value = (response as any).is_collected
    collectCount.value = (response as any).count
  } catch (err) {
    console.error('检查收藏状态失败:', err)
    // 设置默认值
    isCollected.value = false
    collectCount.value = 0
  } finally {
    collectStatusLoading.value = false
    console.log('收藏状态检查完成:', { isCollected: isCollected.value, collectCount: collectCount.value })
  }
}

// 检查点赞状态
const checkLikeStatus = async () => {
  likeStatusLoading.value = true
  try {
    const courseId = Number(route.params.id)
    if (!courseId) {
      console.warn('课程ID无效，无法检查点赞状态')
      return
    }
    
    // 并行获取点赞状态和点赞数量
    const [statusResponse] = await Promise.all([
      likeApi.checkLike(courseId, 'course'),
    ])
    
    // 处理点赞状态响应
    if (statusResponse) {
      isLiked.value = (statusResponse as any).liked || false
      likeCount.value = (statusResponse as any).count || 0
    } else {
      isLiked.value = false
      likeCount.value = 0
    }
    
    console.log('点赞状态检查完成:', { isLiked: isLiked.value, likeCount: likeCount.value })
  } catch (err) {
    console.error('检查点赞状态失败:', err)
    // 设置默认值
    isLiked.value = false
    likeCount.value = 0
  } finally {
    likeStatusLoading.value = false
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
      if (response) {
        isCollected.value = false
        collectCount.value = Math.max(0, collectCount.value - 1)
        // 显示成功提示
        alert('取消收藏成功')
      }
    } else {
      // 添加收藏
      const response = await collectApi.createCollect({
        content_id: courseId,
        content_type: 'course'
      })
      if (response) {
        isCollected.value = true
        collectCount.value = (response as any).count
        // 显示成功提示
        alert('收藏成功')
      }
    }
  } catch (err: any) {
    console.error('切换收藏状态失败:', err)
    // 显示错误提示
    let errorMessage = '操作失败，请稍后重试'
    if (err.response?.data?.message) {
      errorMessage = err.response.data.message
    } else if (err.message) {
      errorMessage = err.message
    }
    alert(errorMessage)
  } finally {
    collectLoading.value = false
  }
}

// 切换点赞状态
const toggleLike = async () => {
  likeLoading.value = true
  try {
    const courseId = Number(route.params.id)
    if (!courseId) {
      throw new Error('课程ID无效')
    }
    
    if (isLiked.value) {
      // 取消点赞
      const response = await likeApi.unlike(courseId, 'course')
      if (response) {
        isLiked.value = false
        likeCount.value = Math.max(0, likeCount.value - 1)
        // 显示成功提示
        alert('取消点赞成功')
      }
    } else {
      // 添加点赞
      const response = await likeApi.like({
        target_id: courseId,
        target_type: 'course'
      })
      if (response) {
        isLiked.value = true
        likeCount.value++
        // 显示成功提示
        alert('点赞成功')
      }
    }
  } catch (err: any) {
    console.error('切换点赞状态失败:', err)
    // 显示错误提示
    let errorMessage = '操作失败，请稍后重试'
    if (err.response?.data?.message) {
      errorMessage = err.response.data.message
    } else if (err.message) {
      errorMessage = err.message
    }
    alert(errorMessage)
  } finally {
    likeLoading.value = false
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
      if (enrollResponse) {
        isEnrolled.value = (enrollResponse as any).enrolled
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
      status: OrderStatus.PAID
    })
    
    if (response) {
      const orders = (response as any).list
      isEnrolled.value = orders.some((order: any) => order.courseId === courseId)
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

// 跳转到课程学习页面
const goToLearn = () => {
  const courseId = Number(route.params.id)
  if (!courseId) {
    console.error('课程ID无效，无法跳转到学习页面')
    return
  }
  router.push(`/course/learn/${courseId}`)
}

onMounted(() => {
  fetchCourseDetail()
  fetchCourseChapters()
  fetchCourseReviews()
  // 收藏状态和报名状态检查已移到 fetchCourseDetail 内部，确保在课程详情加载完成后执行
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

.course-tags {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}

.tag {
  padding: 2px 8px;
  background-color: #ecf5ff;
  border-radius: 10px;
  font-size: 12px;
  color: #409eff;
}

.course-meta {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}

.course-level,
.course-duration,
.course-students,
.course-status {
  padding: 2px 8px;
  background-color: #f5f7fa;
  border-radius: 10px;
  font-size: 12px;
  color: #606266;
}

.course-status.published {
  background-color: #f0f9eb;
  color: #67c23a;
}

.course-status.draft {
  background-color: #fdf6ec;
  color: #e6a23c;
}

.course-status.archived {
  background-color: #f4f4f5;
  color: #909399;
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

.course-time {
  display: flex;
  gap: 16px;
  margin-bottom: 16px;
  font-size: 14px;
  color: #606266;
}

.course-teacher {
  display: flex;
  align-items: center;
  margin-bottom: 16px;
  padding: 12px;
  background-color: #f9f9f9;
  border-radius: 4px;
}

.teacher-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  margin-right: 12px;
}

.teacher-info {
  display: flex;
  flex-direction: column;
}

.teacher-name {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 4px;
}

.teacher-title {
  font-size: 12px;
  color: #909399;
}

.collect-count {
  color: #606266;
  font-size: 14px;
  display: flex;
  align-items: center;
  gap: 4px;
}

.collect-icon {
  transition: all 0.3s ease;
  font-size: 16px;
  display: inline-block;
}

.collect-icon.collected {
  animation: heartBeat 0.6s ease-in-out;
}

.collect-icon.loading {
  animation: pulse 1s infinite;
}

.collect-text {
  color: inherit;
  transition: all 0.3s ease;
}

.collect-text.count-changed {
  animation: countPulse 0.6s ease-in-out;
  color: #f56c6c;
  font-weight: 600;
}

@keyframes countPulse {
  0% { transform: scale(1); }
  50% { transform: scale(1.1); color: #f56c6c; }
  100% { transform: scale(1); color: inherit; }
}

/* 点赞样式 */
.like-icon {
  transition: all 0.3s ease;
  font-size: 16px;
  display: inline-block;
  cursor: pointer;
}

.like-icon:hover {
  transform: scale(1.1);
}

.like-icon.liked {
  animation: thumbBeat 0.6s ease-in-out;
  color: #409eff;
}

.like-text {
  color: inherit;
  transition: all 0.3s ease;
}

.like-text.count-changed {
  animation: countPulse 0.6s ease-in-out;
  color: #409eff;
  font-weight: 600;
}

@keyframes thumbBeat {
  0% { transform: scale(1); }
  50% { transform: scale(1.2); }
  100% { transform: scale(1); }
}

.collect-empty {
  color: #909399;
  font-size: 12px;
  margin-left: 4px;
}

.like-empty {
  color: #909399;
  font-size: 12px;
  margin-left: 4px;
}

@keyframes heartBeat {
  0% { transform: scale(1); }
  25% { transform: scale(1.1); }
  50% { transform: scale(1); }
  75% { transform: scale(1.05); }
  100% { transform: scale(1); }
}

@keyframes pulse {
  0% { opacity: 1; }
  50% { opacity: 0.6; }
  100% { opacity: 1; }
}

.favorite-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  transition: all 0.3s ease;
  border: 1px solid #dcdfe6;
}

.favorite-btn.collected {
  background-color: #fef0f0;
  border-color: #fbc4c4;
  color: #f56c6c;
}

.favorite-btn.collected:hover {
  background-color: #fde2e2;
  border-color: #fab6b6;
}

.favorite-btn .btn-icon {
  font-size: 16px;
  transition: transform 0.3s ease;
}

.favorite-btn:hover .btn-icon {
  transform: scale(1.1);
}

.favorite-btn .btn-text {
  font-weight: 500;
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

.tab-content.description h2 {
  font-size: 20px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 16px;
}

.description p {
  font-size: 14px;
  color: #606266;
  line-height: 1.8;
}

.info-section {
  margin-top: 24px;
  padding-top: 24px;
  border-top: 1px solid #ebeef5;
}

.info-section h3 {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 12px;
}

.info-section p {
  font-size: 14px;
  color: #606266;
  line-height: 1.8;
}

.info-section ul {
  margin: 0;
  padding-left: 20px;
}

.info-section li {
  font-size: 14px;
  color: #606266;
  line-height: 1.8;
  margin-bottom: 8px;
}

.chapter-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.chapter {
  border: 1px solid #ebeef5;
  border-radius: 8px;
  overflow: hidden;
}

.chapter-header {
  padding: 16px;
  background-color: #f5f7fa;
}

.chapter-title {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 4px;
}

.chapter-desc {
  font-size: 13px;
  color: #606266;
  line-height: 1.5;
}

.lesson-list {
  padding: 8px 16px;
}

.lesson {
  padding: 12px 0;
  border-bottom: 1px solid #f0f0f0;
}

.lesson:last-child {
  border-bottom: none;
}

.lesson.is-free {
  background-color: #f0f9eb;
  margin: 0 -16px;
  padding: 12px 16px;
}

.lesson-main {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.lesson-type-icon {
  font-size: 16px;
}

.lesson-name {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
  flex: 1;
}

.free-badge {
  padding: 2px 6px;
  background-color: #67c23a;
  color: #fff;
  font-size: 11px;
  border-radius: 4px;
}

.lesson-meta {
  display: flex;
  gap: 12px;
  margin-bottom: 8px;
}

.lesson-duration {
  font-size: 12px;
  color: #909399;
}

.lesson-type {
  font-size: 12px;
  color: #409eff;
  padding: 2px 6px;
  background-color: #ecf5ff;
  border-radius: 4px;
}

.lesson-desc {
  font-size: 13px;
  color: #606266;
  line-height: 1.5;
  margin-bottom: 8px;
}

.lesson-actions {
  display: flex;
  gap: 8px;
}

.btn-sm {
  padding: 4px 12px;
  font-size: 12px;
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
