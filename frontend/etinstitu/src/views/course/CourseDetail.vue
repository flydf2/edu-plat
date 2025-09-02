<template>
  <div class="course-detail-container">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-content">
        <h1>{{ course.name }}</h1>
        <p class="subtitle">{{ course.description }}</p>
      </div>
    </div>
    
    <!-- 面包屑导航 -->
    <el-breadcrumb separator-class="el-icon-arrow-right">
      <el-breadcrumb-item><router-link to="/">首页</router-link></el-breadcrumb-item>
      <el-breadcrumb-item><router-link to="/courses">课程列表</router-link></el-breadcrumb-item>
      <el-breadcrumb-item>{{ course.name }}</el-breadcrumb-item>
    </el-breadcrumb>
    
    <!-- 主要内容区域 -->
    <div class="main-content">
      <!-- 左侧内容 -->
      <div class="content-left">
        <!-- 课程图片轮播 -->
        <div class="course-gallery">
          <el-carousel :interval="4000" type="card" height="400px">
            <el-carousel-item v-for="(image, index) in course.images" :key="index">
              <img :src="image" alt="课程图片" class="carousel-image">
            </el-carousel-item>
          </el-carousel>
        </div>
        
        <!-- 课程基本信息 -->
        <div class="course-basic-info">
          <div class="info-row">
            <div class="info-item">
              <span class="info-label">课程类型：</span>
              <span class="info-value">{{ getCourseTypeLabel(course.type) }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">学科分类：</span>
              <span class="info-value">{{ course.subject }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">课程难度：</span>
              <span class="info-value">{{ getDifficultyLabel(course.difficulty) }}</span>
            </div>
          </div>
          
          <div class="info-row">
            <div class="info-item">
              <span class="info-label">授课方式：</span>
              <span class="info-value">{{ getTeachingMethodLabel(course.teachingMethod) }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">课程时长：</span>
              <span class="info-value">{{ course.duration }}课时（总计{{ course.totalHours }}小时）</span>
            </div>
            <div class="info-item">
              <span class="info-label">课程状态：</span>
              <el-tag :type="getStatusType(course.status)">{{ getStatusLabel(course.status) }}</el-tag>
            </div>
          </div>
        </div>
        
        <!-- 课程大纲 -->
        <div class="course-syllabus">
          <h3 class="section-title">课程大纲</h3>
          <div class="syllabus-content">
            <div v-if="course.syllabusSections && course.syllabusSections.length > 0">
              <div class="syllabus-sections">
                <div 
                  v-for="(section, index) in course.syllabusSections" 
                  :key="index"
                  class="syllabus-section"
                >
                  <div class="section-header" @click="toggleSection(index)">
                    <h4 class="section-title">{{ section.title }}</h4>
                    <el-icon class="section-icon" :class="{ 'expanded': activeSection.includes(index.toString()) }">
                      <ArrowDown />
                    </el-icon>
                  </div>
                  <div 
                    v-show="activeSection.includes(index.toString())"
                    class="section-content"
                  >
                    <p class="section-desc">{{ section.description }}</p>
                    <div class="lessons-list">
                      <div 
                        v-for="(lesson, lessonIndex) in section.lessons" 
                        :key="lessonIndex"
                        class="lesson-item"
                      >
                        <el-icon class="lesson-icon"><Document /></el-icon>
                        <div class="lesson-info">
                          <div class="lesson-title">{{ lesson.title }}</div>
                          <div class="lesson-meta">
                            <span class="lesson-duration">{{ lesson.duration }}分钟</span>
                            <span class="lesson-type">{{ getLessonTypeLabel(lesson.type) }}</span>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
            <div v-else>
              <p class="no-syllabus">{{ course.syllabus }}</p>
            </div>
          </div>
        </div>
        
        <!-- 学员评价 -->
        <div class="course-reviews">
          <h3 class="section-title">学员评价</h3>
          <div class="reviews-content">
            <!-- 评分统计 -->
            <div class="rating-summary">
              <div class="overall-rating">
                <div class="rating-score">{{ course.rating }}</div>
                <div class="rating-label">综合评分</div>
              </div>
              <div class="rating-details">
                <div v-for="star in 5" :key="star" class="rating-item">
                  <span class="rating-star">{{ star }}星</span>
                  <el-progress 
                    :percentage="(5 - star + 1) * 20" 
                    :stroke-width="6" 
                    :show-text="false"
                  />
                  <span class="rating-percent">{{ (5 - star + 1) * 20 }}%</span>
                </div>
              </div>
            </div>
            
            <!-- 评价列表 -->
            <div class="reviews-list">
              <div 
                v-for="(review, index) in course.reviews" 
                :key="index"
                class="review-item"
              >
                <div class="review-header">
                  <img :src="review.userAvatar" alt="用户头像" class="user-avatar">
                  <div class="review-meta">
                    <div class="user-name">{{ review.userName }}</div>
                    <div class="review-time">{{ formatDate(review.createdAt) }}</div>
                  </div>
                  <el-rate v-model="review.rating" :max="5" :disabled="true" size="small" />
                </div>
                <div class="review-content">{{ review.content }}</div>
                <div class="review-images" v-if="review.images && review.images.length > 0">
                  <img 
                    v-for="(image, imgIndex) in review.images" 
                    :key="imgIndex"
                    :src="image" 
                    alt="评价图片"
                    class="review-image"
                    @click="handleImagePreview(image)"
                  >
                </div>
                <div class="review-actions">
                  <button class="action-btn" @click="handleLikeReview(index)">
                    <el-icon><Star /></el-icon>
                    <span>{{ review.likes }}</span>
                  </button>
                  <button class="action-btn" @click="handleReplyReview(review.id)">
                    <el-icon><Message /></el-icon>
                    <span>{{ review.replies }}</span>
                  </button>
                </div>
              </div>
            </div>
            
            <!-- 查看更多评价 -->
            <div class="review-more" v-if="course.reviewCount > course.reviews.length">
              <el-button type="primary" @click="loadMoreReviews">查看更多评价</el-button>
            </div>
          </div>
        </div>
        
        <!-- 相关课程推荐 -->
        <div class="related-courses">
          <h3 class="section-title">相关课程推荐</h3>
          <div class="courses-scroll">
            <div 
              v-for="relatedCourse in relatedCourses" 
              :key="relatedCourse.id"
              class="related-course-item"
              @click="handleViewRelatedCourse(relatedCourse.id)"
            >
              <img :src="relatedCourse.coverImage" alt="课程封面" class="related-course-image">
              <div class="related-course-info">
                <div class="related-course-title">{{ relatedCourse.name }}</div>
                <div class="related-course-price">¥{{ relatedCourse.price }}</div>
                <div class="related-course-institution">{{ relatedCourse.institutionName }}</div>
              </div>
            </div>
          </div>
        </div>
      </div>
      
      <!-- 右侧边栏 -->
      <div class="content-right">
        <!-- 课程价格信息 -->
        <div class="price-card">
          <div class="price-info">
            <div class="current-price">
              <span class="price-symbol">¥</span>
              <span class="price-value">{{ course.price }}</span>
              <span class="price-unit" v-if="course.priceUnit">/{{ course.priceUnit }}</span>
            </div>
            <div class="original-price" v-if="course.originalPrice">原价：¥{{ course.originalPrice }}</div>
            <div class="discount-info" v-if="course.discountRules">
              <el-tag type="primary" effect="plain">优惠信息</el-tag>
              <p>{{ course.discountRules }}</p>
            </div>
          </div>
          
          <!-- 报名信息 -->
          <div class="enrollment-info">
            <div class="info-item">
              <el-icon class="info-icon"><User /></el-icon>
              <span class="info-text">{{ course.studentCount }}人已报名</span>
            </div>
            <div class="info-item">
              <el-icon class="info-icon"><Calendar /></el-icon>
              <span class="info-text">开课时间：{{ formatDate(course.startDate) }}</span>
            </div>
            <div class="info-item">
              <el-icon class="info-icon"><Clock /></el-icon>
              <span class="info-text">上课时间：{{ course.schedule }}</span>
            </div>
            <div class="info-item">
              <el-icon class="info-icon"><Location /></el-icon>
              <span class="info-text">上课地点：{{ course.location }}</span>
            </div>
          </div>
          
          <!-- 操作按钮 -->
          <div class="action-buttons">
            <el-button 
              type="primary" 
              size="large" 
              class="primary-btn"
              @click="handleEnroll"
            >
              立即报名
            </el-button>
            <el-button 
              size="large" 
              class="secondary-btn"
              @click="handleTrialClass"
            >
              申请试听
            </el-button>
          </div>
          
          <!-- 服务保障 -->
          <div class="service-guarantee">
            <div class="guarantee-item">
                              <el-icon class="guarantee-icon"><Lock /></el-icon>
                <span class="guarantee-text">品质保证</span>
              </div>
              <div class="guarantee-item">
                <el-icon class="guarantee-icon"><Refresh /></el-icon>
                <span class="guarantee-text">可退可换</span>
              </div>
              <div class="guarantee-item">
                <el-icon class="guarantee-icon"><Service /></el-icon>
                <span class="guarantee-text">专属客服</span>
              </div>
          </div>
        </div>
        
        <!-- 机构信息 -->
        <div class="institution-card">
          <h3 class="card-title">机构信息</h3>
          <div class="institution-info">
            <img :src="course.institutionLogo" alt="机构logo" class="institution-logo">
            <div class="institution-details">
              <router-link 
                :to="{ name: 'InstitutionDetail', params: { id: course.institutionId } }"
                class="institution-name"
              >
                {{ course.institutionName }}
              </router-link>
              <div class="institution-rating">
                <el-rate v-model="course.institutionRating" :max="5" :disabled="true" show-score score-template="{{ value }}" size="small" />
              </div>
            </div>
          </div>
          <div class="institution-stats">
            <div class="stat-item">
              <div class="stat-value">{{ course.institutionCourseCount }}</div>
              <div class="stat-label">课程数</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">{{ course.institutionStudentCount }}</div>
              <div class="stat-label">学员数</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">{{ course.institutionYear }}年</div>
              <div class="stat-label">办学经验</div>
            </div>
          </div>
          <div class="institution-actions">
            <el-button 
              type="text" 
              class="action-btn"
              @click="handleViewInstitution"
            >
              查看机构详情
            </el-button>
          </div>
        </div>
        
        <!-- 联系方式 -->
        <div class="contact-card">
          <h3 class="card-title">联系方式</h3>
          <div class="contact-info">
            <div class="contact-item">
              <el-icon class="contact-icon"><Phone /></el-icon>
              <span class="contact-text">{{ course.contactPhone }}</span>
            </div>
            <div class="contact-item">
                              <el-icon class="contact-icon"><ChatDotRound /></el-icon>
              <span class="contact-text">{{ course.contactWechat }}</span>
            </div>
            <div class="contact-item">
                              <el-icon class="contact-icon"><Message /></el-icon>
              <span class="contact-text">{{ course.contactEmail }}</span>
            </div>
          </div>
          <div class="contact-actions">
            <el-button 
              type="primary" 
              size="large" 
              class="contact-btn"
              @click="handleContactUs"
            >
                              <el-icon><ChatDotRound /></el-icon>
              在线咨询
            </el-button>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 图片预览对话框 -->
    <el-dialog v-model="imagePreviewVisible" :show-close="false" @click="closeImagePreview">
      <img :src="imagePreviewUrl" alt="预览图片" class="preview-image">
    </el-dialog>
    
    <!-- 回到顶部按钮 -->
    <el-backtop :visible-height="300" :right="40" :bottom="40" />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Document, Star, Message, Lock, Refresh, Service, Phone, ChatDotRound, User, Calendar, Clock, Location, ArrowDown } from '@element-plus/icons-vue'
import { getCourseById } from '@/api/course'
import type { Course } from '@/types/api'

// 定义CourseReview类型
interface CourseReview {
  id: number
  userId: number
  userName: string
  userAvatar: string
  rating: number
  content: string
  images?: string[]
  likes: number
  replies: number
  createdAt: string
}

const router = useRouter()
const route = useRoute()
const courseId = Number(route.params.id)

// 课程数据
const course = reactive<Course>({
  id: courseId,
  name: '',
  description: '',
  coverImage: '',
  images: [],
  price: 0,
  priceUnit: '课时',
  originalPrice: 0,
  institutionId: 0,
  institutionName: '',
  institutionLogo: '',
  subject: '',
  type: 'education',
  duration: '24',
  difficulty: 'intermediate',
  teachingMethod: 'offline',
  location: '',
  startDate: '',
  endDate: '',
  schedule: '',
  totalHours: 0,
  studentCount: 0,
  maxStudents: 0,
  teacherIds: [],
  tags: [],
  rating: 0,
  reviewCount: 0,
  isHot: false,
  isRecommended: false,
  status: 'published',
  createdAt: '',
  updatedAt: '',
  syllabus: '',
  syllabusSections: [],
  materials: [],
  refundPolicy: '',
  discountRules: '',
  institutionRating: 0,
  institutionCourseCount: 0,
  institutionStudentCount: 0,
  institutionYear: 0,
  contactPhone: '',
  contactWechat: '',
  contactEmail: '',
  reviews: []
})

// 相关课程
const relatedCourses = ref<Array<{id: number, name: string, coverImage: string, price: number, institutionName: string}>>([])

// 图片预览
const imagePreviewVisible = ref(false)
const imagePreviewUrl = ref('')

// 手风琴激活的部分
const activeSection = ref<string[]>(['0'])

// 切换章节展开/收起
const toggleSection = (index: number) => {
  const sectionKey = index.toString()
  if (activeSection.value.includes(sectionKey)) {
    activeSection.value = activeSection.value.filter(key => key !== sectionKey)
  } else {
    activeSection.value.push(sectionKey)
  }
}

// 课程类型标签
const getCourseTypeLabel = (type: string): string => {
  const typeMap: Record<string, string> = {
    'hobby': '兴趣特长',
    'education': '学历提升',
    'skill': '职业技能',
    'language': '语言培训',
    'certification': '考试认证',
    'youth': '青少年教育'
  }
  return typeMap[type] || type
}

// 难度标签
const getDifficultyLabel = (difficulty: string): string => {
  const difficultyMap: Record<string, string> = {
    'beginner': '入门级',
    'intermediate': '中级',
    'advanced': '高级'
  }
  return difficultyMap[difficulty] || difficulty
}

// 授课方式标签
const getTeachingMethodLabel = (method: string): string => {
  const methodMap: Record<string, string> = {
    'offline': '面授',
    'online': '在线',
    'hybrid': '混合'
  }
  return methodMap[method] || method
}

// 课程状态类型
const getStatusType = (status: string): string => {
  const statusTypeMap: Record<string, string> = {
    'published': 'success',
    'draft': 'warning',
    'closed': 'danger',
    'coming_soon': 'info'
  }
  return statusTypeMap[status] || 'default'
}

// 课程状态标签
const getStatusLabel = (status: string): string => {
  const statusMap: Record<string, string> = {
    'published': '招生中',
    'draft': '未发布',
    'closed': '已结课',
    'coming_soon': '即将开课'
  }
  return statusMap[status] || status
}

// 课时类型标签
const getLessonTypeLabel = (type: string): string => {
  const typeMap: Record<string, string> = {
    'lecture': '理论课',
    'practice': '实践课',
    'discussion': '讨论课',
    'quiz': '测验'
  }
  return typeMap[type] || '普通课'
}

// 格式化日期
const formatDate = (dateString: string): string => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return date.toLocaleDateString('zh-CN')
}

// 加载课程详情
const loadCourseDetail = async () => {
  try {
    // 调用API获取课程详情
    const response = await getCourseById(courseId)
    
    // 如果没有获取到数据，使用模拟数据
    if (!response?.data) {
      // 填充模拟数据
      fillMockData()
    } else {
      // 合并获取到的数据
      Object.assign(course, response.data)
    }
    
    // 加载相关课程
    loadRelatedCourses()
  } catch (error) {
    console.error('加载课程详情失败:', error)
    ElMessage.error('加载课程详情失败，请稍后重试')
    
    // 加载失败时使用模拟数据
    fillMockData()
    loadRelatedCourses()
  }
}

// 填充模拟数据
const fillMockData = () => {
  const courseNames = [
    '新概念英语进阶课程',
    '初中数学强化训练',
    '高中物理竞赛辅导',
    '素描基础入门班',
    'Python编程从入门到精通',
    '钢琴演奏技巧提升',
    '雅思考试冲刺班',
    '高考语文作文专项训练',
    '商务英语口语实战',
    '国画山水技法精讲'
  ]
  
  const name = courseNames[Math.floor(Math.random() * courseNames.length)]
  const subjects = ['语文', '数学', '英语', '物理', '化学', '生物', '历史', '地理', '政治', '编程', '美术', '音乐']
  const subject = subjects[Math.floor(Math.random() * subjects.length)]
  const durations = ['24', '32', '48', '60', '72']
  const duration = durations[Math.floor(Math.random() * durations.length)]
  const totalHours = parseInt(duration) * 1.5
  const locations = ['北京市海淀区', '上海市浦东新区', '广州市天河区', '深圳市南山区', '杭州市西湖区', '成都市锦江区']
  const location = locations[Math.floor(Math.random() * locations.length)]
  const price = Math.floor(Math.random() * 9900) + 100
  const originalPrice = Math.floor(price * 1.2)
  const rating = Math.round((3.5 + Math.random() * 1.5) * 10) / 10
  const studentCount = Math.floor(Math.random() * 500) + 10
  const maxStudents = Math.floor(Math.random() * 50) + 20
  const reviewCount = Math.floor(Math.random() * 200) + 10
  const isHot = Math.random() > 0.7
  const isRecommended = Math.random() > 0.8
  const status = ['published', 'coming_soon', 'closed'][Math.floor(Math.random() * 3)]
  const institutionIds = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]
  const institutionId = institutionIds[Math.floor(Math.random() * institutionIds.length)]
  
  // 机构信息
  const institutions: Record<number, {name: string, logo: string, rating: number, courseCount: number, studentCount: number, year: number}> = {
    1: { name: '优学教育', logo: '/institution-logo-1.jpg', rating: 4.8, courseCount: 120, studentCount: 5000, year: 10 },
    2: { name: '博学教育', logo: '/institution-logo-2.jpg', rating: 4.7, courseCount: 98, studentCount: 4200, year: 8 },
    3: { name: '新东方', logo: '/institution-logo-3.jpg', rating: 4.9, courseCount: 350, studentCount: 25000, year: 25 },
    4: { name: '学而思', logo: '/institution-logo-4.jpg', rating: 4.8, courseCount: 280, studentCount: 22000, year: 20 },
    5: { name: '作业帮', logo: '/institution-logo-5.jpg', rating: 4.6, courseCount: 220, studentCount: 18000, year: 15 },
    6: { name: '猿辅导', logo: '/institution-logo-6.jpg', rating: 4.7, courseCount: 210, studentCount: 16000, year: 12 },
    7: { name: '好未来', logo: '/institution-logo-7.jpg', rating: 4.8, courseCount: 320, studentCount: 28000, year: 22 },
    8: { name: '高思教育', logo: '/institution-logo-8.jpg', rating: 4.7, courseCount: 150, studentCount: 8000, year: 14 },
    9: { name: '精锐教育', logo: '/institution-logo-9.jpg', rating: 4.6, courseCount: 180, studentCount: 12000, year: 16 },
    10: { name: '学大教育', logo: '/institution-logo-10.jpg', rating: 4.7, courseCount: 200, studentCount: 15000, year: 18 }
  }
  
  const institution = institutions[institutionId]
  
  // 课程描述
  const descriptions = [
    '本课程由资深教师团队精心打造，结合多年教学经验，采用先进的教学方法，帮助学员快速掌握知识点，提升学习能力。',
    '这是一门系统性的专业课程，涵盖理论知识和实践技能，适合有一定基础或零基础的学员学习，通过系统学习可以达到专业水平。',
    '课程内容丰富多样，注重实用性和趣味性，采用互动式教学，让学员在轻松愉快的氛围中学习知识，提高技能。',
    '本课程针对考试大纲设计，重点突出，难点解析清晰，配有大量习题和模拟考试，帮助学员顺利通过考试。',
    '课程由行业专家授课，结合实际案例分析，传授实用技能和经验，帮助学员快速适应工作需求。'
  ]
  
  const description = descriptions[Math.floor(Math.random() * descriptions.length)]
  
  // 生成开始和结束日期
  const startDate = new Date(Date.now() + Math.random() * 7 * 24 * 60 * 60 * 1000)
  const endDate = new Date(startDate.getTime() + parseInt(duration) * 7 * 24 * 60 * 60 * 1000)
  
  // 上课时间
  const schedules = [
    '每周六、周日 9:00-11:30',
    '每周一、三、五 19:00-21:30',
    '每周二、四、六 14:00-16:30',
    '每周日全天 9:00-17:00'
  ]
  
  const schedule = schedules[Math.floor(Math.random() * schedules.length)]
  
  // 课程大纲
  const syllabus = `课程大纲：\n1. 基础知识讲解\n2. 实战演练\n3. 复习巩固\n4. 模拟考试\n5. 总结提升`
  
  // 课程大纲章节
  const syllabusSections = [
    {
      title: '第1章：基础知识',
      description: '本章节主要介绍课程的基础知识，包括基本概念、原理和方法，为后续学习打下坚实基础。',
      lessons: [
        { title: '1.1 基本概念', duration: 45, type: 'lecture' },
        { title: '1.2 基本原理', duration: 60, type: 'lecture' },
        { title: '1.3 基础练习', duration: 30, type: 'practice' }
      ]
    },
    {
      title: '第2章：进阶知识',
      description: '本章节在基础上进一步深入，讲解更复杂的知识和应用，提升学员的理解和应用能力。',
      lessons: [
        { title: '2.1 进阶概念', duration: 60, type: 'lecture' },
        { title: '2.2 案例分析', duration: 45, type: 'discussion' },
        { title: '2.3 进阶练习', duration: 45, type: 'practice' },
        { title: '2.4 阶段测验', duration: 30, type: 'quiz' }
      ]
    },
    {
      title: '第3章：实战应用',
      description: '本章节将所学知识应用到实际案例中，通过实战项目提高学员的实际操作能力和解决问题的能力。',
      lessons: [
        { title: '3.1 项目介绍', duration: 30, type: 'lecture' },
        { title: '3.2 项目实施', duration: 90, type: 'practice' },
        { title: '3.3 项目评估', duration: 45, type: 'discussion' }
      ]
    },
    {
      title: '第4章：总结与提高',
      description: '本章节对课程内容进行总结，并提供一些提高技巧和方法，帮助学员巩固所学知识，进一步提升自己。',
      lessons: [
        { title: '4.1 知识总结', duration: 45, type: 'lecture' },
        { title: '4.2 学习方法', duration: 30, type: 'discussion' },
        { title: '4.3 考核与反馈', duration: 60, type: 'quiz' }
      ]
    }
  ]
  
  // 学习资料
  const materials = ['教材一本', '练习册一本', '学习资料电子版', '课程视频回放']
  
  // 退款政策
  const refundPolicy = '开课前可全额退款，开课后可退还剩余课时费用'
  
  // 优惠规则
  const discountRules = '新生报名立减100元，老学员介绍新学员各减200元'
  
  // 联系方式
  const contactPhone = '400-123-4567'
  const contactWechat = 'edutech_service'
  const contactEmail = 'service@edutech.com'
  
  // 生成评价
  const reviews: CourseReview[] = generateMockReviews(reviewCount)
  
  // 标签
  const tags = ['名师授课', '小班教学', '一对一辅导', '免费试听', '课后辅导', '随到随学', '线上课程', '线下课程']
  const courseTags: string[] = []
  const tagsCount = Math.floor(Math.random() * 4) + 2
  const shuffledTags = [...tags].sort(() => 0.5 - Math.random())
  for (let j = 0; j < tagsCount; j++) {
    courseTags.push(shuffledTags[j])
  }
  
  // 课程图片
  const images = [
    `/course-${courseId}-1.jpg`,
    `/course-${courseId}-2.jpg`,
    `/course-${courseId}-3.jpg`,
    `/course-${courseId}-4.jpg`,
    `/course-${courseId}-5.jpg`
  ]
  
  // 填充课程数据
  Object.assign(course, {
    name,
    description,
    coverImage: `/course-${courseId}.jpg`,
    images,
    price,
    priceUnit: '课时',
    originalPrice,
    institutionId,
    institutionName: institution.name,
    institutionLogo: institution.logo,
    subject,
    type: ['hobby', 'education', 'skill', 'language', 'certification', 'youth'][Math.floor(Math.random() * 6)],
    duration,
    difficulty: ['beginner', 'intermediate', 'advanced'][Math.floor(Math.random() * 3)],
    teachingMethod: ['offline', 'online', 'hybrid'][Math.floor(Math.random() * 3)],
    location,
    startDate: startDate.toISOString().split('T')[0],
    endDate: endDate.toISOString().split('T')[0],
    schedule,
    totalHours,
    studentCount,
    maxStudents,
    teacherIds: [Math.floor(Math.random() * 50) + 1],
    tags: courseTags,
    rating,
    reviewCount,
    isHot,
    isRecommended,
    status,
    createdAt: new Date(Date.now() - Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString(),
    updatedAt: new Date(Date.now() - Math.random() * 7 * 24 * 60 * 60 * 1000).toISOString(),
    syllabus,
    syllabusSections,
    materials,
    refundPolicy,
    discountRules,
    institutionRating: institution.rating,
    institutionCourseCount: institution.courseCount,
    institutionStudentCount: institution.studentCount,
    institutionYear: institution.year,
    contactPhone,
    contactWechat,
    contactEmail,
    reviews
  })
}

// 生成模拟评价
const generateMockReviews = (count: number): CourseReview[] => {
  const reviews: CourseReview[] = []
  const comments = [
    '课程内容非常丰富，老师讲解清晰，很有收获。',
    '老师很负责任，课堂氛围好，学到了很多实用的知识。',
    '课程安排合理，进度适中，适合我这种零基础的学员。',
    '老师的教学方法很独特，让我对这门课程产生了浓厚的兴趣。',
    '学习环境很好，设施齐全，服务周到。',
    '通过学习这门课程，我的能力得到了很大的提升。',
    '课程很实用，学到的知识能够直接应用到工作中。',
    '老师经验丰富，讲解深入浅出，易于理解。',
    '课程性价比高，值得推荐给其他同学。',
    '课后辅导很到位，有问题能够及时得到解决。'
  ]
  
  for (let i = 0; i < Math.min(count, 10); i++) {
    const userName = `学员${Math.floor(Math.random() * 10000)}`
    const rating = Math.round((3.5 + Math.random() * 1.5) * 10) / 10
    const content = comments[Math.floor(Math.random() * comments.length)]
    const likes = Math.floor(Math.random() * 50)
    const replies = Math.floor(Math.random() * 10)
    const hasImages = Math.random() > 0.7
    
    const review: CourseReview = {
      id: i + 1,
      courseId: courseId,
      userId: Math.floor(Math.random() * 10000),
      userName,
      userAvatar: `/user-avatar-${Math.floor(Math.random() * 10) + 1}.jpg`,
      content,
      rating,
      likes,
      replies,
      images: hasImages ? [`/review-image-${Math.floor(Math.random() * 10) + 1}.jpg`] : [],
      createdAt: new Date(Date.now() - Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString()
    }
    
    reviews.push(review)
  }
  
  return reviews
}

// 加载相关课程
const loadRelatedCourses = () => {
  const relatedCourseNames = [
    '同类课程进阶版',
    '相关领域入门课程',
    '配套实践课程',
    '专题讲座系列',
    '考前冲刺班',
    '周末特训营'
  ]
  
  const institutions = ['优学教育', '博学教育', '新东方', '学而思', '作业帮']
  
  // 生成3-5个相关课程
  const count = Math.floor(Math.random() * 3) + 3
  for (let i = 0; i < count; i++) {
    const name = relatedCourseNames[Math.floor(Math.random() * relatedCourseNames.length)]
    const institutionName = institutions[Math.floor(Math.random() * institutions.length)]
    const price = Math.floor(Math.random() * 9900) + 100
    
    relatedCourses.value.push({
      id: Math.floor(Math.random() * 1000) + 1,
      name,
      coverImage: `/related-course-${i + 1}.jpg`,
      price,
      institutionName
    })
  }
}

// 查看机构详情
const handleViewInstitution = () => {
  // 验证机构ID
  if (!course.institutionId || course.institutionId === 0) {
    ElMessage.error('机构ID无效，无法跳转')
    return
  }
  
  router.push({ name: 'InstitutionDetail', params: { id: course.institutionId } })
}

// 立即报名
const handleEnroll = () => {
  // 实际项目中需要实现报名流程
  ElMessage.success('报名成功，请等待机构确认！')
}

// 申请试听
const handleTrialClass = () => {
  // 实际项目中需要实现试听申请流程
  ElMessage.success('试听申请已提交，请等待机构联系！')
}

// 在线咨询
const handleContactUs = () => {
  // 实际项目中需要实现在线咨询功能
  ElMessage.success('正在连接客服，请稍候...')
}

// 查看相关课程
const handleViewRelatedCourse = (id: number) => {
  router.push({ name: 'CourseDetail', params: { id } })
}

// 点赞评价
const handleLikeReview = (index: number) => {
  course.reviews[index].likes++
  ElMessage.success('点赞成功！')
}

// 回复评价
const handleReplyReview = (reviewId: number) => {
  // 实际项目中需要实现回复功能
  ElMessage.success('回复功能开发中...')
}

// 加载更多评价
const loadMoreReviews = () => {
  // 实际项目中需要加载更多评价
  const moreReviews = generateMockReviews(5)
  course.reviews = [...course.reviews, ...moreReviews]
  ElMessage.success('加载更多评价成功！')
}

// 图片预览
const handleImagePreview = (imageUrl: string) => {
  imagePreviewUrl.value = imageUrl
  imagePreviewVisible.value = true
}

// 关闭图片预览
const closeImagePreview = () => {
  imagePreviewVisible.value = false
}

// 生命周期
onMounted(() => {
  loadCourseDetail()
})
</script>

<style scoped lang="scss">
.course-detail-container {
  background: #f0f2f5;
  min-height: 100vh;
  padding: 20px;
}

.page-header {
  background: linear-gradient(135deg, #1890ff 0%, #096dd9 100%);
  color: white;
  padding: 40px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.header-content h1 {
  font-size: 32px;
  font-weight: 600;
  margin: 0 0 8px 0;
}

.subtitle {
  font-size: 16px;
  opacity: 0.9;
  margin: 0;
  line-height: 1.5;
}

.el-breadcrumb {
  background: #fff;
  padding: 12px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.main-content {
  display: flex;
  gap: 20px;
}

.content-left {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.content-right {
  width: 380px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

/* 左侧内容样式 */
.course-gallery {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.carousel-image {
  width: 100%;
  height: 100%;
  object-fit: contain;
  background: #f5f5f5;
}

.course-basic-info {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.info-row {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  margin-bottom: 16px;
}

.info-row:last-child {
  margin-bottom: 0;
}

.info-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.info-label {
  font-weight: 500;
  color: #666;
  min-width: 80px;
}

.info-value {
  color: #333;
}

.course-syllabus {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.section-title {
  font-size: 20px;
  font-weight: 600;
  margin: 0 0 16px 0;
  padding-bottom: 12px;
  border-bottom: 2px solid #f0f0f0;
}

.syllabus-content {
  /* 课程大纲内容样式 */
}

.no-syllabus {
  color: #666;
  line-height: 1.6;
  white-space: pre-line;
}

.section-content {
  padding: 12px 0;
}

.section-desc {
  color: #666;
  margin-bottom: 12px;
  line-height: 1.6;
}

.lessons-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.lesson-item {
  display: flex;
  align-items: center;
  padding: 8px 12px;
  background: #f5f5f5;
  border-radius: 4px;
  transition: background-color 0.3s ease;
}

.lesson-item:hover {
  background: #e6f7ff;
}

.lesson-icon {
  margin-right: 8px;
  color: #1890ff;
}

.lesson-info {
  flex: 1;
}

.lesson-title {
  font-weight: 500;
  margin-bottom: 4px;
}

.lesson-meta {
  display: flex;
  gap: 16px;
  font-size: 12px;
  color: #666;
}

.course-reviews {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.rating-summary {
  display: flex;
  align-items: center;
  gap: 40px;
  margin-bottom: 20px;
  padding-bottom: 20px;
  border-bottom: 1px solid #f0f0f0;
}

.overall-rating {
  text-align: center;
}

.rating-score {
  font-size: 48px;
  font-weight: 600;
  color: #1890ff;
  line-height: 1;
}

.rating-label {
  font-size: 14px;
  color: #666;
  margin-top: 8px;
}

.rating-details {
  flex: 1;
}

.rating-item {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 8px;
}

.rating-star {
  min-width: 30px;
  font-size: 14px;
  color: #666;
}

.rating-percent {
  min-width: 40px;
  font-size: 14px;
  color: #666;
  text-align: right;
}

.reviews-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.review-item {
  padding: 16px 0;
  border-bottom: 1px solid #f0f0f0;
}

.review-item:last-child {
  border-bottom: none;
}

.review-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}

.user-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
}

.review-meta {
  flex: 1;
}

.user-name {
  font-weight: 500;
  margin-bottom: 4px;
}

.review-time {
  font-size: 12px;
  color: #999;
}

.review-content {
  color: #333;
  line-height: 1.6;
  margin-bottom: 12px;
}

.review-images {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
}

.review-image {
  width: 80px;
  height: 80px;
  object-fit: cover;
  border-radius: 4px;
  cursor: pointer;
  transition: transform 0.3s ease;
}

.review-image:hover {
  transform: scale(1.05);
}

.review-actions {
  display: flex;
  gap: 16px;
}

.action-btn {
  background: none;
  border: none;
  color: #666;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 4px;
  transition: color 0.3s ease;
}

.action-btn:hover {
  color: #1890ff;
}

.review-more {
  text-align: center;
  margin-top: 16px;
}

.related-courses {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.courses-scroll {
  display: flex;
  gap: 16px;
  overflow-x: auto;
  padding-bottom: 8px;
}

.courses-scroll::-webkit-scrollbar {
  height: 6px;
}

.courses-scroll::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

.courses-scroll::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
}

.courses-scroll::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}

.related-course-item {
  min-width: 200px;
  background: #f5f5f5;
  border-radius: 8px;
  overflow: hidden;
  cursor: pointer;
  transition: transform 0.3s ease;
}

.related-course-item:hover {
  transform: translateY(-4px);
}

.related-course-image {
  width: 100%;
  height: 120px;
  object-fit: cover;
}

.related-course-info {
  padding: 12px;
}

.related-course-title {
  font-weight: 500;
  margin-bottom: 8px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.related-course-price {
  color: #f56c6c;
  font-weight: 600;
  margin-bottom: 4px;
}

.related-course-institution {
  font-size: 12px;
  color: #999;
}

/* 右侧边栏样式 */
.price-card {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  position: sticky;
  top: 20px;
}

.price-info {
  margin-bottom: 20px;
  padding-bottom: 20px;
  border-bottom: 1px solid #f0f0f0;
}

.current-price {
  display: flex;
  align-items: baseline;
  margin-bottom: 8px;
}

.price-symbol {
  font-size: 18px;
  color: #f56c6c;
}

.price-value {
  font-size: 36px;
  font-weight: 600;
  color: #f56c6c;
}

.price-unit {
  font-size: 14px;
  color: #f56c6c;
  margin-left: 4px;
}

.original-price {
  font-size: 14px;
  color: #999;
  text-decoration: line-through;
  margin-bottom: 12px;
}

.discount-info p {
  margin: 8px 0 0 0;
  color: #666;
  font-size: 14px;
}

.enrollment-info {
  margin-bottom: 20px;
}

.enrollment-info .info-item {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
  font-size: 14px;
}

.info-icon {
  color: #1890ff;
}

.info-text {
  color: #666;
}

.action-buttons {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 20px;
}

.primary-btn {
  width: 100%;
  padding: 12px;
  font-size: 16px;
  font-weight: 600;
}

.secondary-btn {
  width: 100%;
  padding: 12px;
  font-size: 16px;
}

.service-guarantee {
  display: flex;
  justify-content: space-around;
  padding-top: 20px;
  border-top: 1px solid #f0f0f0;
}

.guarantee-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}

.guarantee-icon {
  color: #1890ff;
}

.guarantee-text {
  font-size: 12px;
  color: #666;
}

.institution-card {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.card-title {
  font-size: 18px;
  font-weight: 600;
  margin: 0 0 16px 0;
  padding-bottom: 12px;
  border-bottom: 2px solid #f0f0f0;
}

.institution-info {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

.institution-logo {
  width: 60px;
  height: 60px;
  border-radius: 50%;
}

.institution-name {
  font-size: 16px;
  font-weight: 500;
  color: #333;
  margin-bottom: 4px;
  text-decoration: none;
  transition: color 0.3s ease;
}

.institution-name:hover {
  color: #1890ff;
}

.institution-rating {
  display: flex;
  align-items: center;
}

.institution-stats {
  display: flex;
  justify-content: space-around;
  margin-bottom: 16px;
  padding: 16px 0;
  background: #f5f5f5;
  border-radius: 4px;
}

.stat-item {
  text-align: center;
}

.stat-value {
  font-size: 20px;
  font-weight: 600;
  color: #1890ff;
  margin-bottom: 4px;
}

.stat-label {
  font-size: 12px;
  color: #666;
}

.institution-actions {
  text-align: center;
}

.contact-card {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.contact-info {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 16px;
}

.contact-item {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
}

.contact-icon {
  color: #1890ff;
}

.contact-text {
  color: #666;
}

.contact-actions {
  text-align: center;
}

.contact-btn {
  width: 100%;
  padding: 12px;
  font-size: 16px;
}

/* 图片预览 */
.preview-image {
  max-width: 100%;
  max-height: 80vh;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .content-right {
    width: 320px;
  }
}

@media (max-width: 992px) {
  .main-content {
    flex-direction: column;
  }
  
  .content-right {
    width: 100%;
  }
  
  .price-card {
    position: relative;
  }
  
  .rating-summary {
    flex-direction: column;
    gap: 20px;
  }
  
  .rating-details {
    width: 100%;
  }
}

@media (max-width: 768px) {
  .course-detail-container {
    padding: 10px;
  }
  
  .page-header {
    padding: 30px 16px;
  }
  
  .header-content h1 {
    font-size: 24px;
  }
  
  .subtitle {
    font-size: 14px;
  }
  
  .el-breadcrumb {
    padding: 12px 16px;
    overflow-x: auto;
    white-space: nowrap;
  }
  
  .course-gallery,
  .course-basic-info,
  .course-syllabus,
  .course-reviews,
  .related-courses,
  .price-card,
  .institution-card,
  .contact-card {
    padding: 16px;
  }
  
  .info-row {
    flex-direction: column;
    gap: 12px;
  }
  
  .info-item {
    width: 100%;
  }
  
  .section-title {
    font-size: 18px;
  }
  
  .card-title {
    font-size: 16px;
  }
  
  .courses-scroll {
    gap: 12px;
  }
  
  .related-course-item {
    min-width: 160px;
  }
  
  .primary-btn,
  .secondary-btn,
  .contact-btn {
    padding: 10px;
    font-size: 14px;
  }
  
  .service-guarantee {
    flex-direction: column;
    gap: 8px;
  }
  
  .institution-stats {
    flex-direction: column;
    gap: 8px;
  }
  
  .stat-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 8px 16px;
    background: #fff;
    border-radius: 4px;
  }
}
</style>