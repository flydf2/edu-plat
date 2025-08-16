<template>
  <div class="course-detail-page">
    <div class="container">
      <div class="back-button">
        <el-button @click="goBack" plain><el-icon><ArrowLeft /></el-icon> 返回列表</el-button>
      </div>

      <!-- 课程头部组件 -->
      <CourseHeader
        :course="course"
        :enrollment="enrollment"
        :payment-status="paymentStatus"
        :join-status="join"
        @enroll-course="enrollCourse"
        @handle-payment="handlePayment"
        @enroll-course-join="enrollCourseJoin"
        @add-to-favorite="addToFavorite"
      />

      <!-- 课程内容导航 -->
      <div class="course-tabs">
        <el-tabs v-model="activeTab" type="border-card">
          <el-tab-pane label="课程介绍" name="introduction"></el-tab-pane>
          <el-tab-pane label="课程大纲" name="syllabus"></el-tab-pane>
          <el-tab-pane label="教师信息" name="teacher"></el-tab-pane>
          <el-tab-pane label="学员评价" name="reviews"></el-tab-pane>
        </el-tabs>
      </div>

      <!-- 课程内容区域 -->
      <div class="course-content">
        <!-- 课程介绍 -->
        <div v-if="activeTab === 'introduction'" class="introduction-content">
          <div class="course-description">
            <h3>课程简介</h3>
            <div v-html="course.description"></div>
          </div>

          <div class="course-benefits">
            <h3>学习收获</h3>
            <ul>
              <li v-for="benefit in course.learningBenefits" :key="benefit.id">{{ benefit }}</li>
            </ul>
          </div>

          <div class="course-target">
            <h3>适合人群</h3>
            <ul>
              <li v-for="target in course.targetAudience" :key="target.id">{{ target }}</li>
            </ul>
          </div>

          <div class="course-materials">
            <h3>课程资料</h3>
            <div v-if="course.materials.length === 0" class="empty-state">
              <el-empty description="暂无课程资料" />
            </div>
            <div v-else class="materials-list">
              <div v-for="material in course.materials" :key="material.id" class="material-item">
                <FileText size="18" class="file-icon" />
                <div class="material-info">
                  <h4>{{ material.name }}</h4>
                  <p>{{ formatFileSize(material.size) }} · {{ formatDate(material.updatedAt) }}</p>
                </div>
                <el-button type="primary" size="small" @click="downloadMaterial(material.id)">下载</el-button>
              </div>
            </div>
          </div>
        </div>

        <!-- 课程大纲 -->
        <div v-if="activeTab === 'syllabus'" class="syllabus-content">
          <div class="total-duration">
            <span>共 {{ course.totalDuration }} 小时 · {{ course.chapterCount }} 章节 · {{ course.lectureCount }} 课时</span>
          </div>

          <div class="chapters-list">
            <div v-for="chapter in course.chapters" :key="chapter.id" class="chapter-item">
              <div class="chapter-header" @click="toggleChapter(chapter.id)">
                <div class="chapter-title">
                  <span class="chapter-index">{{ chapter.index }}.</span>
                  <h3>{{ chapter.title }}</h3>
                </div>
                <div class="chapter-duration">
                  <Clock size="16" /> {{ chapter.duration }} 小时
                  <ChevronDown :class="{ 'rotate-180': expandedChapters.includes(chapter.id) }" size="18" />
                </div>
              </div>

              <div class="lectures-list" v-if="expandedChapters.includes(chapter.id)">
                <div v-for="lecture in chapter.lectures" :key="lecture.id" class="lecture-item" @click="playLecture(lecture.id)">
                  <div class="lecture-type-icon">
                    <PlayCircle size="20" v-if="lecture.type === 'video'" />
                    <FileText size="20" v-else-if="lecture.type === 'document'" />
                    <Quiz size="20" v-else-if="lecture.type === 'quiz'" />
                  </div>
                  <div class="lecture-info">
                    <h4>{{ lecture.title }}</h4>
                    <p>{{ lecture.duration }} 分钟 · {{ formatLectureType(lecture.type) }}</p>
                  </div>
                  <div class="lecture-access">
                    <span v-if="lecture.isFree">免费</span>
                    <span v-else-if="isPurchased">已购买</span>
                    <span v-else>会员</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 教师信息 -->
        <div v-if="activeTab === 'teacher'" class="teacher-content">
          <div class="teacher-profile" @click="viewTeacherProfile">
            <img :src="course.teacherAvatar || 'https://picsum.photos/200/200'" alt="教师头像" class="teacher-avatar-lg">
            <div class="teacher-details">
              <h3>{{ course.teacherName }}</h3>
              <p>{{ course.teacherTitle }}</p>
              <div class="teacher-rating">
                <el-rate v-model="course.teacherRating" disabled :max="5" show-score score-template="{{ course.teacherRating }}" />
                <span class="teacher-courses">({{ course.teacherCourseCount }} 门课程)</span>
              </div>
            </div>
          </div>

          <div class="teacher-introduction">
            <h3>教师介绍</h3>
            <p>{{ course.teacherIntroduction }}</p>
          </div>

          <div class="teacher-experience">
            <h3>教学经历</h3>
            <div v-for="exp in course.teacherExperiences" :key="exp.id" class="experience-item">
              <div class="experience-time">{{ exp.startDate }} - {{ exp.endDate || '至今' }}</div>
              <div class="experience-details">
                <h4>{{ exp.title }}</h4>
                <p>{{ exp.organization }}</p>
                <p>{{ exp.description }}</p>
              </div>
            </div>
          </div>
        </div>

        <!-- 学员评价 -->
        <div v-if="activeTab === 'reviews'" class="reviews-content">
          <div class="reviews-summary">
            <div class="overall-rating">
              <span class="rating-value">{{ course.rating }}</span>
              <div class="rating-stars">
                <el-rate v-model="course.rating" disabled :max="5" :show-score="false" />
              </div>
              <span class="rating-count">{{ course.reviewCount }} 条评价</span>
            </div>

            <div class="rating-distribution">
              <div v-for="star in [5, 4, 3, 2, 1]" :key="star" class="star-distribution">
                <span class="star-count">{{ star }}星</span>
                <div class="star-progress">
                  <el-progress :percentage="getStarPercentage(star)" :show-text="false" />
                </div>
                <span class="star-percentage">{{ getStarPercentage(star) }}%</span>
              </div>
            </div>
          </div>

          <div class="reviews-filter">
            <el-radio-group v-model="reviewFilter" size="small">
              <el-radio label="all">全部评价</el-radio>
              <el-radio label="5">5星</el-radio>
              <el-radio label="4">4星</el-radio>
              <el-radio label="3">3星</el-radio>
              <el-radio label="2">2星</el-radio>
              <el-radio label="1">1星</el-radio>
            </el-radio-group>
          </div>

          <div class="reviews-list">
            <div v-if="course.reviews.length === 0" class="empty-state">
              <el-empty description="暂无评价" />
            </div>
            <div v-else>
              <div v-for="review in course.reviews" :key="review.id" class="review-item">
                <div class="reviewer-info">
                  <img :src="review.userAvatar || 'https://picsum.photos/200/200?random=' + review.id" alt="用户头像" class="reviewer-avatar">
                  <div class="reviewer-details">
                    <h4>{{ review.userName }}</h4>
                    <div class="review-rating-time">
                      <el-rate v-model="review.rating" disabled :max="5" :show-score="false" />
                      <span class="review-time">{{ formatDate(review.createdAt) }}</span>
                    </div>
                  </div>
                </div>
                <div class="review-content">
                  <p>{{ review.content }}</p>
                </div>
              </div>

              <div class="pagination-container">
                <el-pagination
                  v-model:current-page="reviewPagination.currentPage"
                  v-model:page-size="reviewPagination.pageSize"
                  layout="total, prev, pager, next, sizes"
                  :page-sizes="[5, 10, 20]"
                  :total="course.reviewCount"
                  @size-change="handleReviewSizeChange"
                  @current-change="handleReviewCurrentChange"
                />
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>

  <!-- 支付对话框组件 -->
  <PaymentDialog
    :visible="showPaymentDialog"
    @update:model-value="(value) => showPaymentDialog = value"
    :order-id="orderId!"
    :course-price="course.price"
    :PaymentChannels="paymentChannels"
    :selected-channel="selectedPaymentChannel"
    :qr-code-url="qrCodeUrl"
    :is-countdown-visible="isCountdownVisible"
    :offline-payment-countdown="offlinePaymentCountdown"
    @select-channel="handlePaymentChannelSelect"
    @confirm-offline-payment="handleOfflinePaymentConfirm"
    @close="handlePaymentCancel"
  />
  <!-- 视频播放器组件 -->
  <div v-if="isVideoPlayerVisible" class="video-player-overlay">
    <div class="video-player-container">
      <div class="video-player-header">
        <h3>{{ currentLecture?.title }}</h3>
        <button class="close-button" @click="isVideoPlayerVisible = false">关闭</button>
      </div>
      <div class="video-player-content">
        <video
          :src="currentLecture?.videoUrl"
          controls
          class="video-element"
          :poster="course.image"
        ></video>
        <div class="video-description">
          <p>{{ currentLecture?.description }}</p>
        </div>
      </div>
    </div>
  </div>

  <!-- 样式 -->
  <style scoped>
  .course-detail-page {
    padding: 20px 0;
    background-color: #f5f7fa;
  }

  .container {
    max-width: 1200px;
    margin: 0 auto;
    padding: 0 20px;
  }

  .back-button {
    margin-bottom: 20px;
  }

  .course-tabs {
    margin: 20px 0;
  }

  .course-content {
    background-color: #fff;
    border-radius: 8px;
    box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.08);
    padding: 20px;
    margin-bottom: 30px;
  }

  .introduction-content h3,
  .syllabus-content h3,
  .teacher-content h3,
  .reviews-content h3 {
    color: #333;
    font-size: 18px;
    margin-bottom: 15px;
    padding-bottom: 10px;
    border-bottom: 1px solid #eee;
  }

  .course-description,
  .course-benefits,
  .course-target,
  .course-materials {
    margin-bottom: 25px;
  }

  .course-benefits ul,
  .course-target ul {
    padding-left: 20px;
  }

  .course-benefits li,
  .course-target li {
    margin-bottom: 8px;
    list-style-type: disc;
  }

  .materials-list {
    margin-top: 15px;
  }

  .material-item {
    display: flex;
    align-items: center;
    padding: 12px 0;
    border-bottom: 1px dashed #f0f0f0;
  }

  .file-icon {
    margin-right: 12px;
    color: #4096ff;
  }

  .material-info {
    flex: 1;
  }

  .material-info h4 {
    font-size: 14px;
    margin-bottom: 5px;
  }

  .material-info p {
    font-size: 12px;
    color: #999;
  }

  .total-duration {
    margin-bottom: 20px;
    padding: 10px;
    background-color: #f9f9f9;
    border-radius: 4px;
  }

  .chapters-list {
    margin-top: 15px;
  }

  .chapter-item {
    margin-bottom: 10px;
    border: 1px solid #f0f0f0;
    border-radius: 4px;
    overflow: hidden;
  }

  .chapter-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 15px;
    background-color: #f9f9f9;
    cursor: pointer;
  }

  .chapter-title {
    display: flex;
    align-items: center;
  }

  .chapter-index {
    margin-right: 10px;
    font-weight: bold;
    color: #4096ff;
  }

  .chapter-title h3 {
    margin: 0;
    font-size: 16px;
    border: none;
  }

  .chapter-duration {
    display: flex;
    align-items: center;
    color: #666;
    font-size: 14px;
  }

  .chapter-duration .el-icon {
    margin-right: 5px;
  }

  .rotate-180 {
    transform: rotate(180deg);
    transition: transform 0.3s;
  }

  .lectures-list {
    padding: 10px 15px;
    background-color: #fff;
  }

  .lecture-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 0;
    border-bottom: 1px dashed #f0f0f0;
    cursor: pointer;
  }

  .lecture-type-icon {
    margin-right: 12px;
    color: #4096ff;
  }

  .lecture-info {
    flex: 1;
  }

  .lecture-info h4 {
    font-size: 14px;
    margin-bottom: 5px;
  }

  .lecture-info p {
    font-size: 12px;
    color: #999;
  }

  .lecture-access {
    padding: 4px 8px;
    background-color: #f0f9eb;
    color: #67c23a;
    border-radius: 4px;
    font-size: 12px;
  }

  .teacher-profile {
    display: flex;
    align-items: center;
    padding: 15px 0;
    border-bottom: 1px solid #eee;
    cursor: pointer;
  }

  .teacher-avatar-lg {
    width: 80px;
    height: 80px;
    border-radius: 50%;
    margin-right: 15px;
    object-fit: cover;
  }

  .teacher-details {
    flex: 1;
  }

  .teacher-details h3 {
    margin: 0 0 5px 0;
    border: none;
  }

  .teacher-rating {
    display: flex;
    align-items: center;
    margin-top: 10px;
  }

  .teacher-courses {
    margin-left: 10px;
    color: #999;
    font-size: 14px;
  }

  .teacher-introduction,
  .teacher-experience {
    margin-top: 20px;
  }

  .experience-item {
    margin-bottom: 15px;
    padding-bottom: 15px;
    border-bottom: 1px dashed #f0f0f0;
  }

  .experience-time {
    font-size: 14px;
    color: #666;
    margin-bottom: 5px;
  }

  .experience-details h4 {
    margin: 5px 0;
    font-size: 14px;
  }

  .experience-details p {
    margin: 5px 0;
    color: #666;
  }

  .reviews-summary {
    display: flex;
    flex-wrap: wrap;
    margin-bottom: 20px;
    padding: 15px;
    background-color: #f9f9f9;
    border-radius: 4px;
  }

  .overall-rating {
    flex: 0 0 150px;
    text-align: center;
  }

  .rating-value {
    font-size: 36px;
    font-weight: bold;
    color: #ff7d00;
  }

  .rating-stars {
    margin: 10px 0;
  }

  .rating-count {
    font-size: 14px;
    color: #666;
  }

  .rating-distribution {
    flex: 1;
    min-width: 200px;
    margin-left: 20px;
  }

  .star-distribution {
    display: flex;
    align-items: center;
    margin-bottom: 8px;
  }

  .star-count {
    flex: 0 0 40px;
  }

  .star-progress {
    flex: 1;
    margin: 0 10px;
  }

  .reviews-filter {
    margin-bottom: 15px;
  }

  .review-item {
    padding: 15px 0;
    border-bottom: 1px dashed #f0f0f0;
  }

  .reviewer-info {
    display: flex;
    align-items: center;
    margin-bottom: 10px;
  }

  .reviewer-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    margin-right: 10px;
  }

  .reviewer-details h4 {
    margin: 0 0 5px 0;
    font-size: 14px;
  }

  .review-rating-time {
    display: flex;
    align-items: center;
    font-size: 12px;
    color: #999;
  }

  .review-time {
    margin-left: 10px;
  }

  .pagination-container {
    margin-top: 20px;
    text-align: center;
  }

  .video-player-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.8);
    z-index: 1000;
    display: flex;
    justify-content: center;
    align-items: center;
  }

  .video-player-container {
    width: 90%;
    max-width: 1000px;
    background-color: #fff;
    border-radius: 8px;
    overflow: hidden;
  }

  .video-player-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 15px;
    background-color: #333;
    color: #fff;
  }

  .close-button {
    background-color: transparent;
    border: none;
    color: #fff;
    font-size: 16px;
    cursor: pointer;
  }

  .video-player-content {
    padding: 20px;
  }

  .video-element {
    width: 100%;
    height: auto;
    max-height: 600px;
  }

  .video-description {
    margin-top: 15px;
    padding: 15px;
    background-color: #f9f9f9;
    border-radius: 4px;
  }
  </style>
