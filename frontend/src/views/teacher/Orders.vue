<template>
  <div class="orders-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>接单管理</h1>
        </div>
        <p>查看和申请学生发布的家教需求</p>
      </div>

      <div class="order-filter-container">
        <el-card class="filter-card">
          <div class="search-form">
            <el-input
              v-model="searchQuery"
              placeholder="搜索任务标题或关键词"
              class="search-input"
              :prefix-icon="Search"
            />
            <el-select
              v-model="subjectFilter"
              placeholder="教学科目"
              class="subject-select"
            >
              <el-option label="全部" value=""></el-option>
              <el-option label="语文" value="chinese"></el-option>
              <el-option label="数学" value="math"></el-option>
              <el-option label="英语" value="english"></el-option>
              <el-option label="物理" value="physics"></el-option>
              <el-option label="化学" value="chemistry"></el-option>
              <el-option label="生物" value="biology"></el-option>
              <el-option label="历史" value="history"></el-option>
              <el-option label="地理" value="geography"></el-option>
              <el-option label="政治" value="politics"></el-option>
              <el-option label="计算机" value="computer"></el-option>
              <el-option label="美术" value="art"></el-option>
              <el-option label="音乐" value="music"></el-option>
              <el-option label="体育" value="sports"></el-option>
              <el-option label="其他" value="other"></el-option>
            </el-select>
            <el-select
              v-model="difficultyFilter"
              placeholder="难度级别"
              class="difficulty-select"
            >
              <el-option label="全部" value=""></el-option>
              <el-option label="初级" value="beginner"></el-option>
              <el-option label="中级" value="intermediate"></el-option>
              <el-option label="高级" value="advanced"></el-option>
              <el-option label="专家级" value="expert"></el-option>
            </el-select>
            <el-select
              v-model="distanceFilter"
              placeholder="距离范围"
              class="distance-select"
            >
              <el-option label="全部" value=""></el-option>
              <el-option label="3公里以内" value="3"></el-option>
              <el-option label="5公里以内" value="5"></el-option>
              <el-option label="10公里以内" value="10"></el-option>
              <el-option label="20公里以内" value="20"></el-option>
            </el-select>
            <el-button type="primary" @click="searchOrders">搜索</el-button>
            <el-button @click="resetFilters">重置</el-button>
            <el-button type="default" @click="openMapDialog">地图筛选</el-button>
          </div>
        </el-card>
      </div>

      <!-- 地图筛选对话框 -->
      <el-dialog
        v-model="mapDialogVisible"
        title="地图筛选"
        width="800px"
        :before-close="handleMapDialogClose"
      >
        <div class="map-container">
          <!-- 地图组件占位 -->
          <div class="map-placeholder">
            <p>地图组件将在这里加载</p>
            <p>当前位置: {{ currentLocation }}</p>
            <el-slider
              v-model="radius"
              :min="1"
              :max="50"
              label-position="right"
              :format-tooltip="formatRadiusTooltip"
            />
            <p>筛选半径: {{ radius }} 公里</p>
          </div>

        <!-- 任务详情弹窗 -->
        <el-dialog
          v-model="detailDialogVisible"
          title="任务详情"
          width="700px"
          :before-close="handleDetailDialogClose"
        >
          <div v-if="selectedOrder" class="order-detail-container">
            <div class="detail-header">
              <h3>{{ selectedOrder.title }}</h3>
              <div class="detail-tags">
                <el-tag size="small">{{ formatSubject(selectedOrder.subject) }}</el-tag>
                <el-tag size="small">{{ formatDifficulty(selectedOrder.difficulty) }}</el-tag>
                <el-tag size="small" v-if="selectedOrder.status === 'active'" type="success">招募中</el-tag>
                <el-tag size="small" v-else type="info">{{ formatStatus(selectedOrder.status) }}</el-tag>
              </div>
            </div>
            <div class="detail-content">
              <div class="detail-section">
                <h4>基本信息</h4>
                <div class="info-grid">
                  <div class="info-item">
                    <span class="info-label">总课时:</span>
                    <span class="info-value">{{ selectedOrder.total_hours }} 小时</span>
                  </div>
                  <div class="info-item">
                    <span class="info-label">预算范围:</span>
                    <span class="info-value">{{ selectedOrder.budget_range }}</span>
                  </div>
                  <div class="info-item">
                    <span class="info-label">学生年级:</span>
                    <span class="info-value">{{ selectedOrder.student_grade }}</span>
                  </div>
                  <div class="info-item">
                    <span class="info-label">发布时间:</span>
                    <span class="info-value">{{ formatDate(selectedOrder.created_at) }}</span>
                  </div>
                </div>
              </div>
              <div class="detail-section">
                <h4>地理位置</h4>
                <div class="location-info">
                  <el-icon class="location-icon"><MapPin /></el-icon>
                  <span>{{ selectedOrder.location?.address || '暂无地址信息' }}</span>
                  <span class="distance-text">(距离 {{ formatDistance(selectedOrder.distance) }})</span>
                </div>
                <div class="map-preview">
                  <!-- 地图预览占位 -->
                  <div class="map-preview-placeholder">
                    <p>地图预览</p>
                  </div>
                </div>
              </div>
              <div class="detail-section">
                <h4>任务描述</h4>
                <p class="task-description">
                  该任务要求教师具有丰富的教学经验，能够根据学生的学习情况制定个性化的教学计划，帮助学生提高成绩。
                  具体教学内容可根据学生需求进行调整。
                </p>
              </div>
            </div>
          </div>
          <template #footer>
            <span class="dialog-footer">
              <el-button @click="detailDialogVisible = false">关闭</el-button>
              <el-button type="success" @click="applyForOrder(selectedOrder?.id || 0)" v-if="selectedOrder && canApplyForOrder(selectedOrder) && !isTaskApplied(selectedOrder.id)">申请接单</el-button>
            </span>
          </template>
        </el-dialog>
      </div>
        <template #footer>
          <span class="dialog-footer">
            <el-button @click="mapDialogVisible = false">取消</el-button>
            <el-button type="primary" @click="applyMapFilter">应用筛选</el-button>
          </span>
        </template>
      </el-dialog>

      <div class="order-stats-container">
        <div class="stats-grid">
          <el-statistic
            :value="availableTasks"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">可接单数量</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="appliedTasks"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">已申请任务</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="pendingResponses"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">待回复申请</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="avgDistance"
            :precision="1"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">平均距离 (km)</span>
            </template>
          </el-statistic>
        </div>
      </div>

      <div class="orders-container">
        <el-card class="orders-card">
          <template #header>
            <div class="card-header">
              <span>学生需求列表</span>
              <el-button type="text" @click="refreshOrders" :loading="isRefreshing">
                <el-icon><Refresh /></el-icon> 刷新
              </el-button>
            </div>
          </template>

          <!-- 加载状态 -->
          <div v-if="loading" class="loading-container">
            <el-loading :fullscreen="false" />
            <p>加载中...</p>
          </div>

          <!-- 空状态 -->
          <div v-else-if="orders.length === 0" class="empty-state">
            <el-empty description="暂无家教需求" />
          </div>

          <!-- 订单列表 -->
          <div class="orders-table-container">
            <el-table
              :data="filteredOrders"
              style="width: 100%"
              border
              size="medium"
              :row-class-name="tableRowClassName"
              @row-click="handleRowClick"
            >
              <el-table-column prop="title" label="任务标题" min-width="200" />
              <el-table-column prop="subject" label="教学科目" width="120" :formatter="formatSubject" />
              <el-table-column prop="difficulty" label="难度级别" width="100" :formatter="formatDifficulty" />
              <el-table-column prop="total_hours" label="总课时" width="80" />
              <el-table-column prop="budget_range" label="预算范围" width="120" />
              <el-table-column prop="distance" label="距离" width="100" :formatter="formatDistance" />
              <el-table-column prop="student_grade" label="学生年级" width="100" />
              <el-table-column prop="created_at" label="发布时间" width="160" :formatter="formatDate" />
              <el-table-column prop="status" label="状态" width="100" :formatter="formatStatus" />
              <el-table-column label="操作" width="150" fixed="right">
                <template #default="scope">
                  <div class="action-buttons">
                    <el-button type="primary" size="small" @click="viewOrderDetail(scope.row.id)">详情</el-button>
                    <el-button type="success" size="small" @click="applyForOrder(scope.row.id)" v-if="canApplyForOrder(scope.row) && !isTaskApplied(scope.row.id)">申请</el-button>
                    <el-button type="info" size="small" @click="viewApplicationStatus(scope.row.id)" v-if="isTaskApplied(scope.row.id)">已申请</el-button>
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
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
// 临时声明API模块，实际开发中应替换为真实API导入
const taskAPI = {
  getStudentTasks: async (params: any) => {
    // 模拟API请求
    const mockTasks = Array(20).fill(0).map((_, index) => ({
      id: index + 1,
      title: `高中${['数学', '物理', '英语'][index % 3]}${['基础', '进阶', '竞赛'][index % 3]}辅导`,
      subject: ['math', 'physics', 'english'][index % 3],
      difficulty: ['beginner', 'intermediate', 'advanced'][index % 3],
      total_hours: 10 + Math.floor(Math.random() * 20),
      budget_range: `${50 + Math.floor(Math.random() * 50)}-${100 + Math.floor(Math.random() * 100)}元/小时`,
      distance: parseFloat((Math.random() * 20).toFixed(1)),
      student_grade: `高一${index % 3 + 1}班`,
      created_at: new Date(Date.now() - Math.random() * 7 * 24 * 60 * 60 * 1000).toISOString(),
      status: 'active',
      deadline: new Date(Date.now() + Math.random() * 7 * 24 * 60 * 60 * 1000).toISOString(),
      location: {
        latitude: 39.9042 + Math.random() * 0.1 - 0.05,
        longitude: 116.4074 + Math.random() * 0.1 - 0.05,
        address: `北京市海淀区${['中关村', '五道口', '学院路', '西二旗'][index % 4]}${index + 1}号`
      }
    }))
    return {
      list: mockTasks,
      total: 100
    }
  }
}

