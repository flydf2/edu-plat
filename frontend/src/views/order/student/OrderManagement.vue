<template>
  <div class="order-management-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>我的订单</h1>
        </div>
        <p>查看和管理您的家教订单</p>
      </div>

      <div class="order-filter-container">
        <el-card class="filter-card">
          <div class="search-form">
            <el-input
              v-model="searchQuery"
              placeholder="搜索教师姓名或课程名称"
              class="search-input"
              :prefix-icon="Search"
            />
            <el-select
              v-model="statusFilter"
              placeholder="订单状态"
              class="status-select"
            >
              <el-option label="全部" value=""></el-option>
              <el-option label="待接单" value="pending"></el-option>
              <el-option label="进行中" value="in_progress"></el-option>
              <el-option label="已完成" value="completed"></el-option>
              <el-option label="已取消" value="cancelled"></el-option>
            </el-select>
            <el-button type="primary" @click="searchOrders">搜索</el-button>
            <el-button @click="resetFilters">重置</el-button>
          </div>
        </el-card>
      </div>

      <div class="order-stats-container">
        <div class="stats-grid">
          <el-statistic
            :value="pendingOrders"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">待接单</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="inProgressOrders"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">进行中</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="completedOrders"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">已完成</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="totalSpent"
            :precision="2"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">总支出 (元)</span>
            </template>
          </el-statistic>
        </div>
      </div>

      <div class="orders-container">
        <el-card class="orders-card">
          <template #header>
            <div class="card-header">
              <span>订单列表</span>
              <el-button type="text" @click="refreshOrders" :loading="isRefreshing">
                <el-icon><Refresh /></el-icon> 刷新
              </el-button>
            </div>
          </template>

          <!-- 加载状态 -->
          <div v-if="loading" class="loading-container">
            <el-loading :fullscreen="false" />+
            <p>加载中...</p>
          </div>

          <!-- 空状态 -->
          <div v-else-if="orders.length === 0" class="empty-state">
            <el-empty description="暂无订单" />
            <el-button type="primary" @click="createNewOrder">发布新需求</el-button>
          </div>

          <!-- 订单列表 -->
          <div v-else class="orders-table-container">
            <el-table
              :data="orders"
              style="width: 100%"
              border
              size="medium"
              :row-class-name="tableRowClassName"
              @row-click="handleRowClick"
            >
              <el-table-column prop="id" label="订单编号" width="100" />
              <el-table-column prop="teacher_name" label="教师姓名" width="120" />
              <el-table-column prop="subject" label="科目" width="100" :formatter="formatSubject" />
              <el-table-column prop="total_hours" label="总课时" width="80" />
              <el-table-column prop="hourly_rate" label="小时单价" width="100" :formatter="formatPrice" />
              <el-table-column prop="total_price" label="订单总价" width="100" :formatter="formatPrice" />
              <el-table-column prop="status" label="订单状态" width="100" :formatter="formatStatus" />
              <el-table-column prop="created_at" label="创建时间" width="160" :formatter="formatDate" />
              <el-table-column label="操作" width="180" fixed="right">
                <template #default="scope">
                  <div class="action-buttons">
                    <el-button type="primary" size="small" @click="viewOrderDetail(scope.row.id)">详情</el-button>
                    <el-button type="success" size="small" @click="confirmOrder(scope.row.id)" v-if="scope.row.status === 'pending'">确认接单</el-button>
                    <el-button type="warning" size="small" @click="cancelOrder(scope.row.id)" v-if="scope.row.status === 'pending' || scope.row.status === 'in_progress'">取消订单</el-button>
                    <el-button type="info" size="small" @click="leaveReview(scope.row.id)" v-if="scope.row.status === 'completed' && !scope.row.reviewed">评价</el-button>
                  </div>
                </template>
              </el-table-column>
            </el-table>

            <!-- 分页 -->
            <div class="pagination-container">
              <el-pagination
                v-model:current-page="currentPage"
                v-model:page-size="pageSize"
                :page-sizes="[10, 20, 50, 100]"
                layout="total, sizes, prev, pager, next, jumper"
                :total="totalCount"
                @size-change="handleSizeChange"
                @current-change="handleCurrentChange"
              />
            </div>
          </div>
        </el-card>
      </div>

      <!-- 订单详情弹窗 -->
      <el-dialog
        v-model="detailDialogVisible"
        title="订单详情"
        width="700px"
        :before-close="handleDetailDialogClose"
      >
        <div v-if="selectedOrder" class="order-detail-container">
          <div class="detail-header">
            <h3>订单 #{{ selectedOrder?.id }} - {{ formatSubject(selectedOrder?.subject || '') }}</h3>
            <el-tag :type="getStatusTagType(selectedOrder?.status || '')">{{ formatStatus(selectedOrder?.status || '') }}</el-tag>
          </div>
          <div class="detail-content">
            <div class="detail-section">
              <h4>订单信息</h4>
              <div class="info-grid">
                <div class="info-item">
                  <span class="info-label">订单编号:</span>
                  <span class="info-value">{{ selectedOrder.id }}</span>
                </div>
                <div class="info-item">
                  <span class="info-label">创建时间:</span>
                  <span class="info-value">{{ formatDate(selectedOrder.created_at) }}</span>
                </div>
                <div class="info-item">
                  <span class="info-label">总课时:</span>
                  <span class="info-value">{{ selectedOrder.total_hours }} 小时</span>
                </div>
                <div class="info-item">
                  <span class="info-label">小时单价:</span>
                  <span class="info-value">{{ formatPrice(selectedOrder?.hourly_rate || 0) }}</span>
                </div>
                <div class="info-item">
                  <span class="info-label">订单总价:</span>
                  <span class="info-value">{{ formatPrice(selectedOrder?.items?.[0]?.price || 0) }}</span>
                </div>
                <div class="info-item">
                  <span class="info-label">支付状态:</span>
                  <span class="info-value">已支付</span>
                </div>
              </div>
            </div>
            <div class="detail-section">
              <h4>教师信息</h4>
              <div class="teacher-info">
                <div class="teacher-avatar">
                  <img :src="selectedOrder.teacher_avatar || 'https://picsum.photos/200/200'" alt="教师头像">
                </div>
                <div class="teacher-details">
                  <h5>{{ selectedOrder?.teacher_name }}</h5>
                  <p class="teacher-subject">{{ formatSubject(selectedOrder?.subject || '') }} - {{ formatDifficulty(selectedOrder?.difficulty || '') }}</p>
                  <div class="teacher-rating">
                    <el-rate v-model="selectedOrder.teacher_rating" disabled :max="5" />
                    <span class="rating-text">({{ selectedOrder.teacher_rating || 0 }}分)</span>
                  </div>
                  <p class="teacher-experience">教学经验: {{ selectedOrder.teacher_experience }}年</p>
                </div>
              </div>
            </div>
            <div class="detail-section">
              <h4>课程安排</h4>
              <div class="schedule-list">
                <div v-for="(session, index) in selectedOrder.schedule" :key="index" class="schedule-item">
                  <div class="schedule-date">{{ formatDate(session.start_time || '') }}</div>
                  <div class="schedule-time">{{ session.start_time }} - {{ session.end_time }}</div>
                  <div class="schedule-status" :class="session.status === 'completed' ? 'status-completed' : session.status === 'upcoming' ? 'status-upcoming' : 'status-cancelled'">{{ formatSessionStatus(session.status) }}</div>
                </div>
              </div>
            </div>
            <div class="detail-section" v-if="selectedOrder.reviewed">
              <h4>我的评价</h4>
              <div class="review-info">
                <div class="review-rating">
                  <el-rate v-model="selectedOrder.review_rating" disabled :max="5" />
                </div>
                <p class="review-content">{{ selectedOrder.review_content }}</p>
              </div>
            </div>
          </div>
        </div>
        <template #footer>
          <span class="dialog-footer">
            <el-button @click="detailDialogVisible = false">关闭</el-button>
            <el-button type="success" @click="confirmOrder(selectedOrder?.id || 0)" v-if="selectedOrder && selectedOrder.status === 'pending'"></el-button>
            <el-button type="warning" @click="cancelOrder(selectedOrder?.id || 0)" v-if="selectedOrder && ['pending', 'in_progress'].includes(selectedOrder.status)">取消订单</el-button>
            <el-button type="info" @click="leaveReview(selectedOrder?.id || 0)" v-if="selectedOrder && selectedOrder.status === 'completed' && !selectedOrder.reviewed">评价</el-button>
          </span>
        </template>
      </el-dialog>

      <!-- 评价弹窗 -->
      <el-dialog
        v-model="reviewDialogVisible"
        title="评价教师"
        width="500px"
        :before-close="handleReviewDialogClose"
      >
        <div class="review-form-container">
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
        </div>
        <template #footer>
          <span class="dialog-footer">
            <el-button @click="reviewDialogVisible = false">取消</el-button>
            <el-button type="primary" @click="submitReview" :loading="isSubmittingReview">提交评价</el-button>
          </span>
        </template>
      </el-dialog>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Refresh, Location, Clock, Bookmark, Star } from '@element-plus/icons-vue'
