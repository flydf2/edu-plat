<template>
  <div class="task-list-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>我的教学任务</h1>
          <el-button type="primary" @click="navigateToCreateTask">
            <el-icon><Plus /></el-icon> 发布新任务
          </el-button>
        </div>
        <p>管理您发布的所有教学任务</p>
      </div>

      <div class="task-filter-container">
        <el-card class="filter-card">
          <div class="search-form">
            <el-input
              v-model="searchQuery"
              placeholder="搜索任务标题"
              class="search-input"
              :prefix-icon="Search"
            />
            <el-select
              v-model="statusFilter"
              placeholder="任务状态"
              class="status-select"
            >
              <el-option label="全部" value=""></el-option>
              <el-option label="招募中" value="active"></el-option>
              <el-option label="已关闭" value="closed"></el-option>
              <el-option label="草稿" value="draft"></el-option>
            </el-select>
            <el-select
              v-model="typeFilter"
              placeholder="课程类型"
              class="type-select"
            >
              <el-option label="全部" value=""></el-option>
              <el-option label="学科辅导" value="subject_coaching"></el-option>
              <el-option label="考试备考" value="exam_preparation"></el-option>
              <el-option label="兴趣培养" value="interest_development"></el-option>
              <el-option label="语言学习" value="language_learning"></el-option>
              <el-option label="技能培训" value="skill_training"></el-option>
              <el-option label="其他" value="other"></el-option>
            </el-select>
            <el-button type="primary" @click="searchTasks">搜索</el-button>
            <el-button @click="resetFilters">重置</el-button>
          </div>
        </el-card>
      </div>

      <div class="task-stats-container">
        <div class="stats-grid">
          <el-statistic
            :value="totalTasks"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">总任务数</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="activeTasks"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">招募中任务</span>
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
            :value="avgApplicationsPerTask"
            :precision="1"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">平均申请数/任务</span>
            </template>
          </el-statistic>
        </div>
      </div>

      <div class="task-list-container">
        <el-card class="task-list-card">
          <template #header>
            <div class="card-header">
              <span>任务列表</span>
              <el-button type="text" @click="refreshTasks" :loading="isRefreshing">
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
          <div v-else-if="tasks.length === 0" class="empty-state">
            <el-empty description="暂无任务数据" />
            <el-button type="primary" @click="navigateToCreateTask">
              <el-icon><Plus /></el-icon> 发布第一个任务
            </el-button>
          </div>

          <!-- 任务列表 -->
          <div v-else class="tasks-table-container">
            <el-table
              v-loading="loading"
              :data="tasks"
              style="width: 100%"
              border
              class="tasks-table"
              size="medium"
            >
              <el-table-column prop="title" label="任务标题" min-width="200" />
              <el-table-column prop="subject" label="教学科目" width="120" :formatter="formatSubject" />
              <el-table-column prop="type" label="课程类型" width="120" :formatter="formatType" />
              <el-table-column prop="total_hours" label="总课时" width="80" :formatter="formatHours" />
              <el-table-column prop="hourly_price" label="课时费" width="100" :formatter="formatPrice" />
              <el-table-column prop="applications_count" label="申请数" width="80" />
              <el-table-column prop="created_at" label="发布日期" width="160" :formatter="formatDate" />
              <el-table-column prop="status" label="状态" width="100" :formatter="formatStatus" />
              <el-table-column label="操作" width="180" fixed="right">
                <template #default="scope">
                  <div class="action-buttons">
                    <el-button type="primary" size="small" @click="viewTaskDetail(scope.row.id)">详情</el-button>
                    <el-button type="warning" size="small" @click="editTask(scope.row.id)" v-if="scope.row.status !== 'closed'">编辑</el-button>
                    <el-button type="danger" size="small" @click="deleteTask(scope.row.id)" v-if="scope.row.status !== 'closed'">删除</el-button>
                    <el-button type="info" size="small" @click="toggleTaskStatus(scope.row.id, scope.row.status)" v-if="scope.row.status !== 'draft'">
                      {{ scope.row.status === 'active' ? '关闭' : '开启' }}
                    </el-button>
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
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Plus, Refresh } from '@element-plus/icons-vue'
import taskAPIWrapper from '@/api/task-mock'
import type { Task } from '@/api/task'

const router = useRouter()

// 状态定义
const loading = ref(false)
const isRefreshing = ref(false)
const tasks = ref<Task[]>([])
const totalCount = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

// 搜索和筛选条件
const searchQuery = ref('')
const statusFilter = ref('')
const typeFilter = ref('')

// 统计数据
const totalTasks = ref(0)
const activeTasks = ref(0)
const pendingApplications = ref(0)
const avgApplicationsPerTask = ref(0)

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

const formatPrice = (price: number | undefined) => {
  if (!price) return '¥0'
  return `¥${price}`
}

const formatStatus = (status: string) => {
  const statusMap: Record<string, string> = {
    'active': '<span style="color: #67c23a;">招募中</span>',
    'closed': '<span style="color: #909399;">已关闭</span>',
    'draft': '<span style="color: #e6a23c;">草稿</span>',
    'in_progress': '<span style="color: #409eff;">进行中</span>',
    'completed': '<span style="color: #1989fa;">已完成</span>',
    'paused': '<span style="color: #e6a23c;">已暂停</span>'
  }
  return statusMap[status] || status
}

