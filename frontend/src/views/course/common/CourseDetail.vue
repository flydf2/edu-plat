<template>
  <div class="course-detail-page">
    <div class="container">
      <div class="back-button">
        <el-button @click="goBack" plain><el-icon><ArrowLeft /></el-icon> 返回列表</el-button>
      </div>

      <!-- 课程头部组件 -->
      <CourseHeader
        :course="course"
        :enrollment="enrollment || { enrolled: false, order: null }"
        :payment-status="paymentStatus as OrderStatus"
        :join-status="join.toString()"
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
                <Document size="18" class="file-icon" />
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
                  <ArrowDown :class="{ 'rotate-180': expandedChapters.includes(chapter.id) }" size="18" />
                </div>
              </div>

              <div class="lectures-list" v-if="expandedChapters.includes(chapter.id)">
                <div v-for="lecture in chapter.lectures" :key="lecture.id" class="lecture-item" @click="playLecture(lecture.id)">
                  <div class="lecture-type-icon">
                    <VideoPlay size="20" v-if="lecture.type === 'video'" />
                    <Document size="20" v-else-if="lecture.type === 'document'" />
                    <ChatDotRound size="20" v-else-if="lecture.type === 'quiz'" />
                  </div>
                  <div class="lecture-info">
                    <h4>{{ lecture.title }}</h4>
                    <p>{{ lecture.duration }} 分钟 · {{ formatLectureType(lecture.type) }}</p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 教师信息 -->
        <div v-if="activeTab === 'teacher'" class="teacher-content">
          <div class="teacher-profile">
            <img :src="course.teacher?.avatar" alt="{{ course.teacher?.name }}" class="teacher-avatar" />
            <div class="teacher-info">
              <h3>{{ course.teacher?.name }}</h3>
              <p class="teacher-title">{{ course.teacher?.title }}</p>
              <div class="teacher-rating">
                <el-rate :model-value="course.teacher?.rating" disabled :max="5" :precision="0.5" />
                <span class="rating-score">{{ course.teacher?.rating }}</span>
              </div>
              <p class="teacher-experience">{{ course.teacher?.experience }} 年教学经验</p>
            </div>
          </div>
          <div class="teacher-description">
            <h3>教师介绍</h3>
            <div v-html="course.description"></div>
          </div>
          <div class="teacher-courses">
            <h3>其他课程</h3>
            <div v-if="teacherCourses.length === 0" class="empty-state">
              <el-empty description="暂无更多课程" />
            </div>
            <div v-else class="courses-grid">
              <div v-for="tc in teacherCourses" :key="tc.id" class="course-card" @click="navigateToCourse(tc.id)">
                <img :src="tc.image" alt="{{ tc.title }}" class="course-card-image" />
                <div class="course-card-content">
                  <h4>{{ tc.title }}</h4>
                  <p class="course-card-meta">{{ tc.studentCount }} 学员 · {{ tc.rating }} 评分</p>
                  <p class="course-card-price">¥{{ tc.price }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 学员评价 -->
        <div v-if="activeTab === 'reviews'" class="reviews-content">
          <div class="reviews-summary">
            <div class="overall-rating">
              <span class="rating-number">{{ course.rating }}</span>
              <el-rate v-model="course.rating" disabled :max="5" :precision="0.5" />
              <span class="rating-count">({{ course.reviewCount }} 评价)</span>
            </div>
            <div class="rating-distribution">
              <div v-for="i in 5" :key="i" class="rating-item">
                <span class="rating-label">{{ i }}星</span>
                <div class="rating-bar-container">
                  <div class="rating-bar" :style="{ width: `${getRatingPercentage(i)}%` }"></div>
                </div>
                <span class="rating-percentage">{{ getRatingPercentage(i) }}%</span>
              </div>
            </div>
          </div>

          <div class="review-filter">
            <el-radio-group v-model="reviewRatingFilter" size="small">
              <el-radio-button label="all">全部</el-radio-button>
              <el-radio-button v-for="i in 5" :key="i" :label="i">{{ i }}星</el-radio-button>
            </el-radio-group>
          </div>

          <div class="reviews-list">
            <div v-for="review in filteredReviews" :key="review.id" class="review-item">
              <img :src="review.userAvatar" alt="{{ review.userName }}" class="reviewer-avatar" />
              <div class="review-content">
                <div class="review-header">
                  <h4>{{ review.userName }}</h4>
                  <el-rate v-model="review.rating" disabled :max="5" :show-score="false" />
                </div>
                <p class="review-text">{{ review.content }}</p>
                <p class="review-date">{{ formatDate(review.createdAt) }}</p>
              </div>
            </div>
          </div>

          <div class="reviews-pagination">
            <el-pagination
              v-model:current-page="reviewPage"
              v-model:page-size="reviewPageSize"
              :page-sizes="[5, 10, 20, 50]"
              layout="total, sizes, prev, pager, next, jumper"
              :total="course.reviewCount || 0"
              @size-change="handleReviewSizeChange"
              @current-change="handleReviewCurrentChange"
            />
          </div>
        </div>
      </div>
    </div>
  </div>

  <!-- 支付弹窗 -->
  <PaymentDialog
    :visible="showPaymentDialog"
    :order-id="orderId"
    :course-price="Number(course.price)"
    :PaymentChannels="paymentChannels.map(channel => ({ 
      id: channel === 'wechat' ? 1 : channel === 'alipay' ? 2 : 3, 
      name: channel === 'wechat' ? '微信支付' : channel === 'alipay' ? '支付宝' : '线下支付', 
      code: channel.toString(), 
      icon: channel.toString() 
    }))"
    :selected-channel="selectedPaymentChannel.toString()"
    :qr-code-url="qrCodeUrl"
    :is-countdown-visible="Boolean(isCountdownVisible)"
    :offline-payment-countdown="Number(offlinePaymentCountdown)"
    @select-channel="(channel: string) => handlePaymentChannelSelect(channel as PaymentChannel)"
    @confirm-offline-payment="handleOfflinePaymentConfirm"
    @close="handlePaymentCancel"
    @update:visible="showPaymentDialog = $event"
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
</template>

