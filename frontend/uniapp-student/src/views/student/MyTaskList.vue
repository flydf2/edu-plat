<template>
  <div class="task-list">
    <h1>我的家教</h1>
    
    <div class="filter-bar">
      <select v-model="statusFilter" class="filter-select">
        <option value="">全部状态</option>
        <option :value="TaskStatus.ACTIVE">活跃</option>
        <option :value="TaskStatus.PAUSED">暂停</option>
        <option :value="TaskStatus.COMPLETED">已完成</option>
        <option :value="TaskStatus.CANCELLED">已取消</option>
      </select>
      <input type="text" v-model="searchKeyword" placeholder="搜索任务" class="search-input">
      <button class="btn btn-primary" @click="searchTasks">搜索</button>
    </div>
    <div v-if="loading" class="loading-state">
      <div class="loading-spinner"></div>
      <p>加载中...</p>
    </div>
    <div v-else-if="error" class="error-state">
      <div class="error-icon">⚠️</div>
      <p>{{ error }}</p>
      <button class="btn btn-primary" @click="fetchTasks">重新加载</button>
    </div>
    <div v-else-if="tasks.length > 0" class="task-card-list">
      <div v-for="task in tasks" :key="task.id" class="task-card">
        <div class="task-header">
          <h3 class="task-title">{{ task.title }}</h3>
          <span :class="['task-status', task.status]">{{ getStatusText(task.status) }}</span>
        </div>
        <div class="task-content">
          <p class="task-description">{{ task.description }}</p>
          <div class="task-meta">
            <span class="task-subject">{{ task.subject }}</span>
            <span class="task-grade">{{ task.grade }}</span>
            <span class="task-price">💰 ¥{{ task.price.amount }}/{{ task.price.unit }}</span>
          </div>
        </div>
        <div class="task-actions">
          <button class="btn btn-primary" @click="goToTaskDetail(task.id)">查看详情</button>
        </div>
      </div>
      
      <!-- 分页 -->
      <div v-if="!loading && total > 0" class="pagination">
        <button 
          class="page-btn" 
          :disabled="currentPage === 1" 
          @click="changePage(currentPage - 1)"
        >
          上一页
        </button>
        
        <!-- 页码列表 -->
        <div class="page-numbers">
          <button 
            v-for="page in pageNumbers" 
            :key="page"
            class="page-number-btn"
            :class="{ active: page === currentPage }"
            @click="changePage(page)"
          >
            {{ page }}
          </button>
        </div>
        
        <button 
          class="page-btn" 
          :disabled="currentPage === totalPages" 
          @click="changePage(currentPage + 1)"
        >
          下一页
        </button>
      </div>
    </div>
    <div v-else class="empty-state">
      <div class="empty-icon">📋</div>
      <h3>暂无任务</h3>
      <p>您还没有发布过家教任务</p>
      <button class="btn btn-primary" @click="resetSearch">重置搜索</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, markRaw } from 'vue'
import { useRouter } from 'vue-router'
import { taskApi, TaskStatus } from '../../api/task'
import type { Task } from '../../api/task'

const router = useRouter()
const statusFilter = ref<TaskStatus | ''>('')
const searchKeyword = ref('')
const loading = ref(false)
const error = ref('')

