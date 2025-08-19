<template>
  <div class="interviews-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>面试管理</h1>
        </div>
        <p>管理学生家教需求的面试安排</p>
      </div>

      <div class="interview-filter-container">
        <el-card class="filter-card">
          <div class="search-form">
            <el-input
              v-model="searchQuery"
              placeholder="搜索任务标题或学生名称"
              class="search-input"
              :prefix-icon="Search"
            />
            <el-select
              v-model="statusFilter"
              placeholder="面试状态"
              class="status-select"
            >
              <el-option label="全部" value=""></el-option>
              <el-option label="待确认" value="pending"></el-option>
              <el-option label="已确认" value="confirmed"></el-option>
              <el-option label="已完成" value="completed"></el-option>
              <el-option label="已取消" value="cancelled"></el-option>
            </el-select>
            <el-date-picker
              v-model="dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              class="date-range-picker"
            />
            <el-button type="primary" @click="searchInterviews">搜索</el-button>
            <el-button @click="resetFilters">重置</el-button>
          </div>
        </el-card>
      </div>

      <div class="interview-stats-container">
        <div class="stats-grid">
          <el-statistic
            :value="upcomingInterviews"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">待进行面试</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="pendingInterviews"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">待确认面试</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="completedInterviews"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">已完成面试</span>
            </template>
          </el-statistic>
          <el-statistic
            :value="todayInterviews"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">今日面试</span>
            </template>
          </el-statistic>
        </div>
      </div>

      <div class="interviews-container">
        <el-card class="interviews-card">
          <template #header>
            <div class="card-header">
              <span>面试列表</span>
              <el-button type="text" @click="refreshInterviews" :loading="isRefreshing">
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
          <div v-else-if="interviews.length === 0" class="empty-state">
            <el-empty description="暂无面试安排" />
          </div>

          <!-- 面试列表 -->
          <div v-else class="interviews-table-container">
            <el-table
              :data="interviews"
              style="width: 100%"
              border
              size="medium"
              :row-class-name="tableRowClassName"
            >
              <el-table-column prop="id" label="面试ID" width="100" />
              <el-table-column prop="task_title" label="任务标题" min-width="200" />
              <el-table-column prop="student_name" label="学生名称" width="120" />
              <el-table-column prop="interview_time" label="面试时间" width="180" :formatter="formatDateTime" />
              <el-table-column prop="interview_type" label="面试方式" width="100" :formatter="formatInterviewType" />
              <el-table-column prop="status" label="状态" width="100" :formatter="formatStatus" />
              <el-table-column label="操作" width="180" fixed="right">
                <template #default="scope">
                  <div class="action-buttons">
                    <el-button type="primary" size="small" @click="viewInterviewDetail(scope.row.id)">详情</el-button>
                    <el-button type="success" size="small" @click="confirmInterview(scope.row.id)" v-if="canConfirmInterview(scope.row)">确认时间</el-button>
                    <el-button type="warning" size="small" @click="rescheduleInterview(scope.row.id)" v-if="canRescheduleInterview(scope.row)">重新安排</el-button>
                    <el-button type="danger" size="small" @click="cancelInterview(scope.row.id)" v-if="canCancelInterview(scope.row)">取消</el-button>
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
import { Search, Refresh } from '@element-plus/icons-vue'
import { InterviewStatus, MeetingPlatform, interviewAPI } from '@/api/interview'
import type { Interview } from '@/api/interview'
import type { UserInfo } from '@/api/task'

// 搜索面试参数接口
interface SearchInterviewParams {
  keyword?: string
  page: number
  pageSize: number
  status?: InterviewStatus[]
  start_time?: string
  end_time?: string
  role: 'interviewer'
}

const router = useRouter()

// 状态定义
const loading = ref(false)
const isRefreshing = ref(false)
const interviews = ref<Interview[]>([])
const totalCount = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

// 搜索和筛选条件
const searchQuery = ref('')
const statusFilter = ref('')
const dateRange = ref<[string, string] | null>(null)

// 统计数据
const upcomingInterviews = ref(0)
const pendingInterviews = ref(0)
const completedInterviews = ref(0)
const todayInterviews = ref(0)

