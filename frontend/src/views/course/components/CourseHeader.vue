<template>
  <div class="course-header">
    <div class="course-cover">
      <img :src="course.image" alt="课程封面" class="cover-image">
    </div>
    <div class="course-basic-info">
      <span class="course-category">{{ course.category }}</span>
      <h1 class="course-title">{{ course.title }}</h1>
      <div class="course-teacher">
        <img :src="course.teacherAvatar" alt="教师头像" class="teacher-avatar">
        <div class="teacher-info">
          <div class="teacher-name">{{ course.teacherName }}</div>
          <div class="teacher-title">{{ course.teacherTitle }}</div>
          <div class="teacher-education">{{ course.teacherEducation }}</div>
          <div class="teacher-experience">{{ course.teacherExperience }}</div>
        </div>
      </div>
      <div class="teacher-introduction">
        <h3>教师介绍</h3>
        <p>{{ course.teacherIntroduction }}</p>
      </div>
      <div class="course-rating">
        <el-rate :model-value="course.rating" disabled></el-rate>
        <span class="review-count">{{ course.reviewCount }} 条评价</span>
        <span class="student-count">{{ course.studentCount }} 人已报名</span>
      </div>
      <div class="course-price">
        ¥{{ course.price }}
        <span class="original-price" v-if="course.originalPrice">¥{{ course.originalPrice }}</span>
      </div>
      <div class="course-actions">
        <!-- 报名按钮 -->
        <template v-if="!enrollment.enrolled">
          <el-button type="primary" size="large" @click="handleEnroll">立即报名</el-button>
        </template>
        <template v-else>
          <el-button type="success" size="large" disabled>已报名</el-button>
        </template>

        <!-- 支付按钮 -->
        <template v-if="enrollment.enrolled && enrollment.orderId">
          <el-button 
            :type="paymentStatus === 'paid' ? 'success' : 'primary'" 
            size="large"
            @click="handlePayment" 
            :loading="paymentStatus === 'pending'" 
            :disabled="paymentStatus === 'paid'">
            {{ paymentStatus === 'paid' ? '已支付' : '支付订单' }}
          </el-button>
        </template>

        <!-- 加入/进入课程按钮 -->
        <template v-if="enrollment.enrolled">
          <el-button 
            :type="joinButtonType || 'success'" 
            size="large" 
            @click="handleJoinButtonClick">
            {{ joinButtonText || '加入学习' }}
          </el-button>
        </template>

        <!-- 收藏按钮 -->
        <el-button size="large" @click="handleFavorite" :type="isFavorite ? 'warning' : 'default'">
          <el-icon>
            <Star v-if="isFavorite" />
            <StarFilled v-else />
          </el-icon>
          {{ isFavorite ? '已收藏' : '收藏' }}
          <span v-if="favoriteCount > 0" class="favorite-count">({{ favoriteCount }})</span>
        </el-button>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { defineProps, defineEmits, ref, computed } from 'vue'
import { ElButton, ElMessage, ElRate } from 'element-plus'
import { Star, StarFilled } from '@element-plus/icons-vue'

// 定义课程和报名类型
export interface ExtendedCourse {
  id: number
  title: string
  description: string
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
      font-size: 1.1rem;
      font-weight: 600;
      color: #303133;
      margin-bottom: 5px;
    }

    .teacher-title {
      font-size: 0.9rem;
      color: #409eff;
      margin-bottom: 5px;
    }

    .teacher-education,
    .teacher-experience {
      font-size: 0.85rem;
      color: #606266;
      margin-bottom: 3px;
      display: flex;
      align-items: center;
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
  
  .favorite-count {
    margin-left: 5px;
    font-size: 0.9em;
    color: #909399;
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