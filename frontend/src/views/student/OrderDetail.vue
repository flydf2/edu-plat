<template>
  <div class="order-detail-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>需求详情</h1>
        </div>
        <div class="header-actions">
          <el-button type="primary" @click="editOrder" v-if="orderStatus === 'pending'">编辑需求</el-button>
          <el-button type="danger" @click="cancelOrder" v-if="orderStatus === 'pending'
>取消需求</el-button>
        </div>
      </div>

      <div class="order-status-badge">
        <el-tag :type="getStatusTagType(orderStatus)">{{ formatStatus(orderStatus) }}</el-tag>
        <p>{{ getStatusDescription(orderStatus) }}</p>
      </div>

      <div class="order-info-container">
        <el-card class="info-card">
          <template #header>
            <div class="card-header">
              <span>基本信息</span>
            </div>
          </template>
          <div class="info-content">
            <div class="info-grid">
              <div class="info-item">
                <span class="info-label">需求编号:</span>
                <span class="info-value">{{ order.id }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">发布时间:</span>
                <span class="info-value">{{ formatDate(order.createdAt) }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">科目:</span>
                <span class="info-value">{{ formatSubject(order.subject) }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">难度级别:</span>
                <span class="info-value">{{ formatDifficulty(order.difficulty) }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">教学方式:</span>
                <span class="info-value">{{ formatTeachingMethod(order.teachingMethod) }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">预期课时:</span>
                <span class="info-value">{{ order.totalHours }} 课时</span>
              </div>
              <div class="info-item">
                <span class="info-label">课时单价:</span>
                <span class="info-value">¥{{ order.hourlyRate }}/小时</span>
              </div>
              <div class="info-item">
                <span class="info-label">总预算:</span>
                <span class="info-value">¥{{ order.totalHours * order.hourlyRate }}</span>
              </div>
            </div>
          </div>
        </el-card>

        <el-card class="info-card">
          <template #header>
            <div class="card-header">
              <span>时间安排</span>
            </div>
          </template>
          <div class="info-content">
            <div class="info-grid">
              <div class="info-item">
                <span class="info-label">开始日期:</span>
                <span class="info-value">{{ formatDate(order.startDate) }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">结束日期:</span>
                <span class="info-value">{{ formatDate(order.endDate) }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">每周上课频率:</span>
                <span class="info-value">{{ order.weeklyFrequency }} 次/周</span>
              </div>
              <div class="info-item full-width">
                <span class="info-label">可上课时间:</span>
                <div class="available-time-list">
                  <div v-for="time in order.availableTime" :key="time.day" class="time-item">
                    <span class="day-label">{{ formatDay(time.day) }}:</span>
                    <span class="time-range">{{ time.startTime }} - {{ time.endTime }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </el-card>

        <el-card class="info-card">
          <template #header>
            <div class="card-header">
              <span>详细要求</span>
            </div>
          </template>
          <div class="info-content">
            <div class="info-grid">
              <div class="info-item full-width">
                <span class="info-label">教学目标:</span>
                <span class="info-value">{{ order.teachingGoal }}</span>
              </div>
              <div class="info-item full-width">
                <span class="info-label">详细要求:</span>
                <span class="info-value">{{ order.detailedRequirements }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">教师性别偏好:</span>
                <span class="info-value">{{ formatGender(order.teacherGender) }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">教师年龄范围:</span>
                <span class="info-value">{{ order.teacherAgeRange === 'any' ? '不限' : order.teacherAgeRange }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">教师经验要求:</span>
                <span class="info-value">{{ formatExperience(order.teacherExperience) }}</span>
              </div>
              <div class="info-item full-width" v-if="order.files.length > 0">
                <span class="info-label">上传文件:</span>
                <div class="file-list">
                  <el-link v-for="file in order.files" :key="file.id" :href="file.url" target="_blank">{{ file.name }}</el-link>
                </div>
              </div>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 教师申请列表 -->
      <div v-if="orderStatus === 'pending'" class="applications-container">
        <el-card class="applications-card">
          <template #header>
            <div class="card-header">
              <span>教师申请列表</span>
              <span class="application-count">({{ applications.length }} 位教师已申请)</span>
            </div>
          </template>

          <!-- 空状态 -->
          <div v-if="applications.length === 0" class="empty-state">
            <el-empty description="暂无教师申请" />
          </div>

          <!-- 申请列表 -->
          <div v-else class="applications-list">
            <div v-for="app in applications" :key="app.id" class="application-item" @click="viewTeacherProfile(app.teacherId)">
              <div class="teacher-info">
                <div class="teacher-avatar">
                  <img :src="app.teacherAvatar || 'https://picsum.photos/200/200?random=' + app.id" alt="教师头像">
                </div>
                <div class="teacher-details">
                  <div class="teacher-name-rating">
                    <h4>{{ app.teacherName }}</h4>
                    <div class="teacher-rating">
                      <el-rate v-model="app.teacherRating" disabled :max="5" show-score score-template="{{ app.teacherRating }}" />
                    </div>
                  </div>
                  <p class="teacher-subject">{{ formatSubject(order.subject) }} - {{ app.teacherExperience }}年经验</p>
                  <p class="application-message">{{ app.message }}</p>
                </div>
              </div>
              <div class="application-actions">
                <el-button type="primary" size="small" @click.stop="acceptApplication(app.id)">接受申请</el-button>
                <el-button type="default" size="small" @click.stop="rejectApplication(app.id)">拒绝</el-button>
              </div>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 已匹配教师信息 -->
      <div v-else-if="orderStatus === 'in_progress' || orderStatus === 'completed'" class="matched-teacher-container">
        <el-card class="teacher-card">
          <template #header>
            <div class="card-header">
              <span>匹配教师信息</span>
            </div>
          </template>
          <div class="teacher-info">
            <div class="teacher-avatar">
              <img :src="matchedTeacher.avatar || 'https://picsum.photos/200/200'" alt="教师头像">
            </div>
            <div class="teacher-details">
              <div class="teacher-name-rating">
                <h4>{{ matchedTeacher.name }}</h4>
                <div class="teacher-rating">
                  <el-rate v-model="matchedTeacher.rating" disabled :max="5" show-score score-template="{{ matchedTeacher.rating }}" />
                </div>
              </div>
              <p class="teacher-subject">{{ formatSubject(order.subject) }} - {{ matchedTeacher.experience }}年经验</p>
              <p class="teacher-intro">{{ matchedTeacher.introduction }}</p>
              <div class="teacher-contact">
                <el-button type="primary" size="small" @click="contactTeacher">联系教师</el-button>
                <el-button type="default" size="small" @click="viewTeacherProfile(matchedTeacher.id)">查看详情</el-button>
              </div>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 课程安排 -->
      <div v-if="orderStatus === 'in_progress' || orderStatus === 'completed'" class="schedule-container">
        <el-card class="schedule-card">
          <template #header>
            <div class="card-header">
              <span>课程安排</span>
            </div>
          </template>
          <div class="schedule-content">
            <el-calendar v-model="currentDate" :first-day-of-week="1">
              <template #dateCell="{ data }">
                <div class="calendar-day" :class="{ 'has-class': hasClassOnDate(data.day) }">
                  <span class="day-number">{{ data.day.split('-').slice(2).join('-') }}</span>
                  <div v-if="hasClassOnDate(data.day)" class="class-indicator"></div>
                </div>
              </template>
            </el-calendar>

            <div class="upcoming-classes" v-if="upcomingClasses.length > 0">
              <h4>近期课程</h4>
              <div v-for="cls in upcomingClasses" :key="cls.id" class="class-item">
                <div class="class-date-time">
                  <span class="class-date">{{ formatDate(cls.date) }}</span>
                  <span class="class-time">{{ cls.startTime }} - {{ cls.endTime }}</span>
                </div>
                <div class="class-status">
                  <el-tag :type="getClassStatusTagType(cls.status)">{{ formatClassStatus(cls.status) }}</el-tag>
                </div>
                <div class="class-actions">
                  <el-button type="primary" size="small" v-if="cls.status === 'upcoming'" @click="joinClass(cls.id)">进入课堂</el-button>
                  <el-button type="default" size="small" @click="viewClassDetails(cls.id)">详情</el-button>
                </div>
              </div>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 评价教师 -->
      <div v-if="orderStatus === 'completed' && !hasReviewed" class="review-container">
        <el-card class="review-card">
          <template #header>
            <div class="card-header">
              <span>评价教师</span>
            </div>
          </template>
          <div class="review-form">
            <div class="review-rating">
              <span>评分:</span>
              <el-rate v-model="reviewRating" :max="5" />
            </div>
            <div class="review-content">
              <el-input
                v-model="reviewContent"
                type="textarea"
                placeholder="请输入您的评价内容"
                rows="4"
              />
            </div>
            <div class="review-actions">
              <el-button type="primary" @click="submitReview" :loading="isSubmittingReview">提交评价</el-button>
            </div>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, reactive } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Calendar, Clock, Location, File, Star, User, Message, Check, Close } from '@element-plus/icons-vue'

// 临时声明API模块，实际开发中应替换为真实API
const orderAPI = {
  getOrderDetail: async (orderId: number) => {
    // 模拟API请求
    return {
      id: orderId,
      subject: 'math',
      difficulty: 'intermediate',
      teachingMethod: 'both',
      totalHours: 10,
      hourlyRate: 120,
      teachingGoal: '提高数学成绩，重点攻克几何和代数部分',
      startDate: '2023-06-15',
      endDate: '2023-07-15',
      weeklyFrequency: '2',
      availableTime: [
        { day: 'mon', startTime: '19:00', endTime: '21:00' },
        { day: 'wed', startTime: '19:00', endTime: '21:00' },
        { day: 'sat', startTime: '14:00', endTime: '16:00' }
      ],
      detailedRequirements: '希望教师有耐心，善于讲解，能够根据学生情况调整教学方法。',
      teacherGender: 'any',
      teacherAgeRange: '25-40',
      teacherExperience: '3-5',
      files: [
        { id: 1, name: '数学教材.pdf', url: '#' },
        { id: 2, name: '练习册.pdf', url: '#' }
      ],
      status: 'pending', // pending, in_progress, completed, cancelled
      createdAt: '2023-06-10T10:30:00Z',
      updatedAt: '2023-06-10T10:30:00Z',
      applications: [
        {
          id: 1,
          teacherId: 101,
          teacherName: '张数学老师',
          teacherAvatar: 'https://picsum.photos/200/200?random=1',
          teacherRating: 4.8,
          teacherExperience: 5,
          message: '您好，我有5年数学教学经验，擅长几何和代数教学，期待与您合作。'
        },
        {
          id: 2,
          teacherId: 102,
          teacherName: '李数学老师',
          teacherAvatar: 'https://picsum.photos/200/200?random=2',
          teacherRating: 4.6,
          teacherExperience: 3,
          message: '我是重点中学数学教师，有丰富的教学经验，能够帮助学生快速提高成绩。'
        }
      ],
      matchedTeacher: null,
      classes: [],
      reviewed: false
    }
  },
  cancelOrder: async (orderId: number, reason: string) => {
    // 模拟API请求
    return { success: true }
  },
  acceptApplication: async (applicationId: number) => {
    // 模拟API请求
    return { success: true }
  },
  rejectApplication: async (applicationId: number, reason: string) => {
    // 模拟API请求
    return { success: true }
  },
  submitReview: async (orderId: number, rating: number, content: string) => {
    // 模拟API请求
    return { success: true }
  }
}

// 类型定义
interface Order {
  id: number
  subject: string
  difficulty: string
  teachingMethod: string
  totalHours: number
  hourlyRate: number
  teachingGoal: string
  startDate: string
  endDate: string
  weeklyFrequency: string
  availableTime: Array<{
    day: string
    startTime: string
    endTime: string
  }>
  detailedRequirements: string
  teacherGender: string
  teacherAgeRange: string
  teacherExperience: string
  files: Array<{
    id: number
    name: string
    url: string
  }>
  status: string
  createdAt: string
  updatedAt: string
  applications: Array<{
    id: number
    teacherId: number
    teacherName: string
    teacherAvatar?: string
    teacherRating: number
    teacherExperience: number
    message: string
  }>
  matchedTeacher: null | {
    id: number
    name: string
    avatar?: string
    rating: number
    experience: number
    introduction: string
  }
  classes: Array<{
    id: number
    date: string
    startTime: string
    endTime: string
    status: string
  }>
  reviewed: boolean
}

const router = useRouter()
const route = useRoute()
const orderId = Number(route.params.id || 0)

// 状态定义
const order = ref<Order>({} as Order)
const loading = ref(true)
const currentDate = ref(new Date())
const reviewRating = ref(5)
const reviewContent = ref('')
const isSubmittingReview = ref(false)
const applications = ref<any[]>([])
const matchedTeacher = ref<any>(null)
const upcomingClasses = ref<any[]>([])

// 计算属性
const orderStatus = computed(() => order.value.status || 'pending')
const hasReviewed = computed(() => order.value.reviewed || false)

// 格式化函数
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

const formatSubject = (subject: string) => {
  const subjectMap: Record<string, string> = {
    'math': '数学',
    'physics': '物理',
    'english': '英语',
    'chemistry': '化学',
    'biology': '生物',
    'history': '历史',
    'geography': '地理',
    'politics': '政治',
    'computer': '计算机',
    'art': '美术',
    'music': '音乐',
    'sports': '体育',
    'other': '其他'
  }
  return subjectMap[subject] || subject
}

const formatDifficulty = (difficulty: string) => {
  const difficultyMap: Record<string, string> = {
    'beginner': '初级',
    'intermediate': '中级',
    'advanced': '高级',
    'expert': '专家级'
  }
  return difficultyMap[difficulty] || difficulty
}

const formatTeachingMethod = (method: string) => {
  const methodMap: Record<string, string> = {
    'online': '线上',
    'offline': '线下',
    'both': '均可'
  }
  return methodMap[method] || method
}

const formatDay = (day: string) => {
  const dayMap: Record<string, string> = {
    'mon': '周一',
    'tue': '周二',
    'wed': '周三',
    'thu': '周四',
    'fri': '周五',
    'sat': '周六',
    'sun': '周日'
  }
  return dayMap[day] || day
}

const formatGender = (gender: string) => {
  const genderMap: Record<string, string> = {
    'any': '不限',
    'male': '男',
    'female': '女'
  }
  return genderMap[gender] || gender
}

const formatExperience = (experience: string) => {
  const experienceMap: Record<string, string> = {
    'any': '不限',
    '<1': '1年以内',
    '1-3': '1-3年',
    '3-5': '3-5年',
    '>5': '5年以上'
  }
  return experienceMap[experience] || experience
}

const formatStatus = (status: string) => {
  const statusMap: Record<string, string> = {
    'pending': '待接单',
    'in_progress': '进行中',
    'completed': '已完成',
    'cancelled': '已取消'
  }
  return statusMap[status] || status
}

const formatClassStatus = (status: string) => {
  const statusMap: Record<string, string> = {
    'upcoming': '待上课',
    'completed': '已完成',
    'cancelled': '已取消'
  }
  return statusMap[status] || status
}

// 获取状态标签类型
const getStatusTagType = (status: string) => {
  const typeMap: Record<string, string> = {
    'pending': 'info',
    'in_progress': 'primary',
    'completed': 'success',
    'cancelled': 'danger'
  }
  return typeMap[status] || 'default'
}

// 获取课程状态标签类型
const getClassStatusTagType = (status: string) => {
  const typeMap: Record<string, string> = {
    'upcoming': 'primary',
    'completed': 'success',
    'cancelled': 'danger'
  }
  return typeMap[status] || 'default'
}

// 获取状态描述
const getStatusDescription = (status: string) => {
  const descMap: Record<string, string> = {
    'pending': '您的需求正在等待教师接单',
    'in_progress': '已匹配教师，课程正在进行中',
    'completed': '订单已完成，感谢您的使用',
    'cancelled': '订单已取消'
  }
  return descMap[status] || ''
}

// 检查日期是否有课程
const hasClassOnDate = (date: string) => {
  if (!order.value.classes || order.value.classes.length === 0) return false
  const targetDate = date.split('T')[0]
  return order.value.classes.some(cls => cls.date.split('T')[0] === targetDate)
}

// 获取订单详情
const fetchOrderDetail = async () => {
  try {
    loading.value = true
    const response = await orderAPI.getOrderDetail(orderId)
    order.value = response
    applications.value = response.applications || []
    matchedTeacher.value = response.matchedTeacher
    upcomingClasses.value = (response.classes || [])
      .filter((cls: any) => new Date(cls.date) >= new Date())
      .sort((a: any, b: any) => new Date(a.date).getTime() - new Date(b.date).getTime())
      .slice(0, 3)
  } catch (error: any) {
    ElMessage.error('获取订单详情失败：' + (error.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

// 编辑需求
const editOrder = () => {
  router.push(`/student/edit-order/${orderId}`)
}

// 取消需求
const cancelOrder = () => {
  ElMessageBox.prompt(
    '请输入取消需求的原因：',
    '取消需求',
    {
      confirmButtonText: '确认取消',
      cancelButtonText: '取消',
      inputType: 'textarea',
      placeholder: '请简要描述取消需求的原因',
      validate: (value: string) => {
        if (!value.trim()) {
          return '请输入取消原因'
        }
        if (value.length < 10) {
          return '取消原因至少10个字符'
        }
        return true
      }
    }
  )
    .then(async ({ value }) => {
      try {
        await orderAPI.cancelOrder(orderId, value)
        ElMessage.success('需求已取消')
        router.push('/student/order-management')
      } catch (error: any) {
        ElMessage.error('操作失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 接受教师申请
const acceptApplication = (applicationId: number) => {
  ElMessageBox.confirm(
    '确认接受该教师的申请吗？',
    '确认接单',
    {
      confirmButtonText: '确认',
      cancelButtonText: '取消',
      type: 'warning'
    }
  )
    .then(async () => {
      try {
        await orderAPI.acceptApplication(applicationId)
        ElMessage.success('已接受教师申请')
        fetchOrderDetail()
      } catch (error: any) {
        ElMessage.error('操作失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 拒绝教师申请
const rejectApplication = (applicationId: number) => {
  ElMessageBox('请输入拒绝理由', '拒绝申请', {
      showCancelButton: true,
      inputType: 'textarea',
      inputPlaceholder: '请详细描述拒绝理由',
      validateInput: (value) => {
        if (!value) {
          return '拒绝理由不能为空';
        }
        return null;
      }
    })
    .then(async ({ value }) => {
      try {
        await orderAPI.rejectApplication(applicationId, value)
        ElMessage.success('已拒绝教师申请')
        // 从列表中移除已拒绝的申请
        applications.value = applications.value.filter(app => app.id !== applicationId)
      } catch (error: any) {
        ElMessage.error('操作失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 查看教师资料
const viewTeacherProfile = (teacherId: number) => {
  router.push(`/student/teacher-profile/${teacherId}`)
}

// 联系教师
const contactTeacher = () => {
  ElMessage.info('跳转到消息界面与教师联系')
  // 实际开发中应跳转到消息界面
}

// 进入课堂
const joinClass = (classId: number) => {
  ElMessage.info('进入课堂 ID: ' + classId)
  // 实际开发中应跳转到课堂界面
}

// 查看课程详情
const viewClassDetails = (classId: number) => {
  router.push(`/student/class-details/${classId}`)
}

// 提交评价
const submitReview = async () => {
  if (reviewContent.value.trim().length < 10) {
    ElMessage.warning('评价内容至少10个字符')
    return
  }

  try {
    isSubmittingReview.value = true
    await orderAPI.submitReview(orderId, reviewRating.value, reviewContent.value)
    ElMessage.success('评价提交成功')
    order.value.reviewed = true
  } catch (error: any) {
    ElMessage.error('评价提交失败：' + (error.message || '未知错误'))
  } finally {
    isSubmittingReview.value = false
  }
}

// 组件挂载时执行
onMounted(() => {
  if (orderId) {
    fetchOrderDetail()
  } else {
    ElMessage.error('无效的订单ID')
    router.push('/student/order-management')
  }
})
</script>

<style scoped lang="scss">
.order-detail-page {
  min-height: 100vh;
  background-color: #f5f7fa;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  .header-content {
    h1 {
      font-size: 24px;
      font-weight: 600;
      color: #303133;
      margin: 0;
    }
  }
  .header-actions {
    display: flex;
    gap: 10px;
  }
}

.order-status-badge {
  margin-bottom: 20px;
  display: flex;
  align-items: center;
  gap: 10px;
  p {
    margin: 0;
    color: #606266;
  }
}

.order-info-container {
  margin-bottom: 20px;
  .info-card {
    margin-bottom: 20px;
    .card-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
    }
    .info-content {
      padding: 15px 0;
      .info-grid {
        display: grid;
        grid-template-columns: repeat(2, 1fr);
        gap: 15px;
      }
      .info-item {
        .info-label {
          display: inline-block;
          width: 100px;
          color: #606266;
          font-weight: 500;
        }
        .info-value {
          color: #303133;
        }
      }
      .full-width {
        grid-column: 1 / -1;
      }
      .available-time-list {
        display: flex;
        flex-wrap: wrap;
        gap: 10px;
        .time-item {
          display: flex;
          align-items: center;
          gap: 5px;
          .day-label {
            font-weight: 500;
          }
          .time-range {
            color: #606266;
          }
        }
      }
      .file-list {
        display: flex;
        flex-wrap: wrap;
        gap: 10px;
      }
    }
  }
}

// 教师申请列表样式
.applications-container {
  margin-bottom: 20px;
  .applications-card {
    .card-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      .application-count {
        font-size: 14px;
        color: #606266;
      }
    }
    .empty-state {
      padding: 40px 0;
      text-align: center;
    }
    .applications-list {
      .application-item {
        padding: 15px;
        border-bottom: 1px solid #eee;
        cursor: pointer;
        display: flex;
        justify-content: space-between;
        align-items: center;
        &:hover {
          background-color: #f5f7fa;
        }
        .teacher-info {
          display: flex;
          gap: 15px;
          .teacher-avatar {
            width: 60px;
            height: 60px;
            border-radius: 50%;
            overflow: hidden;
            img {
              width: 100%;
              height: 100%;
              object-fit: cover;
            }
          }
          .teacher-details {
            flex: 1;
            .teacher-name-rating {
              display: flex;
              justify-content: space-between;
              align-items: center;
              h4 {
                margin: 0;
                font-size: 16px;
              }
              .teacher-rating {
                display: flex;
                align-items: center;
              }
            }
            .teacher-subject {
              color: #606266;
              margin: 5px 0;
            }
            .application-message {
              color: #303133;
              margin: 0;
              display: -webkit-box;
              -webkit-line-clamp: 2;
              -webkit-box-orient: vertical;
              overflow: hidden;
            }
          }
        }
        .application-actions {
          display: flex;
          gap: 6px;
        }
      }
    }
  }
}

// 匹配教师信息样式
.matched-teacher-container {
  margin-bottom: 20px;
  .teacher-card {
    .teacher-info {
      display: flex;
      gap: 15px;
      padding: 15px 0;
      .teacher-avatar {
        width: 80px;
        height: 80px;
        border-radius: 50%;
        overflow: hidden;
        img {
          width: 100%;
          height: 100%;
          object-fit: cover;
        }
      }
      .teacher-details {
        flex: 1;
        .teacher-name-rating {
          display: flex;
          justify-content: space-between;
          align-items: center;
          h4 {
            margin: 0;
            font-size: 18px;
          }
          .teacher-rating {
            display: flex;
            align-items: center;
          }
        }
        .teacher-subject {
          color: #606266;
          margin: 5px 0;
        }
        .teacher-intro {
          color: #303133;
          margin: 5px 0;
          display: -webkit-box;
          -webkit-line-clamp: 2;
          -webkit-box-orient: vertical;
          overflow: hidden;
        }
        .teacher-contact {
          display: flex;
          gap: 10px;
          margin-top: 10px;
        }
      }
    }
  }
}

// 课程安排样式
.schedule-container {
  margin-bottom: 20px;
  .schedule-card {
    .schedule-content {
      padding: 15px 0;
      .calendar-day {
        position: relative;
        height: 70px;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        .day-number {
          font-size: 14px;
        }
        .class-indicator {
          width: 6px;
          height: 6px;
          border-radius: 50%;
          background-color: #4096ff;
          margin-top: 5px;
        }
      }
      .has-class {
        background-color: rgba(64, 150, 255, 0.1);
      }
      .upcoming-classes {
        margin-top: 20px;
        h4 {
          margin-bottom: 10px;
          font-size: 16px;
          font-weight: 500;
        }
        .class-item {
          padding: 10px 0;
          border-bottom: 1px solid #eee;
          display: flex;
          justify-content: space-between;
          align-items: center;
          .class-date-time {
            .class-date {
              font-weight: 500;
            }
            .class-time {
              color: #606266;
              font-size: 14px;
            }
          }
          .class-status {
            margin: 0 10px;
          }
          .class-actions {
            display: flex;
            gap: 6px;
          }
        }
      }
    }
  }
}

// 评价样式
.review-container {
  margin-bottom: 20px;
  .review-card {
    .review-form {
      padding: 15px 0;
      .review-rating {
        display: flex;
        align-items: center;
        margin-bottom: 15px;
        span {
          margin-right: 10px;
          color: #606266;
        }
      }
      .review-content {
        margin-bottom: 15px;
      }
      .review-actions {
        display: flex;
        justify-content: flex-end;
      }
    }
  }
}

// 响应式调整
@media (max-width: 768px) {
  .order-info-container {
    .info-card {
      .info-content {
        .info-grid {
          grid-template-columns: 1fr;
        }
      }
    }
  }
  .applications-container {
    .applications-card {
      .applications-list {
        .application-item {
          flex-direction: column;
          align-items: flex-start;
          .teacher-info {
            width: 100%;
          }
          .application-actions {
            margin-top: 10px;
            width: 100%;
            justify-content: flex-end;
          }
        }
      }
    }
  }
  .matched-teacher-container {
    .teacher-card {
      .teacher-info {
        flex-direction: column;
        .teacher-details {
          width: 100%;
        }
      }
    }
  }
  .schedule-container {
    .schedule-card {
      .schedule-content {
        .upcoming-classes {
          .class-item {
            flex-direction: column;
            align-items: flex-start;
            gap: 10px;
            .class-status {
              margin: 0;
            }
            .class-actions {
              width: 100%;
              justify-content: flex-end;
            }
          }
        }
      }
    }
  }
}
</style>