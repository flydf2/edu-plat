<template>
  <div class="task-list">
    <div class="scroll-container" 
         @touchstart="touchStart"
         @touchmove="touchMove"
         @touchend="touchEnd"
         @scroll="handleScroll"
         ref="scrollContainer"
    >
    <h1>任务列表</h1>
    
    <!-- 下拉刷新提示 -->
    <div class="pull-refresh" v-if="isPulling">
      <div class="refresh-icon">{{ isRefreshing ? '🔄' : '👇' }}</div>
      <p>{{ isRefreshing ? '刷新中...' : '下拉刷新' }}</p>
    </div>
    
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
    <div v-if="loading && !isRefreshing" class="loading-state">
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
      
      <!-- 加载更多 -->
      <div class="load-more" v-if="!loading && !isRefreshing && hasMore" ref="loadMoreRef">
        <div class="loading-spinner small"></div>
        <p>加载更多...</p>
      </div>
      
      <!-- 已加载全部 -->
      <div class="load-all" v-if="!loading && !isRefreshing && !hasMore && tasks.length > 0">
        <p>已经加载全部任务</p>
      </div>
    </div>
    <div v-else class="empty-state">
      <div class="empty-icon">📋</div>
      <h3>暂无任务</h3>
      <p>未找到符合条件的任务</p>
      <button class="btn btn-primary" @click="resetSearch">重置搜索</button>
    </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue'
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
// 是否正在下拉
const isPulling = ref(false)
// 是否正在刷新
const isRefreshing = ref(false)
// 是否还有更多数据
const hasMore = ref(true)
// 触摸起始位置
const touchStartY = ref(0)
// 触摸结束位置
const touchEndY = ref(0)
// 加载更多元素引用
const loadMoreRef = ref<HTMLElement | null>(null)
// 滚动容器引用
const scrollContainer = ref<HTMLElement | null>(null)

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
  hasMore.value = true
  await fetchTasks()
}

