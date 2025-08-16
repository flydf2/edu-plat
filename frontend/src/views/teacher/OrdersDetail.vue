<template>
  <div class="orders-detail-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>接单管理详情</h1>
          <div class="header-actions">
            <el-button @click="goBack">返回列表</el-button>
          </div>
        </div>
        <p>查看学生发布的家教需求详细信息</p>
      </div>

      <!-- 加载状态 -->
      <div v-if="loading" class="loading-container">
        <el-loading :fullscreen="false" />
        <p>加载中...</p>
      </div>

      <!-- 错误状态 -->
      <div v-else-if="error" class="error-container">
        <el-alert :message="error" type="error" show-icon />
        <el-button type="primary" @click="fetchOrderDetail">重试</el-button>
      </div>

      <!-- 订单详情内容 -->
      <div v-else class="order-detail-content">
        <!-- 基本信息卡片 -->
        <el-card class="order-basic-info">
          <template #header>
            <span>基本信息</span>
          </template>
          <div class="order-basic-info-content">
            <div class="order-title-section">
              <h2>{{ order.title }}</h2>
              <div class="order-tags">
                <el-tag>{{ formatSubject(order.subject) }}</el-tag>
                <el-tag>{{ formatDifficulty(order.difficulty) }}</el-tag>
                <el-tag v-if="order.status === 'active'" type="success">招募中</el-tag>
                <el-tag v-else type="info">{{ formatStatus(order.status) }}</el-tag>
              </div>
            </div>
            <div class="order-meta">
              <div class="meta-item">
                <span class="meta-label">总课时：</span>
                <span class="meta-value">{{ order.total_hours }} 小时</span>
              </div>
              <div class="meta-item">
                <span class="meta-label">预算范围：</span>
                <span class="meta-value">{{ order.budget_range }}</span>
              </div>
              <div class="meta-item">
                <span class="meta-label">学生年级：</span>
                <span class="meta-value">{{ order.student_grade }}</span>
              </div>
              <div class="meta-item">
                <span class="meta-label">发布时间：</span>
                <span class="meta-value">{{ formatDate(order.created_at) }}</span>
              </div>
              <div class="meta-item">
                <span class="meta-label">申请截止：</span>
                <span class="meta-value">{{ order.deadline ? formatDate(order.deadline) : '暂无' }}</span>
              </div>
            </div>
          </div>
        </el-card>

        <!-- 地理位置 -->
        <el-card class="order-location">
          <template #header>
            <span>教学地点</span>
          </template>
          <div class="location-content">
            <div class="location-info">
              <div class="location-icon"><Location /></div>
              <div class="location-details">
                <div class="location-address">{{ order.location?.address || '暂无地址信息' }}</div>
                <div class="location-distance" v-if="order.distance">距离您约 {{ order.distance.toFixed(1) }} 公里</div>
              </div>
            </div>
            <div class="location-map" v-if="order.location?.latitude && order.location?.longitude">
              <!-- 地图组件将在这里渲染 -->
              <div class="map-placeholder">
                <p>地图加载中...</p>
              </div>
            </div>
          </div>
        </el-card>

        <!-- 任务描述 -->
        <el-card class="order-description">
          <template #header>
            <span>任务描述</span>
          </template>
          <div v-html="order.description" class="description-content"></div>
        </el-card>

        <!-- 申请信息 -->
        <el-card class="application-section">
          <template #header>
            <span>申请状态</span>
          </template>
          <div class="application-content">
            <div v-if="currentApplication" class="application-status">
              <div class="status-item">
                <span class="status-label">申请状态：</span>
                <span class="status-value" :class="currentApplication.status">
                  {{ applicationStatusMap[currentApplication.status] || currentApplication.status }}
                </span>
              </div>
              <div class="status-item" v-if="currentApplication.reject_reason">
                <span class="status-label">拒绝原因：</span>
                <span class="status-value reject-reason">{{ currentApplication.reject_reason }}</span>
              </div>
              <div class="status-item">
                <span class="status-label">申请时间：</span>
                <span class="status-value">{{ formatDate(currentApplication.applied_at) }}</span>
              </div>
            </div>
            <div v-else-if="canApplyForOrder(order)" class="apply-section">
              <p class="apply-hint">您可以申请此任务，点击下方按钮提交申请理由</p>
              <el-button type="primary" @click="openApplyDialog">申请接单</el-button>
            </div>
            <div v-else class="cannot-apply-section">
              <p class="cannot-apply-hint">
                {{ !canApplyForOrder(order) ? '该任务已关闭招募或已过申请截止日期' : '您已申请过此任务' }}
              </p>
            </div>
          </div>
        </el-card>

        <!-- 相关推荐 -->
        <el-card class="related-tasks">
          <template #header>
            <span>相关推荐</span>
          </template>
          <div class="related-tasks-list">
            <div v-if="relatedTasks.length > 0" class="tasks-grid">
              <el-card v-for="task in relatedTasks" :key="task.id" class="task-card" @click="goToTaskDetail(task.id)">
                <div class="task-card-content">
                  <h4 class="task-card-title">{{ task.title }}</h4>
                  <div class="task-card-meta">
                    <span class="task-card-subject">{{ formatSubject(task.subject) }}</span>
                    <span class="task-card-distance">{{ task.distance.toFixed(1) }} km</span>
                  </div>
                  <div class="task-card-budget">{{ task.budget_range }}</div>
                </div>
              </el-card>
            </div>
            <div v-else class="empty-related-tasks">
              <p>暂无相关任务推荐</p>
            </div>
          </div>
        </el-card>
      </div>
    </div>
  </div>

  <!-- 申请对话框 -->
  <el-dialog
    v-model="applyDialogVisible"
    title="申请接单"
    width="500px"
    :before-close="handleApplyDialogClose"
  >
    <div class="apply-dialog-content">
      <p class="apply-task-title">{{ order.title }}</p>
      <div class="apply-form">
        <el-form :model="applyForm" ref="applyFormRef" :rules="applyRules">
          <el-form-item prop="reason" label="申请理由">
            <el-input
              v-model="applyForm.reason"
              type="textarea"
              placeholder="请详细描述您的教学经验和优势，为什么您适合这个任务"
              :rows="5"
            />
          </el-form-item>
        </el-form>
      </div>
    </div>
    <template #footer>
      <span class="dialog-footer">
        <el-button @click="handleApplyDialogClose">取消</el-button>
        <el-button type="primary" @click="submitApplication" :loading="submittingApplication">提交申请</el-button>
      </span>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Location } from '@element-plus/icons-vue'