</template>


<script setup lang="ts">
import { ref, onMounted, reactive, onErrorCaptured, defineAsyncComponent } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ArrowLeft, Clock, ChevronDown, FileText, PlayCircle, Quiz } from '@element-plus/icons-vue'
import { ElMessage, ElButton, ElForm, ElRate, ElEmpty, ElPagination, ElRadioGroup, ElRadio } from 'element-plus'
import { courseAPI } from '@/api/course'
import { userAPI } from '@/api/user'
import { enrollmentAPI } from '@/api/enrollment'
import { orderAPI } from '@/api/order'
import { paymentAPI, PaymentChannel } from '@/api/payment'
import type { OrderStatus } from '@/api/order'
import { commentAPI } from '@/api/comment'
import type { Comment } from '@/api/comment'

// 动态导入组件，实现分块加载
const CourseHeader = defineAsyncComponent(() => import('@/views/student/components/CourseHeader.vue'));
const PaymentDialog = defineAsyncComponent(() => import('@/views/student/components/PaymentDialog.vue'));

// 定义课程相关接口
interface CourseSection {
  id?: number
  title: string
  description: string
  lessons: CourseLesson[]
  index?: number
  duration?: string
}

interface CourseLesson {
  id?: number
  title: string
  description: string
  duration: string
  videoUrl?: string
  type?: string
  isFree?: boolean
}