const tasks = ref<Task[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

// 数据缓存
const cache = ref<Record<string, { tasks: Task[], total: number }>>({})

// 生成缓存键
const generateCacheKey = () => {
  return `page_${currentPage.value}_size_${pageSize.value}_status_${statusFilter.value}_search_${searchKeyword.value}`
}

// 计算属性 - 分页
const totalPages = computed(() => {
  return Math.ceil(total.value / pageSize.value)
})

// 生成页码列表
const pageNumbers = computed(() => {
  const pages = []
  const total = totalPages.value
  const current = currentPage.value
  
  let start = Math.max(1, current - 2)
  let end = Math.min(total, start + 4)
  
  if (end - start < 4) {
    start = Math.max(1, end - 4)
  }
  
  for (let i = start; i <= end; i++) {
    pages.push(i)
  }
  
  return pages
})

const getStatusText = (status: TaskStatus) => {
  const statusMap: Record<TaskStatus, string> = {
    [TaskStatus.ACTIVE]: '活跃',
    [TaskStatus.PAUSED]: '暂停',
    [TaskStatus.COMPLETED]: '已完成',
    [TaskStatus.CANCELLED]: '已取消'
  }
  return statusMap[status] || status
}

const goToTaskDetail = (taskId: number) => {
  router.push(`/task/detail/${taskId}`)
}

// 搜索和过滤任务
const searchTasks = async () => {
  currentPage.value = 1
  await fetchTasks()
}

const fetchTasks = async () => {
  // 生成缓存键
  const cacheKey = generateCacheKey()
  
  // 检查缓存
  if (cache.value[cacheKey]) {
    const cachedData = cache.value[cacheKey]
    tasks.value = cachedData.tasks
    total.value = cachedData.total
    return
  }
  
  loading.value = true
  error.value = ''
  try {
    // 添加0.5秒等待，模拟网络请求延迟
    await new Promise(resolve => setTimeout(resolve, 500))
    
    const response = await taskApi.getMyTasks({
      page: currentPage.value,
      pageSize: pageSize.value,
      status: statusFilter.value || undefined,
      keyword: searchKeyword.value || undefined
    })
    if (response) {
      // 处理不同的响应结构
      const responseData = response.data || response
      const tasksList = responseData.list || []
      
      // 使用markRaw减少响应式开销
      const rawTasks = tasksList.map((task: Task) => markRaw(task))
      tasks.value = rawTasks
      total.value = responseData.total || 0
      
      // 缓存数据
      cache.value[cacheKey] = {
        tasks: rawTasks,
        total: total.value
      }
    }
  } catch (err) {
    console.error('获取任务列表失败:', err)
    error.value = '获取任务列表失败'
    
    // 使用备用数据
    const fallbackTasks = [
      {
        id: 1,
        user_id: 1,
        task_type: 'tutoring_request',
        teach_type: 'one_on_one',
        course_type: 'subject_coaching',
        title: '编程作业辅导',
        description: '完成第三章的编程练习，包括数组和对象的操作',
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
          preferred_times: ['周六下午', '周日上午']
        },
        price: {
          amount: 100,
          unit: 'per_hour'
        },
        student_count: 1,
        requirements: '有编程基础',
        status: 'active',
        applications_count: 0,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        user: {
          id: 1,
          username: 'student_123',
          role: 'student'
        }
      },
      {
        id: 2,
        user_id: 1,
        task_type: 'tutoring_request',
        teach_type: 'one_on_one',
        course_type: 'subject_coaching',
        title: '数学作业辅导',
        description: '完成高等数学下册的习题，重点是微积分部分',
        subject: '数学',
        grade: '大学',
        level: '高级',
        objectives: '掌握微积分',
        teaching_methods: '一对一辅导',
        commitments: '每周3次',
        location: {
          address: '北京市海淀区',
          latitude: 39.9042,
          longitude: 116.4074
        },
        schedule: {
          start_date: new Date().toISOString(),
          end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
          duration: 90,
          frequency: 'weekly',
          preferred_times: ['周一至周五晚上']
        },
        price: {
          amount: 150,
          unit: 'per_hour'
        },
        student_count: 1,
        requirements: '有高等数学基础',
        status: 'active',
        applications_count: 0,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        user: {
          id: 1,
          username: 'student_123',
          role: 'student'
        }
      }
    ]
    
    // 使用markRaw处理备用数据
    const rawFallbackTasks = fallbackTasks.map((task: Task) => markRaw(task))
    tasks.value = rawFallbackTasks
    total.value = rawFallbackTasks.length
    
    // 缓存备用数据
    cache.value[cacheKey] = {
      tasks: rawFallbackTasks,
      total: total.value
    }
  } finally {
    loading.value = false
  }
}

const resetSearch = () => {
  statusFilter.value = ''
  searchKeyword.value = ''
  currentPage.value = 1
  // 清空缓存
  cache.value = {}
  fetchTasks()
}

const changePage = (page: number) => {
  currentPage.value = page
  fetchTasks()
}

onMounted(() => {
  fetchTasks()
})

// 监听状态过滤器变化
watch(statusFilter, () => {
  searchTasks()
})

// 监听搜索关键词变化，实现防抖
let searchTimeout: number | null = null
watch(searchKeyword, () => {
  if (searchTimeout) {
    clearTimeout(searchTimeout)
  }
  searchTimeout = window.setTimeout(() => {
    searchTasks()
  }, 300)
})
</script>