const applicationAPI = {
  getMyApplications: async () => {
    // 模拟API请求
    return {
      list: Array(5).fill(0).map((_, index) => ({
        id: index + 1,
        task_id: index + 1,
        status: ['pending', 'accepted', 'rejected'][index % 3],
        reject_reason: index % 3 === 2 ? '学生已找到合适的老师' : ''
      }))
    }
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
}

type Application = {
  id: number
  task_id: number
  status: string
  reject_reason?: string
}

const router = useRouter()

// 状态定义
const loading = ref(false)
const isRefreshing = ref(false)
const orders = ref<Task[]>([])
const myApplications = ref<Application[]>([])
const totalCount = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

// 搜索和筛选条件
const searchQuery = ref('')
const subjectFilter = ref('')
const difficultyFilter = ref('')
const distanceFilter = ref('')
const locationFilter = ref('')
const radius = ref(5)
const mapDialogVisible = ref(false)
const currentLocation = ref('北京市海淀区中关村')
const detailDialogVisible = ref(false)
const selectedOrder = ref<Task | null>(null)

// 统计数据
const availableTasks = ref(0)
const appliedTasks = ref(0)
const pendingResponses = ref(0)
const avgDistance = ref(0)

// 格式化函数
const formatRadiusTooltip = (value: number) => {
  return `${value} 公里`
}

// 处理行点击事件
const handleRowClick = (row: Task) => {
  selectedOrder.value = row
  detailDialogVisible.value = true
}

// 处理详情对话框关闭
const handleDetailDialogClose = () => {
  detailDialogVisible.value = false
  selectedOrder.value = null
}

// 过滤订单列表
const filteredOrders = computed(() => {
  return orders.value.filter(order => {
    // 距离过滤
    if (distanceFilter.value && order.distance) {
      const maxDistance = parseFloat(distanceFilter.value)
      return order.distance <= maxDistance
    }
    return true
  })
})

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
    'active': '<span style="color: #67c23a;">招募中</span>',
    'closed': '<span style="color: #909399;">已关闭</span>',
    'draft': '<span style="color: #e6a23c;">草稿</span>'
  }
  return statusMap[status] || status
}