interface CourseReview {
  id: number
  userId: number
  userName: string
  userAvatar: string
  rating: number
  content: string
  createdAt: string
}

interface Pagination {
  currentPage: number
  pageSize: number
}

// 扩展Course接口
interface ExtendedCourse {
  id: number
  title: string
  category: string
  image: string
  price: number
  originalPrice?: number
  teacherId: number
  teacherName: string
  teacherAvatar: string
  teacherTitle: string
  teacherEducation: string
  teacherExperience: string
  description: string
  outline: CourseSection[]
  targetStudents: string
  requirements: string
  duration: number
  chapters: CourseSection[]
  reviews: Comment[]
  reviewCount: number
  teacherUniversity?: string
  teacherMajor?: string
  teacherSubjects?: string[]
  teacherStudents?: number
  teacherRating?: number
  teacherIntroduction?: string
  rating: number
  studentCount: number
  ratingDistribution?: Record<number, number>
  learningBenefits?: string[]
  targetAudience?: string[]
  materials?: {id: number, name: string, size: number, updatedAt: string}[]
  totalDuration?: string
  chapterCount?: number
  lectureCount?: number
}

// 修复Enrollment接口，确保包含orderId属性
interface ExtendedEnrollment {
  enrolled: boolean
  orderId?: number
  course?: {id: number, title: string, price: number} // 最小课程信息结构
}

// 常量定义
const DEFAULT_STUDENT_AVATAR = 'https://picsum.photos/id/1005/100/100'

const router = useRouter()
const route = useRoute()
const course = ref<ExtendedCourse>({
  id: 0,
  title: '',
  category: '',
  image: '',
  price: 0,
  teacherId: 0,
  teacherName: '',
  teacherAvatar: '',
  teacherTitle: '',
  teacherEducation: '',
  teacherExperience: '',
  description: '',
  outline: [],
  targetStudents: '',
  requirements: '',
  duration: 0,
  chapters: [],
  reviews: [],
  reviewCount: 0,
  teacherUniversity: '',
  teacherMajor: '',
  teacherSubjects: [],
  teacherStudents: 0,
  teacherRating: 0,
  teacherIntroduction: '',
  rating: 0,
  studentCount: 0
})
const activeTab = ref('introduction')
const reviewFilter = ref('all')
const reviewPagination = reactive<Pagination>({
  currentPage: 1,
  pageSize: 10
})
const enrollment = ref<ExtendedEnrollment>({ enrolled: false })
const join = ref('no')
const paymentStatus = ref<OrderStatus>()
const paymentChannels = ref<{id: number, name: string, code: string, icon: string}[]>([])
const selectedPaymentChannel = ref<PaymentChannel>(PaymentChannel.WECHAT)
// 评论相关状态
const commentForm = reactive({content: '',rating: 5})
const commentFormRef = ref<InstanceType<typeof ElForm> | null>(null)
const isCommentVisible = ref(false)
const submitLoading = ref(false)
const showPaymentDialog = ref(false)
const qrCodeUrl = ref('')
const offlinePaymentCountdown = ref(5)
const isCountdownVisible = ref(false)

