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
</template>


<script setup lang="ts">
import { ref, onMounted, reactive, onErrorCaptured, defineAsyncComponent } from 'vue'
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

// 导出类型供子组件使用
export type { ExtendedCourse, ExtendedEnrollment, CourseSection, CourseReview };

export type { PaymentChannel } from '@/api/payment'

// 动态导入组件，实现分块加载
const CourseHeader = defineAsyncComponent(() => import('@/views/student/components/CourseHeader.vue'));
const CourseTabs = defineAsyncComponent(() => import('@/views/student/components/CourseTabs.vue'));
const PaymentDialog = defineAsyncComponent(() => import('@/views/student/components/PaymentDialog.vue'));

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
}

// 修复Enrollment接口，确保包含orderId属性
interface ExtendedEnrollment {
  enrolled: boolean
  orderId?: number
  course?: {id: number, title: string, price: number} // 最小课程信息结构
}

interface PaymentInfo {
  orderId: number
  amount: number
  status: string
  channel: PaymentChannel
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
const activeTab = ref('0')
const activeSection = ref<string[]>([])
const reviewFilter = ref('all')
const reviewPagination = reactive<Pagination>({
  currentPage: 1,
  pageSize: 10
})
const enrollment = ref<ExtendedEnrollment>({ enrolled: false })
const join = ref('no')
const paymentStatus = ref<OrderStatus>() // 更新支付状态类型为OrderStatus","},{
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
