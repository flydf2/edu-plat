<template>
  <div class="orders-container">
    <!-- 页面头部 -->
    <div class="page-header">
      <h1>接单管理</h1>
      <div class="header-actions">
        <el-button type="primary" @click="refreshOrders">
          <el-icon><Refresh /></el-icon> 刷新
        </el-button>
      </div>
    </div>

    <!-- 搜索筛选区域 -->
    <div class="filter-section">
      <el-card>
        <el-form :inline="true" :model="searchForm" class="search-form">
          <el-form-item label="关键词搜索">
            <el-input v-model="searchForm.keyword" placeholder="搜索任务标题/科目" />
          </el-form-item>
          <el-form-item label="科目">
            <el-select v-model="searchForm.subject" placeholder="选择科目" style="width: 180px;">
              <el-option label="全部" value="" />
              <el-option label="语文" value="chinese" />
              <el-option label="数学" value="math" />
              <el-option label="英语" value="english" />
              <el-option label="物理" value="physics" />
              <el-option label="化学" value="chemistry" />
              <el-option label="生物" value="biology" />
              <el-option label="历史" value="history" />
              <el-option label="地理" value="geography" />
              <el-option label="政治" value="politics" />
            </el-select>
          </el-form-item>
          <el-form-item label="年级">
            <el-select v-model="searchForm.grade" placeholder="选择年级" style="width: 180px;">
              <el-option label="全部" value="" />
              <el-option label="小学" value="primary_school" />
              <el-option label="初中" value="middle_school" />
              <el-option label="高中" value="high_school" />
            </el-select>
          </el-form-item>
          <el-form-item label="任务状态">
            <el-select v-model="searchForm.status" placeholder="选择任务状态" style="width: 180px;">
              <el-option label="全部" value="" />
              <el-option label="可接单" value="active" />
              <el-option label="已完成" value="completed" />
              <el-option label="已取消" value="cancelled" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="searchOrders">搜索</el-button>
          </el-form-item>
          <el-form-item>
            <el-button @click="resetFilters">重置</el-button>
          </el-form-item>
        </el-form>

        <div class="advanced-filter">
          <el-button type="primary" plain @click="openMapDialog">
            <el-icon><MapLocation /></el-icon> 地图筛选
          </el-button>
        </div>
      </el-card>
    </div>

    <!-- 统计卡片 -->
    <div class="stats-section">
      <div class="stats-grid">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-number">{{ stats.availableTasks }}</div>
            <div class="stat-label">可接单数量</div>
          </div>
        </el-card>
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-number">{{ stats.appliedTasks }}</div>
            <div class="stat-label">已申请任务</div>
          </div>
        </el-card>
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-number">{{ stats.inProgressTasks }}</div>
            <div class="stat-label">进行中任务</div>
          </div>
        </el-card>
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-number">{{ stats.completedTasks }}</div>
            <div class="stat-label">已完成任务</div>
          </div>
        </el-card>
      </div>
    </div>

    <!-- 任务列表 -->
    <div class="order-list-section">
      <el-card>
        <el-table v-loading="loading" :data="ordersData" style="width: 100%" :row-class-name="getRowClass">
          <el-table-column prop="id" label="任务ID" width="80" />
          <el-table-column prop="title" label="任务标题" min-width="200">
            <template #default="scope">
              <span class="task-title" @click="viewOrderDetail(scope.row)">{{ scope.row.title }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="grade" label="年级" width="100">
            <template #default="scope">
              <span :class="`grade-tag ${scope.row.grade}`">
                {{ formatGrade(scope.row.grade) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column prop="subject" label="科目" width="100">
            <template #default="scope">
              <span>{{ formatSubject(scope.row.subject) }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="grade" label="难度" width="100">
            <template #default="scope">
              <span :class="`difficulty-tag ${scope.row.grade}`">
                {{ formatDifficulty(scope.row.grade) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column prop="duration" label="课时" width="80" />
          <el-table-column prop="price" label="价格" width="100">
            <template #default="scope">
              ¥{{ scope.row.price.amount }}{{ formatPriceUnit(scope.row.price.unit) }}
            </template>
          </el-table-column>
          <el-table-column prop="location" label="地点" min-width="150">
            <template #default="scope">
              <div class="location-info">
                <span>{{ scope.row.location.address }}</span>
                <el-tooltip content="查看地图">
                  <el-icon class="location-icon" @click.stop="showMapPreview(scope.row.location)"><MapLocation /></el-icon>
                </el-tooltip>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="createdAt" label="发布时间" width="180" :formatter="formatDate" />
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <el-tag :type="getStatusType(scope.row.status)">{{ formatStatus(scope.row.status) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="180" fixed="right">
            <template #default="scope">
              <div class="action-buttons">
                <el-button type="primary" size="small" @click="viewOrderDetail(scope.row)">详情</el-button>
                <el-button v-if="canApplyForOrder(scope.row)" type="success" size="small" @click="applyForOrder(scope.row)">申请</el-button>
                <el-button v-else-if="isTaskApplied(scope.row)" type="info" size="small" @click="viewApplicationStatus(scope.row)">申请状态</el-button>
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
            :total="totalOrders"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
      </el-card>
    </div>

    <!-- 地图筛选对话框 -->
    <el-dialog title="地图筛选" v-model="mapDialogVisible" width="800px" :before-close="handleMapDialogClose">
      <div class="map-container" style="height: 400px">
        <!-- 地图组件将在这里渲染 -->
        <div class="map-placeholder">地图加载中...</div>
      </div>
      <div class="map-filter-controls">
        <el-form :inline="true" :model="mapFilterForm">
          <el-form-item label="搜索地址">
            <el-input v-model="mapFilterForm.address" placeholder="输入地址" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="searchAddress">搜索</el-button>
          </el-form-item>
          <el-form-item label="搜索半径">
            <el-input-number v-model="mapFilterForm.radius" :min="1" :max="50" :step="1" suffix="km" />
          </el-form-item>
        </el-form>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="handleMapDialogClose">取消</el-button>
          <el-button type="primary" @click="applyMapFilter">确定筛选</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 任务详情弹窗 -->
    <el-dialog title="任务详情" v-model="orderDetailVisible" width="700px" :before-close="handleOrderDetailClose">
      <div v-if="selectedOrder" class="order-detail-content">
        <div class="detail-section">
          <h3>{{ selectedOrder.title }}</h3>
          <div class="basic-info">
            <span class="info-tag">科目：{{ selectedOrder.subject }}</span>
            <span class="info-tag">难度：{{ formatDifficulty(selectedOrder.grade) }}</span>
            <span class="info-tag">价格：¥{{ selectedOrder.price?.amount }}{{ formatPriceUnit(selectedOrder.price?.unit) }}</span>
          </div>
        </div>
        <div class="detail-section">
          <h4>任务描述</h4>
          <p class="description">{{ selectedOrder.description }}</p>
        </div>
        <div class="detail-section">
          <h4>课程安排</h4>
          <div class="schedule-info">
            <p>开始日期：{{ formatDate(selectedOrder.schedule?.start_date) }}</p>
            <p>结束日期：{{ formatDate(selectedOrder.schedule?.end_date) }}</p>
            <p>课时时长：{{ selectedOrder.schedule?.duration }}分钟/课时</p>
            <p>上课频率：{{ selectedOrder.schedule?.frequency }}</p>
            <p>偏好时间：{{ selectedOrder.schedule?.preferred_times?.join('，') }}</p>
          </div>
        </div>
        <div class="detail-section">
          <h4>地点信息</h4>
          <div class="location-details">
            <p>{{ selectedOrder.location?.address }}</p>
            <div class="map-preview" @click="showFullMap(selectedOrder)">点击查看地图</div>
          </div>
        </div>
        <div class="detail-section">
          <h4>其他要求</h4>
          <p class="requirements">{{ selectedOrder.requirements }}</p>
        </div>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button v-if="selectedOrder && canApplyForOrder(selectedOrder)" type="primary" @click="applyForOrder(selectedOrder)">申请接单</el-button>
          <el-button v-else-if="selectedOrder && isTaskApplied(selectedOrder)" type="info" @click="viewApplicationStatus(selectedOrder)">申请状态</el-button>
          <el-button @click="handleOrderDetailClose">关闭</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 申请任务弹窗 -->
    <el-dialog 
      title="申请接单" 
      v-model="applyDialogVisible" 
      width="500px" 
      :before-close="handleApplyDialogClose"
      :destroy-on-close="true"
      :lock-scroll="false"
    >
      <el-form ref="applyFormRef" :model="applyForm" label-width="80px">
        <el-form-item label="任务标题" prop="taskTitle">
          <el-input v-model="applyForm.taskTitle" disabled />
        </el-form-item>
        <el-form-item label="申请留言" prop="message" :rules="[{ required: true, message: '请输入申请留言', trigger: 'blur' }]">
          <el-input 
            v-model="applyForm.message"
            type="textarea"
            :rows="4"
            placeholder="请输入您的申请留言，介绍您的优势和教学经验"
            :maxlength="500"
            show-word-limit
            resize="none"
          />
        </el-form-item>
        <el-form-item label="价格报价" prop="priceOffer">
          <el-input-number 
            v-model="applyForm.priceOffer" 
            :min="1"
            :max="9999"
            :precision="0"
            placeholder="期望价格"
            style="width: 100%"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="handleApplyDialogClose">取消</el-button>
          <el-button type="primary" :loading="submitting" @click="submitApplication">提交申请</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 申请状态弹窗 -->
    <el-dialog title="申请状态" v-model="applicationStatusVisible" width="500px" :before-close="handleApplicationStatusClose">
      <div v-if="selectedApplication" class="application-status-content">
        <div class="status-section">
          <div class="status-icon">
            <el-icon v-if="selectedApplication.status === ApplicationStatus.PENDING">
              <Clock />
            </el-icon>
            <el-icon v-else-if="selectedApplication.status === ApplicationStatus.ACCEPTED" class="success-icon">
              <CheckCircleFilled />
            </el-icon>
            <el-icon v-else-if="selectedApplication.status === ApplicationStatus.REJECTED" class="error-icon">
              <CloseCircleFilled />
            </el-icon>
          </div>
          <div class="status-info">
            <h3>{{ formatApplicationStatus(selectedApplication.status) }}</h3>
            <p class="status-time">申请时间：{{ formatDate(selectedApplication.created_at) }}</p>
          </div>
        </div>
        <div class="info-section">
          <h4>申请信息</h4>
          <p><strong>任务标题：</strong>{{ selectedApplication.task_title }}</p>
          <p><strong>申请留言：</strong>{{ selectedApplication.message }}</p>
          <p v-if="selectedApplication.price_offer"><strong>价格报价：</strong>¥{{ selectedApplication.price_offer }}</p>
        </div>
        <div v-if="selectedApplication.status === ApplicationStatus.REJECTED" class="info-section">
          <h4>拒绝原因</h4>
          <p class="rejection-reason">{{ selectedApplication.rejection_reason }}</p>
        </div>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="handleApplicationStatusClose">关闭</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 地图预览弹窗 -->
    <el-dialog title="地图预览" v-model="mapPreviewVisible" width="800px" :before-close="handleMapPreviewClose">
      <div class="map-container" style="height: 400px">
        <!-- 地图组件将在这里渲染 -->
        <div class="map-placeholder">地图加载中...</div>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="handleMapPreviewClose">关闭</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted, onUnmounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
// 修复图标导入
import { Search, Refresh, MapLocation, Check as CheckCircleFilled, Close as CloseCircleFilled, Clock } from '@element-plus/icons-vue'
import { applicationAPI } from '@/api/application'
import { ApplicationStatus } from '@/api/application'
import { taskAPI } from '@/api/task'
import type { Application } from '@/api/application'
import type { Task, TeacherTaskStats } from '@/api/task'

// 定义类型
interface ApplyForm {
  taskId: number
  taskTitle: string
  message: string
  priceOffer?: number
}

interface ApplicationStatusInfo {
  id: number
  task_id: number
  task_title: string
  status: number
  message: string
  price_offer?: number
  rejection_reason?: string
  created_at: string
}

// 定义AppStatus枚举替代ApplicationStatus
const AppStatus = {
  PENDING: 1,
  ACCEPTED: 2,
  REJECTED: 3,
  CANCELLED: 4
}

// 状态管理
const ordersData = ref<Task[]>([])
const myApplications = ref<Application[]>([])
const totalOrders = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const loading = ref(false)
const stats = ref({
  availableTasks: 0,
  appliedTasks: 0,
  inProgressTasks: 0,
  completedTasks: 0
})

// 搜索筛选条件
const searchForm = ref({
  keyword: '',
  subject: '',
  grade: '',
  status: ''
})

// 地图筛选
const mapDialogVisible = ref(false)
const mapFilterForm = ref({
  address: '',
  radius: 5
})

// 弹窗状态
const orderDetailVisible = ref(false)
const selectedOrder = ref<Task | null>(null)
const applyDialogVisible = ref(false)
const submitting = ref(false)
const applyFormRef = ref()
const applyForm = ref<ApplyForm>({
  taskId: 0,
  taskTitle: '',
  message: '',
  priceOffer: undefined
})
const applicationStatusVisible = ref(false)
const selectedApplication = ref<ApplicationStatusInfo | null>(null)
const mapPreviewVisible = ref(false)

// 格式化函数
const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleString('zh-CN')
}

const formatGrade = (grade: string) => {
  switch (grade) {
    case 'primary_school':
      return '小学'
    case 'middle_school':
      return '初中'
    case 'high_school':
      return '高中'
    default:
      return grade
  }
}

const formatSubject = (subject: string) => {
  switch (subject) {
    case 'chinese':
      return '语文'
    case 'math':
      return '数学'
    case 'english':
      return '英语'
    case 'physics':
      return '物理'
    case 'chemistry':
      return '化学'
    case 'biology':
      return '生物'
    case 'history':
      return '历史'
    case 'geography':
      return '地理'
    case 'politics':
      return '政治'
    default:
      return subject
  }
}

const formatDifficulty = (difficulty: string) => {
  switch (difficulty) {
    case 'primary_school':
    case 'primary':
      return '小学'
    case 'middle_school':
    case 'junior':
      return '初中'
    case 'high_school':
    case 'senior':
      return '高中'
    default:
      return difficulty
  }
}

const formatPriceUnit = (unit: string) => {
  switch (unit) {
    case 'hour':
    case 'per_hour':
      return '/小时'
    case 'session':
    case 'per_session':
      return '/课时'
    default:
      return ''
  }
}

const formatStatus = (status: string) => {
  switch (status) {
    case 'active':
      return '可接单'
    case 'completed':
      return '已完成'
    case 'cancelled':
      return '已取消'
    default:
      return status
  }
}

const getStatusType = (status: string) => {
  switch (status) {
    case 'active':
      return 'success'
    case 'completed':
      return 'primary'
    case 'cancelled':
      return 'danger'
    default:
      return 'default'
  }
}

const formatApplicationStatus = (status: number) => {
  switch (status) {
    case AppStatus.PENDING:
      return '等待审核'
    case AppStatus.ACCEPTED:
      return '申请通过'
    case AppStatus.REJECTED:
      return '申请拒绝'
    case AppStatus.CANCELLED:
      return '已取消'
    default:
      return status.toString()
  }
}

// 判断是否可以申请任务
const canApplyForOrder = (task: Task | null) => {
  if (!task) return false
  return task.status === 'active' && !isTaskApplied(task)
}

// 判断是否已经申请了任务
const isTaskApplied = (task: Task | null) => {
  if (!task || !myApplications.value.length) return false
  return myApplications.value.some(application => application.task_id === task.id)
}

// 获取表格行样式
const getRowClass = ({ row }: { row: Task }) => {
  if (row.status === 'completed') return 'task-completed'
  if (row.status === 'cancelled') return 'task-cancelled'
  return ''
}

// 地图筛选对话框操作
const openMapDialog = () => {
  mapDialogVisible.value = true
}

const handleMapDialogClose = () => {
  mapDialogVisible.value = false
}

const searchAddress = () => {
  // 实际项目中这里会调用地图API搜索地址
  ElMessage.success('地址搜索功能待实现')
}

const applyMapFilter = () => {
  // 实际项目中这里会应用地图筛选条件
  ElMessage.success('地图筛选功能待实现')
  mapDialogVisible.value = false
}

// 获取任务列表
const fetchOrders = async () => {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      pageSize: pageSize.value,
      keyword: searchForm.value.keyword || undefined,
      subject: searchForm.value.subject || undefined,
      grade: searchForm.value.grade || undefined,
      status: (searchForm.value.status as any) || undefined
    }
    
    // 调用真实API获取任务列表
    const response = await taskAPI.getTaskList(params)
    
    ordersData.value = response.data?.list || []
    totalOrders.value = response.data?.total || 0
    
    // 更新统计数据
    updateStats()
  } catch (error) {
    // 如果API调用失败，使用模拟数据
    console.error('获取任务列表失败:', error)
    ElMessage.warning('获取任务列表失败，使用模拟数据')
  } finally {
    loading.value = false
  }
}

// 获取我的申请列表
const fetchMyApplications = async () => {
  try {
    const params = {
      page: 1,
      pageSize: 100, // 获取所有申请
      status: undefined
    }
    
    // 调用真实API获取我的申请列表
    const response = await applicationAPI.getMyApplications(params)
    
    myApplications.value = response.data.list || []
    
    // 更新统计数据
    updateStats()
  } catch (error) {
    ElMessage.error('获取申请列表失败')
    console.error('获取申请列表失败:', error)
  }
}

// 更新统计数据
const updateStats = async () => {
    try {
      // 根据搜索条件构建统计参数
      const statsParams = {
        subject: searchForm.value.subject || undefined,
        grade: searchForm.value.grade || undefined,
        status: searchForm.value.status ? (searchForm.value.status as any) : undefined
        // 可以根据需要添加更多参数
      }
      
      const statsResponse = await taskAPI.getTeacherTaskStats(statsParams)
      stats.value = {
        availableTasks: statsResponse.data.availableTasks || 0,
        appliedTasks: statsResponse.data.appliedTasks || 0,
        inProgressTasks: statsResponse.data.inProgressTasks || 0,
        completedTasks: statsResponse.data.completedTasks || 0
      }
    } catch (error) {
      console.error('获取统计数据失败:', error)
      // 计算本地统计数据作为备选
      const available = ordersData.value.filter(task => task.status === 'active').length
      const applied = myApplications.value.length
      const inProgress = myApplications.value.filter(app => app.status === ApplicationStatus.ACCEPTED).length
      const completed = ordersData.value.filter(task => task.status === 'completed').length
      
      stats.value = {
        availableTasks: available,
        appliedTasks: applied,
        inProgressTasks: inProgress,
        completedTasks: completed
      }
    }
  }

// 搜索任务
const searchOrders = () => {
  currentPage.value = 1
  fetchOrders()
}

// 重置筛选条件
const resetFilters = () => {
  searchForm.value = {
    keyword: '',
    subject: '',
    grade: '',
    status: ''
  }
  fetchOrders()
}

// 刷新任务列表
const refreshOrders = () => {
  fetchOrders()
  fetchMyApplications()
}

// 分页处理
const handleSizeChange = (size: number) => {
  pageSize.value = size
  fetchOrders()
}

const handleCurrentChange = (current: number) => {
  currentPage.value = current
  fetchOrders()
}

// 查看任务详情
const viewOrderDetail = (task: Task) => {
  selectedOrder.value = task
  orderDetailVisible.value = true
}

const handleOrderDetailClose = () => {
  orderDetailVisible.value = false
}

// 申请任务
const applyForOrder = async (task: Task) => {
  // 检查接单资格
  try {
    const eligibility = await applicationAPI.checkEligibility(task.id)
    if (!eligibility.data.is_eligible) {
      ElMessage.warning(eligibility.data.reasons.join('\n'))
      return
    }

    // 打开申请弹窗
    applyForm.value = {
      taskId: task.id,
      taskTitle: task.title,
      message: '',
      priceOffer: undefined
    }
    applyDialogVisible.value = true
  } catch (error: any) {
    const errorMessage = error?.response?.message || error?.message || '检查资格失败'
    ElMessage.error(errorMessage)
    console.error('检查资格失败:', error)
  }
}

const handleApplyDialogClose = () => {
  // 重置表单状态
  if (applyFormRef.value) {
    applyFormRef.value.resetFields()
  }
  applyForm.value = {
    taskId: 0,
    taskTitle: '',
    message: '',
    priceOffer: undefined
  }
  submitting.value = false
  applyDialogVisible.value = false
}

// 提交申请
const submitApplication = async () => {
  if (!applyFormRef.value) return
  
  try {
    await applyFormRef.value.validate()
    
    submitting.value = true
    
    const data = {
      task_id: applyForm.value.taskId,
      message: applyForm.value.message,
      price_offer: Number(applyForm.value.priceOffer) || undefined
    }
    
    // 调用真实API提交申请
    await applicationAPI.createApplication(data)
    
    ElMessage.success('申请提交成功')
    applyDialogVisible.value = false
    
    // 重置表单
    applyForm.value = {
      taskId: 0,
      taskTitle: '',
      message: '',
      priceOffer: undefined
    }
    
    // 刷新申请列表
    fetchMyApplications()
  } catch (error: any) {
    // 优先显示接口返回的错误信息
    let errorMessage = '申请提交失败'
    
    if (error?.response?.message) {
      // 如果有接口返回的错误信息，使用接口信息
      errorMessage = error.response.message
    } else if (error?.message) {
      // 如果有错误消息，使用错误消息
      errorMessage = error.message
    }
    
    ElMessage.error(errorMessage)
    console.error('申请提交失败:', error)
  } finally {
    submitting.value = false
  }
}

// 查看申请状态
const viewApplicationStatus = async (task: Task) => {
  try {
    // 查找该任务的申请
    const application = myApplications.value.find(app => app.task_id === task.id)
    if (!application) {
      ElMessage.warning('未找到该任务的申请记录')
      return
    }
    
    // 获取申请详情
    const response = await applicationAPI.getApplicationDetail(application.id)
    
    selectedApplication.value = {
      id: response.data.id,
      task_id: response.data.task_id,
      task_title: task.title,
      status: response.data.status,
      message: response.data.message,
      price_offer: response.data.price_offer,
      rejection_reason: response.data.rejection_reason || (response.data.status === ApplicationStatus.REJECTED ? '申请人未通过审核' : undefined),
      created_at: response.data.created_at
    }
    
    applicationStatusVisible.value = true
  } catch (error: any) {
    const errorMessage = error?.response?.message || error?.message || '获取申请状态失败'
    ElMessage.error(errorMessage)
    console.error('获取申请状态失败:', error)
  }
}

const handleApplicationStatusClose = () => {
  applicationStatusVisible.value = false
}

// 地图预览
const showMapPreview = (task: Task) => {
  // 实际项目中这里会加载地图预览
  mapPreviewVisible.value = true
}

const showFullMap = (task: Task) => {
  // 实际项目中这里会显示完整地图
  mapPreviewVisible.value = true
}

const handleMapPreviewClose = () => {
  mapPreviewVisible.value = false
}

// 组件挂载时加载数据
onMounted(() => {
  fetchOrders()
  fetchMyApplications()
})
</script>

<style scoped lang="sass">
.orders-container
  padding: 20px
  background-color: #f5f7fa

.page-header
  display: flex
  justify-content: space-between
  align-items: center
  margin-bottom: 20px
  h1
    margin: 0
    font-size: 24px

.filter-section
  margin-bottom: 20px

.search-form
  margin-bottom: 15px
  .el-form-item
    margin-bottom: 15px

.advanced-filter
  display: flex
  justify-content: flex-end

.stats-section
  margin-bottom: 20px

.stats-grid
  display: grid
  grid-template-columns: repeat(4, 1fr)
  gap: 16px
  .stat-card
    border: none
    box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1)
    .stat-content
      text-align: center
      .stat-number
        font-size: 32px
        font-weight: bold
        color: #1890ff
        margin-bottom: 8px
      .stat-label
        font-size: 14px
        color: #666

.order-list-section
  .pagination-container
    margin-top: 16px
    display: flex
    justify-content: flex-end

.task-title
  color: #1890ff
  cursor: pointer
  &:hover
    text-decoration: underline

.difficulty-tag
  padding: 2px 8px
  border-radius: 4px
  font-size: 12px
  &.primary
    background-color: #e6f7ff
    color: #1890ff
  &.junior
    background-color: #f6ffed
    color: #52c41a
  &.senior
    background-color: #fff2e8
    color: #fa8c16

.location-info
  display: flex
  align-items: center
  .location-icon
    margin-left: 8px
    cursor: pointer
    color: #1890ff

.map-container
  border: 1px solid #dcdfe6
  border-radius: 4px
  overflow: hidden

.map-placeholder
  width: 100%
  height: 100%
  display: flex
  justify-content: center
  align-items: center
  background-color: #f5f5f5
  color: #999

.order-detail-content
  .detail-section
    margin-bottom: 20px
    h3
      margin-bottom: 10px
      color: #333
    h4
      margin-bottom: 8px
      color: #666
    .basic-info
      display: flex
      gap: 16px
      margin-bottom: 10px
      .info-tag
        padding: 4px 8px
        background-color: #f0f9ff
        border-radius: 4px
        font-size: 14px
    .description
      line-height: 1.6
      color: #333
    .schedule-info
      p
        margin: 5px 0
        color: #666
    .location-details
      p
        margin-bottom: 10px
        color: #333
      .map-preview
        padding: 10px
        background-color: #f0f9ff
        border: 1px dashed #1890ff
        border-radius: 4px
        text-align: center
        color: #1890ff
        cursor: pointer
        &:hover
          background-color: #e6f7ff

.application-status-content
  .status-section
    display: flex
    align-items: center
    margin-bottom: 20px
    padding: 20px
    background-color: #f0f9ff
    border-radius: 4px
    .status-icon
      font-size: 48px
      margin-right: 20px
      color: #1890ff
      .success-icon
        color: #52c41a
      .error-icon
        color: #f56c6c
    .status-info
      h3
        margin: 0 0 5px 0
        font-size: 20px
      .status-time
        margin: 0
        color: #666
    .info-section
      margin-bottom: 15px
      h4
        margin-bottom: 8px
        color: #666
      p
        margin: 5px 0
        color: #333
    .rejection-reason
      color: #f56c6c
      padding: 10px
      background-color: #fef0f0
      border-radius: 4px

.task-completed
  opacity: 0.6

.task-cancelled
  opacity: 0.6
  text-decoration: line-through

.action-buttons
  display: flex
  gap: 8px
</style>