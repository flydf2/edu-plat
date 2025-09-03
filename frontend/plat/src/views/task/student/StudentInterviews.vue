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
              <el-option label="待处理" value="pending"></el-option>
              <el-option label="已安排" value="scheduled"></el-option>
              <el-option label="进行中" value="in_progress"></el-option>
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
        <div class="stats-container">
          <div class="stat-item">
            <div class="stat-icon">
              <el-icon><Document /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ totalInterviews }}</div>
              <div class="stat-label">总面试数</div>
            </div>
          </div>
          
          <div class="stat-item">
            <div class="stat-icon">
              <el-icon><Clock /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ pendingInterviews }}</div>
              <div class="stat-label">待处理面试</div>
            </div>
          </div>
          
          <div class="stat-item">
            <div class="stat-icon">
              <el-icon><Check /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ confirmedInterviews }}</div>
              <div class="stat-label">已安排面试</div>
            </div>
          </div>
          
          <div class="stat-item">
            <div class="stat-icon">
              <el-icon><Calendar /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ todayInterviews }}</div>
              <div class="stat-label">今日面试</div>
            </div>
          </div>
          
          <div class="stat-item highlight">
            <div class="stat-icon">
              <el-icon><Star /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ Math.round((confirmedInterviews / Math.max(totalInterviews, 1)) * 100) }}%</div>
              <div class="stat-label">面试安排率</div>
            </div>
            <div class="progress-ring">
              <el-progress 
                type="circle" 
                :percentage="Math.round((confirmedInterviews / Math.max(totalInterviews, 1)) * 100)" 
                :width="60"
                :stroke-width="6"
                :color="getProgressColor((confirmedInterviews / Math.max(totalInterviews, 1)) * 100)"
              />
            </div>
          </div>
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
              <el-table-column prop="id" label="面试ID" width="120" />
              <el-table-column label="课程名称" min-width="200">
                <template #default="scope">
                  {{ scope.row.task?.title || '未知课程' }}
                </template>
              </el-table-column>
              <el-table-column label="教师姓名" width="120">
                <template #default="scope">
                  {{ '未知教师' }}
                </template>
              </el-table-column>
              <el-table-column label="面试时间" width="180">
                <template #default="scope">
                  {{ formatDateTime(scope.row.scheduled_at) }}
                </template>
              </el-table-column>
              <el-table-column label="面试方式" width="100">
                <template #default="scope">
                  {{ formatMethod(scope.row.type) }}
                </template>
              </el-table-column>
              <el-table-column label="状态" width="100">
                <template #default="scope">
                  <span v-html="formatStatus(scope.row.status)"></span>
                </template>
              </el-table-column>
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
                    <el-button type="success" size="small" @click="confirmInterview(scope.row.id)" v-if="canConfirmInterview(scope.row)">确认参加</el-button>
                    <el-button type="warning" size="small" @click="rescheduleInterview(scope.row.id)" v-if="canRescheduleInterview(scope.row)">修改时间</el-button>
                    <el-button type="info" size="small" @click="openInterviewResultDialog(scope.row.id)" v-if="canSubmitInterviewResult(scope.row)">面试结果</el-button>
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

  <!-- 面试结果对话框 -->
  <el-dialog
    v-model="showInterviewResultDialog"
    title="提交面试结果"
    width="500px"
    :close-on-click-modal="false"
  >
    <el-form :model="interviewResultForm" label-width="100px">
      <el-form-item label="面试结果" required>
        <el-select v-model="interviewResultForm.result" style="width: 100%">
          <el-option label="通过" value="passed" />
          <el-option label="未通过" value="failed" />
          <el-option label="待定" value="pending" />
        </el-select>
      </el-form-item>
      <el-form-item label="评分" required>
        <el-rate
          v-model="interviewResultForm.rating"
          :max="5"
          :texts="['很差', '较差', '一般', '较好', '很好']"
          show-text
        />
      </el-form-item>
      <el-form-item label="备注">
        <el-input
          v-model="interviewResultForm.notes"
          type="textarea"
          :rows="4"
          placeholder="请输入面试评价和备注信息"
        />
      </el-form-item>
    </el-form>
    <template #footer>
      <span class="dialog-footer">
        <el-button @click="showInterviewResultDialog = false">取消</el-button>
        <el-button type="primary" @click="submitInterviewResult">提交结果</el-button>
      </span>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Refresh, Document, Clock, Check, Calendar, Star } from '@element-plus/icons-vue'
import { interviewAPI, InterviewStatus } from '@/api/interview'
import type { Interview } from '@/api/interview'
import { TaskType, TaskStatus, PriceUnit } from '@/api/task'

const router = useRouter()

// 状态定义
const loading = ref(false)
const isRefreshing = ref(false)
const interviews = ref<Interview[]>([])
const totalCount = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