const formatDistance = (distance: number) => {
  return `${distance.toFixed(1)} km`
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
  
  // 可以添加更多的条件检查，如教师是否已达到申请上限等
  return true
}

// 判断是否已经申请了某个任务
const isTaskApplied = (taskId: number) => {
  return myApplications.value.some(app => app.task_id === taskId)
}

// 表格行样式
const tableRowClassName = ({ row }: { row: Task }) => {
  if (!canApplyForOrder(row)) {
    return 'row-disabled'
  }
  if (isTaskApplied(row.id)) {
    return 'row-applied'
  }
  return ''
}

// 打开地图筛选对话框
const openMapDialog = () => {
  mapDialogVisible.value = true
  // 在实际应用中，这里可以调用获取当前位置的API
}

// 处理地图对话框关闭
const handleMapDialogClose = () => {
  mapDialogVisible.value = false
}

// 应用地图筛选
const applyMapFilter = () => {
  // 在实际应用中，这里可以根据地图选择的区域设置locationFilter
  locationFilter.value = `radius:${radius.value}km`
  searchOrders()
  mapDialogVisible.value = false
}

// 获取任务列表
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
      title: searchQuery.value,
      subject: subjectFilter.value,
      difficulty: difficultyFilter.value,
      location: locationFilter.value,
      distance: distanceFilter.value,
      status: 'active',
      sort: 'created_at',
      order: 'desc'
    }

    const response = await taskAPI.getStudentTasks(params)
    orders.value = response.list
    totalCount.value = response.total
    
    // 获取我的申请列表
    await fetchMyApplications()
    
    // 更新统计数据
    updateStats()
  } catch (error: any) {
    ElMessage.error('获取任务列表失败：' + (error.message || '未知错误'))
  } finally {
    loading.value = false
    isRefreshing.value = false
  }
}