// 实际开发中应替换为真实API导入
const taskAPI = {
  getTaskDetail: async (taskId: number) => {
    // 模拟API请求
    return {
      id: taskId,
      title: `高中${['数学', '物理', '英语'][taskId % 3]}${['基础', '进阶', '竞赛'][(taskId + 1) % 3]}辅导`,
      subject: ['math', 'physics', 'english'][taskId % 3],
      difficulty: ['beginner', 'intermediate', 'advanced'][taskId % 3],
      total_hours: 10 + Math.floor(Math.random() * 20),
      budget_range: `${50 + Math.floor(Math.random() * 50)}-${100 + Math.floor(Math.random() * 100)}元/小时`,
      distance: parseFloat((Math.random() * 20).toFixed(1)),
      student_grade: `高一${taskId % 3 + 1}班`,
      created_at: new Date(Date.now() - Math.random() * 7 * 24 * 60 * 60 * 1000).toISOString(),
      status: 'active',
      deadline: new Date(Date.now() + Math.random() * 7 * 24 * 60 * 60 * 1000).toISOString(),
      location: {
        latitude: 39.9042 + Math.random() * 0.1 - 0.05,
        longitude: 116.4074 + Math.random() * 0.1 - 0.05,
        address: `北京市海淀区${['中关村', '五道口', '学院路', '西二旗'][taskId % 4]}${taskId + 1}号`
      },
      description: `<p>该任务要求教师具有丰富的教学经验，能够根据学生的学习情况制定个性化的教学计划，帮助学生提高成绩。</p>
        <p>具体要求：</p>
        <ul>
          <li>有相关科目教学经验2年以上</li>
          <li>能够制定详细的教学计划</li>
          <li>有耐心，善于与学生沟通</li>
          <li>能够提供相关证明材料</li>
        </ul>
        <p>教学内容可根据学生需求进行调整。</p>`
    }
  },
  getRelatedTasks: async (taskId: number, limit: number = 5) => {
    // 模拟API请求
    return {
      list: Array(limit).fill(0).map((_, index) => ({
        id: taskId * 100 + index + 1,
        title: `高中${['数学', '物理', '英语'][(taskId + index) % 3]}${['基础', '进阶', '竞赛'][(taskId + index + 1) % 3]}辅导`,
        subject: ['math', 'physics', 'english'][(taskId + index) % 3],
        difficulty: ['beginner', 'intermediate', 'advanced'][(taskId + index) % 3],
        total_hours: 10 + Math.floor(Math.random() * 20),
        budget_range: `${50 + Math.floor(Math.random() * 50)}-${100 + Math.floor(Math.random() * 100)}元/小时`,
        distance: parseFloat((Math.random() * 20).toFixed(1)),
        student_grade: `高一${(taskId + index) % 3 + 1}班`,
        created_at: new Date(Date.now() - Math.random() * 7 * 24 * 60 * 60 * 1000).toISOString(),
        status: 'active'
      }))
    }
  }
}