<style scoped>
.task-list {
  min-height: 100vh;
  background-color: #f5f7fa;
  padding: 20px;
}

.filter-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.filter-select,
.search-input {
  padding: 10px 15px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
}

.filter-select {
  min-width: 120px;
}

.search-input {
  flex: 1;
  min-width: 200px;
}

.filter-select:focus,
.search-input:focus {
  outline: none;
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.2);
}

.task-card-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-bottom: 30px;
}

.task-card {
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  padding: 16px;
  transition: all 0.3s ease;
}

.task-card:hover {
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

.task-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 12px;
}

.task-title {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
  margin: 0;
  flex: 1;
  margin-right: 12px;
}

.task-status {
  padding: 2px 8px;
  border-radius: 10px;
  font-size: 12px;
  font-weight: 500;
}

.task-status.active {
  background-color: #f0f9eb;
  color: #67c23a;
}

.task-status.paused {
  background-color: #fdf6ec;
  color: #e6a23c;
}

.task-status.completed {
  background-color: #ecf5ff;
  color: #409eff;
}

.task-status.cancelled {
  background-color: #fef0f0;
  color: #f56c6c;
}

.task-content {
  margin-bottom: 16px;
}

.task-description {
  font-size: 14px;
  color: #606266;
  margin-bottom: 12px;
  line-height: 1.5;
}

.task-meta {
  display: flex;
  gap: 16px;
  font-size: 12px;
  color: #909399;
  flex-wrap: wrap;
  margin-bottom: 16px;
}

.task-subject,
.task-grade,
.task-price {
  padding: 2px 8px;
  background-color: #f5f7fa;
  border-radius: 10px;
}

.task-actions {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
}

.btn {
  padding: 8px 16px;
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

.btn-default {
  background-color: #f5f7fa;
  color: #606266;
  border: 1px solid #dcdfe6;
}

.btn-default:hover {
  background-color: #e4e7ed;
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

.empty-state {
  padding: 60px 20px;
  text-align: center;
  color: #909399;
  font-size: 14px;
}

.empty-icon {
  font-size: 48px;
  margin-bottom: 16px;
}

.empty-state h3 {
  font-size: 18px;
  font-weight: 600;
  color: #303133;
  margin: 0 0 8px 0;
}

.empty-state p {
  margin: 0 0 16px 0;
}

/* 加载动画 */
.loading-spinner {
  width: 40px;
  height: 40px;
  border: 4px solid #f3f3f3;
  border-top: 4px solid #409eff;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin: 0 auto 16px;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

/* 错误状态 */
.error-icon {
  font-size: 48px;
  margin-bottom: 16px;
}

/* 分页样式 */
.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 15px;
  margin-top: 30px;
  padding-top: 20px;
  border-top: 1px solid #ebeef5;
}

.page-btn {
  padding: 6px 12px;
  background-color: #fff;
  color: #606266;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.page-btn:hover:not(:disabled) {
  border-color: #409eff;
  color: #409eff;
}

.page-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.page-numbers {
  display: flex;
  gap: 8px;
}

.page-number-btn {
  padding: 6px 12px;
  background-color: #fff;
  color: #606266;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.page-number-btn:hover {
  border-color: #409eff;
  color: #409eff;
}

.page-number-btn.active {
  background-color: #409eff;
  color: #fff;
  border-color: #409eff;
}

.page-number-btn.active:hover {
  background-color: #66b1ff;
  border-color: #66b1ff;
}

@media (max-width: 768px) {
  .task-list {
    padding: 12px;
  }
  
  .filter-bar {
    flex-direction: column;
  }
  
  .filter-select,
  .search-input {
    width: 100%;
  }
  
  .task-actions {
    flex-direction: column;
  }
  
  .btn {
    width: 100%;
  }
  
  .task-meta {
    flex-direction: column;
    gap: 4px;
  }
  
  .empty-state {
    padding: 40px 12px;
  }
  
  .pagination {
    flex-wrap: wrap;
  }
  
  .page-numbers {
    flex-wrap: wrap;
    justify-content: center;
  }
  
  .page-number-btn {
    flex: 1;
    min-width: 30px;
  }
}
</style>