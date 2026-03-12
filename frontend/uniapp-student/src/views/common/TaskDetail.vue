<template>
  <div class="task-detail">
    <div v-if="loading" class="loading-state">
      <p>加载中...</p>
    </div>
    <div v-else-if="error" class="error-state">
      <p>{{ error }}</p>
      <button class="btn btn-primary" @click="fetchTaskDetail">重新加载</button>
    </div>
    <div v-else>
      <div class="task-header">
        <h1 class="task-title">{{ task.title }}</h1>
        <div class="task-meta">
          <span class="task-status" :class="task.status">{{ getStatusText(task.status) }}</span>
          <span class="task-deadline">截止时间：{{ formatDate(task.schedule.end_date) }}</span>
        </div>
        <div class="task-tags">
          <span class="tag">{{ getTaskTypeText(task.task_type) }}</span>
          <span class="tag">{{ getTeachTypeText(task.teach_type) }}</span>
          <span class="tag">{{ getCourseTypeText(task.course_type) }}</span>
        </div>
      </div>
      <div class="task-content">
        <div class="task-info">
          <div class="info-item">
            <span class="label">任务类型：</span>
            <span class="value">{{ getTaskTypeText(task.task_type) }}</span>
          </div>
          <div class="info-item">
            <span class="label">授课类型：</span>
            <span class="value">{{ getTeachTypeText(task.teach_type) }}</span>
          </div>
          <div class="info-item">
            <span class="label">课程类型：</span>
            <span class="value">{{ getCourseTypeText(task.course_type) }}</span>
          </div>
          <div class="info-item">
            <span class="label">任务价格：</span>
            <span class="value price">¥{{ task.price.amount }}/{{ getPriceUnitText(task.price.unit) }}</span>
          </div>
          <div class="info-item">
            <span class="label">支付方式：</span>
            <span class="value">{{ getPaymentMethodsText(task.payment_methods) }}</span>
          </div>
          <div class="info-item">
            <span class="label">总课时：</span>
            <span class="value">{{ task.schedule.total_hours }}小时</span>
          </div>
          <div class="info-item">
            <span class="label">偏好时间：</span>
            <span class="value">{{ formatPreferredTimes(task.schedule.preferred_times) }}</span>
          </div>
          <div class="info-item">
            <span class="label">教学材料：</span>
            <span class="value">{{ task.materials ? task.materials.join(', ') : '无' }}</span>
          </div>
          <div class="info-item">
            <span class="label">学科：</span>
            <span class="value">{{ getSubjectText(task.subject) }}</span>
          </div>
          <div class="info-item">
            <span class="label">年级：</span>
            <span class="value">{{ getGradeText(task.grade) }}</span>
          </div>
          <div class="info-item">
            <span class="label">难度：</span>
            <span class="value">{{ getLevelText(task.level) }}</span>
          </div>
          <div class="info-item">
            <span class="label">发布用户：</span>
            <div class="teacher-info">
              <img :src="task.user?.avatar_url || 'https://via.placeholder.com/40'" alt="用户头像" class="teacher-avatar">
              <span class="teacher-name">{{ task.user?.username || '未知用户' }}</span>
            </div>
          </div>
          <div class="info-item">
            <span class="label">发布时间：</span>
            <span class="value">{{ formatDate(task.created_at) }}</span>
          </div>
          <div class="info-item">
            <span class="label">地点：</span>
            <span class="value">{{ task.location.address }}</span>
          </div>
          <div class="info-item">
            <span class="label">开始时间：</span>
            <span class="value">{{ formatDate(task.schedule.start_date) }}</span>
          </div>
          <div class="info-item">
            <span class="label">课时时长：</span>
            <span class="value">{{ task.schedule.duration }}分钟</span>
          </div>
        </div>
        <div class="task-description">
          <h2>任务描述</h2>
          <p>{{ task.description }}</p>
        </div>
        <div class="task-objectives">
          <h2>教学目标</h2>
          <p>{{ task.objectives }}</p>
        </div>
        <div class="task-methods">
          <h2>教学方法</h2>
          <p>{{ task.teaching_methods }}</p>
        </div>
        <div class="task-commitments">
          <h2>时间承诺</h2>
          <p>{{ task.commitments }}</p>
        </div>
        <div class="task-requirements">
          <h2>任务要求</h2>
          <p>{{ task.requirements }}</p>
        </div>
        <div class="task-submission" v-if="task.status === 'active'">
          <h2>任务申请</h2>
          <form @submit.prevent="applyTask">
            <div class="form-item">
              <label for="application-content" class="form-label">申请理由</label>
              <textarea 
                id="application-content" 
                v-model="application.content" 
                class="form-textarea" 
                placeholder="请输入申请理由"
                rows="5"
                required
              ></textarea>
            </div>
            <div class="form-actions">
              <button type="submit" class="btn btn-primary" :disabled="loading">
                {{ loading ? '申请中...' : '申请任务' }}
              </button>
            </div>
          </form>
        </div>
        <div class="task-applications">
          <h2>申请记录</h2>
          <div v-if="applicationsLoading" class="loading-state">
            <p>加载申请记录中...</p>
          </div>
          <div v-else-if="applicationsError" class="error-state">
            <p>{{ applicationsError }}</p>
            <button class="btn btn-primary" @click="fetchTaskApplications">重新加载</button>
          </div>
          <div v-else-if="applications.length === 0" class="empty-state">
            <p>暂无申请记录</p>
          </div>
          <div v-else class="applications-list">
            <div v-for="item in applications" :key="item.id" class="application-item">
              <div class="application-header">
                <div class="application-user">
                  <img :src="item.user?.avatar_url || 'https://via.placeholder.com/40'" alt="用户头像" class="user-avatar">
                  <span class="user-name">{{ item.user?.username || '未知用户' }}</span>
                </div>
                <span class="application-status" :class="item.status">{{ getApplicationStatusText(item.status) }}</span>
              </div>
              <div class="application-content">
                <p>{{ item.content }}</p>
              </div>
              <div class="application-meta">
                <span class="application-time">{{ item.created_at }}</span>
              </div>
            </div>
          </div>
        </div>
        
        <!-- 评论部分 -->
        <div class="task-comments">
          <h2>评论</h2>
          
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
          <div v-if="commentsLoading" class="loading-state">
            <p>加载评论中...</p>
          </div>
          <div v-else-if="commentsError" class="error-state">
            <p>{{ commentsError }}</p>
            <button class="btn btn-primary" @click="fetchTaskComments">重新加载</button>
          </div>
          <div v-else-if="comments.length === 0" class="empty-state">
            <p>暂无评论</p>
          </div>
          <div v-else class="comments-list">
            <div v-for="comment in comments" :key="comment.id" class="comment-item">
              <div class="comment-header">
                <div class="comment-user">
                  <img :src="comment.user_avatar || 'https://via.placeholder.com/40'" alt="用户头像" class="user-avatar">
                  <span class="user-name">{{ comment.user_name || '未知用户' }}</span>
                </div>
                <div class="comment-rating">
                  <span 
                    v-for="star in 5" 
                    :key="star"
                    class="star" 
                    :class="{ active: star <= comment.rating }"
                  >★</span>
                </div>
              </div>
              <div class="comment-content">
                <p>{{ comment.content }}</p>
              </div>
              <div class="comment-meta">
                <span class="comment-time">{{ comment.created_at }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
      <div class="task-actions">
        <button v-if="task.status === 'active'" class="btn btn-primary" @click="applyTask">申请任务</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { taskApi, TaskStatus, TaskType, TeachType, CourseType, PriceUnit, ApplicationStatus } from '../../api/task'
import { commentAPI } from '../../api/comment'
import type { Task, Application } from '../../api/task'
import type { Comment, CommentResponse } from '../../api/comment'

const route = useRoute()
const loading = ref(false)
const error = ref('')
const application = ref({
  task_id: 0,
  content: '',
  price_offer: 0
})
const applications = ref<Application[]>([])
const applicationsLoading = ref(false)
const applicationsError = ref('')

// 评论相关状态
const comments = ref<Comment[]>([])
const commentsLoading = ref(false)
const commentsError = ref('')
const commentForm = ref({
  content: '',
  rating: 5
})
const commentSubmitting = ref(false)

// 任务数据
const task = ref<Task>({
  id: 0,
  user_id: 0,
  task_type: 'tutoring_request',
  teach_type: 'one_on_one',
  course_type: 'subject_coaching',
  title: '',
  description: '',
  subject: '',
  grade: '',
  level: '',
  objectives: '',
  teaching_methods: '',
  commitments: '',
  location: {
    address: '',
    latitude: 0,
    longitude: 0
  },
  schedule: {
    start_date: '',
    end_date: '',
    duration: 0,
    frequency: '',
    preferred_times: [],
    total_hours: 0
  },
  price: {
    amount: 0,
    unit: 'per_hour'
  },
  student_count: 0,
  requirements: '',
  status: 'active',
  applications_count: 0,
  created_at: '',
  updated_at: '',
  user: {
    id: 0,
    username: '',
    role: ''
  },
  payment_methods: [],
  materials: []
})

// 获取任务状态文本
const getStatusText = (status: TaskStatus | undefined) => {
  if (!status) {
    return '未知'
  }
  const statusMap: Record<TaskStatus, string> = {
    [TaskStatus.ACTIVE]: '活跃',
    [TaskStatus.PAUSED]: '暂停',
    [TaskStatus.COMPLETED]: '已完成',
    [TaskStatus.CANCELLED]: '已取消'
  }
  return statusMap[status] || status
}

// 获取任务类型文本
const getTaskTypeText = (taskType: TaskType | undefined) => {
  if (!taskType) {
    return '未知'
  }
  const taskTypeMap: Record<TaskType, string> = {
    [TaskType.TUTORING_REQUEST]: ' tutoring_request',
    [TaskType.TEACHING_OFFER]: ' teaching_offer'
  }
  return taskTypeMap[taskType] || taskType
}

// 获取授课类型文本
const getTeachTypeText = (teachType: TeachType | undefined) => {
  if (!teachType) {
    return '未知'
  }
  const teachTypeMap: Record<TeachType, string> = {
    [TeachType.ONE_ON_ONE]: '一对一',
    [TeachType.SMALL_GROUP]: '小组',
    [TeachType.LARGE_LECTURE]: '大课'
  }
  return teachTypeMap[teachType] || teachType
}

// 获取课程类型文本
const getCourseTypeText = (courseType: CourseType | undefined) => {
  if (!courseType) {
    return '未知'
  }
  const courseTypeMap: Record<CourseType, string> = {
    [CourseType.SUBJECT_COACHING]: '学科辅导',
    [CourseType.EXAM_PREPARATION]: '考试准备',
    [CourseType.INTEREST_DEVELOPMENT]: '兴趣发展',
    [CourseType.LANGUAGE_LEARNING]: '语言学习',
    [CourseType.SKILL_TRAINING]: '技能培训',
    [CourseType.OTHER]: '其他'
  }
  return courseTypeMap[courseType] || courseType
}

// 获取价格单位文本
const getPriceUnitText = (priceUnit: PriceUnit | undefined) => {
  if (!priceUnit) {
    return '未知'
  }
  const priceUnitMap: Record<PriceUnit, string> = {
    [PriceUnit.PER_HOUR]: '小时',
    [PriceUnit.PER_SESSION]: '课时',
    [PriceUnit.TOTAL]: '总计'
  }
  return priceUnitMap[priceUnit] || priceUnit
}

// 获取申请状态文本
const getApplicationStatusText = (status: ApplicationStatus) => {
  const statusMap: Record<ApplicationStatus, string> = {
    [ApplicationStatus.PENDING]: '待处理',
    [ApplicationStatus.ACCEPTED]: '已接受',
    [ApplicationStatus.REJECTED]: '已拒绝',
    [ApplicationStatus.CANCELLED]: '已取消'
  }
  return statusMap[status] || status
}

// 获取支付方式文本
const getPaymentMethodsText = (methods: string[] | undefined) => {
  if (!methods || !Array.isArray(methods) || methods.length === 0) {
    return '暂无支付方式'
  }
  const methodMap: Record<string, string> = {
    '微信支付': '微信',
    '支付宝': '支付宝',
    '银行转账': '银行转账',
    'wechat': '微信',
    'alipay': '支付宝',
    'bank': '银行转账'
  }
  return methods.map(method => methodMap[method] || method).join('、')
}

// 格式化偏好时间
const formatPreferredTimes = (preferredTimes: any[] | undefined) => {
  if (!preferredTimes || !Array.isArray(preferredTimes) || preferredTimes.length === 0) {
    return '暂无偏好时间'
  }
  return preferredTimes.map(time => {
    if (typeof time === 'string') {
      return time
    } else if (time && typeof time === 'object') {
      const day = time.day || ''
      const timeArray = time.time || []
      const timeStr = Array.isArray(timeArray) ? timeArray.join('-') : timeArray
      return day + (timeStr ? ' ' + timeStr : '')
    }
    return ''
  }).filter(Boolean).join(', ')
}

// 获取学科中文名称
const getSubjectText = (subject: string | undefined) => {
  if (!subject) return '未知学科'
  const subjectMap: Record<string, string> = {
    'math': '数学',
    'chinese': '语文',
    'english': '英语',
    'physics': '物理',
    'chemistry': '化学',
    'biology': '生物',
    'history': '历史',
    'geography': '地理',
    'politics': '政治',
    'computer': '计算机',
    'music': '音乐',
    'art': '美术',
    'pe': '体育',
    'other': '其他'
  }
  return subjectMap[subject] || subject
}

// 获取年级中文名称
const getGradeText = (grade: string | undefined) => {
  if (!grade) return '未知年级'
  const gradeMap: Record<string, string> = {
    'grade1': '一年级',
    'grade2': '二年级',
    'grade3': '三年级',
    'grade4': '四年级',
    'grade5': '五年级',
    'grade6': '六年级',
    'grade7': '七年级',
    'grade8': '八年级',
    'grade9': '九年级',
    'grade10': '高一',
    'grade11': '高二',
    'grade12': '高三',
    'university': '大学',
    'adult': '成人'
  }
  return gradeMap[grade] || grade
}

// 获取难度中文名称
const getLevelText = (level: string | undefined) => {
  if (!level) return '未知难度'
  const levelMap: Record<string, string> = {
    'beginner': '初级',
    'intermediate': '中级',
    'advanced': '高级',
    'expert': '专家'
  }
  return levelMap[level] || level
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

// 获取任务详情
const fetchTaskDetail = async () => {
  loading.value = true
  error.value = ''
  try {
    const taskId = Number(route.params.id)
    if (!taskId) {
      throw new Error('任务ID无效')
    }
    const response = await taskApi.getTaskDetail(taskId)
    if (response) {
      task.value = (response as any)
    }
  } catch (err) {
    console.error('获取任务详情失败:', err)
    error.value = '获取任务详情失败'
    // 使用备用数据
    task.value = {
      id: 1,
      user_id: 1,
      task_type: 'tutoring_request',
      teach_type: 'one_on_one',
      course_type: 'subject_coaching',
      title: '编程作业辅导',
      description: '完成第三章的编程练习，包括数组和对象的操作。要求：1. 实现数组的增删改查功能；2. 实现对象的属性操作；3. 编写测试用例验证功能正确性。',
      subject: '计算机',
      grade: '高中',
      level: '中级',
      objectives: '掌握编程基础',
      teaching_methods: '一对一辅导',
      commitments: '每周2次',
      location: {
        address: '北京市海淀区',
        latitude: 39.9042,
        longitude: 116.4074
      },
      schedule: {
        start_date: new Date().toISOString(),
        end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
        duration: 60,
        frequency: 'weekly',
        preferred_times: ['周六下午', '周日上午'],
        total_hours: 20
      },
      price: {
        amount: 100,
        unit: 'per_hour'
      },
      payment_methods: ['微信支付', '支付宝'],
      student_count: 1,
      requirements: '有编程基础，能够独立完成作业',
      status: 'active',
      applications_count: 0,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      user: {
        id: 1,
        username: 'teacher_123',
        role: 'teacher'
      }
    }
  } finally {
    loading.value = false
  }
}

// 申请任务
const applyTask = async () => {
  try {
    loading.value = true
    // 实际项目中这里会调用 API 申请任务
    const response = await taskApi.applyTask(task.value.id, {
      task_id: task.value.id,
      message: application.value.content,
      price_offer: application.value.price_offer
    })
    console.log('申请任务成功:', response)
    // 模拟申请成功
    task.value.status = 'paused'
    // 重新获取申请记录
    fetchTaskApplications()
  } catch (error) {
    console.error('申请任务失败:', error)
  } finally {
    loading.value = false
  }
}

// 获取任务的申请记录
const fetchTaskApplications = async () => {
  try {
    applicationsLoading.value = true
    const taskId = Number(route.params.id)
    if (!taskId) {
      throw new Error('任务ID无效')
    }
    const response = await taskApi.getTaskApplications(taskId, {
      page: 1,
      pageSize: 10
    })
    if (response) {
      applications.value = (response as any).list
    }
  } catch (err: any) {    
    // 检查是否为403无权限错误
    if (err.response && err.response.status === 403) {
      applicationsError.value = '不是任务所申请的用户，无权限'
    } else {
      applicationsError.value = '获取申请记录失败'
    }
  } finally {
    applicationsLoading.value = false
  }
}

// 获取任务评论
const fetchTaskComments = async () => {
  try {
    commentsLoading.value = true
    const taskId = Number(route.params.id)
    if (!taskId) {
      throw new Error('任务ID无效')
    }
    const response = await commentAPI.getTaskCommentsWithReplies(taskId, {
      page: 1,
      pageSize: 10
    })
    if (response) {
      comments.value = (response as any).list
    }
  } catch (err) {
    console.error('获取评论失败:', err)
    commentsError.value = '获取评论失败'
    // 使用备用数据
    comments.value = [
      {
        id: 1,
        object_id: task.value.id,
        object_type: 'task',
        user_id: 2,
        content: '这个任务很有意义，我很感兴趣',
        rating: 5,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        user_name: 'teacher_456',
        user_avatar: 'https://via.placeholder.com/40',
        parent_id: 0,
        course_id: 0
      }
    ]
  } finally {
    commentsLoading.value = false
  }
}

// 提交评论
const submitComment = async () => {
  try {
    commentSubmitting.value = true
    const taskId = Number(route.params.id)
    if (!taskId) {
      throw new Error('任务ID无效')
    }
    await commentAPI.createTaskComment(taskId, {
      content: commentForm.value.content,
      rating: commentForm.value.rating
    })
    // 清空表单
    commentForm.value.content = ''
    commentForm.value.rating = 5
    // 重新获取评论
    fetchTaskComments()
  } catch (error) {
    console.error('提交评论失败:', error)
  } finally {
    commentSubmitting.value = false
  }
}

onMounted(() => {
  fetchTaskDetail()
  fetchTaskApplications()
  fetchTaskComments()
})
</script>

<style scoped>
.task-detail {
  background-color: #f5f5f5;
  min-height: 100vh;
  padding: 20px;
}

.task-header {
  background-color: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  margin-bottom: 20px;
}

.task-title {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 12px;
}

.task-meta {
  display: flex;
  gap: 16px;
  align-items: center;
  flex-wrap: wrap;
}

.task-tags {
  display: flex;
  gap: 8px;
  margin-top: 12px;
  flex-wrap: wrap;
}

.task-tags .tag {
  padding: 2px 8px;
  background-color: #ecf5ff;
  border-radius: 10px;
  font-size: 12px;
  color: #409eff;
}

.task-status {
  padding: 2px 8px;
  border-radius: 10px;
  font-size: 12px;
  font-weight: 500;
}

.task-status.pending {
  background-color: #fdf6ec;
  color: #e6a23c;
}

.task-status.in_progress {
  background-color: #ecf5ff;
  color: #409eff;
}

.task-status.completed {
  background-color: #f0f9eb;
  color: #67c23a;
}

.task-deadline {
  font-size: 14px;
  color: #606266;
}

.task-content {
  background-color: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  margin-bottom: 20px;
}

.task-info {
  margin-bottom: 24px;
  padding-bottom: 24px;
  border-bottom: 1px solid #ebeef5;
}

.info-item {
  display: flex;
  margin-bottom: 12px;
  align-items: flex-start;
}

.label {
  width: 100px;
  color: #909399;
  font-size: 14px;
  flex-shrink: 0;
}

.value {
  color: #303133;
  font-size: 14px;
  flex: 1;
}

.value.price {
  color: #f56c6c;
  font-weight: 500;
  font-size: 16px;
}

.teacher-info {
  display: flex;
  align-items: center;
  flex: 1;
}

.teacher-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  margin-right: 8px;
}

.teacher-name {
  color: #303133;
  font-size: 14px;
}

.task-description,
.task-objectives,
.task-methods,
.task-commitments,
.task-requirements,
.task-submission {
  margin-bottom: 24px;
}

.task-description h2,
.task-objectives h2,
.task-methods h2,
.task-commitments h2,
.task-requirements h2,
.task-submission h2 {
  font-size: 18px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 12px;
}

.task-description p,
.task-objectives p,
.task-methods p,
.task-commitments p,
.task-requirements p {
  font-size: 14px;
  color: #606266;
  line-height: 1.5;
}

.loading-state,
.error-state {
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

.file-upload {
  margin-bottom: 12px;
}

.file-upload input[type="file"] {
  margin-bottom: 12px;
}

.file-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.file-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 12px;
  background-color: #f5f7fa;
  border-radius: 4px;
}

.file-name {
  font-size: 14px;
  color: #606266;
  flex: 1;
}

.file-remove {
  background: none;
  border: none;
  font-size: 18px;
  color: #f56c6c;
  cursor: pointer;
  padding: 0;
  width: 20px;
  height: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.form-actions {
  margin-top: 20px;
}

.task-actions {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
}

.btn {
  padding: 10px 20px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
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

.btn-primary:disabled {
  background-color: #c6e2ff;
  cursor: not-allowed;
}

.btn-default {
  background-color: #f5f7fa;
  color: #606266;
  border: 1px solid #dcdfe6;
}

.btn-default:hover {
  background-color: #e4e7ed;
}

/* 申请记录样式 */
.task-applications {
  margin-bottom: 24px;
}

.applications-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.application-item {
  padding: 16px;
  background-color: #f5f7fa;
  border-radius: 8px;
  border-left: 4px solid #409eff;
}

.application-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.application-user {
  display: flex;
  align-items: center;
}

.user-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  margin-right: 8px;
}

.user-name {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
}

.application-status {
  padding: 2px 8px;
  border-radius: 10px;
  font-size: 12px;
  font-weight: 500;
}

.application-status.pending {
  background-color: #fdf6ec;
  color: #e6a23c;
}

.application-status.accepted {
  background-color: #f0f9eb;
  color: #67c23a;
}

.application-status.rejected {
  background-color: #fef0f0;
  color: #f56c6c;
}

.application-status.cancelled {
  background-color: #f5f7fa;
  color: #909399;
}

.application-content {
  margin-bottom: 12px;
}

.application-content p {
  font-size: 14px;
  color: #606266;
  line-height: 1.5;
}

.application-meta {
  font-size: 12px;
  color: #909399;
}

.empty-state {
  padding: 40px 20px;
  text-align: center;
  color: #909399;
  font-size: 14px;
  background-color: #f5f7fa;
  border-radius: 8px;
}

/* 评论样式 */
.task-comments {
  margin-bottom: 24px;
}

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

.comments-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.comment-item {
  padding: 16px;
  background-color: #f5f7fa;
  border-radius: 8px;
  border-left: 4px solid #409eff;
}

.comment-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.comment-user {
  display: flex;
  align-items: center;
}

.comment-rating {
  display: flex;
  gap: 4px;
}

.comment-rating .star {
  font-size: 16px;
  cursor: default;
}

.comment-content {
  margin-bottom: 12px;
}

.comment-content p {
  font-size: 14px;
  color: #606266;
  line-height: 1.5;
}

.comment-meta {
  font-size: 12px;
  color: #909399;
}

@media (max-width: 768px) {
  .task-detail {
    padding: 12px;
  }
  
  .task-header,
  .task-content {
    padding: 16px;
  }
  
  .task-title {
    font-size: 20px;
  }
  
  .task-meta {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }
  
  .info-item {
    flex-direction: column;
    align-items: flex-start;
    gap: 4px;
  }
  
  .label {
    width: auto;
  }
  
  .task-actions {
    flex-direction: column;
  }
  
  .btn {
    width: 100%;
  }
}
</style>
