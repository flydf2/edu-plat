<template>
  <div class="student-interviews-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>我的面试</h1>
        </div>
        <p>查看和管理您的家教面试安排</p>
      </div>

      <div class="interviews-filter-container">
        <el-card class="filter-card">
          <div class="search-form">
            <el-input
              v-model="searchQuery"
              placeholder="搜索教师姓名或课程名称"
              class="search-input"
              :prefix-icon="Search"
            />
            <el-select
              v-model="statusFilter"
              placeholder="面试状态"
              class="status-select"
            >
              <el-option label="全部" value=""></el-option>
              <el-option label="待确认" value="pending_confirmation"></el-option>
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
            :value="totalInterviews"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">总面试数</span>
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
            :value="confirmedInterviews"
            :precision="0"
            class="stat-card"
          >
            <template #label>
              <span class="stat-label">已确认面试</span>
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
            <el-button type="primary" @click="goToRequirements" style="margin-top: 20px;">发布家教需求</el-button>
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
              <el-table-column prop="interview_id" label="面试ID" width="120" />
              <el-table-column prop="task_title" label="课程名称" min-width="200" />
              <el-table-column prop="teacher_name" label="教师姓名" width="120" />
              <el-table-column prop="interview_time" label="面试时间" width="180" :formatter="formatDateTime" />
              <el-table-column prop="interview_method" label="面试方式" width="100" :formatter="formatMethod" />
              <el-table-column prop="status" label="状态" width="100" :formatter="formatStatus" />
              <el-table-column prop="meeting_link" label="会议链接" min-width="150" show-overflow-tooltip>
                <template #default="scope">
                  <a v-if="scope.row.meeting_link" :href="scope.row.meeting_link" target="_blank" class="meeting-link">进入会议</a>
                  <span v-else>暂无</span>
                </template>
              </el-table-column>
              <el-table-column label="操作" width="200" fixed="right">
                <template #default="scope">
                  <div class="action-buttons">
                    <el-button type="primary" size="small" @click="viewInterviewDetail(scope.row.id)">详情</el-button>
                    <el-button type="success" size="small" @click="confirmInterview(scope.row.id)" v-if="canConfirmInterview(scope.row)">确认时间</el-button>
                    <el-button type="warning" size="small" @click="rescheduleInterview(scope.row.id)" v-if="canRescheduleInterview(scope.row)">重新安排</el-button>
                    <el-button type="danger" size="small" @click="cancelInterview(scope.row.id)" v-if="canCancelInterview(scope.row)">取消面试</el-button>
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
import { Search, Refresh, Calendar, Clock, VideoPlay, Phone, User } from '@element-plus/icons-vue'
import { interviewAPI } from '@/api/interview'
import type { Interview, InterviewStatus, MeetingPlatform } from '@/api/interview'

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
const totalInterviews = ref(0)
const pendingInterviews = ref(0)
const confirmedInterviews = ref(0)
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

const formatDate = (dateString: string) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit'
  }).format(date)
}

const formatMethod = (method: string) => {
  const methodMap: Record<string, string> = {
    'online': '线上视频',
    'offline': '线下面谈',
    'phone': '电话沟通'
  }
  return methodMap[method] || method
}

const formatStatus = (status: string) => {
  const statusMap: Record<string, { text: string, color: string }> = {
    'pending_confirmation': { text: '待确认', color: '#e6a23c' },
    'confirmed': { text: '已确认', color: '#67c23a' },
    'completed': { text: '已完成', color: '#409eff' },
    'cancelled': { text: '已取消', color: '#f56c6c' }
  }
  const statusInfo = statusMap[status] || { text: status, color: '#909399' }
  return `<span style="color: ${statusInfo.color};">${statusInfo.text}</span>`
}

// 判断是否可以确认面试
const canConfirmInterview = (interview: Interview) => {
  // 待确认状态可以确认
  return interview.status === 'pending_confirmation'
}

// 判断是否可以重新安排面试
const canRescheduleInterview = (interview: Interview) => {
  // 待确认和已确认状态可以重新安排
  return interview.status === 'pending_confirmation' || interview.status === 'confirmed'
}