// 分类名称映射
const categoryMap: Record<string, string> = {
  'math': '数学',
  'english': '英语',
  'programming': '编程',
  'physics': '物理',
  'chemistry': '化学'
}

// 状态定义
const isLoading = ref(false);
const expandedChapters = ref<number[]>([]);
const isPurchased = ref(false);
const isVideoPlayerVisible = ref(false);
const currentLecture = ref<any>(null);
const orderId = ref<number | null>(null);

// 获取分类名称
const getCategoryName = (category: string) => {
  return categoryMap[category] || category
}

// 格式化日期
const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleDateString('zh-CN', { year: 'numeric', month: 'long', day: 'numeric' })
}

// 格式化文件大小
const formatFileSize = (size: number) => {
  if (size < 1024) return `${size} B`;
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(2)} KB`;
  if (size < 1024 * 1024 * 1024) return `${(size / (1024 * 1024)).toFixed(2)} MB`;
  return `${(size / (1024 * 1024 * 1024)).toFixed(2)} GB`;
}

// 检查课程购买状态
const checkCoursePurchaseStatus = async () => {
  if (!course.value.id || !userAPI.isLoggedIn()) {
    isPurchased.value = false;
    return;
  }
  try {
    const res = await courseAPI.checkPurchaseStatus(course.value.id);
    isPurchased.value = res?.data?.isPurchased || false;
  } catch (error) {
    console.error('Failed to check purchase status:', error);
    isPurchased.value = false;
  }
}

// 切换章节展开/折叠状态
const toggleChapter = (chapterId: number) => {
  const index = expandedChapters.value.indexOf(chapterId);
  if (index > -1) {
    expandedChapters.value.splice(index, 1);
  } else {
    expandedChapters.value.push(chapterId);
  }
}

// 播放课程视频
const playLecture = (lectureId: number) => {
  if (!isPurchased.value) {
    ElMessage.warning('请先购买课程');
    showPaymentDialog.value = true;
    return;
  }

  const chapter = course.value.chapters.find((c: any) => c.lessons.some((l: any) => l.id === lectureId));
  if (chapter) {
    const lecture = chapter.lessons.find((l: any) => l.id === lectureId);
    if (lecture) {
      currentLecture.value = lecture;
      isVideoPlayerVisible.value = true;
    }
  }
}

// 下载课程资料
const downloadMaterial = (materialId: number) => {
  if (!isPurchased.value) {
    ElMessage.warning('请先购买课程');
    showPaymentDialog.value = true;
    return;
  }

  try {
    courseAPI.downloadMaterial(materialId);
    ElMessage.success('下载已开始');
  } catch (error) {
    ElMessage.error('下载失败');
    console.error('Failed to download material:', error);
  }
}

// 获取星级百分比
const getStarPercentage = (star: number) => {
  if (!course.value.ratingDistribution) return 0;
  const count = course.value.ratingDistribution[star] || 0;
  return ((count / course.value.reviewCount) * 100).toFixed(0);
}

// 格式化课时类型
const formatLectureType = (type: string) => {
  const types: { [key: string]: string } = {
    'video': '视频',
    'document': '文档',
    'quiz': '测验'
  };
  return types[type] || type;
}

// 查看教师详情
const viewTeacherProfile = () => {
  if (course.value.teacherId) {
    router.push(`/student/teacher/${course.value.teacherId}`);
  }
}

// 返回列表
const goBack = () => {
  router.go(-1)
}

// 报名课程
const enrollCourse = async () => {
  try {
    const courseId = Number(route.params.id)

    // 1. 创建订单
    ElMessage.info('正在创建订单...')
    const orderResponse = await orderAPI.createOrder({
      payment_method: 'wechat',
      course_id: courseId,
      price: course.value.price,
      quantity: 1,
      course_name: course.value.title,
      teacher_name: course.value.teacherName ?? '--nn--',
      teacher_id: course.value.teacherId
    })
    orderId.value = orderResponse?.data?.id || null
    // paymentStatus.value = 'pending' as OrderStatus
    // 更新enrollment状态
    enrollment.value = {
      enrolled: false,
      orderId: orderId.value
    }

  } catch (error) {
    console.error('创建订单或支付失败:', error)
    ElMessage.error('报名课程失败，请重试')
  }
}

// 报名课程-加入
const enrollCourseJoin = async () => {
  try {
    const courseId = Number(route.params.id)
    await enrollmentAPI.enrollCourse(courseId, orderId.value!)
    ElMessage.success('报名成功！')
    enrollment.value.enrolled = true
    join.value = 'yes'
    // 更新学生数量
    course.value.studentCount += 1
  } catch (error) {
    console.error('确认订单或报名失败:', error)
    ElMessage.error('报名课程失败，请重试')
  }
}

// 添加收藏
const addToFavorite = async () => {
  try {
    const courseId = Number(route.params.id)
    await userAPI.addToFavorite(courseId)
    ElMessage.success('收藏成功！')
  } catch (error) {
    console.error('添加收藏失败:', error)
    ElMessage.error('添加收藏失败，请重试')
  }
}

// 评价分页大小变化
const handleReviewSizeChange = (size: number) => {
  reviewPagination.pageSize = size
}

// 评价当前页码变化
const handleReviewCurrentChange = (current: number) => {
  reviewPagination.currentPage = current
}

// 加载评论列表
const loadCourseReviews = async (courseId: number) => {
  try {
    const response = await commentAPI.getCourseComments(courseId, {
      page: reviewPagination.currentPage,
      pageSize: reviewPagination.pageSize
    })
    course.value.reviews = response?.data?.list || []
    course.value.reviewCount = response?.data?.total || 0
    course.value.rating = response?.data?.rating || 0
    course.value.ratingDistribution = response?.data?.ratingDistribution || {};
  } catch (error) {
    console.error('Failed to load reviews:', error);
  }
}

// 控制评论对话框的显示/隐藏
const toggleCommentVisibility = (visible: boolean) => {
  isCommentVisible.value = visible;
};

// 提交评论
const submitComment = async () => {
  if (!commentFormRef.value) return

  commentFormRef.value.validate(async (valid) => {
    if (valid) {
      submitLoading.value = true
      try {
        const courseId = Number(route.params.id)
        await commentAPI.createComment({
          course_id: courseId,
          content: commentForm.content,
          rating: commentForm.rating
        })
        ElMessage.success('评论成功！')
        // 重置表单
        commentForm.content = ''
        commentForm.rating = 5
        // 重新加载评论
        await loadCourseReviews(courseId)
        isCommentVisible.value = false
      } catch (error) {
        console.error('提交评论失败:', error)
        ElMessage.error('提交评论失败，请重试')
      } finally {
        submitLoading.value = false
      }
    }
  })
}

// 加载课程详情
const loadCourseDetail = async () => {
  try {
    console.log('route.params:', route.params)
    const courseId = Number(route.params.id)
    if (isNaN(courseId)) {
      ElMessage.error('无效的课程ID: ' + route.params.id)
      router.push('/student/courses')
      return
    }
    console.log('Loading course detail for ID:', courseId)
    // 调用API获取课程详情
    const response = await courseAPI.getCourseDetail(courseId)

    // 映射API数据到课程对象
    course.value = {
      id: response?.data?.id || 0,
      title: response?.data?.title || '未知课程',
      category: response?.data?.category_id?.toString() || 'unknown',
      image: response?.data?.cover_image || '',
      price: response?.data?.price || 0,
      originalPrice: response?.data?.original_price,
      teacherId: Number(response?.data?.teacher_id) || 0,
      teacherName: '', // 将在后面获取
      teacherAvatar: '', // 将在后面获取
      teacherTitle: '', // 将在后面获取
      teacherEducation: '', // 将在后面获取
      teacherExperience: '', // 将在后面获取
      teacherIntroduction: '', // 将在后面获取
      rating: response?.data?.rating || 0,
      reviewCount: 0, // 暂时设为0，需要调用评价API
      studentCount: response?.data?.student_count || 0,
      description: response?.data?.description || '',
      outline: [], // 将在获取章节时填充
      targetStudents: '', // 后续可以从其他接口获取
      requirements: '', // 后续可以从其他接口获取
      duration: 0, // 后续可以从章节计算得出
      chapters: [], // 将在获取章节时填充
      reviews: [] // 暂时为空，需要调用评价API
    }

    // 获取用户报名状态
    await checkEnrollmentStatus(courseId)

    // 获取教师信息
    try {
      const teacherResponse = await userAPI.getTeacherInfo(response?.data?.teacher_id)
      course.value.teacherName = teacherResponse?.data?.real_name || '未知教师'
      course.value.teacherAvatar = teacherResponse?.data?.avatar_url || DEFAULT_STUDENT_AVATAR
      course.value.teacherTitle = teacherResponse?.data?.verification_status === 'verified' ? '认证教师' : '教师'
      course.value.teacherEducation = teacherResponse?.data?.education || '未知'
      course.value.teacherUniversity = teacherResponse?.data?.university || '未知'
      course.value.teacherMajor = teacherResponse?.data?.major || '未知'
      course.value.teacherExperience = `${teacherResponse?.data?.experience_years || 0}年教学经验`
      course.value.teacherSubjects = teacherResponse?.data?.subjects || []
      course.value.teacherStudents = teacherResponse?.data?.total_students || 0
      course.value.teacherRating = teacherResponse?.data?.rating || 0
      course.value.teacherIntroduction = teacherResponse?.data?.introduction || '暂无介绍'
    } catch (error) {
      console.error('获取教师信息失败:', error)
      // 使用默认值
      course.value.teacherName = '未知教师'
      course.value.teacherAvatar = DEFAULT_STUDENT_AVATAR
      course.value.teacherTitle = '教师'
      course.value.teacherEducation = '未知'
      course.value.teacherExperience = '未知'
      course.value.teacherIntroduction = '暂无介绍'
    }

    // 获取课程章节和课时
    await loadCourseChapters(courseId)
    // 获取课程评论
    await loadCourseReviews(courseId)
    // 检查购买状态
    await checkCoursePurchaseStatus()

    console.log('Loading course detail done for ID:', courseId)
    console.log('Course detail:', course)

  } catch (error) {
    ElMessage.error('获取课程详情失败: ' + (error instanceof Error ? error.message : String(error)))
    console.error('加载课程详情失败:', error)
    // 显示错误信息在页面上
    course.value = {
      id: 0,
      title: '课程加载失败',
      category: 'unknown',
      image: '',
      price: 0,
      teacherId: 0,
      teacherName: '未知教师',
      teacherAvatar: '',
      teacherTitle: '教师',
      teacherEducation: '未知',
      teacherExperience: '未知',
      description: '无法加载课程详情，请稍后重试。错误信息: ' + (error instanceof Error ? error.message : String(error)),
      outline: [],
      targetStudents: '',
      requirements: '',
      duration: 0,
      chapters: [],
      reviews: [],
      reviewCount: 0,
      teacherUniversity: '',
      teacherMajor: '',
      teacherSubjects: [],
      teacherStudents: 0,
      teacherRating: 0,
      teacherIntroduction: '暂无介绍',
      rating: 0,
      studentCount: 0
    }
  }
}

// 加载课程章节和课时
const loadCourseChapters = async (courseId: number) => {
  try {
    const chaptersResponse = await courseAPI.getCourseChapters(courseId)

    // 映射章节数据
    course.value.outline = chaptersResponse?.data?.map(chapter => ({
      title: chapter.title,
      description: chapter.description,
      lessons: chapter.lessons?.map(lesson => ({
        title: lesson.title,
        description: lesson.description || '',
        duration: formatDuration(lesson.duration)
      })) || []
    })) || []
  } catch (error) {
    console.error('获取课程章节失败:', error)
    ElMessage.error('获取课程大纲失败')
  }
}

// 格式化时长（秒转分:秒）
const formatDuration = (seconds: number) => {
  const mins = Math.floor(seconds / 60)
  const secs = seconds % 60
  return `${mins}:${secs < 10 ? '0' : ''}${secs}`
}

// 检查报名状态
const checkEnrollmentStatus = async (courseId: number) => {
  try {
    const enrollmentResponse = await enrollmentAPI.checkEnrollment(courseId)
    enrollment.value.enrolled = enrollmentResponse?.data?.enrolled || false

    // 如果已经报名，尝试获取订单ID和支付状态
    if (enrollment.value.enrolled) {
      // 假设报名状态API会返回订单信息，这里先设置为undefined
      orderId.value = undefined
      enrollment.value.orderId = orderId.value
      // 只有当有订单ID时才获取支付状态
      if (orderId.value) {
        await fetchPaymentStatus()
      }
    }
  } catch (error) {
    console.error('检查报名状态失败:', error)
    enrollment.value.enrolled = false
  }
}

// 新增获取支付状态函数
const fetchPaymentStatus = async () => {
  if (!orderId.value) return
  try {
    // 调用API获取订单详情
    const response = await orderAPI.getOrderDetail(orderId.value!)
    paymentStatus.value = response?.data?.status as OrderStatus
  } catch (error) {
    console.error('获取支付状态失败:', error)
    ElMessage.error('获取支付状态失败')
  }
}

// 修改支付按钮点击事件
const handlePayment = async () => {
  if (!orderId.value) {
    ElMessage.warning('请先创建订单')
    return
  }
  
  if (paymentStatus.value === 'paid') {
    ElMessage.info('订单已支付')
    return
  }
  
  try {
    // 获取支付渠道信息
    ElMessage.info('获取支付渠道信息...')
    const methodsResponse = await paymentAPI.getPaymentChannels()
    // 只筛选微信支付和线下支付
    paymentChannels.value = methodsResponse?.data?.list.filter(method => 
      method.code === 'wechat' || method.code === 'offline'
    ) || []
    
    // 默认选择微信支付
    selectedPaymentChannel.value = PaymentChannel.WECHAT
    
    // 显示支付渠道选择弹窗
    showPaymentDialog.value = true
  } catch (error) {
    console.error('获取支付渠道失败:', error)
    ElMessage.error('获取支付渠道失败，请重试')
  }
}

// 处理支付方式选择
const handlePaymentChannelSelect = async (method: string) => {
  selectedPaymentChannel.value = method as PaymentChannel
  
  if (!orderId.value) return
  
  try {
    // 获取支付渠道凭证
    const credentialsResponse = await paymentAPI.createPayment({
      order_id: orderId.value!,
      channel: selectedPaymentChannel.value,
      amount: course.value.price
    })
    
    if (selectedPaymentChannel.value === PaymentChannel.WECHAT) {
      // 微信支付展示二维码
      qrCodeUrl.value = credentialsResponse?.data?.qr_code || ''
    } else if (selectedPaymentChannel.value === PaymentChannel.OFFLINE) {
      // 线下支付显示倒计时
      isCountdownVisible.value = true
      offlinePaymentCountdown.value = 180
    }
  } catch (error) {
    console.error('获取支付凭证失败:', error)
    ElMessage.error('获取支付凭证失败，请重试')
  }
}

// 处理线下支付确认
const handleOfflinePaymentConfirm = async () => {
  if (!orderId.value) return
  
  try {
    // 调用线下支付确认接口
    await paymentAPI.confirmOfflinePayment(orderId.value,1)
    
    // 确认订单
    await orderAPI.confirmOrder(orderId.value!)
    paymentStatus.value = 'paid' as OrderStatus
    ElMessage.success('支付成功！')
    
    // 关闭弹窗
    showPaymentDialog.value = false
    isCountdownVisible.value = false
  } catch (error) {
    console.error('确认线下支付失败:', error)
    ElMessage.error('确认支付失败，请重试')
  }
}

// 倒计时结束处理
const handleCountdownFinish = () => {
  handleOfflinePaymentConfirm()
}

// 取消支付
const handlePaymentCancel = () => {
  showPaymentDialog.value = false
  isCountdownVisible.value = false
}

// 加载支付渠道
const loadPaymentChannels = async () => {
  try {
    const response = await paymentAPI.getPaymentChannels();
    paymentChannels.value = response?.data || [];
  } catch (error) {
    console.error('Failed to load payment channels:', error);
  }
};

// 初始加载
onMounted(() => {
  console.log('CourseDetail mounted')
  loadCourseDetail()
  loadPaymentChannels()
})

// 捕获组件错误
onErrorCaptured((error, instance, info) => {
  console.error('CourseDetail component error:', error, info)
  ElMessage.error('组件加载错误: ' + error.message)
  // 返回true以阻止错误继续传播
  return true
})

console.log('CourseDetail component initialized')","},{
const paymentChannels = ref<{id: number, name: string, code: string, icon: string}[]>([])
const selectedPaymentChannel = ref<PaymentChannel>(PaymentChannel.WECHAT)
// 评论相关状态
const commentForm = reactive({
  content: '',
  rating: 5
})
const commentFormRef = ref<InstanceType<typeof ElForm> | null>(null)
const isCommentVisible = ref(false)
const submitLoading = ref(false)
const showPaymentDialog = ref(false)
const qrCodeUrl = ref('')
const offlinePaymentCountdown = ref(5)
const isCountdownVisible = ref(false)

// 分类名称映射
const categoryMap: Record<string, string> = {
  'math': '数学',
  'english': '英语',
  'programming': '编程',
  'physics': '物理',
  'chemistry': '化学'
}

// 状态定义
const isLoading = ref(false);
const expandedChapters = ref<number[]>([]);
const isPurchased = ref(false);
const isVideoPlayerVisible = ref(false);
const currentLecture = ref<any>(null);
const orderId = ref<number | null>(null);

// 获取分类名称
const getCategoryName = (category: string) => {
  return categoryMap[category] || category
}

// 格式化日期
const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleDateString('zh-CN', { year: 'numeric', month: 'long', day: 'numeric' })
}

// 格式化文件大小
const formatFileSize = (size: number) => {
  if (size < 1024) return `${size} B`;
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(2)} KB`;
  if (size < 1024 * 1024 * 1024) return `${(size / (1024 * 1024)).toFixed(2)} MB`;
  return `${(size / (1024 * 1024 * 1024)).toFixed(2)} GB`;
}