<script setup lang="ts">
import { ref, onMounted, reactive, onErrorCaptured, defineAsyncComponent, computed } from 'vue'
import { useAuthStore } from '@/store/modules/auth' // 导入认证store
import { useRouter, useRoute } from 'vue-router'
// 图标通过 unplugin-vue-components 自动导入
import { ArrowLeft, Clock, ArrowDown, Document, VideoPlay, ChatDotRound } from '@element-plus/icons-vue'
import { ElMessage, ElButton, ElForm, ElRate, ElEmpty, ElPagination, ElRadioGroup, ElRadio, ElTabs, ElTabPane, ElIcon } from 'element-plus'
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

// 定义报名状态接口
interface Enrollment {
  id?: number
  enrolled: boolean
  order?: {
    id?: number
    status?: string
    [key: string]: any
  }
  [key: string]: any
}

// 状态管理
const authStore = useAuthStore()
const router = useRouter()
const route = useRoute()

// 课程ID
const courseId = ref(Number(route.params.id) || 0)

// 课程数据
const course = ref<any>({
  id: 0,
  title: '',
  description: '',
  image: '',
  price: 0,
  originalPrice: 0,
  discount: 1,
  studentCount: 0,
  rating: 0,
  reviewCount: 0,
  totalDuration: 0,
  chapterCount: 0,
  lectureCount: 0,
  learningBenefits: [] as string[],
  targetAudience: [] as string[],
  materials: [] as any[],
  chapters: [] as any[],
  category: '',
  teacherName: '',
  teacherTitle: '',
  teacherEducation: '',
  teacherExperience: '',
  teacherIntroduction: '',
  teacherAvatar: '',
  teacher: {
    id: 0,
    name: '',
    title: '',
    avatar: '',
    rating: 0,
    experience: 0,
    bio: ''
  }
})

// 教师其他课程
const teacherCourses = ref<any[]>([])

// 评价数据
const reviews = ref<CourseReview[]>([])
const reviewPage = ref(1)
const reviewPageSize = ref(10)
const reviewRatingFilter = ref('all')

// 展开的章节
const expandedChapters = ref<number[]>([])

// 当前标签页
const activeTab = ref('introduction')