// 获取我的申请列表
const fetchMyApplications = async () => {
  try {
    const response = await applicationAPI.getMyApplications()
    myApplications.value = response.list
  } catch (error) {
    console.error('获取我的申请列表失败', error)
  }
}

// 更新统计数据
const updateStats = () => {
  // 可接单数量
  availableTasks.value = orders.value.filter(order => canApplyForOrder(order)).length
  
  // 已申请任务数量
  appliedTasks.value = myApplications.value.length
  
  // 待回复申请数量
  pendingResponses.value = myApplications.value.filter(app => app.status === 'pending').length
  
  // 计算平均距离
  const distances = orders.value.map(order => order.distance || 0)
  const sum = distances.reduce((acc, val) => acc + val, 0)
  avgDistance.value = distances.length > 0 ? sum / distances.length : 0
}

// 搜索任务
const searchOrders = () => {
  currentPage.value = 1
  fetchOrders(1, pageSize.value)
}

// 重置筛选条件
const resetFilters = () => {
  searchQuery.value = ''
  subjectFilter.value = ''
  difficultyFilter.value = ''
  distanceFilter.value = ''
  locationFilter.value = ''
  currentPage.value = 1
  fetchOrders(1, pageSize.value)
}

// 刷新任务列表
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

// 查看任务详情
const viewOrderDetail = (taskId: number) => {
  router.push(`/teacher/orders/${taskId}`)
}