// 检查课程购买状态
const checkCoursePurchaseStatus = async () => {
  if (!course.value.id || !userAPI.isLoggedIn()) {
    isPurchased.value = false;
    return;
  }
  try {
    const res = await courseAPI.checkPurchaseStatus(course.value.id);
    isPurchased.value = res.data.isPurchased;
  } catch (error) {
    console.error('Failed to check purchase status:', error);
    isPurchased.value = false;
  }
}

// 切换章节展开/折叠状态
const toggleChapter = (chapterId: number) => {
  const index = expandedChapters.value.indexOf(chapterId);
  if (index > -1) {
    expandedChapters.value.splice(index, 1);
  } else {
    expandedChapters.value.push(chapterId);
  }
}

// 播放课程视频
const playLecture = (lectureId: number) => {
  if (!isPurchased.value) {
    ElMessage.warning('请先购买课程');
    showPaymentDialog.value = true;
    return;
  }

  const chapter = course.value.chapters.find((c: any) => c.lessons.some((l: any) => l.id === lectureId));
  if (chapter) {
    const lecture = chapter.lessons.find((l: any) => l.id === lectureId);
    if (lecture) {
      currentLecture.value = lecture;
      isVideoPlayerVisible.value = true;
    }
  }
}

// 下载课程资料
const downloadMaterial = (materialId: number) => {
  if (!isPurchased.value) {
    ElMessage.warning('请先购买课程');
    showPaymentDialog.value = true;
    return;
  }

  try {
    courseAPI.downloadMaterial(materialId);
    ElMessage.success('下载已开始');
  } catch (error) {
    ElMessage.error('下载失败');
    console.error('Failed to download material:', error);
  }
}