// 报名状态
const enrollment = ref<Enrollment>({
  enrolled: false,
  order: undefined
})
const paymentStatus = ref<OrderStatus>('pending' as OrderStatus)
const join = ref(false)

// 订单相关
const orderId = ref<number | undefined>(undefined)
const showPaymentDialog = ref(false)
const selectedPaymentChannel = ref<PaymentChannel>('wechat' as PaymentChannel)
const paymentChannels = ref<PaymentChannel[]>(['wechat' as PaymentChannel, 'alipay' as PaymentChannel, 'offline' as PaymentChannel])
const qrCodeUrl = ref<string>('')
const isCountdownVisible = ref<boolean>(false)
const offlinePaymentCountdown = ref<number>(300)

// 当前选中的课时
const currentLecture = ref<any>(null)
const isVideoPlayerVisible = ref(false)

// 加载课程详情
const loadCourseDetail = async () => {
  try {
    const response = await courseAPI.getCourseDetail(courseId.value)
    if (response && response.data) {
      const courseData = response.data as any
      course.value = {
        ...course.value,
        ...courseData,
        // 确保 CourseHeader 组件需要的属性存在
        category: courseData.category || courseData.category_name || '',
        teacherName: courseData.teacher?.name || '',
        teacherTitle: courseData.teacher?.title || '',
        teacherEducation: courseData.teacher?.education || '',
        teacherExperience: courseData.teacher?.experience || '',
        teacherIntroduction: courseData.teacher?.bio || courseData.detail || '',
        teacherAvatar: courseData.teacher?.avatar || '',
        // 确保其他必要属性存在
        image: courseData.cover_image || courseData.image || '',
        price: courseData.price || 0,
        originalPrice: courseData.original_price || 0,
        studentCount: courseData.student_count || 0,
        rating: courseData.rating || 0,
        reviewCount: courseData.review_count || courseData.comment_count || 0
      }
      // 初始展开第一个章节
      if (course.value.chapters && course.value.chapters.length > 0) {
        expandedChapters.value = [course.value.chapters[0].id]
      }
    }
    // 加载教师其他课程
    await loadTeacherCourses()
    // 加载评价
    await loadReviews()
    // 检查报名状态
    await checkEnrollmentStatus()
  } catch (error: any) {
    ElMessage.error('加载课程详情失败：' + (error.message || '未知错误'))
  }
}

// 加载教师其他课程
const loadTeacherCourses = async () => {
  try {
    if (course.value.teacher?.id) {
      // 替换为实际存在的API方法
      // const response = await courseAPI.getCoursesByTeacher(course.value.teacher.id, { page: 1, pageSize: 4 })
      // 临时使用模拟数据
      teacherCourses.value = []
    }
  } catch (error) {
    console.error('加载教师其他课程失败', error)
  }
}

// 加载评价
const loadReviews = async () => {
  try {
    const response = await commentAPI.getCourseComments(courseId.value, {
      page: reviewPage.value,
      pageSize: reviewPageSize.value,
      rating: reviewRatingFilter.value !== 'all' ? Number(reviewRatingFilter.value) : undefined
    })
    if (response && response.data) {
      const comments = response.data.list || []
      // 正确格式化评价数据为CourseReview[]类型
      reviews.value = comments.map((comment: any) => ({
        id: comment.id,
        userId: comment.user_id,
        userName: comment.user?.name || comment.user?.nickname || '',
        userAvatar: comment.user?.avatar || '',
        rating: comment.rating,
        content: comment.content,
        createdAt: comment.created_at
      }))
    }
  } catch (error) {
    console.error('加载评价失败', error)
  }
}

// 检查报名状态
const checkEnrollmentStatus = async () => {
  try {
    // 使用正确的API方法名
    const response = await enrollmentAPI.checkEnrollment(courseId.value)
    if (response && response.data) {
      enrollment.value = response.data
      join.value = !!enrollment.value
      // 检查支付状态
      if (enrollment.value.order) {
        paymentStatus.value = enrollment.value.order.status as OrderStatus
      }
    }
  } catch (error) {
    console.error('检查报名状态失败', error)
  }
}