const applicationAPI = {
  getApplicationByTaskId: async (taskId: number) => {
    // 模拟API请求 - 随机返回是否已申请
    const hasApplied = Math.random() > 0.5
    if (hasApplied) {
      return {
        id: taskId * 10 + 1,
        task_id: taskId,
        status: ['pending', 'accepted'][Math.random() > 0.5 ? 0 : 1],
        applied_at: new Date(Date.now() - Math.random() * 3 * 24 * 60 * 60 * 1000).toISOString()
      }
    }
    return null
  },
  applyForTask: async (taskId: number, reason: string) => {
    // 模拟API请求
    return { success: true }
  }
}

type Task = {
  id: number
  title: string
  subject: string
  difficulty: string
  total_hours: number
  budget_range: string
  distance: number
  student_grade: string
  created_at: string
  status: string
  deadline?: string
  location?: {
    latitude: number
    longitude: number
    address: string
  }
  description?: string
}

type Application = {
  id: number
  task_id: number
  status: string
  reject_reason?: string
  applied_at: string
}

type ApplyForm = {
  reason: string
}

const router = useRouter()
const route = useRoute()
const orderId = Number(route.params.id)

// 状态定义
const loading = ref(false)
const error = ref('')
const order = ref<Task>({
  id: 0,
  title: '',
  subject: '',
  difficulty: '',
  total_hours: 0,
  budget_range: '',
  distance: 0,
  student_grade: '',
  created_at: '',
  status: '',
  description: '暂无任务描述'
})
const relatedTasks = ref<Task[]>([])
const currentApplication = ref<Application | null>(null)

// 申请表单状态
const applyDialogVisible = ref(false)
const applyForm = ref<ApplyForm>({
  reason: ''
})
const submittingApplication = ref(false)

// 映射表
const subjectMap: Record<string, string> = {
  'chinese': '语文',
  'math': '数学',
  'english': '英语',
  'physics': '物理',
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

const difficultyMap: Record<string, string> = {
  'beginner': '初级',
  'intermediate': '中级',
  'advanced': '高级',
  'expert': '专家级'
}

const statusMap: Record<string, string> = {
  'active': '招募中',
  'closed': '已关闭',
  'draft': '草稿'
}

const applicationStatusMap: Record<string, string> = {
  'pending': '待审核',
  'accepted': '已接受',
  'rejected': '已拒绝'
}

// 申请表单验证规则
const applyRules = {
  reason: [
    { required: true, message: '请输入申请理由', trigger: 'blur' },
    { min: 10, max: 500, message: '申请理由长度在10-500个字符之间', trigger: 'blur' }
  ]
}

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
  return subjectMap[subject] || subject
}

const formatDifficulty = (difficulty: string) => {
  return difficultyMap[difficulty] || difficulty
}