// 获取星级百分比
const getStarPercentage = (star: number) => {
  if (!course.value.ratingDistribution) return 0;
  const count = course.value.ratingDistribution[star] || 0;
  return ((count / course.value.reviewCount) * 100).toFixed(0);
}

// 格式化课时类型
const formatLectureType = (type: string) => {
  const types: { [key: string]: string } = {
    'video': '视频',
    'document': '文档',
    'quiz': '测验'
  };
  return types[type] || type;
}

// 查看教师详情
const viewTeacherProfile = () => {
  if (course.value.teacherId) {
    router.push(`/student/teacher/${course.value.teacherId}`);
  }
}

// 返回列表
const goBack = () => {
  router.go(-1)
}

// 报名课程
const enrollCourse = async () => {
  try {
    const courseId = Number(route.params.id)

    // 1. 创建订单
    ElMessage.info('正在创建订单...')
    const orderResponse = await orderAPI.createOrder({
      payment_method: 'wechat',
      course_id: courseId,
      price: course.value.price,
      quantity: 1,
      course_name: course.value.title,
      teacher_name: course.value.teacherName ?? "--nn--",
      teacher_id: course.value.teacherId
    })
    orderId.value = orderResponse.data.id
    // paymentStatus.value = 'pending' as OrderStatus
    // 更新enrollment状态
    enrollment.value = {
      enrolled: false,
      orderId: orderId.value
    }

  } catch (error) {
    console.error('创建订单或支付失败:', error)
    ElMessage.error('报名课程失败，请重试')
  }
}

