<template>
  <div class="requirement-list-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>我的家教需求</h1>
        </div>
        <p>管理您发布的家教需求和查看申请情况</p>
      </div>

      <div class="requirement-filter-container">
        <el-card class="filter-card">
          <div class="search-form">
            <el-input
              v-model="searchQuery"
              placeholder="搜索需求标题或关键词"
              class="search-input"
              :prefix-icon="Search"
            />
            <el-select
              v-model="statusFilter"
              placeholder="需求状态"
              class="status-select"
            >
              <el-option label="全部" value=""></el-option>
              <el-option label="招募中" value="active"></el-option>
              <el-option label="已匹配" value="matched"></el-option>
              <el-option label="已完成" value="completed"></el-option>
              <el-option label="已关闭" value="closed"></el-option>
              <el-option label="草稿" value="draft"></el-option>
            </el-select>
            <el-date-picker
              v-model="dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              class="date-range-picker"
            />
            <el-button type="primary" @click="searchRequirements">搜索</el-button>
            <el-button @click="resetFilters">重置</el-button>
          </div>
        </el-card>
      </div>

      <div class="requirement-stats-container">
        <div class="stats-grid">
          <el-statistic
            :value="totalRequirements"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">总需求数</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="activeRequirements"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">招募中</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="pendingApplications"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">待处理申请</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="completedRequirements"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">已完成</span>
            </template>
          </el-statistic>
        </div>
      </div>

      <div class="requirements-container">
        <el-card class="requirements-card">
          <template #header>
            <div class="card-header">
              <span>需求列表</span>
              <el-button type="primary" @click="createNewRequirement">发布新需求</el-button>
              <el-button type="text" @click="refreshRequirements" :loading="isRefreshing">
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
          <div v-else-if="requirements.length === 0" class="empty-state">
            <el-empty description="暂无家教需求" />
            <el-button type="primary" @click="createNewRequirement" style="margin-top: 20px;">发布第一个需求</el-button>
          </div>

          <!-- 需求列表 -->
          <div v-else class="requirements-table-container">
            <el-table
              :data="requirements"
              style="width: 100%"
              border
              size="medium"
              :row-class-name="tableRowClassName"
            >
              <el-table-column prop="title" label="需求标题" min-width="200" />
              <el-table-column prop="subject" label="教学科目" width="120" :formatter="formatSubject" />
              <el-table-column prop="total_hours" label="总课时" width="80" />
              <el-table-column prop="budget_range" label="预算范围" width="120" />
              <el-table-column prop="application_count" label="申请数" width="80" />
              <el-table-column prop="status" label="状态" width="100" :formatter="formatStatus" />
              <el-table-column prop="created_at" label="发布时间" width="160" :formatter="formatDate" />
              <el-table-column label="操作" width="180" fixed="right">
                <template #default="scope">
                  <div class="action-buttons">
                    <el-button type="primary" size="small" @click="viewRequirementDetail(scope.row.id)">详情</el-button>
                    <el-button type="success" size="small" @click="editRequirement(scope.row.id)" v-if="canEditRequirement(scope.row)">编辑</el-button>
                    <el-button type="warning" size="small" @click="closeRequirement(scope.row.id)" v-if="canCloseRequirement(scope.row)">关闭</el-button>
                    <el-button type="danger" size="small" @click="deleteRequirement(scope.row.id)" v-if="canDeleteRequirement(scope.row)">删除</el-button>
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
import { Search, Refresh, Edit, Delete, CheckCircle, CloseCircle } from '@element-plus/icons-vue'
import { taskAPI } from '@/api/task'
import { TaskStatus } from '@/api/task'

// 定义需求接口
interface Requirement {
  id: number
  title: string
  subject: string
  grade: string
  description: string
  status: TaskStatus
  createdAt: string
  applications: number
  isUrgent: boolean
  requirements?: string
  price?: {
    amount: number
    unit: string
  }
  location?: {
    address: string
  }
}

const router = useRouter()

// 状态定义
const loading = ref(false)
const isRefreshing = ref(false)
const requirements = ref<Requirement[]>([])
const totalCount = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

// 搜索和筛选条件
const searchQuery = ref('')
const statusFilter = ref('')
const dateRange = ref<[string, string] | null>(null)

// 统计数据
const totalRequirements = ref(0)
const activeRequirements = ref(0)
const pendingApplications = ref(0)
const completedRequirements = ref(0)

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

const formatStatus = (status: string) => {
  const statusMap: Record<string, { text: string, color: string }> = {
    'active': { text: '招募中', color: '#67c23a' },
    'matched': { text: '已匹配', color: '#409eff' },
    'completed': { text: '已完成', color: '#909399' },
    'closed': { text: '已关闭', color: '#f56c6c' },
    'draft': { text: '草稿', color: '#e6a23c' }
  }
  const statusInfo = statusMap[status] || { text: status, color: '#909399' }
  return `<span style="color: ${statusInfo.color};">${statusInfo.text}</span>`
}

// 判断是否可以编辑需求
const canEditRequirement = (requirement: Requirement) => {
  // 草稿和招募中状态可以编辑
  return requirement.status === 'draft' || requirement.status === 'active'
}

// 判断是否可以关闭需求
const canCloseRequirement = (requirement: Requirement) => {
  // 招募中状态可以关闭
  return requirement.status === 'active'
}

// 判断是否可以删除需求
const canDeleteRequirement = (requirement: Requirement) => {
  // 草稿、已关闭和已完成状态可以删除
  return requirement.status === 'draft' || requirement.status === 'closed' || requirement.status === 'completed'
}