// 格式化函数
const formatDateTime = (dateString: string) => {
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

const formatInterviewType = (type: string) => {
  const typeMap: Record<string, string> = {
    'online': '线上视频',
    'offline': '线下面试'
  }
  return typeMap[type] || type
}

const formatStatus = (status: string) => {
  const statusMap: Record<string, { text: string, color: string }> = {
    'pending': { text: '待确认', color: '#e6a23c' },
    'confirmed': { text: '已确认', color: '#67c23a' },
    'completed': { text: '已完成', color: '#909399' },
    'cancelled': { text: '已取消', color: '#f56c6c' }
  }
  const statusInfo = statusMap[status] || { text: status, color: '#909399' }
  return `<span style="color: ${statusInfo.color};">${statusInfo.text}</span>`
}

// 判断是否可以确认面试（开始面试）
const canConfirmInterview = (interview: Interview) => {
  // 只有待确认状态可以开始面试
  return interview.status === InterviewStatus.SCHEDULED
}

// 判断是否可以重新安排面试
const canRescheduleInterview = (interview: Interview) => {
  // 待确认和已确认状态可以重新安排
  return interview.status === InterviewStatus.SCHEDULED || interview.status === InterviewStatus.IN_PROGRESS
}

// 判断是否可以取消面试
const canCancelInterview = (interview: Interview) => {
  // 待确认和已确认状态可以取消
  return interview.status === InterviewStatus.SCHEDULED || interview.status === InterviewStatus.IN_PROGRESS
}

// 表格行样式
const tableRowClassName = ({ row }: { row: Interview }) => {
  switch (row.status) {
    case InterviewStatus.SCHEDULED:
      return 'row-pending'
    case InterviewStatus.IN_PROGRESS:
      return 'row-confirmed'
    case InterviewStatus.COMPLETED:
      return 'row-completed'
    case InterviewStatus.CANCELLED:
      return 'row-cancelled'
    default:
      return ''
  }
}

// 获取面试列表
const fetchInterviews = async (page: number = 1, pageSize: number = 10, refresh: boolean = false, searchParams?: Partial<SearchInterviewParams>) => {
  loading.value = true
  try {
    const params: SearchInterviewParams = {
      page: page,
      pageSize: pageSize,
      role: 'interviewer',
      ...searchParams
    }
    
    const response = await interviewAPI.getMyInterviews(params)
    interviews.value = response.data.map((interview: Interview) => ({
      id: interview.id,
      task_title: interview.task?.title || '未知任务',
      student_name: interview.interviewee?.name || '未知学生',
      interview_time: interview.scheduled_time,
      interview_type: interview.meeting_info.platform === MeetingPlatform.TENCENT_MEETING || 
                      interview.meeting_info.platform === MeetingPlatform.ZOOM ? 'online' : 'offline',
      status: interview.status
    }))
    totalCount.value = response.total
    updateStats()
  } catch (error: any) {
    ElMessage.error('获取面试列表失败：' + (error.message || '未知错误'))
    console.error('Error fetching interviews:', error)
  } finally {
    loading.value = false
  }
}

// 更新统计数据
const updateStats = () => {
  const today = new Date().toISOString().split('T')[0]
  
  // 待进行面试数量（进行中）
  upcomingInterviews.value = interviews.value.filter(i => i.status === InterviewStatus.IN_PROGRESS).length
  
  // 待确认面试数量
  pendingInterviews.value = interviews.value.filter(i => i.status === InterviewStatus.SCHEDULED).length
  
  // 已完成面试数量
  completedInterviews.value = interviews.value.filter(i => i.status === InterviewStatus.COMPLETED).length
  
  // 今日面试数量
  todayInterviews.value = interviews.value.filter(i => 
    (i.status === InterviewStatus.IN_PROGRESS || i.status === InterviewStatus.SCHEDULED) && 
    i.interview_time?.startsWith(today)
  ).length
}

// 搜索面试
const searchInterviews = () => {
  currentPage.value = 1
  // 构建搜索参数并调用API
  const searchParams: Partial<SearchInterviewParams> = {}
  
  // 添加关键词筛选
  if (searchQuery.value) {
    searchParams.keyword = searchQuery.value
  }
  
  // 添加状态筛选
  if (statusFilter.value) {
    // 将前端状态字符串映射回InterviewStatus枚举值
    const statusMap: Record<string, InterviewStatus> = {
      'pending': InterviewStatus.SCHEDULED,
      'confirmed': InterviewStatus.IN_PROGRESS,
      'completed': InterviewStatus.COMPLETED,
      'cancelled': InterviewStatus.CANCELLED
    }
    
    if (statusMap[statusFilter.value]) {
      searchParams.status = [statusMap[statusFilter.value]]
    }
  }
  
  // 添加日期范围筛选
  if (dateRange.value) {
    searchParams.start_time = dateRange.value[0]
    searchParams.end_time = dateRange.value[1]
  }
  
  fetchInterviews(1, pageSize.value, false, searchParams)
}

// 重置筛选条件
const resetFilters = () => {
  searchQuery.value = ''
  statusFilter.value = ''
  dateRange.value = null
  currentPage.value = 1
  fetchInterviews(1, pageSize.value)
}

// 刷新面试列表
const refreshInterviews = () => {
  fetchInterviews(currentPage.value, pageSize.value, true)
}

// 分页处理
const handleSizeChange = (size: number) => {
  pageSize.value = size
  fetchInterviews(1, size)
}

const handleCurrentChange = (current: number) => {
  currentPage.value = current
  fetchInterviews(current, pageSize.value)
}

// 查看面试详情
const viewInterviewDetail = (interviewId: number) => {
  router.push(`/teacher/interviews/${interviewId}`)
}

// 确认面试时间（开始面试）
const confirmInterview = async (interviewId: number) => {
  try {
    // 查找当前面试信息以确保状态正确
    const interview = interviews.value.find(i => i.id === interviewId)
    if (!interview || interview.status !== InterviewStatus.SCHEDULED) {
      ElMessage.warning('只有待确认的面试才能开始')
      return
    }
    
    await interviewAPI.startInterview(interviewId)
    ElMessage.success('面试已开始')
    // 重新加载面试列表
    fetchInterviews(currentPage.value, pageSize.value)
  } catch (error: any) {
    ElMessage.error('操作失败：' + (error.message || '未知错误'))
  }
}

// 重新安排面试
const rescheduleInterview = (interviewId: number) => {
  ElMessageBox.prompt(
    '请选择新的面试时间：',
    '重新安排面试',
    {
      confirmButtonText: '确认',
      cancelButtonText: '取消',
      inputPlaceholder: '选择时间',
      inputType: 'datetime-local'
    }
  )
    .then(async ({ value }) => {
      if (!value) {
        ElMessage.warning('请选择面试时间')
        return
      }
      if (new Date(value) <= new Date()) {
        ElMessage.warning('面试时间不能早于当前时间')
        return
      }
      
      try {
        // API 需要的参数格式是 { scheduled_time: value }
        await interviewAPI.updateInterviewSchedule(interviewId, { scheduled_time: value })
        ElMessage.success('面试时间已重新安排')
        // 重新加载面试列表
        fetchInterviews(currentPage.value, pageSize.value)
      } catch (error: any) {
        ElMessage.error('重新安排失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 取消面试
const cancelInterview = (interviewId: number) => {
  ElMessageBox.prompt(
    '请输入取消原因：',
    '取消面试',
    {
      confirmButtonText: '确认取消',
      cancelButtonText: '取消',
      inputType: 'textarea',
      placeholder: '请简要说明取消面试的原因'
    }
  )
    .then(async ({ value }) => {
      if (!value || value.trim() === '') {
        ElMessage.warning('请输入取消原因')
        return
      }
      try {
        // API 需要的参数格式是 { reason: value }
        await interviewAPI.cancelInterview(interviewId, { reason: value })
        ElMessage.success('面试已取消')
        // 重新加载面试列表
        fetchInterviews(currentPage.value, pageSize.value)
      } catch (error: any) {
        ElMessage.error('取消失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 组件挂载时加载数据
onMounted(() => {
  fetchInterviews()
})
</script>

<style scoped lang="scss">
.interviews-page {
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

.interview-filter-container {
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

.interview-stats-container {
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

.interviews-container {
  .interviews-card {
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
  .interviews-table-container {
    .interviews-table {
      margin-top: 10px;
      .row-pending {
        background-color: #fdf6ec;
      }
      .row-confirmed {
        background-color: #f0f9eb;
      }
      .row-completed {
        background-color: #f5f5f5;
        opacity: 0.7;
      }
      .row-cancelled {
        background-color: #fef0f0;
        opacity: 0.7;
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
  .interviews-table {
    display: block;
    overflow-x: auto;
  }
}
</style>