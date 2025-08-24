<template>
  <div class="course-header">
    <div class="course-cover">
      <img :src="course.image" alt="课程封面" class="cover-image">
      <div class="course-badge" v-if="course.discount">
        <span class="discount-text">{{ course.discount }}折</span>
      </div>
    </div>
    <div class="course-basic-info">
      <div class="course-meta">
        <span class="course-category">{{ getCategoryName(course.category) }}</span>
        <span class="course-level" v-if="course.level">{{ course.level }}</span>
        <span class="course-duration" v-if="course.duration">
          <el-icon><Clock /></el-icon>
          {{ formatDuration(course.duration) }}
        </span>
      </div>
      
      <h1 class="course-title">{{ course.title }}</h1>
      
      <div class="course-stats">
        <div class="stat-item">
          <el-rate :model-value="course.rating" disabled show-score></el-rate>
          <span class="stat-text">{{ course.rating }}分</span>
        </div>
        <div class="stat-item">
          <el-icon><ChatDotRound /></el-icon>
          <span class="stat-text">{{ course.reviewCount }} 条评价</span>
        </div>
        <div class="stat-item">
          <el-icon><User /></el-icon>
          <span class="stat-text">{{ course.studentCount }} 人已报名</span>
        </div>
        <div class="stat-item" v-if="course.viewCount">
          <el-icon><View /></el-icon>
          <span class="stat-text">{{ course.viewCount }} 次浏览</span>
        </div>
      </div>

      <div class="course-teacher">
        <img :src="course.teacherAvatar" alt="教师头像" class="teacher-avatar">
        <div class="teacher-info">
          <div class="teacher-name">{{ course.teacherName }}</div>
          <div class="teacher-title">{{ course.teacherTitle }}</div>
          <div class="teacher-education" v-if="course.teacherEducation">
            <el-icon><School /></el-icon>
            {{ course.teacherEducation }}
          </div>
          <div class="teacher-experience" v-if="course.teacherExperience">
            <el-icon><Medal /></el-icon>
            {{ course.teacherExperience }}
          </div>
          <div class="teacher-subjects" v-if="course.teacherSubjects && course.teacherSubjects.length > 0">
            <el-icon><Collection /></el-icon>
            <span>擅长：{{ course.teacherSubjects.join('、') }}</span>
          </div>
        </div>
      </div>

      <div class="teacher-introduction" v-if="course.teacherIntroduction">
        <h3>教师介绍</h3>
        <p>{{ course.teacherIntroduction }}</p>
      </div>

      <div class="course-features" v-if="course.features && course.features.length > 0">
        <h3>课程特色</h3>
        <div class="features-list">
          <div class="feature-item" v-for="feature in course.features" :key="feature">
            <el-icon><Check /></el-icon>
            <span>{{ feature }}</span>
          </div>
        </div>
      </div>

      <div class="course-price-section">
        <div class="price-info">
          <div class="current-price">
            <span class="price-label">课程价格</span>
            <span class="price-value">¥{{ course.price }}</span>
          </div>
          <div class="original-price" v-if="course.originalPrice && course.originalPrice > course.price">
            <span class="price-label">原价</span>
            <span class="price-value">¥{{ course.originalPrice }}</span>
          </div>
          <div class="price-savings" v-if="course.originalPrice && course.originalPrice > course.price">
            <span class="savings-text">省¥{{ course.originalPrice - course.price }}</span>
          </div>
        </div>
        
        <div class="course-actions">
          <!-- 报名按钮 -->
          <template v-if="!enrollment.enrolled">
            <el-button type="primary" size="large" @click="handleEnroll" class="enroll-btn">
              <el-icon><Plus /></el-icon>
              立即报名
            </el-button>
          </template>
          <template v-else>
            <el-button type="success" size="large" disabled class="enroll-btn">
              <el-icon><Check /></el-icon>
              已报名
            </el-button>
          </template>

          <!-- 支付按钮 -->
          <template v-if="enrollment.enrolled && enrollment.orderId">
            <el-button 
              :type="paymentStatus === 'paid' ? 'success' : 'primary'" 
              size="large"
              @click="handlePayment" 
              :loading="paymentStatus === 'pending'" 
              :disabled="paymentStatus === 'paid'"
              class="payment-btn">
              <el-icon v-if="paymentStatus === 'paid'"><Check /></el-icon>
              <el-icon v-else-if="paymentStatus === 'pending'"><Loading /></el-icon>
              <el-icon v-else><Money /></el-icon>
              {{ paymentStatus === 'paid' ? '已支付' : '支付订单' }}
            </el-button>
          </template>

          <!-- 加入/进入课程按钮 -->
          <template v-if="enrollment.enrolled">
            <el-button 
              :type="joinButtonType || 'success'" 
              size="large" 
              @click="handleJoinButtonClick"
              class="join-btn">
              <el-icon><Right /></el-icon>
              {{ joinButtonText || '加入学习' }}
            </el-button>
          </template>

          <!-- 收藏按钮 -->
          <el-button size="large" @click="handleFavorite" :type="isFavorite ? 'warning' : 'default'" class="favorite-btn">
            <el-icon>
              <Star v-if="isFavorite" />
              <StarFilled v-else />
            </el-icon>
            {{ isFavorite ? '已收藏' : '收藏' }}
            <span v-if="favoriteCount > 0" class="favorite-count">({{ favoriteCount }})</span>
          </el-button>

          <!-- 分享按钮 -->
          <el-button size="large" @click="handleShare" class="share-btn">
            <el-icon><Share /></el-icon>
            分享
          </el-button>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { defineProps, defineEmits, ref, computed } from 'vue'
