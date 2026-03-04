<template>
  <div class="application-list">
    <h1 class="page-title">家教申请记录</h1>
    
    <div class="filter-bar">
      <select v-model="statusFilter" class="filter-select" @change="fetchApplications">
        <option value="">全部状态</option>
        <option value="pending">待处理</option>
        <option value="accepted">已接受</option>
        <option value="rejected">已拒绝</option>
        <option value="cancelled">已取消</option>
      </select>
    </div>
    
    <div v-if="loading" class="loading-state">
      <p>加载中...</p>
    </div>
    <div v-else-if="error" class="error-state">
      <p>{{ error }}</p>
      <button class="btn btn-primary" @click="fetchApplications">重新加载</button>
    </div>
    <div v-else-if="applications.length === 0" class="empty-state">
      <p>暂无申请记录</p>
    </div>
    <div v-else class="applications-container">
      <div v-for="item in applications" :key="item.id" class="application-card">
        <div class="card-header">
          <h3 class="task-title">{{ item.task.title }}</h3>
          <span class="application-status" :class="item.status">{{ getApplicationStatusText(item.status) }}</span>
        </div>
        <div class="card-content">
          <div class="task-info">
            <span class="info-item">
              <strong>任务类型：</strong>{{ getTaskTypeText(item.task.task_type) }}
            </span>
            <span class="info-item">
              <strong>价格：</strong>¥{{ item.task.price.amount }}/{{ getPriceUnitText(item.task.price.unit) }}
            </span>
            <span class="info-item">
              <strong>发布时间：</strong>{{ item.task.created_at }}
            </span>
          </div>
          <div class="application-info">
            <h4>申请理由</h4>
            <p class="application-content">{{ item.content }}</p>
            <p class="application-time">申请时间：{{ item.created_at }}</p>
          </div>
        </div>
        <div class="card-actions">
          <router-link :to="`/task/detail/${item.task.id}`" class="btn btn-default">查看任务详情</router-link>
          <button v-if="item.status === 'pending'" class="btn btn-primary" @click="cancelApplication(item.id)">
            取消申请
          </button>
        </div>
      </div>
    </div>
    
    <div v-if="total > 0" class="pagination">
      <button class="page-btn" :disabled="currentPage === 1" @click="changePage(currentPage - 1)">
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
      
      <button class="page-btn" :disabled="currentPage === totalPages" @click="changePage(currentPage + 1)">
        下一页
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { taskApi, ApplicationStatus, TaskType, PriceUnit } from '../../api/task'
import type { Application } from '../../api/task'

const loading = ref(false)
const error = ref('')
const applications = ref<Application[]>([])
const statusFilter = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)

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

// 获取申请状态文本
const getApplicationStatusText = (status: ApplicationStatus) => {
  const statusMap: Record<ApplicationStatus, string> = {
    [ApplicationStatus.PENDING]: '待处理',
    [ApplicationStatus.ACCEPTED]: '已接受',
    [ApplicationStatus.REJECTED]: '已拒绝',
    [ApplicationStatus.CANCELLED]: '已取消'
  }
  return statusMap[status] || status
}

// 获取任务类型文本
const getTaskTypeText = (taskType: TaskType) => {
  const taskTypeMap: Record<TaskType, string> = {
    [TaskType.TUTORING_REQUEST]: 'tutoring_request',
    [TaskType.TEACHING_OFFER]: 'teaching_offer'
  }
  return taskTypeMap[taskType] || taskType
}

// 获取价格单位文本
const getPriceUnitText = (priceUnit: PriceUnit) => {
  const priceUnitMap: Record<PriceUnit, string> = {
    [PriceUnit.PER_HOUR]: '小时',
    [PriceUnit.PER_SESSION]: '课时',
    [PriceUnit.TOTAL]: '总计'
  }
  return priceUnitMap[priceUnit] || priceUnit
}

// 切换页码
const changePage = (page: number) => {
  currentPage.value = page
  fetchApplications()
}