// 面试结果对话框相关
const showInterviewResultDialog = ref(false)
const currentInterviewId = ref<number | null>(null)
const interviewResultForm = ref({
  result: 'passed' as 'passed' | 'failed' | 'pending',
  notes: '',
  rating: 5
})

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
  try {
    const date = new Date(dateString)
    // 检查是否是有效的日期
    if (isNaN(date.getTime())) return dateString
    
    return new Intl.DateTimeFormat('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    }).format(date)
  } catch (error) {
    return dateString
  }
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
    'online': '在线面试',
    'offline': '线下面试',
    'phone': '电话面试'
  }
  return methodMap[method] || method
}

// 获取进度颜色
const getProgressColor = (progress: number) => {
  if (progress >= 80) return '#67c23a'
  if (progress >= 60) return '#e6a23c'
  if (progress >= 40) return '#f56c6c'
  return '#909399'
}

const formatStatus = (status: string) => {
  const statusMap: Record<string, { text: string, color: string }> = {
    'pending': { text: '待处理', color: '#e6a23c' },
    'scheduled': { text: '已安排', color: '#67c23a' },
    'in_progress': { text: '进行中', color: '#409eff' },
    'completed': { text: '已完成', color: '#52c41a' },
    'cancelled': { text: '已取消', color: '#f56c6c' }
  }
  const statusInfo = statusMap[status] || { text: status, color: '#909399' }
  return `<span style="color: ${statusInfo.color};">${statusInfo.text}</span>`
}

// 判断是否可以确认面试
const canConfirmInterview = (interview: Interview) => {
  // 待处理状态可以确认参加
  return interview.status === InterviewStatus.PENDING
}

// 判断是否可以修改面试时间
const canRescheduleInterview = (interview: Interview) => {
  // 待处理和已安排状态可以修改时间
  return [InterviewStatus.PENDING, InterviewStatus.SCHEDULED].includes(interview.status)
}

// 判断是否可以取消面试
const canCancelInterview = (interview: Interview) => {
  // 待处理和已安排状态可以取消
  return [InterviewStatus.PENDING, InterviewStatus.SCHEDULED].includes(interview.status)
}

// 判断是否可以提交面试结果
const canSubmitInterviewResult = (interview: Interview) => {
  // 已完成状态可以提交面试结果
  return interview.status === InterviewStatus.COMPLETED || interview.status === InterviewStatus.CONFIRMED
}

// 表格行样式
const tableRowClassName = ({ row }: { row: Interview }) => {
  switch (row.status) {
    case InterviewStatus.PENDING:
      return 'row-pending'
    case InterviewStatus.SCHEDULED:
      return 'row-scheduled'
    case InterviewStatus.IN_PROGRESS:
      return 'row-in-progress'
    case InterviewStatus.COMPLETED:
      return 'row-completed'
    case InterviewStatus.CANCELLED:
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
      status: statusFilter.value as InterviewStatus,
      application_id: undefined,
      task_id: undefined,
      role: 'interviewee' as const
    }

    // 临时使用模拟数据进行调试
    // if (process.env.NODE_ENV === 'development') {
    //   console.log('开发环境，使用模拟数据')
    //   const mockData = createMockInterviewData()
    //   interviews.value = mockData
    //   totalCount.value = mockData.length
    //   updateStats()
    //   return
    // }
    
    const response = await interviewAPI.getMyInterviews(params)
    console.log('API响应数据:', response.data)
    console.log('面试列表:', response.data.list)
    
    interviews.value = response.data.list
    totalCount.value = response.data.total
    
    // 更新统计数据
    updateStats()
  } catch (error: any) {
    ElMessage.error('获取面试列表失败：' + (error.message || '未知错误'))
  } finally {
    loading.value = false
    isRefreshing.value = false
  }
}