// 格式化文件大小
const formatFileSize = (bytes: number) => {
  if (bytes < 1024) return bytes + ' B'
  else if (bytes < 1048576) return (bytes / 1024).toFixed(2) + ' KB'
  else return (bytes / 1048576).toFixed(2) + ' MB'
}

// 格式化日期
const formatDate = (dateString: string) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  }).format(date)
}

// 格式化课时类型
const formatLectureType = (type: string) => {
  const typeMap: Record<string, string> = {
    'video': '视频',
    'document': '文档',
    'quiz': '测验'
  }
  return typeMap[type] || type
}

// 获取评分百分比
const getRatingPercentage = (rating: number) => {
  // 简单模拟评分分布数据
  const ratingDistribution: Record<number, number> = {
    5: 60,
    4: 25,
    3: 10,
    2: 3,
    1: 2
  }
  return ratingDistribution[rating] || 0
}

// 过滤评价
const filteredReviews = computed(() => {
  if (reviewRatingFilter.value === 'all') {
    return reviews.value
  }
  return reviews.value.filter(review => review.rating === Number(reviewRatingFilter.value))
})

// 切换章节展开/收起
const toggleChapter = (chapterId: number) => {
  if (expandedChapters.value.includes(chapterId)) {
    expandedChapters.value = expandedChapters.value.filter(id => id !== chapterId)
  } else {
    expandedChapters.value = [...expandedChapters.value, chapterId]
  }
}

// 播放课时
const playLecture = async (lectureId: number) => {
  try {
    // 检查是否有权限观看
    if (!join.value) {
      ElMessage.warning('请先报名课程')
      return
    }
    
    // 查找对应的课时
    let foundLecture = null
    for (const chapter of course.value.chapters) {
      foundLecture = chapter.lectures.find((lecture: any) => lecture.id === lectureId)
      if (foundLecture) break
    }
    
    if (foundLecture) {
      currentLecture.value = foundLecture
      isVideoPlayerVisible.value = true
      
      // 记录学习进度
      try {
        // 使用正确的API方法
        // await enrollmentAPI.updateProgress({
        //   course_id: courseId.value,
        //   lecture_id: lectureId,
        //   progress: 0
        // })
      } catch (error) {
        console.error('记录学习进度失败', error)
      }
    }
  } catch (error: any) {
    ElMessage.error('播放课时失败：' + (error.message || '未知错误'))
  }
}

// 下载课程资料
const downloadMaterial = async (materialId: number) => {
  try {
    // 检查是否有权限下载
    if (!join.value) {
      ElMessage.warning('请先报名课程')
      return
    }
    
    // 模拟下载
    ElMessage.success('开始下载...')
    // 实际项目中应该调用API获取下载链接
  } catch (error: any) {
    ElMessage.error('下载资料失败：' + (error.message || '未知错误'))
  }
}

// 报名课程
const enrollCourse = async () => {
  try {
    // 检查用户是否登录
    if (!authStore.isAuthenticated) {
      router.push('/login')
      return
    }
    
    // 创建订单 - 使用正确的参数
    const orderResponse = await orderAPI.createOrder({
      course_id: courseId.value,
      price: course.value.price,
      quantity: 1,
      course_name: course.value.title,
      teacher_name: course.value.teacher?.name || '',
      payment_method: selectedPaymentChannel.value,
      teacher_id: course.value.teacher?.id || 0
    })
    
    if (orderResponse && orderResponse.data) {
      orderId.value = orderResponse.data.id
      // 显示支付弹窗
      showPaymentDialog.value = true
      
      // 如果选择的是线下支付，显示倒计时
      if (selectedPaymentChannel.value === 'offline') {
        isCountdownVisible.value = true
      }
    }
  } catch (error: any) {
    ElMessage.error('报名失败：' + (error.message || '未知错误'))
  }
}

// 已有订单直接支付
const handlePayment = () => {
  if (enrollment.value?.order?.id) {
    orderId.value = enrollment.value.order.id
    showPaymentDialog.value = true
  } else {
    ElMessage.warning('没有找到可支付的订单')
  }
}

// 已报名用户直接加入课程
const enrollCourseJoin = () => {
  join.value = true
  ElMessage.success('已成功加入课程！')
}