const fetchTasks = async () => {
  // 只有在第一页加载时才显示加载状态，避免加载更多时页面闪烁
  if (currentPage.value === 1) {
    loading.value = true
  }
  error.value = ''
  try {
    // 添加0.5秒等待，模拟网络请求延迟
    await new Promise(resolve => setTimeout(resolve, 500))
    
    const response = await taskApi.getTaskList({
      page: currentPage.value,
      pageSize: pageSize.value,
      task_type: 'tutoring_request', // 只获取家教需求类型的任务
      status: statusFilter.value || undefined
    })
    if (response) {
      // 处理不同的响应结构
      const responseData = response.data || response
      const tasksList = responseData.list || []
      
      // 处理无限滚动：如果是第一页则替换，否则追加
      if (currentPage.value === 1) {
        tasks.value = tasksList
      } else {
        // 使用push方法逐个添加，避免整个数组替换
        tasksList.forEach(task => {
          tasks.value.push(task)
        })
      }
      
      total.value = responseData.total || 0
      // 检查是否还有更多数据
      hasMore.value = tasks.value.length < total.value
    } else {
      // 响应为空时，对于加载更多的情况，应该停止加载
      if (currentPage.value > 1) {
        hasMore.value = false
        console.log('加载更多时响应为空，停止加载')
      }
    }
  } catch (err) {
    console.error('获取任务列表失败:', err)
    error.value = '获取任务列表失败'
    
    if (currentPage.value === 1) {
      // 只有在第一页时才使用备用数据
      tasks.value = [
        {
          id: 1,
          user_id: 2,
          task_type: 'tutoring_request',
          teach_type: 'one_on_one',
          course_type: 'subject_coaching',
          title: '英语听力辅导',
          description: '提高英语口语和听力能力，准备雅思考试',
          subject: '英语',
          grade: '大学',
          level: '中级',
          objectives: '提高英语听力和口语',
          teaching_methods: '一对一辅导',
          commitments: '每周2次',
          location: {
            address: '北京市朝阳区',
            latitude: 39.9042,
            longitude: 116.4074
          },
          schedule: {
            start_date: new Date().toISOString(),
            end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
            duration: 60,
            frequency: 'weekly',
            preferred_times: ['周六上午', '周日下午']
          },
          price: {
            amount: 200,
            unit: 'per_hour'
          },
          student_count: 1,
          requirements: '有雅思教学经验',
          status: 'active',
          applications_count: 3,
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
          user: {
            id: 2,
            username: 'student_456',
            role: 'student'
          }
        },
        {
          id: 2,
          user_id: 3,
          task_type: 'tutoring_request',
          teach_type: 'small_group',
          course_type: 'exam_preparation',
          title: '高考数学冲刺',
          description: '针对高考数学进行系统复习和冲刺训练',
          subject: '数学',
          grade: '高中',
          level: '高级',
          objectives: '提高高考数学成绩',
          teaching_methods: '小班辅导',
          commitments: '每周3次',
          location: {
            address: '北京市海淀区',
            latitude: 39.9042,
            longitude: 116.4074
          },
          schedule: {
            start_date: new Date().toISOString(),
            end_date: new Date(Date.now() + 60 * 24 * 60 * 60 * 1000).toISOString(),
            duration: 90,
            frequency: 'weekly',
            preferred_times: ['周一至周五晚上']
          },
          price: {
            amount: 150,
            unit: 'per_hour'
          },
          student_count: 5,
          requirements: '有高考教学经验',
          status: 'active',
          applications_count: 5,
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
          user: {
            id: 3,
            username: 'student_789',
            role: 'student'
          }
        },
        {
          id: 3,
          user_id: 4,
          task_type: 'tutoring_request',
          teach_type: 'one_on_one',
          course_type: 'subject_coaching',
          title: '物理竞赛辅导',
          description: '针对物理竞赛进行专项辅导，提高竞赛成绩',
          subject: '物理',
          grade: '高中',
          level: '高级',
          objectives: '准备物理竞赛',
          teaching_methods: '一对一辅导',
          commitments: '每周2次',
          location: {
            address: '北京市西城区',
            latitude: 39.9042,
            longitude: 116.4074
          },
          schedule: {
            start_date: new Date().toISOString(),
            end_date: new Date(Date.now() + 90 * 24 * 60 * 60 * 1000).toISOString(),
            duration: 120,
            frequency: 'weekly',
            preferred_times: ['周六下午']
          },
          price: {
            amount: 300,
            unit: 'per_hour'
          },
          student_count: 1,
          requirements: '有物理竞赛辅导经验',
          status: 'active',
          applications_count: 2,
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
          user: {
            id: 4,
            username: 'student_101',
            role: 'student'
          }
        }
      ]
      hasMore.value = false
    } else {
      // 加载更多时发生错误，停止加载
      hasMore.value = false
      console.log('加载更多时获取失败，停止加载')
    }
  } finally {
    // 只有在第一页加载时才设置loading为false，避免加载更多时页面闪烁
    if (currentPage.value === 1) {
      loading.value = false
    }
  }
}

const resetSearch = () => {
  statusFilter.value = ''
  searchKeyword.value = ''
  currentPage.value = 1
  hasMore.value = true
  fetchTasks()
}

// 触摸开始事件
const touchStart = (e: TouchEvent) => {
  touchStartY.value = e.touches[0].clientY
  isPulling.value = false
}

// 触摸移动事件
const touchMove = (e: TouchEvent) => {
  if (isRefreshing.value) return
  
  touchEndY.value = e.touches[0].clientY
  const scrollTop = scrollContainer.value?.scrollTop || 0
  
  // 只有当滚动到顶部时才允许下拉刷新
  if (scrollTop <= 10 && touchEndY.value > touchStartY.value) {
    isPulling.value = true
  }
}

// 触摸结束事件
const touchEnd = async () => {
  if (isPulling.value && !isRefreshing.value) {
    isRefreshing.value = true
    await refreshTasks()
    isRefreshing.value = false
    isPulling.value = false
  }
}

// 刷新任务列表
const refreshTasks = async () => {
  currentPage.value = 1
  hasMore.value = true
  await fetchTasks()
}