const formatType = (type: string | undefined) => {
  if (!type) return ''
  const typeMap: Record<string, string> = {
    'subject_coaching': '学科辅导',
    'exam_preparation': '考试备考',
    'interest_development': '兴趣培养',
    'language_learning': '语言学习',
    'skill_training': '技能培训',
    'other': '其他'
  }
  return typeMap[type] || type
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

const formatHours = (hours: number | undefined) => {
  if (!hours) return '0'
  return hours.toString()
}

// 获取任务列表
const fetchTasks = async (page: number = 1, size: number = 10, refresh: boolean = false) => {
  try {
    if (refresh) {
      isRefreshing.value = true
    } else {
      loading.value = true
    }

    const params = {
      page,
      pageSize: size,
      keyword: searchQuery.value,
      status: statusFilter.value,
      type: typeFilter.value,
      sort: 'created_at',
      order: 'desc'
    }

    // 根据API实现选择不同的方法
    let response;
    if (taskAPIWrapper.getMyTasks) {
      response = await taskAPIWrapper.getMyTasks(params)
    } else if (taskAPIWrapper.getTaskList) {
      // 适配模拟API的接口
      response = await taskAPIWrapper.getTaskList(params)
    }
    
    if (response && response.data) {
      tasks.value = response.data.list || response.data
      totalCount.value = response.data.total || mockTasks.length
    } else {
      tasks.value = response?.list || []
      totalCount.value = response?.total || mockTasks.length
    }
    
    // 更新统计数据
    updateStats()
  } catch (error: any) {
    ElMessage.error('获取任务列表失败：' + (error.message || '未知错误'))
  } finally {
    loading.value = false
    isRefreshing.value = false
  }
}

// 导入mock数据用于统计计算
import { mockTasks, mockApplications } from '@/api/mock/teacher-task-mock'

// 更新统计数据
const updateStats = () => {
  try {
    // 从mock数据中计算统计信息
    totalTasks.value = mockTasks.length
    activeTasks.value = mockTasks.filter(task => task.status === 'active').length
    pendingApplications.value = mockApplications.filter(app => app.status === 'pending').length
    avgApplicationsPerTask.value = mockTasks.length > 0 
      ? mockApplications.length / mockTasks.length 
      : 0
  } catch (error) {
    console.error('获取任务统计数据失败', error)
  }
}

// 搜索任务
const searchTasks = () => {
  currentPage.value = 1
  fetchTasks(1, pageSize.value)
}

// 重置筛选条件
const resetFilters = () => {
  searchQuery.value = ''
  statusFilter.value = ''
  typeFilter.value = ''
  currentPage.value = 1
  fetchTasks(1, pageSize.value)
}

// 刷新任务列表
const refreshTasks = () => {
  fetchTasks(currentPage.value, pageSize.value, true)
}

// 分页处理
const handleSizeChange = (size: number) => {
  pageSize.value = size
  fetchTasks(1, size)
}

const handleCurrentChange = (current: number) => {
  currentPage.value = current
  fetchTasks(current, pageSize.value)
}

// 导航到创建任务页面
const navigateToCreateTask = () => {
  router.push('/teacher/tasks/create')
}

// 查看任务详情
const viewTaskDetail = (id: number) => {
  router.push(`/teacher/tasks/${id}`)
}

// 编辑任务
const editTask = (id: number) => {
  router.push(`/teacher/tasks/edit/${id}`)
}

// 删除任务
const deleteTask = (id: number) => {
  ElMessageBox.confirm(
    '确定要删除这个任务吗？删除后将无法恢复。',
    '确认删除',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }
  )
    .then(async () => {
      try {
        await taskAPIWrapper.deleteTask(id)
        ElMessage.success('任务删除成功')
        fetchTasks(currentPage.value, pageSize.value)
      } catch (error: any) {
        ElMessage.error('任务删除失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消删除
    })
}

// 切换任务状态
const toggleTaskStatus = (id: number, currentStatus: string) => {
  const newStatus = currentStatus === 'active' ? 'closed' : 'active'
  const statusText = newStatus === 'active' ? '开启' : '关闭'
  
  ElMessageBox.confirm(
    `确定要${statusText}这个任务吗？`,
    `确认${statusText}`,
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }
  )
    .then(async () => {
      try {
        if (taskAPIWrapper.changeTaskStatus) {
          await taskAPIWrapper.changeTaskStatus(id, { status: newStatus })
        } else if (taskAPIWrapper.updateTaskStatus) {
          await taskAPIWrapper.updateTaskStatus(id, newStatus)
        }
        ElMessage.success(`任务${statusText}成功`)
        fetchTasks(currentPage.value, pageSize.value)
      } catch (error: any) {
        ElMessage.error(`任务${statusText}失败：` + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 组件挂载时加载数据
onMounted(() => {
  fetchTasks()
})
</script>

<style scoped lang="scss">
.task-list-page {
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

.task-filter-container {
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
  .status-select,
  .type-select {
    width: 180px;
  }
}

.task-stats-container {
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

.task-list-container {
  .task-list-card {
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
  .empty-state button {
    margin-top: 20px;
  }
  .tasks-table-container {
    .tasks-table {
      margin-top: 10px;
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
  .type-select {
    width: 100%;
  }
  .stats-grid {
    flex-direction: column;
  }
  .tasks-table {
    display: block;
    overflow-x: auto;
  }
}
</style>