// 表格行样式
const tableRowClassName = ({ row }: { row: Requirement }) => {
  switch (row.status) {
    case 'active':
      return 'row-active'
    case 'matched':
      return 'row-matched'
    case 'completed':
      return 'row-completed'
    case 'closed':
      return 'row-closed'
    case 'draft':
      return 'row-draft'
    default:
      return ''
  }
}

// 获取需求列表
const fetchRequirements = async (page: number = 1, size: number = 10, refresh: boolean = false) => {
  try {
    if (refresh) {
      isRefreshing.value = true
    } else {
      loading.value = true
    }

    const params = {
      page,
      pageSize: size,
      status: statusFilter.value ? statusFilter.value : undefined,
      // 注意：真实API的参数格式与模拟API不同
    }

    const response = await taskAPI.getMyTasks(params)
    // 转换Task数据为Requirement格式
    requirements.value = response.data.list.map((task: any) => ({
      id: task.id,
      title: task.title,
      subject: task.subject,
      grade: task.grade,
      description: task.description,
      status: task.status,
      createdAt: task.created_at,
      applications: task.applications_count,
      isUrgent: false, // 默认值，真实数据中可能没有这个字段
      requirements: task.requirements,
      price: task.price,
      location: task.location,
      // 为表格添加需要的字段
      total_hours: task.schedule?.duration || 0,
      budget_range: task.price ? `${task.price.amount} ${task.price.unit === 'per_hour' ? '元/小时' : '元/次'}` : '未设置',
      application_count: task.applications_count
    }))
    totalCount.value = response.data.total
    
    // 更新统计数据
    updateStats()
  } catch (error: any) {
    ElMessage.error('获取需求列表失败：' + (error.message || '未知错误'))
  } finally {
    loading.value = false
    isRefreshing.value = false
  }
}

// 更新统计数据
const updateStats = () => {
  // 总需求数
  totalRequirements.value = requirements.value.length
  
  // 招募中需求数
  activeRequirements.value = requirements.value.filter(r => r.status === 'active').length
  
  // 待处理申请数
  pendingApplications.value = requirements.value.reduce((sum, requirement) => sum + (requirement.application_count || 0), 0)
  
  // 已完成需求数
  completedRequirements.value = requirements.value.filter(r => r.status === 'completed').length
}

// 搜索需求
const searchRequirements = () => {
  currentPage.value = 1
  fetchRequirements(1, pageSize.value)
}

// 重置筛选条件
const resetFilters = () => {
  searchQuery.value = ''
  statusFilter.value = ''
  dateRange.value = null
  currentPage.value = 1
  fetchRequirements(1, pageSize.value)
}

// 刷新需求列表
const refreshRequirements = () => {
  fetchRequirements(currentPage.value, pageSize.value, true)
}

// 分页处理
const handleSizeChange = (size: number) => {
  pageSize.value = size
  fetchRequirements(1, size)
}

const handleCurrentChange = (current: number) => {
  currentPage.value = current
  fetchRequirements(current, pageSize.value)
}

// 创建新需求
const createNewRequirement = () => {
  router.push('/student/requirements/create')
}

// 查看需求详情
const viewRequirementDetail = (requirementId: number) => {
  router.push(`/student/requirements/${requirementId}`)
}

// 编辑需求
const editRequirement = (requirementId: number) => {
  router.push(`/student/requirements/edit/${requirementId}`)
}

// 关闭需求
const closeRequirement = async (requirementId: number) => {
  ElMessageBox.confirm(
    '确定要关闭该需求吗？关闭后将不再接受新的申请。',
    '关闭需求',
    {
      confirmButtonText: '确定关闭',
      cancelButtonText: '取消',
      type: 'warning'
    }
  )
    .then(async () => {
      try {
        await taskAPI.changeTaskStatus(requirementId, { status: TaskStatus.CANCELLED, reason: '用户主动关闭' })
        ElMessage.success('需求已关闭')
        // 重新加载需求列表
        fetchRequirements(currentPage.value, pageSize.value)
      } catch (error: any) {
        ElMessage.error('关闭失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 删除需求
const deleteRequirement = async (requirementId: number) => {
  ElMessageBox.confirm(
    '确定要删除该需求吗？删除后数据将无法恢复。',
    '删除需求',
    {
      confirmButtonText: '确定删除',
      cancelButtonText: '取消',
      type: 'error'
    }
  )
    .then(async () => {
      try {
        await taskAPI.deleteTask(requirementId)
        ElMessage.success('需求已删除')
        // 重新加载需求列表
        fetchRequirements(currentPage.value, pageSize.value)
      } catch (error: any) {
        ElMessage.error('删除失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 组件挂载时加载数据
onMounted(() => {
  fetchRequirements()
})
</script>

<style scoped lang="scss">
.requirement-list-page {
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

.requirement-filter-container {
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
  .status-select {
    width: 180px;
  }
  .date-range-picker {
    width: 280px;
  }
}

.requirement-stats-container {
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

.requirements-container {
  .requirements-card {
    background-color: white;
    border-radius: 8px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
    .card-header {
      display: flex;
      align-items: center;
      gap: 10px;
      flex-wrap: wrap;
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
  .requirements-table-container {
    .requirements-table {
      margin-top: 10px;
      .row-active {
        background-color: #f0f9eb;
      }
      .row-matched {
        background-color: #ecf5ff;
      }
      .row-completed {
        background-color: #f5f5f5;
        opacity: 0.7;
      }
      .row-closed {
        background-color: #fef0f0;
        opacity: 0.7;
      }
      .row-draft {
        background-color: #fdf6ec;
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
  .status-select,
  .date-range-picker {
    width: 100%;
  }
  .stats-grid {
    flex-direction: column;
  }
  .card-header {
    flex-direction: column;
    align-items: flex-start !important;
  }
  .requirements-table {
    display: block;
    overflow-x: auto;
  }
}
</style>