// 加载更多任务
const loadMoreTasks = async () => {
  if (loading.value || !hasMore.value) return
  
  // 记录当前滚动位置和容器状态
  const container = scrollContainer.value
  if (!container) return
  
  // 设置加载状态，防止重复触发
  loading.value = true
  
  const scrollTop = container.scrollTop
  const scrollHeight = container.scrollHeight
  const clientHeight = container.clientHeight
  
  // 计算相对于底部的位置，这样更准确
  const distanceFromBottom = scrollHeight - scrollTop - clientHeight
  
  currentPage.value++
  
  try {
    // 确保加载状态至少显示0.5秒，提供更好的用户体验
    const startTime = Date.now()
    await fetchTasks()
    const endTime = Date.now()
    const loadTime = endTime - startTime
    
    // 如果加载时间小于0.5秒，添加延迟确保用户能看到加载提示
    if (loadTime < 500) {
      await new Promise(resolve => setTimeout(resolve, 500 - loadTime))
    }
    
    // 恢复滚动位置
    setTimeout(() => {
      if (scrollContainer.value) {
        const newScrollHeight = scrollContainer.value.scrollHeight
        // 保持相对于底部的位置不变
        scrollContainer.value.scrollTop = newScrollHeight - clientHeight - distanceFromBottom
      }
    }, 100) // 增加一点延迟，确保DOM完全更新
  } finally {
    // 无论成功失败，都设置加载状态为false
    loading.value = false
  }
}

// 监听滚动事件，实现无限滚动
const handleScroll = (e: Event) => {
  const target = e.target as HTMLElement
  const scrollTop = target.scrollTop
  const scrollHeight = target.scrollHeight
  const clientHeight = target.clientHeight
  
  // 当滚动到距离底部100px时，加载更多
  if (scrollTop + clientHeight >= scrollHeight - 100 && !loading.value && hasMore.value) {
    loadMoreTasks()
  }
}

onMounted(() => {
  fetchTasks()
})

// 监听状态过滤器变化
watch(statusFilter, () => {
  searchTasks()
})

onUnmounted(() => {
  console.log('瀑布流加载功能已销毁')
})
</script>

<style scoped>
.task-list {
  height: 100vh;
  background-color: #f5f7fa;
  overflow: hidden;
}

.scroll-container {
  height: 100%;
  overflow-y: auto;
  padding: 20px;
  scroll-behavior: smooth;
}

.scroll-container::-webkit-scrollbar {
  width: 6px;
}

.scroll-container::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

.scroll-container::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
}

.scroll-container::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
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

/* 下拉刷新提示 */
.pull-refresh {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background-color: #f5f7fa;
  border-radius: 8px;
  margin-bottom: 20px;
}

.refresh-icon {
  font-size: 24px;
  margin-bottom: 8px;
}

.pull-refresh p {
  font-size: 14px;
  color: #606266;
  margin: 0;
}

/* 加载更多 */
.load-more {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background-color: #f5f7fa;
  border-radius: 8px;
  margin-top: 20px;
}

.load-more .loading-spinner {
  width: 30px;
  height: 30px;
  margin-bottom: 8px;
}

.load-more p {
  font-size: 14px;
  color: #606266;
  margin: 0;
}

/* 已加载全部 */
.load-all {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background-color: #f5f7fa;
  border-radius: 8px;
  margin-top: 20px;
}

.load-all p {
  font-size: 14px;
  color: #909399;
  margin: 0;
}

/* 加载动画 */
.loading-spinner {
  width: 40px;
  height: 40px;
  border: 4px solid #f3f3f3;
  border-top: 4px solid #409eff;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

.loading-spinner.small {
  width: 20px;
  height: 20px;
  border-width: 2px;
}

/* 错误状态 */
.error-icon {
  font-size: 48px;
  margin-bottom: 16px;
}

.error-state {
  padding: 60px 20px;
  text-align: center;
  color: #f56c6c;
  font-size: 14px;
}

.error-state p {
  margin-bottom: 16px;
}

@media (max-width: 768px) {
  .task-list {
    height: 100vh;
  }
  
  .scroll-container {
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
  
  .pull-refresh,
  .load-more,
  .load-all {
    padding: 15px;
  }
}
</style>