// 导入真实的订单API
import { orderAPI } from '@/api/order'
import type { Order, OrderStatus, LessonRecord } from '@/api/order'

// 扩展订单接口以适应页面显示需求
interface ExtendedOrder extends Order {
  teacher_name?: string
  teacher_avatar?: string
  teacher_rating?: number
  teacher_experience?: number
  subject?: string
  difficulty?: string
  total_hours?: number
  hourly_rate?: number
  reviewed?: boolean
  review_rating?: number
  review_content?: string
  schedule?: LessonRecord[]
}

// 课时状态映射
const sessionStatusMap: Record<string, string> = {
  'completed': '已完成',
  'upcoming': '待上课',
  'cancelled': '已取消'
}

const router = useRouter()

// 状态定义
const loading = ref(false)
const isRefreshing = ref(false)
const orders = ref<ExtendedOrder[]>([])
const totalCount = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const searchQuery = ref('')
const statusFilter = ref<string>('')
const detailDialogVisible = ref(false)
const selectedOrder = ref<ExtendedOrder | null>(null)
const reviewDialogVisible = ref(false)
const reviewRating = ref(5)
const reviewContent = ref('')
const isSubmittingReview = ref(false)

// 统计数据
const pendingOrders = computed(() => orders.value.filter(order => order.status === 'pending').length)
const inProgressOrders = computed(() => orders.value.filter(order => order.status === 'in_progress').length)
const completedOrders = computed(() => orders.value.filter(order => order.status === 'completed').length)
const totalSpent = computed(() => orders.value.reduce((sum, order) => sum + (order.items?.[0]?.price || 0), 0))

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