const formatStatus = (status: string) => {
  return statusMap[status] || status
}

// 判断是否可以申请某个任务
const canApplyForOrder = (order: Task) => {
  // 检查任务状态是否为招募中
  if (order.status !== 'active') {
    return false
  }
  
  // 检查是否已超过申请时间
  if (order.deadline && new Date(order.deadline) < new Date()) {
    return false
  }
  
  // 检查是否已经申请过
  if (currentApplication.value) {
    return false
  }
  
  // 可以添加更多的条件检查
  return true
}

// 获取订单详情
const fetchOrderDetail = async () => {
  try {
    loading.value = true
    error.value = ''
    
    // 获取订单详情
    const orderResponse = await taskAPI.getTaskDetail(orderId)
    order.value = orderResponse
    
    // 获取相关推荐任务
    const relatedTasksResponse = await taskAPI.getRelatedTasks(orderId)
    relatedTasks.value = relatedTasksResponse.list
    
    // 检查当前用户是否已申请此任务
    const applicationResponse = await applicationAPI.getApplicationByTaskId(orderId)
    currentApplication.value = applicationResponse
  } catch (err: any) {
    error.value = '获取订单详情失败：' + (err.message || '未知错误')
    ElMessage.error(error.value)
  } finally {
    loading.value = false
  }
}

// 提交申请
const submitApplication = async () => {
  try {
    submittingApplication.value = true
    
    // 提交申请
    await applicationAPI.applyForTask(orderId, applyForm.value.reason)
    
    ElMessage.success('申请提交成功')
    applyDialogVisible.value = false
    
    // 刷新申请状态
    const applicationResponse = await applicationAPI.getApplicationByTaskId(orderId)
    currentApplication.value = applicationResponse
  } catch (err: any) {
    ElMessage.error('申请提交失败：' + (err.message || '未知错误'))
  } finally {
    submittingApplication.value = false
  }
}

// 打开申请对话框
const openApplyDialog = () => {
  applyForm.value = {
    reason: ''
  }
  applyDialogVisible.value = true
}

// 关闭申请对话框
const handleApplyDialogClose = () => {
  applyDialogVisible.value = false
}

// 返回列表页
const goBack = () => {
  router.push('/teacher/orders')
}

// 跳转到其他任务详情
const goToTaskDetail = (taskId: number) => {
  router.push(`/teacher/orders/${taskId}`)
}

// 组件挂载时加载数据
onMounted(() => {
  fetchOrderDetail()
})
</script>

<style scoped lang="scss">
.orders-detail-page {
  min-height: 100vh;
  background-color: #f5f7fa;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  margin-bottom: 20px;
  .header-content {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 10px;
    h1 {
      font-size: 24px;
      font-weight: 600;
      color: #303133;
      margin: 0;
    }
  }
  p {
    font-size: 14px;
    color: #606266;
  }
}

.loading-container, .error-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px 20px;
  min-height: 300px;
  p {
    margin-top: 10px;
    color: #909399;
  }
}

.error-container {
  .el-alert {
    margin-bottom: 20px;
    width: 100%;
    max-width: 600px;
  }
}

.order-detail-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

/* 基本信息卡片 */
.order-basic-info {
  background-color: white;
  border-radius: 8px;
  .order-basic-info-content {
    .order-title-section {
      margin-bottom: 20px;
      h2 {
        font-size: 20px;
        font-weight: 600;
        color: #303133;
        margin: 0 0 10px 0;
      }
      .order-tags {
        display: flex;
        gap: 10px;
        flex-wrap: wrap;
      }
    }
    .order-meta {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
      gap: 15px;
      .meta-item {
        display: flex;
        .meta-label {
          color: #909399;
          font-size: 14px;
          min-width: 80px;
        }
        .meta-value {
          color: #303133;
          font-size: 14px;
          flex: 1;
        }
      }
    }
  }
}

