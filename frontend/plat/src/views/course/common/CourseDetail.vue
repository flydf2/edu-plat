<template>
  

  <div class="course-detail-page">
    <div class="container">
      <div class="back-button">
        <el-button @click="goBack" plain><el-icon><ArrowLeft /></el-icon> 返回列表</el-button>
        <el-button type="primary" @click="showShareDialog" plain><el-icon><Share /></el-icon> 分享课程</el-button>
      </div>

      <!-- 课程头部组件 -->
      <CourseHeader
        :course="course"
        :enrollment="enrollment"
        :payment-status="paymentStatus"
        :join-status="join"
        :favorite-status="favoriteStatus"
        :join-button-text="joinButtonText"
        :join-button-type="joinButtonType"
        @enroll-course="enrollCourse"
        @handle-payment="handlePayment"
        @enroll-course-join="enrollCourseJoin"
        @add-to-favorite="addToFavorite"
        @remove-from-favorite="removeFromFavorite"
        @toggle-favorite="toggleFavorite"
        @join-button-click="handleJoinButtonClick"
      />

      <!-- 课程标签页组件 -->
      <CourseTabs
        v-model:active-tab="activeTab"
        :course="course"
        :review-filter="reviewFilter"
        :is-comment-visible="isCommentVisible"
        :comment-form="commentForm"
        :submit-loading="submitLoading"
        :review-pagination="reviewPagination"
        @toggle-comment-visibility="toggleCommentVisibility"
        @submit-comment="submitComment"
        @handle-review-size-change="handleReviewSizeChange"
        @handle-review-current-change="handleReviewCurrentChange"
      />
    </div>
  </div>

  <!-- 支付对话框组件 -->
  <PaymentDialog
    :visible="showPaymentDialog"
    @update:model-value="(value: boolean) => showPaymentDialog = value"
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

  <!-- 分享对话框组件 -->
  <el-dialog
    v-model="showShareDialogVisible"
    title="感谢分享"
    width="500px"
    :close-on-click-modal="false"
  >
    <div class="share-content">
      <p class="share-text">{{ shareText }}</p>
      <div class="share-actions">
        <el-button type="primary" @click="copyToClipboard">
          <el-icon><CopyDocument /></el-icon>
          复制到剪贴板
        </el-button>
        <el-button @click="copyUrlOnly">
          <el-icon><Link /></el-icon>
          仅复制链接
        </el-button>
      </div>
    </div>
    <template #footer>
      <el-button @click="showShareDialogVisible = false">关闭</el-button>
    </template>
  </el-dialog>
</template>