// 获取日期部分
const getDatePart = (dateString: string) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit'
  }).format(date)
}

// 获取时间部分
const getTimePart = (dateString: string) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return new Intl.DateTimeFormat('zh-CN', {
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

const formatStatus = (status: string) => {
  const statusMap: Record<string, string> = {
    'pending': '待接单',
    'in_progress': '进行中',
    'completed': '已完成',
    'cancelled': '已取消'
  }
  return statusMap[status] || status
}

const formatSessionStatus = (status: string) => {
  return sessionStatusMap[status] || status
}

const formatPrice = (price: number) => {
  return `¥${price.toFixed(2)}`
}

const getStatusTagType = (status: string) => {
  const typeMap: Record<string, string> = {
    'pending': 'info',
    'in_progress': 'primary',
    'completed': 'success',
    'cancelled': 'danger'
  }
  return typeMap[status] || 'default'
}

// 表格行样式
const tableRowClassName = ({ row }: { row: Order }) => {
  switch (row.status) {
    case 'pending':
      return 'row-pending'
    case 'in_progress':
      return 'row-in-progress'
    case 'completed':
      return 'row-completed'
    case 'cancelled':
      return 'row-cancelled'
    default:
      return ''
  }
}

// 获取订单列表
const fetchOrders = async (page: number = 1, size: number = 10, refresh: boolean = false) => {
  try {
    if (refresh) {
      isRefreshing.value = true
    } else {
      loading.value = true
    }

    const params = {
      page,
      pageSize: size,
      status: statusFilter.value ? statusFilter.value : undefined
    }

    const response = await orderAPI.getOrderList(params)
    // 处理API返回的数据，适配页面显示
    const data = response.data as { list: Order[], total: number }
    orders.value = data.list.map((order: Order) => {
      // 尝试获取课时记录
      let lessons: LessonRecord[] = []
      try {
        // 注意：这是一个同步操作的尝试，实际项目中应该在获取订单后异步获取课时记录
        // 为了避免过多的API调用，这里只是简单地设置空数组
        lessons = []
      } catch (error) {
        console.error('获取课时记录失败:', error)
      }

      return {
        ...order,
        teacher_name: order.items?.[0]?.course_title ? `教师_${order.id}` : '未知教师',
        subject: order.items?.[0]?.course_title || '未知科目',
        total_hours: 0,
        hourly_rate: order.items?.[0]?.price || 0,
        reviewed: false,
        schedule: lessons
      } as ExtendedOrder
    })
    totalCount.value = data.total
  } catch (error: any) {
    ElMessage.error('获取订单列表失败：' + (error.message || '未知错误'))
  } finally {
    loading.value = false
    isRefreshing.value = false
  }
}

// 搜索订单
const searchOrders = () => {
  currentPage.value = 1
  fetchOrders(1, pageSize.value)
}

// 重置筛选条件
const resetFilters = () => {
  searchQuery.value = ''
  statusFilter.value = ''
  currentPage.value = 1
  fetchOrders(1, pageSize.value)
}

// 刷新订单列表
const refreshOrders = () => {
  fetchOrders(currentPage.value, pageSize.value, true)
}

// 分页处理
const handleSizeChange = (size: number) => {
  pageSize.value = size
  fetchOrders(1, size)
}

const handleCurrentChange = (current: number) => {
  currentPage.value = current
  fetchOrders(current, pageSize.value)
}

// 查看订单详情
const viewOrderDetail = (orderId: number) => {
  const order = orders.value.find(o => o.id === orderId)
  if (order) {
    selectedOrder.value = order
    detailDialogVisible.value = true
  }
}

// 处理行点击事件
const handleRowClick = (row: Order) => {
  selectedOrder.value = row
  detailDialogVisible.value = true
}

// 处理详情对话框关闭
const handleDetailDialogClose = () => {
  detailDialogVisible.value = false
  selectedOrder.value = null
}

// 确认接单
const confirmOrder = async (orderId: number) => {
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
        await orderAPI.confirmOrder(orderId)
        ElMessage.success('已确认接单')
        fetchOrders(currentPage.value, pageSize.value)
        detailDialogVisible.value = false
      } catch (error: any) {
        ElMessage.error('操作失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 取消订单
const cancelOrder = async (orderId: number) => {
  ElMessageBox.prompt(
    '请输入取消订单的原因：',
    '取消订单',
    {
      confirmButtonText: '确认取消',
      cancelButtonText: '取消',
      inputType: 'textarea',
      inputPlaceholder: '请简要描述取消订单的原因',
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
        // 注意：真实的cancelOrder API可能不接受原因参数，这里需要根据实际API调整
        await orderAPI.cancelOrder(orderId)
        ElMessage.success('订单已取消')
        fetchOrders(currentPage.value, pageSize.value)
        detailDialogVisible.value = false
      } catch (error: any) {
        ElMessage.error('操作失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 评价教师功能
// 注意：当前API中没有找到专门的评价教师的方法，这里使用模拟功能
const leaveReview = (orderId: number) => {
  const order = orders.value.find(o => o.id === orderId)
  if (order) {
    selectedOrder.value = order
    reviewRating.value = 5
    reviewContent.value = ''
    reviewDialogVisible.value = true
  }
}

// 处理评价对话框关闭
const handleReviewDialogClose = () => {
  reviewDialogVisible.value = false
}

// 提交评价
const submitReview = async () => {
  if (!selectedOrder) return

  if (reviewContent.value.trim().length < 10) {
    ElMessage.warning('评价内容至少10个字符')
    return
  }

  try {
    isSubmittingReview.value = true
    // 模拟API请求，因为当前API中没有找到专门的评价教师的方法
    await new Promise(resolve => setTimeout(resolve, 500))
    ElMessage.success('评价提交成功')
    // 更新本地状态
    if (selectedOrder.value) {
      // 创建新对象以触发响应式更新
      selectedOrder.value = {
        ...selectedOrder.value,
        reviewed: true,
        review_rating: reviewRating.value,
        review_content: reviewContent.value
      }
    }
    reviewDialogVisible.value = false
    detailDialogVisible.value = false
  } catch (error: any) {
    ElMessage.error('评价提交失败：' + (error.message || '未知错误'))
  } finally {
    isSubmittingReview.value = false
  }
}

// 发布新需求
const createNewOrder = () => {
  router.push('/student/create-order')
}

// 组件挂载时加载数据
onMounted(() => {
  fetchOrders()
})
</script>

<style scoped lang="scss">
.order-management-page {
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

// 筛选表单样式
.search-form {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
  .search-input {
    width: 250px;
  }
  .status-select {
    width: 150px;
  }
}

// 响应式调整
@media (max-width: 768px) {
  .search-form {
    flex-direction: column;
    align-items: stretch;
    .search-input,
    .status-select {
      width: 100%;
    }
  }
}

// 统计卡片样式
.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
  margin-bottom: 20px;
  .stat-card {
    background-color: #fff;
    border-radius: 8px;
    padding: 15px;
    text-align: center;
    box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.08);
    .stat-label {
      font-size: 14px;
      color: #909399;
    }
  }
}

// 空状态样式
.empty-state {
  padding: 40px 0;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 20px;
}

// 加载状态样式
.loading-container {
  padding: 40px 0;
  text-align: center;
}

// 表格样式
.orders-table-container {
  .el-table {
    margin-bottom: 20px;
  }
}

// 表格行样式
.row-pending {
  background-color: #edf2fc;
}

.row-in-progress {
  background-color: #f0f9eb;
}

.row-completed {
  background-color: #fef0f0;
}

.row-cancelled {
  background-color: #f5f5f5;
  color: #999;
}

// 表格行悬停样式
.el-table__row:hover {
  background-color: #f5f7fa !important;
}

// 操作按钮样式
.action-buttons {
  display: flex;
  gap: 6px;
}

// 分页样式
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

// 订单详情弹窗样式
.order-detail-container {
  padding: 10px 0;
}

.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding-bottom: 10px;
  border-bottom: 1px solid #eee;
}

.detail-content {
  .detail-section {
    margin-bottom: 20px;
    h4 {
      margin-bottom: 10px;
      font-size: 16px;
      color: #303133;
      font-weight: 500;
    }
  }
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 15px;
}

.info-item {
  .info-label {
    color: #606266;
    margin-right: 8px;
  }
  .info-value {
    color: #303133;
    font-weight: 500;
  }
}

.teacher-info {
  display: flex;
  gap: 15px;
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
    h5 {
      margin: 0 0 8px 0;
      font-size: 16px;
      color: #303133;
    }
    .teacher-subject {
      color: #606266;
      margin-bottom: 8px;
    }
    .teacher-rating {
      display: flex;
      align-items: center;
      margin-bottom: 8px;
      .rating-text {
        margin-left: 8px;
        color: #909399;
      }
    }
    .teacher-experience {
      color: #606266;
    }
  }
}

.schedule-list {
  .schedule-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 10px;
    border-bottom: 1px dashed #eee;
    .schedule-date {
      flex: 2;
    }
    .schedule-time {
      flex: 2;
    }
    .schedule-status {
      flex: 1;
      text-align: right;
      &.status-completed {
        color: #67c23a;
      }
      &.status-upcoming {
        color: #4096ff;
      }
      &.status-cancelled {
        color: #f56c6c;
      }
    }
  }
}

.review-info {
  .review-rating {
    margin-bottom: 10px;
  }
  .review-content {
    color: #606266;
    line-height: 1.6;
  }
}

// 评价弹窗样式
.review-form-container {
  .review-rating {
    display: flex;
    align-items: center;
    margin-bottom: 15px;
    span {
      margin-right: 10px;
      color: #606266;
    }
  }
}
</style>