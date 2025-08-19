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
            <el-select v-model="searchForm.subject" placeholder="选择科目">
              <el-option label="全部" value="" />
              <el-option label="语文" value="语文" />
              <el-option label="数学" value="数学" />
              <el-option label="英语" value="英语" />
              <el-option label="物理" value="物理" />
              <el-option label="化学" value="化学" />
              <el-option label="生物" value="生物" />
              <el-option label="历史" value="历史" />
              <el-option label="地理" value="地理" />
              <el-option label="政治" value="政治" />
            </el-select>
          </el-form-item>
          <el-form-item label="难度">
            <el-select v-model="searchForm.difficulty" placeholder="选择难度">
              <el-option label="全部" value="" />
              <el-option label="小学" value="primary" />
              <el-option label="初中" value="junior" />
              <el-option label="高中" value="senior" />
            </el-select>
          </el-form-item>
          <el-form-item label="任务状态">
            <el-select v-model="searchForm.status" placeholder="选择任务状态">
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
            <el-icon><Map /></el-icon> 地图筛选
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
          <el-table-column prop="subject" label="科目" width="100" />
          <el-table-column prop="difficulty" label="难度" width="100">
            <template #default="scope">
              <span :class="`difficulty-tag ${scope.row.difficulty}`">
                {{ formatDifficulty(scope.row.difficulty) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column prop="duration" label="课时" width="80" />
          <el-table-column prop="price" label="价格" width="100">
            <template #default="scope">
              ¥{{ scope.row.price }}{{ formatPriceUnit(scope.row.priceUnit) }}
            </template>
          </el-table-column>
          <el-table-column prop="location" label="地点" min-width="150">
            <template #default="scope">
              <div class="location-info">
                <span>{{ scope.row.location }}</span>
                <el-tooltip content="查看地图">
                  <el-icon class="location-icon" @click.stop="showMapPreview(scope.row)"><Map /></el-icon>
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
            <span class="info-tag">难度：{{ formatDifficulty(selectedOrder.difficulty) }}</span>
            <span class="info-tag">价格：¥{{ selectedOrder.price }}{{ formatPriceUnit(selectedOrder.priceUnit) }}</span>
          </div>
        </div>
        <div class="detail-section">
          <h4>任务描述</h4>
          <p class="description">{{ selectedOrder.description }}</p>
        </div>
        <div class="detail-section">
          <h4>课程安排</h4>
          <div class="schedule-info">
            <p>开始日期：{{ formatDate(selectedOrder.startDate) }}</p>
            <p>结束日期：{{ formatDate(selectedOrder.endDate) }}</p>
            <p>课时时长：{{ selectedOrder.duration }}分钟/课时</p>
            <p>上课频率：{{ selectedOrder.frequency }}</p>
            <p>偏好时间：{{ selectedOrder.preferredTimes?.join('，') }}</p>
          </div>
        </div>
        <div class="detail-section">
          <h4>地点信息</h4>
          <div class="location-details">
            <p>{{ selectedOrder.location }}</p>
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
          <el-button v-if="canApplyForOrder(selectedOrder)" type="primary" @click="applyForOrder(selectedOrder)">申请接单</el-button>
          <el-button v-else-if="isTaskApplied(selectedOrder)" type="info" @click="viewApplicationStatus(selectedOrder)">申请状态</el-button>
          <el-button @click="handleOrderDetailClose">关闭</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 申请任务弹窗 -->
    <el-dialog title="申请接单" v-model="applyDialogVisible" width="500px" :before-close="handleApplyDialogClose">
      <el-form ref="applyForm" :model="applyForm" label-width="80px">
        <el-form-item label="任务标题" prop="taskTitle">
          <el-input v-model="applyForm.taskTitle" disabled />
        </el-form-item>
        <el-form-item label="申请留言" prop="message" :rules="[{ required: true, message: '请输入申请留言', trigger: 'blur' }]">
          <el-input v-model="applyForm.message" type="textarea" :rows="4" placeholder="请输入您的申请留言，介绍您的优势和教学经验" />
        </el-form-item>
        <el-form-item label="价格报价" prop="priceOffer">
          <el-input v-model="applyForm.priceOffer" placeholder="可选，输入您期望的价格" prefix="¥" />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="handleApplyDialogClose">取消</el-button>
          <el-button type="primary" @click="submitApplication">提交申请</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 申请状态弹窗 -->
    <el-dialog title="申请状态" v-model="applicationStatusVisible" width="500px" :before-close="handleApplicationStatusClose">
      <div v-if="selectedApplication" class="application-status-content">
        <div class="status-section">
          <div class="status-icon">
            <el-icon v-if="selectedApplication.status === 'pending'">
              <Clock />
            </el-icon>
            <el-icon v-else-if="selectedApplication.status === 'accepted'" class="success-icon">
              <CheckCircle />
            </el-icon>
            <el-icon v-else-if="selectedApplication.status === 'rejected'" class="error-icon">
              <CloseCircle />
            </el-icon>
          </div>
          <div class="status-info">
            <h3>{{ formatApplicationStatus(selectedApplication.status) }}</h3>
            <p class="status-time">申请时间：{{ formatDate(selectedApplication.createdAt) }}</p>
          </div>
        </div>
        <div class="info-section">
          <h4>申请信息</h4>
          <p><strong>任务标题：</strong>{{ selectedApplication.taskTitle }}</p>
          <p><strong>申请留言：</strong>{{ selectedApplication.message }}</p>
          <p v-if="selectedApplication.priceOffer"><strong>价格报价：</strong>¥{{ selectedApplication.priceOffer }}</p>
        </div>
        <div v-if="selectedApplication.status === 'rejected'" class="info-section">
          <h4>拒绝原因</h4>
          <p class="rejection-reason">{{ selectedApplication.rejectionReason }}</p>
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
import { ref, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
// 图标通过 unplugin-vue-components 自动导入
// import { Map, Refresh, Clock, CheckCircle, CloseCircle } from '@element-plus/icons-vue'
import { applicationAPI } from '@/api/application'
import { taskAPI } from '@/api/task'
import type { Application, ApplicationStatus } from '@/api/application'
import type { Task } from '@/api/task'

// 定义类型
interface ApplyForm {
  taskId: number
  taskTitle: string
  message: string
  priceOffer?: number
}

interface ApplicationStatusInfo {
  id: number
  taskId: number
  taskTitle: string
  status: ApplicationStatus
  message: string
  priceOffer?: number
  rejectionReason?: string
  createdAt: string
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
  difficulty: '',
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

const formatDifficulty = (difficulty: string) => {
  switch (difficulty) {
    case 'primary':
      return '小学'
    case 'junior':
      return '初中'
    case 'senior':
      return '高中'
    default:
      return difficulty
  }
}

const formatPriceUnit = (unit: string) => {
  switch (unit) {
    case 'per_hour':
      return '/小时'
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

const formatApplicationStatus = (status: ApplicationStatus) => {
  switch (status) {
    case ApplicationStatus.PENDING:
      return '等待审核'
    case ApplicationStatus.ACCEPTED:
      return '申请通过'
    case ApplicationStatus.REJECTED:
      return '申请拒绝'
    case ApplicationStatus.CANCELLED:
      return '已取消'
    default:
      return status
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
      difficulty: searchForm.value.difficulty || undefined,
      status: searchForm.value.status || undefined
    }
    
    // 调用真实API获取任务列表
    const response = await taskAPI.getTasks(params)
    
    ordersData.value = response.list || []
    totalOrders.value = response.total || 0
    
    // 更新统计数据
    updateStats()
  } catch (error) {
    // 如果API调用失败，使用模拟数据
    console.error('获取任务列表失败:', error)
    ElMessage.warning('获取任务列表失败，使用模拟数据')
    
    // 模拟数据，格式已修复
    const mockData = {
      list: [
        {
          id: 1,
          title: '高中数学函数部分一对一辅导',
          subject: '数学',
          difficulty: 'senior',
          duration: 90,
          price: 200,
          priceUnit: 'per_hour',
          location: '北京市海淀区中关村',
          createdAt: '2024-01-10T10:00:00Z',
          status: 'active',
          description: '需要老师重点辅导高一函数部分，包括函数的概念、性质、图像等内容。希望老师有丰富的教学经验，能够深入浅出地讲解。',
          startDate: '2024-01-15T00:00:00Z',
          endDate: '2024-02-15T00:00:00Z',
          frequency: '每周2次',
          preferredTimes: ['周一 19:00-20:30', '周四 19:00-20:30'],
          requirements: '有高中数学教学经验，熟悉人教版教材，能够针对性地解决学生问题。'
        },
        {
          id: 2,
          title: '初中英语语法提高班',
          subject: '英语',
          difficulty: 'junior',
          duration: 60,
          price: 150,
          priceUnit: 'per_hour',
          location: '北京市朝阳区建国路',
          createdAt: '2024-01-09T14:30:00Z',
          status: 'active',
          description: '主要辅导初二英语语法，特别是时态、语态和从句部分。希望老师能够系统讲解，并有足够的练习。',
          startDate: '2024-01-16T00:00:00Z',
          endDate: '2024-02-16T00:00:00Z',
          frequency: '每周3次',
          preferredTimes: ['周二 16:00-17:00', '周三 16:00-17:00', '周五 16:00-17:00'],
          requirements: '有初中英语教学经验，发音标准，能够激发学生学习兴趣。'
        },
        {
          id: 3,
          title: '小学语文阅读理解专项训练',
          subject: '语文',
          difficulty: 'primary',
          duration: 45,
          price: 120,
          priceUnit: 'per_hour',
          location: '北京市西城区西单',
          createdAt: '2024-01-08T09:15:00Z',
          status: 'active',
          description: '针对小学四年级学生进行阅读理解专项训练，提高阅读速度和理解能力。',
          startDate: '2024-01-20T00:00:00Z',
          endDate: '2024-02-20T00:00:00Z',
          frequency: '每周2次',
          preferredTimes: ['周六 10:00-10:45', '周日 10:00-10:45'],
          requirements: '有小学语文教学经验，善于引导学生思考，提高阅读兴趣。'
        },
        {
          id: 4,
          title: '高中物理力学部分强化辅导',
          subject: '物理',
          difficulty: 'senior',
          duration: 90,
          price: 220,
          priceUnit: 'per_hour',
          location: '北京市东城区王府井',
          createdAt: '2024-01-07T16:45:00Z',
          status: 'active',
          description: '重点辅导高二物理力学部分，包括牛顿定律、动量守恒、能量守恒等内容。希望老师有丰富的教学经验和解题技巧。',
          startDate: '2024-01-22T00:00:00Z',
          endDate: '2024-02-22T00:00:00Z',
          frequency: '每周2次',
          preferredTimes: ['周三 20:00-21:30', '周六 14:00-15:30'],
          requirements: '有高中物理教学经验，熟悉高考考点，能够针对性辅导。'
        },
        {
          id: 5,
          title: '初中化学基础入门',
          subject: '化学',
          difficulty: 'junior',
          duration: 60,
          price: 160,
          priceUnit: 'per_hour',
          location: '北京市海淀区清华科技园',
          createdAt: '2024-01-06T10:30:00Z',
          status: 'completed',
          description: '为初三学生提供化学基础入门辅导，包括元素、化合物、化学方程式等基础知识。',
          startDate: '2024-01-10T00:00:00Z',
          endDate: '2024-01-25T00:00:00Z',
          frequency: '每周4次',
          preferredTimes: ['周一 18:00-19:00', '周二 18:00-19:00', '周三 18:00-19:00', '周四 18:00-19:00'],
          requirements: '有初中化学教学经验，能够激发学生学习兴趣，基础扎实。'
        }
      ],
      total: 10
    }

    ordersData.value = mockData.list
    totalOrders.value = mockData.total
    
    // 更新统计数据
    updateStats()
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
    
    myApplications.value = response.list || []
    
    // 更新统计数据
    updateStats()
  } catch (error) {
    ElMessage.error('获取申请列表失败')
    console.error('获取申请列表失败:', error)
  }
}

// 更新统计数据
const updateStats = () => {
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
    difficulty: '',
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
    if (!eligibility.is_eligible) {
      ElMessage.warning(eligibility.reasons.join('\n'))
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
  } catch (error) {
    ElMessage.error('检查资格失败')
    console.error('检查资格失败:', error)
  }
}

const handleApplyDialogClose = () => {
  applyDialogVisible.value = false
}

// 提交申请
const submitApplication = async () => {
  try {
    const { taskId, message, priceOffer } = applyForm.value
    
    const data = {
      task_id: taskId,
      message,
      price_offer: priceOffer || undefined
    }
    
    // 调用真实API提交申请
    await applicationAPI.createApplication(data)
    
    ElMessage.success('申请提交成功')
    applyDialogVisible.value = false
    
    // 刷新申请列表
    fetchMyApplications()
  } catch (error) {
    ElMessage.error('申请提交失败')
    console.error('申请提交失败:', error)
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
      id: response.id,
      taskId: response.task_id,
      taskTitle: task.title,
      status: response.status,
      message: response.message,
      priceOffer: response.price_offer,
      rejectionReason: response.rejection_reason || (response.status === ApplicationStatus.REJECTED ? '申请人未通过审核' : undefined),
      createdAt: response.created_at
    }
    
    applicationStatusVisible.value = true
  } catch (error) {
    ElMessage.error('获取申请状态失败')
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