// 获取家教申请列表
const fetchApplications = async () => {
  try {
    loading.value = true
    error.value = ''
    const params: any = {
      page: currentPage.value,
      pageSize: pageSize.value
    }
    if (statusFilter.value) {
      params.status = statusFilter.value
    }
    const response = await taskApi.getMyApplications(params)
    if (response && response.data) {
      applications.value = response.data.list
      total.value = response.data.total
    }
  } catch (err) {
    console.error('获取申请记录失败:', err)
    error.value = '获取申请记录失败'
    // 使用备用数据
    applications.value = [
      {
        id: 1,
        task_id: 1,
        user_id: 1,
        content: '我有丰富的教学经验，能够帮助学生提高成绩',
        status: 'pending',
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        user: {
          id: 1,
          username: 'student_123',
          role: 'student'
        },
        task: {
          id: 1,
          user_id: 2,
          task_type: 'tutoring_request',
          teach_type: 'one_on_one',
          course_type: 'subject_coaching',
          title: '编程作业辅导',
          description: '完成第三章的编程练习，包括数组和对象的操作。',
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
          requirements: '有编程基础，能够独立完成作业',
          status: 'active',
          applications_count: 1,
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
          user: {
            id: 2,
            username: 'teacher_456',
            role: 'teacher'
          }
        }
      }
    ]
    total.value = applications.value.length
  } finally {
    loading.value = false
  }
}

// 取消申请
const cancelApplication = async (id: number) => {
  try {
    loading.value = true
    await taskApi.cancelApplication(id)
    // 重新获取申请记录
    fetchApplications()
  } catch (error) {
    console.error('取消申请失败:', error)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchApplications()
})
</script>

<style scoped>
.application-list {
  background-color: #f5f5f5;
  min-height: 100vh;
  padding: 20px;
}

.page-title {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 20px;
}

.filter-bar {
  margin-bottom: 20px;
  display: flex;
  justify-content: flex-end;
}

.filter-select {
  padding: 8px 16px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  color: #606266;
}

.loading-state,
.error-state,
.empty-state {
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
  color: #909399;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
}

.applications-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-bottom: 20px;
}

.application-card {
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

.card-header {
  padding: 16px 20px;
  border-bottom: 1px solid #ebeef5;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.task-title {
  font-size: 18px;
  font-weight: 500;
  color: #303133;
  margin: 0;
  flex: 1;
}

.application-status {
  padding: 2px 8px;
  border-radius: 10px;
  font-size: 12px;
  font-weight: 500;
}

.application-status.pending {
  background-color: #fdf6ec;
  color: #e6a23c;
}

.application-status.accepted {
  background-color: #f0f9eb;
  color: #67c23a;
}

.application-status.rejected {
  background-color: #fef0f0;
  color: #f56c6c;
}

.application-status.cancelled {
  background-color: #f5f7fa;
  color: #909399;
}

.card-content {
  padding: 20px;
}

.task-info {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  margin-bottom: 16px;
  padding-bottom: 16px;
  border-bottom: 1px solid #ebeef5;
}

.info-item {
  font-size: 14px;
  color: #606266;
}

.application-info h4 {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
  margin: 0 0 12px 0;
}

.application-content {
  font-size: 14px;
  color: #606266;
  line-height: 1.5;
  margin-bottom: 12px;
}

.application-time {
  font-size: 12px;
  color: #909399;
  margin: 0;
}

.card-actions {
  padding: 16px 20px;
  border-top: 1px solid #ebeef5;
  display: flex;
  gap: 12px;
  justify-content: flex-end;
}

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

.btn-primary:disabled {
  background-color: #c6e2ff;
  cursor: not-allowed;
}

.btn-default {
  background-color: #f5f7fa;
  color: #606266;
  border: 1px solid #dcdfe6;
}

.btn-default:hover {
  background-color: #e4e7ed;
}

.btn-default:disabled {
  background-color: #f5f7fa;
  color: #c0c4cc;
  cursor: not-allowed;
}

@media (max-width: 768px) {
  .application-list {
    padding: 12px;
  }
  
  .page-title {
    font-size: 20px;
  }
  
  .task-info {
    flex-direction: column;
    gap: 8px;
  }
  
  .card-actions {
    flex-direction: column;
  }
  
  .btn {
    width: 100%;
  }
  
  .pagination {
    flex-direction: column;
    gap: 8px;
  }
}
</style>