// 报名课程-加入
const enrollCourseJoin = async () => {
  try {
    const courseId = Number(route.params.id)
    await enrollmentAPI.enrollCourse(courseId, orderId.value!)
    ElMessage.success('报名成功！')
    enrollment.value.enrolled = true
    join.value = 'yes'
    // 更新学生数量
    course.value.studentCount += 1
  } catch (error) {
    console.error('确认订单或报名失败:', error)
    ElMessage.error('报名课程失败，请重试')
  }
}


// 添加收藏
const addToFavorite = async () => {
  try {
    const courseId = Number(route.params.id)
    await userAPI.addToFavorite(courseId)
    ElMessage.success('收藏成功！')
  } catch (error) {
    console.error('添加收藏失败:', error)
    ElMessage.error('添加收藏失败，请重试')
  }
}

// 评价分页大小变化
const handleReviewSizeChange = (size: number) => {
  reviewPagination.pageSize = size
}

// 评价当前页码变化
const handleReviewCurrentChange = (current: number) => {
  reviewPagination.currentPage = current
}



// 加载评论列表
const loadCourseReviews = async (courseId: number) => {
  try {
    const response = await commentAPI.getCourseComments(courseId, {
      page: reviewPagination.currentPage,
      pageSize: reviewPagination.pageSize
    })
    course.value.reviews = response.data.list
    course.value.reviewCount = response.data.total
    course.value.rating = response.data.rating
    course.value.ratingDistribution = response.data.ratingDistribution || {};
  } catch (error) {
    console.error('Failed to load reviews:', error);
  }
}




// 控制评论对话框的显示/隐藏
const toggleCommentVisibility = (visible: boolean) => {
  isCommentVisible.value = visible;
};

// 提交评论
const submitComment = async () => {
  if (!commentFormRef.value) return

  commentFormRef.value.validate(async (valid) => {
    if (valid) {
      submitLoading.value = true
      try {
        const courseId = Number(route.params.id)
        await commentAPI.createComment({
          course_id: courseId,
          content: commentForm.content,
          rating: commentForm.rating
        })
        ElMessage.success('评论成功！')
        // 重置表单
        commentForm.content = ''
        commentForm.rating = 5
        // 重新加载评论
        await loadCourseReviews(courseId)
        isCommentVisible.value = false
      } catch (error) {
        console.error('提交评论失败:', error)
        ElMessage.error('提交评论失败，请重试')
      } finally {
        submitLoading.value = false
      }
    }
  })
}

// 加载课程详情
const loadCourseDetail = async () => {
  try {
    console.log('route.params:', route.params)
    const courseId = Number(route.params.id)
    if (isNaN(courseId)) {
      ElMessage.error('无效的课程ID: ' + route.params.id)
      router.push('/student/courses')
      return
    }
    console.log('Loading course detail for ID:', courseId)
    // 调用API获取课程详情
    const response = await courseAPI.getCourseDetail(courseId)

    // 映射API数据到课程对象
    course.value = {
      id: response.data.id || 0,
      title: response.data.title || '未知课程',
      category: response.data.category_id?.toString() || 'unknown', // 假设category需要字符串
      image: response.data.cover_image || '',
      price: response.data.price || 0,
      originalPrice: response.data.original_price,
      teacherId: Number(response.data.teacher_id) || 0,
      teacherName: '', // 将在后面获取
      teacherAvatar: '', // 将在后面获取
      teacherTitle: '', // 将在后面获取
      teacherEducation: '', // 将在后面获取
      teacherExperience: '', // 将在后面获取
      teacherIntroduction: '', // 将在后面获取
      rating: response.data.rating || 0,
      reviewCount: 0, // 暂时设为0，需要调用评价API
      studentCount: response.data.student_count || 0,
      description: response.data.description || '',
      outline: [], // 将在获取章节时填充
      targetStudents: '', // 后续可以从其他接口获取
      requirements: '', // 后续可以从其他接口获取
      duration: 0, // 后续可以从章节计算得出
      chapters: [], // 将在获取章节时填充
      reviews: [] // 暂时为空，需要调用评价API
    }

    // 获取用户报名状态
    await checkEnrollmentStatus(courseId)

    // 获取教师信息
    try {
      const teacherResponse = await userAPI.getTeacherInfo(response.data.teacher_id)
      course.value.teacherName = teacherResponse.data.real_name
      course.value.teacherAvatar = teacherResponse.data.avatar_url || DEFAULT_STUDENT_AVATAR
      course.value.teacherTitle = teacherResponse.data.verification_status === 'verified' ? '认证教师' : '教师'
      course.value.teacherEducation = teacherResponse.data.education
      course.value.teacherUniversity = teacherResponse.data.university
      course.value.teacherMajor = teacherResponse.data.major
      course.value.teacherExperience = `${teacherResponse.data.experience_years}年教学经验`
      course.value.teacherSubjects = teacherResponse.data.subjects || []
      course.value.teacherStudents = teacherResponse.data.total_students
      course.value.teacherRating = teacherResponse.data.rating
      course.value.teacherIntroduction = teacherResponse.data.introduction
    } catch (error) {
      console.error('获取教师信息失败:', error)
      // 使用默认值
      course.value.teacherName = '未知教师'
      course.value.teacherAvatar = DEFAULT_STUDENT_AVATAR
      course.value.teacherTitle = '教师'
      course.value.teacherEducation = '未知'
      course.value.teacherExperience = '未知'
      course.value.teacherIntroduction = '暂无介绍'
    }

    // 获取课程章节和课时
    await loadCourseChapters(courseId)
    // 获取课程评论
    await loadCourseReviews(courseId)

    console.log('Loading course detail done for ID:', courseId)
    console.log('Course detail:', course)

  } catch (error) {
    ElMessage.error('获取课程详情失败: ' + (error instanceof Error ? error.message : String(error)))
      console.error('加载课程详情失败:', error)
      // 显示错误信息在页面上
      course.value = {
        id: 0,
        title: '课程加载失败',
        category: 'unknown',
        image: '',
        price: 0,
        teacherId: 0,
        teacherName: '未知教师',
        teacherAvatar: '',
        teacherTitle: '教师',
        teacherEducation: '未知',
        teacherExperience: '未知',
        description: '无法加载课程详情，请稍后重试。错误信息: ' + (error instanceof Error ? error.message : String(error)),
        outline: [],
        targetStudents: '',
        requirements: '',
        duration: 0,
        chapters: [],
        reviews: [],
        reviewCount: 0,
        teacherUniversity: '',
        teacherMajor: '',
        teacherSubjects: [],
        teacherStudents: 0,
        teacherRating: 0,
        teacherIntroduction: '暂无介绍',
        rating: 0,
        studentCount: 0
      }
  }
}