// 创建模拟面试数据（用于调试）
const createMockInterviewData = (): Interview[] => {
  const now = new Date()
  const tomorrow = new Date(now.getTime() + 24 * 60 * 60 * 1000)
  const nextWeek = new Date(now.getTime() + 7 * 24 * 60 * 60 * 1000)
  
  return [
    {
      id: 1,
      task_id: 1,
      application_id: 1,
      interviewer_id: 1,
      interviewee_id: 1,
      scheduled_at: tomorrow.toISOString(),
      duration: 30,
      type: 'online',
      status: InterviewStatus.PENDING,
      location: '',
      meeting_link: 'https://meet.google.com/abc-defg-hij',
      notes: '请准备数学基础知识',
      created_at: now.toISOString(),
      updated_at: now.toISOString(),
      task: {
        id: 1,
        user_id: 1,
        task_type: TaskType.TUTORING_REQUEST,
        title: '资深数学家教',
        description: '需要高中数学辅导',
        subject: 'math',
        grade: 'high_school',
        location: { address: '北京市', latitude: 39.9042, longitude: 116.4074 },
        schedule: { start_date: '2024-01-01', end_date: '2024-12-31', duration: 60, frequency: 'weekly', preferred_times: ['19:00'] },
        price: { amount: 100, unit: PriceUnit.PER_HOUR },
        student_count: 1,
        requirements: '有经验',
        status: TaskStatus.ACTIVE,
        applications_count: 1,
        created_at: now.toISOString(),
        updated_at: now.toISOString(),
        user: { id: 1, nickname: '张老师', username: 'teacher1', role: 'teacher' }
      },
      application: { id: 1, task_id: 1, applicant_id: 1, applicant_type: 'teacher', message: '我有经验', status: 'pending', contact_count: 0, created_at: now.toISOString(), updated_at: now.toISOString() }
    },
    {
      id: 2,
      task_id: 2,
      application_id: 2,
      interviewer_id: 2,
      interviewee_id: 1,
      scheduled_at: nextWeek.toISOString(),
      duration: 45,
      type: 'offline',
      status: InterviewStatus.SCHEDULED,
      location: '北京市海淀区中关村大街1号',
      meeting_link: '',
      notes: '线下面试，请准时到达',
      created_at: now.toISOString(),
      updated_at: now.toISOString(),
      task: {
        id: 2,
        user_id: 2,
        task_type: TaskType.TUTORING_REQUEST,
        title: '初中英语家教',
        description: '需要初中英语辅导',
        subject: 'english',
        grade: 'middle_school',
        location: { address: '北京市', latitude: 39.9042, longitude: 116.4074 },
        schedule: { start_date: '2024-01-01', end_date: '2024-12-31', duration: 60, frequency: 'weekly', preferred_times: ['20:00'] },
        price: { amount: 80, unit: PriceUnit.PER_HOUR },
        student_count: 1,
        requirements: '英语专业',
        status: TaskStatus.ACTIVE,
        applications_count: 1,
        created_at: now.toISOString(),
        updated_at: now.toISOString(),
        user: { id: 2, nickname: '李老师', username: 'teacher2', role: 'teacher' }
      },
      application: { id: 2, task_id: 2, applicant_id: 2, applicant_type: 'teacher', message: '英语专业毕业', status: 'pending', contact_count: 0, created_at: now.toISOString(), updated_at: now.toISOString() }
    }
  ]
}