<script setup lang="ts">
import { ref, onMounted, reactive, onErrorCaptured, defineAsyncComponent, onUnmounted, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
console.log('CourseDetail script loaded')
import { ArrowLeft } from '@element-plus/icons-vue'
import { ElMessage, ElButton, ElForm } from 'element-plus'
import { courseAPI } from '@/api/course'
import { userAPI } from '@/api/user'
// 确保userAPI类型正确
import { enrollmentAPI } from '@/api/enrollment'
import { orderAPI } from '@/api/order'
import { paymentAPI, PaymentChannel } from '@/api/payment'
import type { OrderStatus } from '@/api/order' // 导入OrderStatus类型
// 修复导入路径问题
import { commentAPI } from '@/api/comment'
import type { Comment } from '@/api/comment'
// 导入收藏API
import { createCollect, deleteCollect, checkCollectStatus, getCollectCountByContentType } from '@/api/collect'
// 导入分享相关图标
import { Share, CopyDocument, Link } from '@element-plus/icons-vue'

// 导出类型供子组件使用
export type { ExtendedCourse, ExtendedEnrollment, CourseSection, CourseReview };

export type { PaymentChannel } from '@/api/payment'

// 动态导入组件，实现分块加载
const CourseHeader = defineAsyncComponent(() => import('@/views/course/components/CourseHeader.vue'));
const CourseTabs = defineAsyncComponent(() => import('@/views/course/components/CourseTabs.vue'));
const PaymentDialog = defineAsyncComponent(() => import('@/views/course/components/PaymentDialog.vue'));

// 定义课程相关接口
interface CourseSection {
  id?: number
  title: string
  description: string
  lessons: CourseLesson[]
}

interface CourseLesson {
  id?: number
  title: string
  description: string
  duration: string
  videoUrl?: string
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
  originalPrice?: string | number
  detail?: string // 富文本内容
  teacherId: number
  teacherName: string
  teacherAvatar: string
  teacherTitle: string
  teacherEducation: string
  teacherExperience: string
  description: string
  outline: CourseSection[]
  // 新增字段 - 支持两种命名方式
  targetStudents: string
  target_students: string
  requirements: string
  learningObjectives: string
  learning_objectives: string
  courseHighlights: string[]
  course_highlights: string[]
  teachingMethods: string[]
  teaching_methods: string[]
  certificate: string
  supportServices: string[]
  support_services: string[]
  careerProspects: string[]
  career_prospects: string[]
  // 支持字符串格式的数组字段
  CourseHighlightsStr: string
  TeachingMethodsStr: string
  SupportServicesStr: string
  CareerProspectsStr: string
  duration: number
  chapters: CourseSection[]
  reviews: Comment[]
  reviewCount: number
  teacherUniversity: string
  teacherMajor: string
  teacherSubjects: string[]
  teacherStudents: number
  teacherRating: number
  teacherIntroduction: string
  rating: number
  studentCount: number
}

// 修复Enrollment接口，确保包含orderId属性
interface ExtendedEnrollment {
  enrolled: boolean
  orderId?: number
  course?: {id: number, title: string, price: number} // 最小课程信息结构
}

// 统一的报名状态管理
interface EnrollmentState {
  enrolled: boolean           // 是否已报名
  orderId?: number           // 订单ID
  paymentStatus: OrderStatus // 支付状态
  joinStatus: boolean        // 是否已加入学习
}

interface PaymentInfo {
  orderId: number
  amount: number
  status: string
  channel: PaymentChannel
}

// 收藏状态接口
interface FavoriteStatus {
  isFavorite: boolean
  favoriteCount: number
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
  // 新增字段初始化为空
  targetStudents: '',
  target_students: '',
  requirements: '',
  learningObjectives: '',
  learning_objectives: '',
  courseHighlights: [],
  course_highlights: [],
  teachingMethods: [],
  teaching_methods: [],
  certificate: '',
  supportServices: [],
  support_services: [],
  careerProspects: [],
  career_prospects: [],
  CourseHighlightsStr: '',
  TeachingMethodsStr: '',
  SupportServicesStr: '',
  CareerProspectsStr: '',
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
const activeTab = ref('0')
const activeSection = ref<string[]>([])
const reviewFilter = ref('all')
const reviewPagination = reactive<Pagination>({
  currentPage: 1,
  pageSize: 10
})

// 统一的报名状态管理
const enrollmentState = ref<EnrollmentState>({
  enrolled: false,
  orderId: undefined,
  paymentStatus: 'pending' as OrderStatus,
  joinStatus: false
})

// 使用计算属性提供向后兼容的接口
const enrollment = computed(() => ({
  enrolled: enrollmentState.value.enrolled,
  orderId: enrollmentState.value.orderId,
  course: { id: course.value.id, title: course.value.title, price: course.value.price }
}))

const join = computed(() => enrollmentState.value.joinStatus ? 'yes' : 'no')
const paymentStatus = computed(() => enrollmentState.value.paymentStatus)

// 加入状态文案和操作
const joinButtonText = computed(() => {
  if (enrollmentState.value.enrolled && enrollmentState.value.joinStatus) {
    return '进入课程'
  } else if (enrollmentState.value.enrolled && !enrollmentState.value.joinStatus) {
    return '确认加入'
  } else {
    return '加入学习'
  }
})

const joinButtonType = computed(() => {
  if (enrollmentState.value.enrolled && enrollmentState.value.joinStatus) {
    return 'success'
  } else if (enrollmentState.value.enrolled && !enrollmentState.value.joinStatus) {
    return 'warning'
  } else {
    return 'primary'
  }
})

// 处理加入/进入课程按钮点击
const handleJoinButtonClick = async () => {
  if (enrollmentState.value.enrolled && enrollmentState.value.joinStatus) {
    // 已报名且已加入，跳转到课程学习页面
    const courseId = Number(route.params.id)
    router.push(`/courses/${courseId}/learn`)
  } else if (enrollmentState.value.enrolled && !enrollmentState.value.joinStatus) {
    // 已报名但未加入，调用加入接口
    await enrollCourseJoin()
  } else {
    // 未报名，调用报名接口
    await enrollCourse()
  }
}

// 收藏状态管理
const favoriteStatus = ref<FavoriteStatus>({
  isFavorite: false,
  favoriteCount: 0
})

// 支付相关状态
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

// 分享相关状态
const showShareDialogVisible = ref(false)
const shareText = ref('')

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
    
    if (orderResponse && orderResponse.data) {
      const newOrderId = orderResponse.data.id
      
      // 同步更新两个状态
      enrollmentState.value.orderId = newOrderId
      orderId.value = newOrderId
      
      enrollmentState.value.paymentStatus = 'pending' as OrderStatus
      enrollmentState.value.enrolled = false
      
      // 自动打开支付对话框
      await handlePayment()
    } else {
      throw new Error('创建订单失败：响应数据为空')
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
    
    if (!enrollmentState.value.orderId) {
      ElMessage.warning('请先创建订单')
      return
    }
    
    await enrollmentAPI.enrollCourse(courseId, enrollmentState.value.orderId)
    ElMessage.success('报名成功！')
    
    // 使用统一的状态更新
    updateEnrollmentAfterPayment()
    
  } catch (error) {
    console.error('确认订单或报名失败:', error)
    ElMessage.error('报名课程失败，请重试')
  }
}


// 添加收藏
const addToFavorite = async () => {
  try {
    const courseId = Number(route.params.id)
    await createCollect({
      content_id: courseId,
      content_type: 'course'
    })
    ElMessage.success('收藏成功！')
    // 更新收藏状态
    favoriteStatus.value.isFavorite = true
    favoriteStatus.value.favoriteCount += 1
  } catch (error) {
    console.error('添加收藏失败:', error)
    ElMessage.error('添加收藏失败，请重试')
  }
}

// 取消收藏
const removeFromFavorite = async () => {
  try {
    const courseId = Number(route.params.id)
    await deleteCollect(courseId, 'course')
    ElMessage.success('取消收藏成功！')
    // 更新收藏状态
    favoriteStatus.value.isFavorite = false
    favoriteStatus.value.favoriteCount = Math.max(0, favoriteStatus.value.favoriteCount - 1)
  } catch (error) {
    console.error('取消收藏失败:', error)
    ElMessage.error('取消收藏失败，请重试')
  }
}

// 切换收藏状态
const toggleFavorite = async () => {
  if (favoriteStatus.value.isFavorite) {
    await removeFromFavorite()
  } else {
    await addToFavorite()
  }
}

// 检查收藏状态
const checkFavoriteStatus = async (courseId: number) => {
  try {
    const response = await checkCollectStatus(courseId, 'course')
    
    // 使用类型断言安全访问响应数据
    const responseData = response.data as any
    
    if (responseData && typeof responseData.is_collected === 'boolean') {
      favoriteStatus.value.isFavorite = responseData.is_collected
    } else {
      console.warn('收藏状态响应数据格式异常:', responseData)
      favoriteStatus.value.isFavorite = false
    }
    
    // 尝试从状态响应中获取收藏数量，如果没有则单独获取
    if (responseData && typeof responseData.collect_count === 'number') {
      favoriteStatus.value.favoriteCount = responseData.collect_count
    } else {
      // 获取收藏数量
      try {
        const countResponse = await getCollectCountByContentType(courseId, 'course')
        const countData = countResponse.data as any
        
        if (countData && typeof countData.count === 'number') {
          favoriteStatus.value.favoriteCount = countData.count
        } else {
          console.warn('收藏数量响应数据格式异常:', countData)
          favoriteStatus.value.favoriteCount = 0
        }
      } catch (countError) {
        console.error('获取收藏数量失败:', countError)
        // 如果获取数量失败，不影响收藏状态检查
        favoriteStatus.value.favoriteCount = 0
      }
    }
  } catch (error) {
    console.error('检查收藏状态失败:', error)
    // 静默处理，不影响主要功能
    favoriteStatus.value.isFavorite = false
    favoriteStatus.value.favoriteCount = 0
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
    course.value.reviewCount = response.data.total || 0
    course.value.rating = response.data.rating || 0
  } catch (error) {
    console.error('获取课程评论失败:', error)
    ElMessage.error('获取课程评论失败')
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
    const courseData = response.data as any // 使用类型断言处理扩展字段
    
    course.value = {
      id: courseData.id || 0,
      title: courseData.title || '未知课程',
      category: courseData.category_id?.toString() || 'unknown', // 假设category需要字符串
      image: courseData.cover_image || '',
      price: courseData.price || 0,
      originalPrice: courseData.original_price,
      detail: courseData.detail || '', // 添加detail字段
      teacherId: Number(courseData.teacher_id) || 0,
      teacherName: '', // 将在后面获取
      teacherAvatar: '', // 将在后面获取
      teacherTitle: '', // 将在后面获取
      teacherEducation: '', // 将在后面获取
      teacherExperience: '', // 将在后面获取
      teacherIntroduction: '', // 将在后面获取
      rating: courseData.rating || 0,
      reviewCount: 0, // 暂时设为0，需要调用评价API
      studentCount: courseData.student_count || 0,
      description: courseData.description || '',
      outline: [], // 将在获取章节时填充
      // 新增字段映射
      targetStudents: courseData.target_students || '',
      target_students: courseData.target_students || '',
      requirements: courseData.requirements || '',
      learningObjectives: courseData.learning_objectives || '',
      learning_objectives: courseData.learning_objectives || '',
      courseHighlights: courseData.course_highlights || [],
      course_highlights: courseData.course_highlights || [],
      teachingMethods: courseData.teaching_methods || [],
      teaching_methods: courseData.teaching_methods || [],
      certificate: courseData.certificate || '',
      supportServices: courseData.support_services || [],
      support_services: courseData.support_services || [],
      careerProspects: courseData.career_prospects || [],
      career_prospects: courseData.career_prospects || [],
      CourseHighlightsStr: courseData.CourseHighlightsStr || '',
      TeachingMethodsStr: courseData.TeachingMethodsStr || '',
      SupportServicesStr: courseData.SupportServicesStr || '',
      CareerProspectsStr: courseData.CareerProspectsStr || '',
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
    
    // 获取收藏状态
    await checkFavoriteStatus(courseId)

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
        // 新增字段初始化为空
        targetStudents: '',
        target_students: '',
        requirements: '',
        learningObjectives: '',
        learning_objectives: '',
        courseHighlights: [],
        course_highlights: [],
        teachingMethods: [],
        teaching_methods: [],
        certificate: '',
        supportServices: [],
        support_services: [],
        careerProspects: [],
        career_prospects: [],
        CourseHighlightsStr: '',
        TeachingMethodsStr: '',
        SupportServicesStr: '',
        CareerProspectsStr: '',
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

// 声明orderId变量（保持向后兼容）
const orderId = ref<number | undefined>(undefined)
console.log('CourseDetail component initialized')

// 检查报名状态
const checkEnrollmentStatus = async (courseId: number) => {
  try {
    const enrollmentResponse = await enrollmentAPI.checkEnrollment(courseId)
    const enrollmentData = enrollmentResponse.data as any
    
    // 更新报名状态
    enrollmentState.value.enrolled = enrollmentData.enrolled || false
    
    if (enrollmentData.enrolled) {
      // 如果已报名，尝试获取订单信息
      if (enrollmentData.orderId || enrollmentData.order_id) {
        const orderId = enrollmentData.orderId || enrollmentData.order_id
        enrollmentState.value.orderId = orderId
        // 获取支付状态
        await fetchPaymentStatus(orderId)
      } else {
        // 如果没有订单ID，设置为已加入状态
        enrollmentState.value.joinStatus = true
        enrollmentState.value.paymentStatus = 'paid' as OrderStatus
      }
    }
  } catch (error) {
    console.error('检查报名状态失败:', error)
    // 重置为未报名状态
    enrollmentState.value = {
      enrolled: false,
      orderId: undefined,
      paymentStatus: 'pending' as OrderStatus,
      joinStatus: false
    }
  }
}

// 新增获取支付状态函数
const fetchPaymentStatus = async (orderId: number) => {
  try {// 调用API获取订单详情
    const response = await orderAPI.getOrderDetail(orderId)
    enrollmentState.value.paymentStatus = response.data.status as OrderStatus
    
    // 如果支付成功，更新报名状态
    if (enrollmentState.value.paymentStatus === 'paid' as OrderStatus) {
      enrollmentState.value.enrolled = true
      
      // 检查是否需要更新学生数量（避免重复更新）
      if (!enrollmentState.value.enrolled) {
        course.value.studentCount += 1
      }
    }
  } catch (error) {
    console.error('获取支付状态失败:', error)
    ElMessage.error('获取支付状态失败')
  }
}

// 支付成功后的统一状态更新
const updateEnrollmentAfterPayment = () => {
  enrollmentState.value.paymentStatus = 'paid' as OrderStatus
  enrollmentState.value.enrolled = true
  enrollmentState.value.joinStatus = true
  
  // 只在第一次支付成功时更新学生数量
  if (!enrollmentState.value.enrolled) {
    course.value.studentCount += 1
  }
}

// 支付状态轮询
let paymentStatusPolling: NodeJS.Timeout | null = null

const startPaymentStatusPolling = () => {
  if (paymentStatusPolling) return
  
  paymentStatusPolling = setInterval(async () => {
    const currentState = enrollmentState.value
    
    if (currentState.orderId && currentState.paymentStatus !== 'paid' as OrderStatus) {
      await fetchPaymentStatus(currentState.orderId)
      
      // 如果支付成功，停止轮询
      if (enrollmentState.value.paymentStatus === 'paid' as OrderStatus) {
        stopPaymentStatusPolling()
        ElMessage.success('支付成功！')
        showPaymentDialog.value = false
      }
    }
  }, 3000) // 每3秒检查一次
}

const stopPaymentStatusPolling = () => {
  if (paymentStatusPolling) {
    clearInterval(paymentStatusPolling)
    paymentStatusPolling = null
  }
}

// 修改支付按钮点击事件
const handlePayment = async () => {
  if (!enrollmentState.value.orderId) {
    ElMessage.warning('请先创建订单')
    return
  }
  
  if (enrollmentState.value.paymentStatus === 'paid' as OrderStatus) {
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
    
    // 开始支付状态轮询
    startPaymentStatusPolling()
  } catch (error) {
    console.error('获取支付渠道失败:', error)
    ElMessage.error('获取支付渠道失败，请重试')
  }
}

// 处理支付方式选择
const handlePaymentChannelSelect = async (method: string) => {
  selectedPaymentChannel.value = method as PaymentChannel
  
  if (!enrollmentState.value.orderId) return
  
  try {
    // 获取支付渠道凭证
    const credentialsResponse = await paymentAPI.createPayment({
      order_id: enrollmentState.value.orderId!,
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
  if (!enrollmentState.value.orderId) return
  
  try {
    // 调用线下支付确认接口
    await paymentAPI.confirmOfflinePayment(enrollmentState.value.orderId!,1)
    
    // 确认订单
    await orderAPI.confirmOrder(enrollmentState.value.orderId!)
    enrollCourseJoin()
    
    ElMessage.success('支付成功！')
    
    // 关闭弹窗
    showPaymentDialog.value = false
    isCountdownVisible.value = false
    
    // 停止支付状态轮询
    stopPaymentStatusPolling()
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
  // 停止支付状态轮询
  stopPaymentStatusPolling()
}

// 组件卸载时清理轮询
onUnmounted(() => {
  stopPaymentStatusPolling()
})

// 显示分享对话框
const showShareDialog = () => {
  const courseUrl = window.location.href
  // 生成50字左右的分享文本
  const courseTitle = course.value.title || '课程'
  const teacherName = course.value.teacherName || '老师'
  const category = course.value.category || '编程'
  
  // 根据课程信息生成不同的分享文本
  let shareContent = ''
  if (course.value.price > 0) {
    shareContent = `强烈推荐《${courseTitle}》！${teacherName}老师精心打造的${category}精品课程，内容深入浅出，实战案例丰富，绝对是提升技能的不二之选！`
  } else {
    shareContent = `发现一门超棒的免费课程《${courseTitle}》！${teacherName}老师倾情奉献，${category}知识体系完整，从基础到进阶，让你轻松掌握核心技能！`
  }
  
  // 如果文本超过50字，进行智能截断
  if (shareContent.length > 50) {
    // 尝试在句号处截断
    const lastPeriodIndex = shareContent.lastIndexOf('！')
    if (lastPeriodIndex > 0 && lastPeriodIndex <= 50) {
      shareContent = shareContent.substring(0, lastPeriodIndex + 1)
    } else {
      // 在合适的位置截断并添加省略号
      shareContent = shareContent.substring(0, 47) + '...'
    }
  }
  
  shareText.value = `${shareContent}\n\n${courseUrl}`
  showShareDialogVisible.value = true
}

// 复制到剪贴板
const copyToClipboard = async () => {
  try {
    await navigator.clipboard.writeText(shareText.value)
    ElMessage.success('分享链接已复制到剪贴板！')
  } catch (err) {
    console.error('复制失败:', err)
    ElMessage.error('复制失败，请手动复制！')
  }
}

// 仅复制链接
const copyUrlOnly = async () => {
  try {
    await navigator.clipboard.writeText(window.location.href)
    ElMessage.success('链接已复制到剪贴板！')
  } catch (err) {
    console.error('复制失败:', err)
    ElMessage.error('复制失败，请手动复制！')
  }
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
  display: flex;
  gap: 10px;
}

/* 分享对话框样式 */
.share-content {
  text-align: center;
}

.share-text {
  background-color: #f5f7fa;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 20px;
  font-size: 14px;
  line-height: 1.6;
  color: #606266;
  white-space: pre-line;
  word-break: break-all;
}

.share-actions {
  display: flex;
  gap: 15px;
  justify-content: center;
}

.share-actions .el-button {
  min-width: 120px;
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