import { ElButton, ElMessage, ElRate } from 'element-plus'
import { Star, StarFilled } from '@element-plus/icons-vue'
import { Clock, ChatDotRound, User, View, School, Medal, Collection, Check, Loading, Money, Plus, Right, Share } from '@element-plus/icons-vue'

// 定义课程和报名类型
export interface ExtendedCourse {
  id: number
  title: string
  description: string
  detail?: string // 富文本内容
  image: string
  price: number
  originalPrice?: number
  discount?: number
  studentCount: number
  rating: number
  reviewCount: number
  category?: string
  teacherName?: string
  teacherTitle?: string
  teacherEducation?: string
  teacherExperience?: string
  teacherIntroduction?: string
  teacherAvatar?: string
  level?: string
  duration?: number
  viewCount?: number
  features?: string[]
  teacherSubjects?: string[]
  [key: string]: any
}

export interface ExtendedEnrollment {
  id?: number
  enrolled: boolean
  order?: {
    id?: number
    status?: string
    [key: string]: any
  }
  [key: string]: any
}

// 收藏状态接口
export interface FavoriteStatus {
  isFavorite: boolean
  favoriteCount: number
}

const props = defineProps<{
  course: ExtendedCourse
  enrollment: ExtendedEnrollment
  paymentStatus?: string
  joinStatus?: string
  favoriteStatus?: FavoriteStatus
  joinButtonText?: string
  joinButtonType?: 'primary' | 'success' | 'warning' | 'info' | 'danger' | 'default'
}>()

const emits = defineEmits<{
  (e: 'enroll-course'): void
  (e: 'handle-payment'): void
  (e: 'enroll-course-join'): void
  (e: 'add-to-favorite'): void
  (e: 'remove-from-favorite'): void
  (e: 'toggle-favorite'): void
  (e: 'join-button-click'): void
  (e: 'handle-share'): void
}>()

// 使用props中的收藏状态，而不是本地状态
const isFavorite = computed(() => props.favoriteStatus?.isFavorite || false)
const favoriteCount = computed(() => props.favoriteStatus?.favoriteCount || 0)

const handleEnroll = () => {
  if (props.enrollment.enrolled) {
    ElMessage.info('您已报名此课程')
    return
  }
  emits('enroll-course')
}

const handlePayment = () => {
  emits('handle-payment')
}

const handleJoin = () => {
  emits('enroll-course-join')
}

const handleJoinButtonClick = () => {
  emits('join-button-click')
}

const handleFavorite = () => {
  if (isFavorite.value) {
    emits('remove-from-favorite')
  } else {
    emits('add-to-favorite')
  }
}

const handleShare = () => {
  emits('handle-share')
}

// 辅助函数
const getCategoryName = (categoryCode: string | undefined) => {
  switch (categoryCode) {
    case 'IT':
      return 'IT技术'
    case 'Business':
      return '商业管理'
    case 'Design':
      return '设计创意'
    case 'Language':
      return '语言学习'
    case 'Science':
      return '科学探索'
    case 'Health':
      return '健康生活'
    case 'Music':
      return '音乐艺术'
    case 'Sports':
      return '体育健身'
    case 'Other':
      return '其他'
    default:
      return categoryCode || '未知'
  }
}