// 判断是否可以取消面试
const canCancelInterview = (interview: Interview) => {
  // 待确认和已确认状态可以取消
  return interview.status === 'pending_confirmation' || interview.status === 'confirmed'
}

// 表格行样式
const tableRowClassName = ({ row }: { row: Interview }) => {
  switch (row.status) {
    case 'pending_confirmation':
      return 'row-pending'
    case 'confirmed':
      return 'row-confirmed'
    case 'completed':
      return 'row-completed'
    case 'cancelled':
      return 'row-cancelled'
    default:
      return ''
  }
}

// 获取面试列表
const fetchInterviews = async (page: number = 1, size: number = 10, refresh: boolean = false) => {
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
      startDate: dateRange.value?.[0] || '',
      endDate: dateRange.value?.[1] || '',
      sort: 'interview_time',
      order: 'asc'
    }

    const response = await interviewAPI.getMyInterviews(params)
    interviews.value = response.list
    totalCount.value = response.total
    
    // 更新统计数据
    updateStats()
  } catch (error: any) {
    ElMessage.error('获取面试列表失败：' + (error.message || '未知错误'))
  } finally {
    loading.value = false
    isRefreshing.value = false
  }
}

// 更新统计数据
const updateStats = () => {
  // 总面试数
  totalInterviews.value = interviews.value.length
  
  // 待确认面试数
  pendingInterviews.value = interviews.value.filter(i => i.status === 'pending_confirmation').length
  
  // 已确认面试数
  confirmedInterviews.value = interviews.value.filter(i => i.status === 'confirmed').length
  
  // 今日面试数
  const today = new Date().toDateString()
  todayInterviews.value = interviews.value.filter(i => {
    if (!i.interview_time) return false
    const interviewDate = new Date(i.interview_time).toDateString()
    return interviewDate === today && (i.status === 'pending_confirmation' || i.status === 'confirmed')
  }).length
}

// 搜索面试
const searchInterviews = () => {
  currentPage.value = 1
  fetchInterviews(1, pageSize.value)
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
  router.push(`/student/interviews/${interviewId}`)
}

// 确认面试时间
const confirmInterview = async (interviewId: number) => {
  ElMessageBox.confirm(
    '确认面试时间安排吗？确认后教师将收到通知。',
    '确认面试',
    {
      confirmButtonText: '确认时间',
      cancelButtonText: '取消',
      type: 'success'
    }
  )
    .then(async () => {
      try {
        await interviewAPI.confirmInterview(interviewId)
        ElMessage.success('面试时间已确认')
        // 重新加载面试列表
        fetchInterviews(currentPage.value, pageSize.value)
      } catch (error: any) {
        ElMessage.error('确认失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 重新安排面试
const rescheduleInterview = (interviewId: number) => {
  // 跳转到重新安排面试页面或打开弹窗
  router.push(`/student/interviews/reschedule/${interviewId}`)
}

// 取消面试
const cancelInterview = async (interviewId: number) => {
  ElMessageBox.prompt(
    '请输入取消面试的原因：',
    '取消面试',
    {
      confirmButtonText: '确定取消',
      cancelButtonText: '取消',
      inputType: 'textarea',
      inputPlaceholder: '请输入取消原因，教师将收到通知',
      type: 'error'
    }
  )
    .then(async ({ value }) => {
      try {
        await interviewAPI.cancelInterview(interviewId, value)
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

// 前往需求发布页面
const goToRequirements = () => {
  router.push('/student/requirements/create')
}

// 组件挂载时加载数据
onMounted(() => {
  fetchInterviews()
})
</script>

<style scoped lang="scss">
.student-interviews-page {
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

.interviews-filter-container {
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
      align-items: center;
      gap: 10px;
      justify-content: space-between;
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
        background-color: #ecf5ff;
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
      .meeting-link {
        color: #409eff;
        text-decoration: none;
        &:hover {
          text-decoration: underline;
        }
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
  .interviews-table {
    display: block;
    overflow-x: auto;
  }
}
</style>