/* 教学地点 */
.order-location {
  background-color: white;
  border-radius: 8px;
  .location-content {
    display: flex;
    gap: 20px;
    align-items: flex-start;
    .location-info {
      flex: 1;
      display: flex;
      gap: 10px;
      align-items: flex-start;
      .location-icon {
        color: #f56c6c;
        margin-top: 2px;
      }
      .location-details {
        flex: 1;
        .location-address {
          font-size: 16px;
          color: #303133;
          margin-bottom: 4px;
        }
        .location-distance {
          font-size: 14px;
          color: #606266;
        }
      }
    }
    .location-map {
      width: 300px;
      height: 200px;
      background-color: #f5f7fa;
      border-radius: 4px;
      display: flex;
      align-items: center;
      justify-content: center;
      .map-placeholder {
        color: #909399;
        font-size: 14px;
      }
    }
  }
}

/* 任务描述 */
.order-description {
  background-color: white;
  border-radius: 8px;
  .description-content {
    padding: 10px 0;
    line-height: 1.8;
    color: #303133;
    font-size: 14px;
    /* 富文本内容样式 */
    h1, h2, h3, h4, h5, h6 {
      margin: 16px 0 8px 0;
      font-weight: 600;
    }
    p {
      margin-bottom: 12px;
    }
    ul, ol {
      margin-left: 24px;
      margin-bottom: 12px;
    }
    li {
      margin-bottom: 4px;
    }
    img {
      max-width: 100%;
      margin: 10px 0;
    }
  }
}

/* 申请信息 */
.application-section {
  background-color: white;
  border-radius: 8px;
  .application-content {
    padding: 10px 0;
    .application-status {
      .status-item {
        display: flex;
        margin-bottom: 10px;
        .status-label {
          color: #909399;
          font-size: 14px;
          min-width: 80px;
        }
        .status-value {
          color: #303133;
          font-size: 14px;
          flex: 1;
        }
        .status-value.pending {
          color: #e6a23c;
        }
        .status-value.accepted {
          color: #67c23a;
        }
        .status-value.rejected {
          color: #f56c6c;
        }
        .status-value.reject-reason {
          color: #f56c6c;
        }
      }
    }
    .apply-section {
      display: flex;
      flex-direction: column;
      align-items: center;
      padding: 20px;
      text-align: center;
      .apply-hint {
        margin-bottom: 20px;
        color: #606266;
      }
    }
    .cannot-apply-section {
      padding: 20px;
      text-align: center;
      .cannot-apply-hint {
        color: #909399;
      }
    }
  }
}

/* 相关推荐 */
.related-tasks {
  background-color: white;
  border-radius: 8px;
  .related-tasks-list {
    padding: 10px 0;
    .tasks-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
      gap: 15px;
    }
    .task-card {
      cursor: pointer;
      transition: all 0.3s;
      &:hover {
        transform: translateY(-2px);
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
      }
      .task-card-content {
        .task-card-title {
          font-size: 16px;
          font-weight: 500;
          color: #303133;
          margin-bottom: 10px;
          overflow: hidden;
          text-overflow: ellipsis;
          white-space: nowrap;
        }
        .task-card-meta {
          display: flex;
          justify-content: space-between;
          margin-bottom: 8px;
          .task-card-subject {
            font-size: 14px;
            color: #606266;
          }
          .task-card-distance {
            font-size: 14px;
            color: #909399;
          }
        }
        .task-card-budget {
          font-size: 14px;
          color: #f56c6c;
          font-weight: 500;
        }
      }
    }
    .empty-related-tasks {
      padding: 40px 20px;
      text-align: center;
      color: #909399;
    }
  }
}

/* 申请对话框 */
.apply-dialog-content {
  .apply-task-title {
    font-size: 16px;
    font-weight: 500;
    color: #303133;
    margin-bottom: 15px;
    padding-bottom: 10px;
    border-bottom: 1px solid #ebeef5;
  }
  .apply-form {
    .el-form-item {
      margin-bottom: 0;
    }
  }
}

@media (max-width: 768px) {
  .page-header .header-content {
    flex-direction: column;
    align-items: stretch;
    gap: 15px;
  }
  .order-meta {
    grid-template-columns: 1fr !important;
  }
  .location-content {
    flex-direction: column;
  }
  .location-map {
    width: 100% !important;
  }
  .tasks-grid {
    grid-template-columns: 1fr !important;
  }
}
</style>