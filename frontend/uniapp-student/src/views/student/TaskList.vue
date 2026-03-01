<template>
  <div class="task-list">
    <h1>任务列表</h1>
    <div class="filter-bar">
      <select v-model="statusFilter" class="filter-select">
        <option value="">全部状态</option>
        <option :value="TaskStatus.ACTIVE">活跃</option>
        <option :value="TaskStatus.PAUSED">暂停</option>
        <option :value="TaskStatus.COMPLETED">已完成</option>
        <option :value="TaskStatus.CANCELLED">已取消</option>
      </select>
      <input type="text" v-model="searchKeyword" placeholder="搜索任务" class="search-input">
      <button class="btn btn-primary" @click="fetchTasks">搜索</button>
    </div>
    <div v-if="loading" class="loading-state">
      <p>加载中...</p>
    </div>
    <div v-else-if="error" class="error-state">
      <p>{{ error }}</p>
    </div>
    <div v-else class="task-card-list">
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
    </div>
    <div v-if="!loading && !error && tasks.length === 0" class="empty-state">
      <p>暂无任务</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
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

const fetchTasks = async () => {
  loading.value = true
  error.value = ''
  try {
    const response = await taskApi.getTaskList({
      page: currentPage.value,
      pageSize: pageSize.value,
      status: statusFilter.value || undefined
    })
    if (response && response.data) {
      tasks.value = response.data.list || []
      total.value = response.data.total || 0
    }
  } catch (err) {
    console.error('获取任务列表失败:', err)
    error.value = '获取任务列表失败'
    // 使用备用数据
    tasks.value = [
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
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchTasks()
})
</script>

<style scoped>
.task-list {
  padding: 20px 0;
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

@media (max-width: 768px) {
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
}
</style>