// 添加到收藏
const addToFavorite = async () => {
  try {
    // 检查用户是否登录
    if (!authStore.isAuthenticated) {
      router.push('/login')
      return
    }
    
    // 实际项目中应该调用API添加收藏
    ElMessage.success('已添加到收藏！')
  } catch (error: any) {
    ElMessage.error('添加收藏失败：' + (error.message || '未知错误'))
  }
}

// 处理支付渠道选择
const handlePaymentChannelSelect = (channel: PaymentChannel) => {
  selectedPaymentChannel.value = channel
  
  // 如果切换到线下支付，显示倒计时
  if (channel === 'offline') {
    isCountdownVisible.value = true
  } else {
    isCountdownVisible.value = false
  }
}

// 确认线下支付
const handleOfflinePaymentConfirm = async () => {
  try {
    if (!orderId.value) return
    
    // 模拟线下支付确认
    await paymentAPI.confirmOfflinePayment(orderId.value, 1)
    
    // 确认订单
    await orderAPI.confirmOrder(orderId.value)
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
  console.error('CourseDetail component error:', error, info);
  ElMessage.error('组件加载错误: ' + error.message);
  // 返回true以阻止错误继续传播
  return true;
});

// 评价分页处理
const handleReviewSizeChange = (size: number) => {
  reviewPageSize.value = size
  reviewPage.value = 1
  loadReviews()
}

const handleReviewCurrentChange = (current: number) => {
  reviewPage.value = current
  loadReviews()
}

// 导航到其他课程
const navigateToCourse = (id: number) => {
  router.push(`/courses/${id}`)
}

// 返回列表页面
const goBack = () => {
  router.back()
}


</script>

<style scoped>
/* 全局样式 */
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

/* 课程标签页样式 */
.course-tabs {
  margin: 20px 0;
}

/* 课程内容样式 */
.course-content {
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.08);
  padding: 20px;
  margin-bottom: 30px;
}

/* 各内容区域标题样式 */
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

/* 课程介绍区域样式 */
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
  line-height: 1.6;
}

/* 课程资料样式 */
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

/* 课程大纲样式 */
.total-duration {
  margin-bottom: 20px;
  font-size: 14px;
  color: #666;
}

.chapters-list {
  margin-top: 20px;
}

.chapter-item {
  margin-bottom: 15px;
  border-bottom: 1px solid #f0f0f0;
  padding-bottom: 15px;
}

.chapter-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  cursor: pointer;
  padding: 10px;
  background-color: #fafafa;
  border-radius: 4px;
  transition: background-color 0.3s;
}

.chapter-header:hover {
  background-color: #f0f0f0;
}

.chapter-title {
  display: flex;
  align-items: center;
  flex: 1;
}

.chapter-index {
  margin-right: 10px;
  color: #999;
}

.chapter-title h3 {
  margin: 0;
  font-size: 16px;
  border: none;
  padding: 0;
  color: #333;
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

.lectures-list {
  margin-top: 10px;
  padding-left: 20px;
}

.lecture-item {
  display: flex;
  align-items: center;
  padding: 10px;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.3s;
}

.lecture-item:hover {
  background-color: #f5f5f5;
}

.lecture-type-icon {
  margin-right: 12px;
  color: #4096ff;
}

.lecture-info {
  flex: 1;
}

.lecture-info h4 {
  margin: 0 0 5px 0;
  font-size: 14px;
}

.lecture-info p {
  margin: 0;
  font-size: 12px;
  color: #999;
}

/* 教师信息样式 */
.teacher-profile {
  display: flex;
  align-items: center;
  margin-bottom: 20px;
  padding: 20px;
  background-color: #fafafa;
  border-radius: 8px;
}

.teacher-avatar {
  width: 120px;
  height: 120px;
  border-radius: 50%;
  margin-right: 20px;
  object-fit: cover;
}

.teacher-info {
  flex: 1;
}

.teacher-info h3 {
  margin: 0 0 10px 0;
  border: none;
  padding: 0;
}

.teacher-title {
  color: #4096ff;
  margin-bottom: 10px;
}

.teacher-rating {
  display: flex;
  align-items: center;
  margin-bottom: 5px;
}

.rating-score {
  margin-left: 10px;
  color: #f56c6c;
  font-size: 16px;
  font-weight: bold;
}

.teacher-experience {
  color: #666;
}

.teacher-description {
  margin-bottom: 30px;
}

.teacher-description div {
  line-height: 1.8;
  color: #333;
}

.courses-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 20px;
  margin-top: 20px;
}