// 申请任务
const applyForOrder = async (taskId: number) => {
  ElMessageBox.prompt(
      '请输入申请理由',
      '申请接单',
      {
        confirmButtonText: '提交申请',
        cancelButtonText: '取消',
        inputType: 'textarea',
        inputPlaceholder: '请详细描述您的教学经验和优势',
        validateInput: (value: string) => {
          if (!value.trim()) {
            return '申请理由不能为空'
          }
          return null
        }
      }
    )
    .then(async ({ value }) => {
      try {
        await applicationAPI.applyForTask(taskId, value)
        ElMessage.success('申请已提交')
        // 重新加载申请列表
        await fetchMyApplications()
        // 更新统计数据
        updateStats()
      } catch (error: any) {
        ElMessage.error('申请失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消申请
    })
}

// 查看申请状态
const viewApplicationStatus = (taskId: number) => {
  const application = myApplications.value.find(app => app.task_id === taskId)
  if (application) {
    let statusText = ''
    let statusColor = ''
    let message = ''
    
    switch (application.status) {
      case 'pending':
        statusText = '待处理'
        statusColor = 'warning'
        message = '您的申请正在等待学生回复，请耐心等待。'
        break
      case 'accepted':
        statusText = '已接受'
        statusColor = 'success'
        message = '恭喜！您的申请已被学生接受，请尽快联系学生确认后续安排。'
        break
      case 'rejected':
        statusText = '已拒绝'
        statusColor = 'error'
        message = application.reject_reason 
          ? `您的申请未被学生接受，原因：${application.reject_reason}` 
          : '您的申请未被学生接受'
        break
      default:
        statusText = application.status
        statusColor = 'info'
        message = '请关注申请状态更新'
    }
    
    ElMessageBox.alert(message, `申请状态：${statusText}`, {
      type: statusColor as any,
      confirmButtonText: '确定'
    })
  }
}

// 组件挂载时加载数据
onMounted(() => {
  fetchOrders()
})
</script>

<style scoped lang="scss">
// 任务详情弹窗样式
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

.detail-tags {
  display: flex;
  gap: 8px;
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

.location-info {
  display: flex;
  align-items: center;
  margin-bottom: 10px;
  .location-icon {
    color: #f56c6c;
    margin-right: 8px;
  }
  .distance-text {
    margin-left: 10px;
    color: #909399;
    font-size: 14px;
  }
}

.map-preview {
  width: 100%;
  height: 200px;
  background-color: #f5f7fa;
  display: flex;
  align-items: center;
  justify-content: center;
  .map-preview-placeholder {
    text-align: center;
    color: #909399;
  }
}

.task-description {
  line-height: 1.6;
  color: #606266;
}

// 表格行悬停样式
.el-table__row:hover {
  background-color: #f5f7fa !important;
}

// 表格样式补充
.action-buttons {
  display: flex;
  gap: 6px;
}

// 地图筛选器样式
.map-container {
  width: 100%;
  height: 400px;
  display: flex;
  flex-direction: column;
  .map-placeholder {
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    background-color: #f5f7fa;
    padding: 20px;
    text-align: center;
    color: #909399;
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
  .subject-select,
  .difficulty-select,
  .distance-select {
    width: 150px;
  }
}

// 响应式调整
@media (max-width: 768px) {
  .search-form {
    flex-direction: column;
    align-items: stretch;
    .search-input,
    .subject-select,
    .difficulty-select,
    .distance-select {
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
}

// 加载状态样式
.loading-container {
  padding: 40px 0;
  text-align: center;
}

// 分页样式
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

// 表格行样式
.row-disabled {
  background-color: #f5f5f5;
  color: #999;
}

.row-applied {
  background-color: #f0f9eb;
}

// 页面头部样式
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

// 容器样式
.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

// 页面样式
.orders-page {
  min-height: 100vh;
  background-color: #f5f7fa;
}
.orders-page {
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

.order-filter-container {
  margin-bottom: 20px;
  .filter-card {
    background-color: white;
    border-radius: 8px;
  }
  .search-form {
    display: flex;
    gap: 15px;
    align-items: center;
    padding: 15px;
    flex-wrap: wrap;
  }
  .search-input {
    width: 300px;
  }
  .subject-select,
  .difficulty-select {
    width: 180px;
  }
}

.order-stats-container {
  margin-bottom: 20px;
  .stats-grid {
    display: flex;
    gap: 20px;
    flex-wrap: wrap;
  }
  .stat-card {
    flex: 1;
    min-width: 200px;
    background-color: white;
    border-radius: 8px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
    .stat-label {
      font-size: 14px;
      color: #606266;
    }
  }
}

.orders-container {
  .orders-card {
    background-color: white;
    border-radius: 8px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
    .card-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
    }
  }
  .loading-container,
  .empty-state {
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
  .orders-table-container {
    .orders-table {
      margin-top: 10px;
      .row-disabled {
        background-color: #f5f5f5;
        opacity: 0.7;
      }
      .row-applied {
        background-color: #f0f9eb;
      }
      .action-buttons {
        display: flex;
        gap: 5px;
        flex-wrap: wrap;
      }
    }
    .pagination-container {
      margin-top: 20px;
      display: flex;
      justify-content: flex-end;
      padding: 10px;
    }
  }
}

@media (max-width: 768px) {
  .search-form {
    flex-direction: column;
    align-items: stretch;
  }
  .search-input,
  .subject-select,
  .difficulty-select {
    width: 100%;
  }
  .stats-grid {
    flex-direction: column;
  }
  .orders-table {
    display: block;
    overflow-x: auto;
  }
}
</style>