// 更新统计数据
const updateStats = () => {
  // 总面试数
  totalInterviews.value = interviews.value.length
  
  // 待处理面试数
  pendingInterviews.value = interviews.value.filter(i => i.status === InterviewStatus.PENDING).length
  
  // 已安排面试数
  confirmedInterviews.value = interviews.value.filter(i => i.status === InterviewStatus.SCHEDULED).length
  
  // 今日面试数
  const today = new Date().toDateString()
  todayInterviews.value = interviews.value.filter(i => {
    if (!i.scheduled_at) return false
    try {
      const interviewDate = new Date(i.scheduled_at).toDateString()
      return interviewDate === today && 
             (i.status === InterviewStatus.PENDING || i.status === InterviewStatus.SCHEDULED)
    } catch {
      return false
    }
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
  router.push(`/applicant/${interviewId}`)
}

// 修改面试时间
const rescheduleInterview = async (interviewId: number) => {
  // 创建时间选择对话框
  ElMessageBox.prompt(
    '请选择新的面试时间（格式：YYYY-MM-DD HH:mm）',
    '修改面试时间',
    {
      confirmButtonText: '确认修改',
      cancelButtonText: '取消',
      inputType: 'text',
      inputPlaceholder: '例如：2024-12-31 14:30',
      inputValue: new Date().toISOString().slice(0, 16).replace('T', ' '),
      type: 'warning'
    }
  )
    .then(async ({ value }) => {
      try {
        // 验证时间格式
        const selectedTime = new Date(value)
        if (isNaN(selectedTime.getTime())) {
          ElMessage.error('时间格式不正确，请使用 YYYY-MM-DD HH:mm 格式')
          return
        }
        
        // 检查时间是否在将来
        if (selectedTime <= new Date()) {
          ElMessage.error('面试时间必须在将来')
          return
        }
        
        // 使用 updateInterviewSchedule 修改面试时间
        await interviewAPI.updateInterviewSchedule(interviewId, {
          scheduled_at: selectedTime.toISOString(),
          reason: '学生重新安排面试时间'
        })
        ElMessage.success('面试时间已修改')
        // 重新加载面试列表
        fetchInterviews(currentPage.value, pageSize.value)
      } catch (error: any) {
        ElMessage.error('修改失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 确认面试时间
const confirmInterview = async (interviewId: number) => {
  ElMessageBox.confirm(
    '确认可以参加面试吗？确认后教师将收到通知。',
    '确认面试',
    {
      confirmButtonText: '确认参加',
      cancelButtonText: '取消',
      type: 'success'
    }
  )
    .then(async () => {
      try {
        // 使用 confirmInterview 确认可以参加面试
        await interviewAPI.confirmInterview(interviewId)
        ElMessage.success('面试已确认')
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

// 重新安排面试（已更新为修改面试时间功能）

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

// 前往需求发布页面
const goToRequirements = () => {
  router.push('/student/requirements/create')
}

// 显示面试结果对话框
const openInterviewResultDialog = (interviewId: number) => {
  currentInterviewId.value = interviewId
  // 重置表单
  interviewResultForm.value = {
    result: 'passed',
    notes: '',
    rating: 5
  }
  showInterviewResultDialog.value = true
}

// 提交面试结果
const submitInterviewResult = async () => {
  if (!currentInterviewId.value) return
  
  try {
    await interviewAPI.completeInterview(currentInterviewId.value, {
      result: interviewResultForm.value.result as any,
      notes: interviewResultForm.value.notes,
      rating: interviewResultForm.value.rating
    })
    
    ElMessage.success('面试结果已提交')
    showInterviewResultDialog.value = false
    currentInterviewId.value = null
    
    // 重新加载面试列表
    fetchInterviews(currentPage.value, pageSize.value)
  } catch (error: any) {
    ElMessage.error('提交面试结果失败：' + (error.message || '未知错误'))
  }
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
  background: linear-gradient(135deg, #f5f7fa 0%, #e4e7ed 100%);
  padding: 24px 20px;
  border-radius: 12px;
  border: 1px solid #e4e7ed;

  .stats-container {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
    gap: 20px;
    max-width: 1200px;
    margin: 0 auto;
  }

  .stat-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 12px;
    background: white;
    border-radius: 12px;
    padding: 20px 16px;
    box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
    transition: all 0.3s ease;
    position: relative;
    overflow: hidden;

    &:hover {
      transform: translateY(-4px);
      box-shadow: 0 8px 30px rgba(0, 0, 0, 0.12);
    }

    &::before {
      content: '';
      position: absolute;
      top: 0;
      left: 0;
      right: 0;
      height: 3px;
      background: linear-gradient(90deg, #409eff, #67c23a);
    }

    .stat-icon {
      font-size: 28px;
      color: #409eff;
      margin-bottom: 8px;
    }

    .stat-content {
      text-align: center;

      .stat-value {
        font-size: 24px;
        font-weight: 700;
        color: #303133;
        margin-bottom: 4px;
        line-height: 1;
      }

      .stat-label {
        font-size: 13px;
        color: #606266;
        font-weight: 500;
      }
    }

    .progress-ring {
      margin-top: 8px;
      
      .el-progress {
        margin: 0;
      }
    }
  }

  .highlight {
    background: linear-gradient(135deg, #e6f7ff 0%, #d9ecff 100%);
    border: 2px solid #409eff;
    transform: scale(1.05);

    &::before {
      background: linear-gradient(90deg, #409eff, #67c23a);
      height: 4px;
    }

    .stat-value {
      color: #409eff;
    }

    .stat-label {
      color: #409eff;
    }

    .stat-icon {
      color: #409eff;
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
      .row-scheduled {
        background-color: #f0f9eb;
      }
      .row-in-progress {
        background-color: #e6f7ff;
      }
      .row-completed {
        background-color: #f6ffed;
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
  
  // 统计信息响应式优化
  .interview-stats-container {
    padding: 16px 12px;
    
    .stats-container {
      grid-template-columns: repeat(2, 1fr);
      gap: 12px;
    }
    
    .stat-item {
      padding: 16px 12px;
      
      .stat-icon {
        font-size: 24px;
        margin-bottom: 6px;
      }
      
      .stat-content {
        .stat-value {
          font-size: 20px;
        }
        
        .stat-label {
          font-size: 12px;
        }
      }
    }
    
    .highlight {
      transform: none;
    }
  }
}

// 平板端适配
@media (max-width: 1200px) and (min-width: 769px) {
  .interview-stats-container {
    .stats-container {
      grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
      gap: 16px;
    }
    
    .stat-item {
      padding: 18px 14px;
      
      .stat-icon {
        font-size: 26px;
      }
      
      .stat-content {
        .stat-value {
          font-size: 22px;
        }
        
        .stat-label {
          font-size: 12px;
        }
      }
    }
  }
}

/* 面试结果对话框样式 */
.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.el-rate {
  margin-top: 8px;
}
</style>