const formatDuration = (duration: number | undefined) => {
  if (duration === undefined) return ''
  const hours = Math.floor(duration / 60)
  const minutes = duration % 60
  if (hours === 0) {
    return `${minutes}分钟`
  } else {
    return `${hours}小时${minutes}分钟`
  }
}
</script>

<style lang="scss" scoped>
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
  position: relative;

  .cover-image {
    width: 100%;
    height: auto;
    border-radius: 8px;
  }

  .course-badge {
    position: absolute;
    top: 10px;
    right: 10px;
    background-color: #f56c6c;
    color: white;
    padding: 4px 8px;
    border-radius: 4px;
    font-size: 0.7rem;
    font-weight: bold;
    display: flex;
    align-items: center;
    gap: 4px;

    .discount-text {
      font-size: 0.8rem;
    }
  }
}

.course-basic-info {
  flex: 1;
  min-width: 300px;
}

.course-meta {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 10px;
  color: #606266;
  font-size: 0.9rem;

  .course-category {
    background-color: #e1f3d8;
    color: #67c23a;
    padding: 2px 8px;
    border-radius: 4px;
  }

  .course-level {
    background-color: #e1f3d8;
    color: #67c23a;
    padding: 2px 8px;
    border-radius: 4px;
  }

  .course-duration {
    background-color: #e1f3d8;
    color: #67c23a;
    padding: 2px 8px;
    border-radius: 4px;
    display: flex;
    align-items: center;
    gap: 4px;
  }
}

.course-title {
  font-size: 1.8rem;
  font-weight: 700;
  color: #303133;
  margin-bottom: 15px;
}

.course-stats {
  display: flex;
  align-items: center;
  gap: 20px;
  margin-bottom: 15px;

  .stat-item {
    display: flex;
    align-items: center;
    gap: 5px;

    .stat-text {
      font-size: 0.9rem;
      color: #909399;
    }
  }
}

.course-teacher {
  display: flex;
  align-items: flex-start;
  margin-bottom: 15px;
  padding-bottom: 15px;
  border-bottom: 1px solid #f0f0f0;

  .teacher-avatar {
    width: 260px;
    height: 260px;
    border-radius: 50%;
    margin-right: 15px;
    margin-top: 5px;
  }

  .teacher-info {
    flex: 1;

    .teacher-name {
      font-size: 1.2rem;
      font-weight: 600;
      color: #303133;
      margin-bottom: 5px;
    }

    .teacher-title {
      font-size: 1rem;
      color: #409eff;
      margin-bottom: 5px;
    }

    .teacher-education,
    .teacher-experience,
    .teacher-subjects {
      font-size: 0.9rem;
      color: #606266;
      margin-bottom: 3px;
      display: flex;
      align-items: center;
      gap: 4px;
    }
  }
}

.teacher-introduction {
  background-color: #f9f9f9;
  padding: 15px;
  border-radius: 8px;
  margin-bottom: 20px;

  h3 {
    font-size: 1rem;
    font-weight: 600;
    color: #303133;
    margin-bottom: 10px;
  }

  p {
    font-size: 0.9rem;
    color: #606266;
    line-height: 1.6;
  }
}

.course-features {
  background-color: #f9f9f9;
  padding: 15px;
  border-radius: 8px;
  margin-bottom: 20px;

  h3 {
    font-size: 1rem;
    font-weight: 600;
    color: #303133;
    margin-bottom: 10px;
  }

  .features-list {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;

    .feature-item {
      display: flex;
      align-items: center;
      gap: 5px;
      font-size: 0.9rem;
      color: #606266;
    }
  }
}

.course-price-section {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  margin-bottom: 20px;
  padding-bottom: 15px;
  border-bottom: 1px solid #f0f0f0;

  .price-info {
    display: flex;
    align-items: baseline;
    gap: 15px;

    .price-label {
      font-size: 0.9rem;
      color: #909399;
    }

    .price-value {
      font-size: 1.8rem;
      font-weight: 600;
      color: #f56c6c;
    }

    .original-price {
      font-size: 1rem;
      color: #909399;
      text-decoration: line-through;
    }

    .price-savings {
      font-size: 0.9rem;
      color: #f56c6c;
      font-weight: bold;
    }
  }
}

.course-actions {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  
  .favorite-count {
    margin-left: 5px;
    font-size: 0.9em;
    color: #909399;
  }

  .enroll-btn,
  .payment-btn,
  .join-btn,
  .favorite-btn,
  .share-btn {
    display: flex;
    align-items: center;
    gap: 5px;
  }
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