.course-card {
  background-color: #fff;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  cursor: pointer;
  transition: box-shadow 0.3s;
}

.course-card:hover {
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.1);
}

.course-card-image {
  width: 100%;
  height: 160px;
  object-fit: cover;
}

.course-card-content {
  padding: 15px;
}

.course-card h4 {
  margin: 0 0 10px 0;
  font-size: 16px;
  color: #333;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.course-card-meta {
  font-size: 12px;
  color: #999;
  margin-bottom: 10px;
}

.course-card-price {
  font-size: 16px;
  color: #f56c6c;
  font-weight: bold;
}

/* 评价样式 */
.reviews-summary {
  display: flex;
  margin-bottom: 30px;
  padding: 20px;
  background-color: #fafafa;
  border-radius: 8px;
}

.overall-rating {
  text-align: center;
  margin-right: 40px;
  min-width: 150px;
}

.rating-number {
  display: block;
  font-size: 48px;
  font-weight: bold;
  color: #f56c6c;
  margin-bottom: 10px;
}

.rating-count {
  display: block;
  margin-top: 10px;
  color: #999;
}

.rating-distribution {
  flex: 1;
}

.rating-item {
  display: flex;
  align-items: center;
  margin-bottom: 10px;
}

.rating-label {
  width: 40px;
}

.rating-bar-container {
  flex: 1;
  height: 8px;
  background-color: #e0e0e0;
  border-radius: 4px;
  overflow: hidden;
  margin: 0 10px;
}

.rating-bar {
  height: 100%;
  background-color: #f56c6c;
}

.rating-percentage {
  width: 50px;
  text-align: right;
  color: #999;
}

.review-filter {
  margin-bottom: 20px;
}

.reviews-list {
  margin-bottom: 20px;
}

.review-item {
  display: flex;
  padding: 20px 0;
  border-bottom: 1px solid #f0f0f0;
}

.reviewer-avatar {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  margin-right: 15px;
  object-fit: cover;
}

.review-content {
  flex: 1;
}

.review-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.review-header h4 {
  margin: 0;
  font-size: 14px;
}

.review-text {
  line-height: 1.6;
  color: #333;
  margin-bottom: 10px;
}

.review-date {
  color: #999;
  font-size: 12px;
}

.reviews-pagination {
  margin-top: 20px;
  text-align: center;
}

/* 视频播放器样式 */
.video-player-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.8);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 1000;
}

.video-player-container {
  background-color: #fff;
  border-radius: 8px;
  overflow: hidden;
  max-width: 90%;
  max-height: 90vh;
  display: flex;
  flex-direction: column;
}

.video-player-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px 20px;
  background-color: #f5f5f5;
  border-bottom: 1px solid #e0e0e0;
}

.video-player-header h3 {
  margin: 0;
  font-size: 16px;
  color: #333;
}

.close-button {
  background: none;
  border: none;
  font-size: 24px;
  cursor: pointer;
  color: #999;
  padding: 0;
  width: 30px;
  height: 30px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  transition: all 0.3s;
}

.close-button:hover {
  background-color: #e0e0e0;
  color: #666;
}

.video-player-content {
  padding: 20px;
  overflow-y: auto;
  max-height: calc(90vh - 60px);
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

/* 空状态样式 */
.empty-state {
  text-align: center;
  padding: 40px 0;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .container {
    width: 95%;
  }
}

@media (max-width: 768px) {
  .container {
    padding: 15px;
  }
  
  .teacher-profile {
    flex-direction: column;
    text-align: center;
  }
  
  .teacher-avatar {
    margin-right: 0;
    margin-bottom: 15px;
  }
  
  .reviews-summary {
    flex-direction: column;
    align-items: center;
  }
  
  .overall-rating {
    margin-right: 0;
    margin-bottom: 20px;
  }
  
  .courses-grid {
    grid-template-columns: 1fr;
  }
}
</style>