// 加载课程章节和课时
const loadCourseChapters = async (courseId: number) => {
  try {
    const chaptersResponse = await courseAPI.getCourseChapters(courseId)

    // 映射章节数据
    course.value.outline = chaptersResponse.data.map(chapter => ({
      title: chapter.title,
      description: chapter.description,
      lessons: chapter.lessons?.map(lesson => ({
        title: lesson.title,
        description: lesson.description || '',
        duration: formatDuration(lesson.duration)
      })) || []
    }))
  } catch (error) {
    console.error('获取课程章节失败:', error)
    ElMessage.error('获取课程大纲失败')
  }
}

// 格式化时长（秒转分:秒）
const formatDuration = (seconds: number) => {
  const mins = Math.floor(seconds / 60)
  const secs = seconds % 60
  return `${mins}:${secs < 10 ? '0' : ''}${secs}`
}

// 声明orderId变量
const orderId = ref<number | undefined>(undefined)
console.log('CourseDetail component initialized')

// 检查报名状态
const checkEnrollmentStatus = async (courseId: number) => {
  try {
    const enrollmentResponse = await enrollmentAPI.checkEnrollment(courseId)
    enrollment.value.enrolled = enrollmentResponse.data.enrolled

    // 如果已经报名，尝试获取订单ID和支付状态
    if (enrollment.value.enrolled) {
      // 假设报名状态API会返回订单信息，这里先设置为undefined
      orderId.value = undefined
      enrollment.value.orderId = orderId.value
      // 只有当有订单ID时才获取支付状态
      if (orderId.value) {
        await fetchPaymentStatus()
      }
    }
  } catch (error) {
    console.error('检查报名状态失败:', error)
    enrollment.value.enrolled = false
  }
}


// 新增获取支付状态函数
const fetchPaymentStatus = async () => {
  if (!orderId.value) return
  try {// 调用API获取订单详情
    const response = await orderAPI.getOrderDetail(orderId.value!)
    paymentStatus.value = response.data.status as OrderStatus
  } catch (error) {
    console.error('获取支付状态失败:', error)
    ElMessage.error('获取支付状态失败')
  }
}


// 修改支付按钮点击事件
const handlePayment = async () => {
  if (!orderId.value) {
    ElMessage.warning('请先创建订单')
    return
  }
  
  if (paymentStatus.value === 'paid') {
    ElMessage.info('订单已支付')
    return
  }
  
  try {
    // 获取支付渠道信息
    ElMessage.info('获取支付渠道信息...')
    const methodsResponse = await paymentAPI.getPaymentChannels()
    // 只筛选微信支付和线下支付
    paymentChannels.value = methodsResponse.data.list.filter(method => 
      method.code === 'wechat' || method.code === 'offline'
    )
    
    // 默认选择微信支付
    selectedPaymentChannel.value = PaymentChannel.WECHAT
    
    // 显示支付渠道选择弹窗
    showPaymentDialog.value = true
  } catch (error) {
    console.error('获取支付渠道失败:', error)
    ElMessage.error('获取支付渠道失败，请重试')
  }
}

// 处理支付方式选择
const handlePaymentChannelSelect = async (method: string) => {
  selectedPaymentChannel.value = method as PaymentChannel
  
  if (!orderId.value) return
  
  try {
    // 获取支付渠道凭证
    const credentialsResponse = await paymentAPI.createPayment({
      order_id: orderId.value!,
      channel: selectedPaymentChannel.value,
      amount: course.value.price
    })
    
    if (selectedPaymentChannel.value === PaymentChannel.WECHAT) {
      // 微信支付展示二维码
      qrCodeUrl.value = credentialsResponse.data.qr_code || ''
    } else if (selectedPaymentChannel.value === PaymentChannel.OFFLINE) {
      // 线下支付显示倒计时
      isCountdownVisible.value = true
      offlinePaymentCountdown.value = 180
    }
  } catch (error) {
    console.error('获取支付凭证失败:', error)
    ElMessage.error('获取支付凭证失败，请重试')
  }
}

// 处理线下支付确认
const handleOfflinePaymentConfirm = async () => {
  if (!orderId.value) return
  
  try {
    // 调用线下支付确认接口
    await paymentAPI.confirmOfflinePayment(orderId.value,1)
    
    // 确认订单
    await orderAPI.confirmOrder(orderId.value!)
    paymentStatus.value = 'paid' as OrderStatus
    ElMessage.success('支付成功！')
    
    // 关闭弹窗
    showPaymentDialog.value = false
    isCountdownVisible.value = false
  } catch (error) {
    console.error('确认线下支付失败:', error)
    ElMessage.error('确认支付失败，请重试')
  }
}

// 倒计时结束处理
const handleCountdownFinish = () => {
  handleOfflinePaymentConfirm()
}

// 取消支付
const handlePaymentCancel = () => {
  showPaymentDialog.value = false
  isCountdownVisible.value = false
}



// 初始加载
onMounted(() => {
  console.log('CourseDetail mounted')
  loadCourseDetail()
})

// 捕获组件错误
onErrorCaptured((error, instance, info) => {
  console.error('CourseDetail component error:', error, info)
  ElMessage.error('组件加载错误: ' + error.message)
  // 返回true以阻止错误继续传播
  return true
})

</script>


<style scoped>
/* 仅保留必要的全局样式 */
.course-detail-page {
  background-color: #f5f5f5;
  padding: 20px 0;
}

.container {
  width: 1200px;
  margin: 0 auto;
  background-color: #fff;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.back-button {
  margin-bottom: 20px;
}

@media (max-width: 1200px) {
  .container {
    width: 95%;
  }
}

@media (max-width: 768px) {
  .container {
    padding: 15px;
  }
}
</style>
