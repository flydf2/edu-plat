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
              <div class="stat-value">{{ scheduledInterviews }}</div>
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
              <div class="stat-value">{{ Math.round((scheduledInterviews / Math.max(totalInterviews, 1)) * 100) }}%</div>
              <div class="stat-label">面试安排率</div>
            </div>
            <div class="progress-ring">
              <el-progress 
                type="circle" 
                :percentage="Math.round((scheduledInterviews / Math.max(totalInterviews, 1)) * 100)" 
                :width="60"
                :stroke-width="6"
                :color="getProgressColor((scheduledInterviews / Math.max(totalInterviews, 1)) * 100)"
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
              <el-table-column label="任务标题" min-width="200">
                <template #default="scope">
                  {{ scope.row.task?.title || '未知任务' }}
                </template>
              </el-table-column>
              <el-table-column label="学生名称" width="120">
                <template #default="scope">
                  {{ '未知学生' }}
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
                    <el-button type="success" size="small" @click="startInterview(scope.row.id)" v-if="canStartInterview(scope.row)">开始面试</el-button>
                    <el-button type="warning" size="small" @click="rescheduleInterview(scope.row.id)" v-if="canRescheduleInterview(scope.row)">重新安排</el-button>
                    <el-button type="info" size="small" @click="completeInterview(scope.row.id)" v-if="canCompleteInterview(scope.row)">完成面试</el-button>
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

      <!-- 完成面试对话框 -->
      <el-dialog
        v-model="showCompleteDialog"
        title="完成面试"
        width="500px"
        :close-on-click-modal="false"
      >
        <el-form :model="completeForm" label-width="100px">
          <el-form-item label="面试结果" required>
            <el-select v-model="completeForm.result" style="width: 100%">
              <el-option label="通过" value="passed" />
              <el-option label="未通过" value="failed" />
              <el-option label="待定" value="pending" />
            </el-select>
          </el-form-item>
          <el-form-item label="评分" required>
            <el-rate
              v-model="completeForm.rating"
              :max="5"
              :texts="['很差', '较差', '一般', '较好', '很好']"
              show-text
            />
          </el-form-item>
          <el-form-item label="备注">
            <el-input
              v-model="completeForm.notes"
              type="textarea"
              :rows="4"
              placeholder="请输入面试评价和备注信息"
            />
          </el-form-item>
        </el-form>
        <template #footer>
          <span class="dialog-footer">
            <el-button @click="showCompleteDialog = false">取消</el-button>
            <el-button type="primary" @click="submitCompleteInterview">提交结果</el-button>
          </span>
        </template>
      </el-dialog>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Refresh, Document, Clock, Check, Calendar, Star } from '@element-plus/icons-vue'
import { interviewAPI, InterviewStatus, InterviewResult } from '@/api/interview'
import type { Interview } from '@/api/interview'

const router = useRouter()

// 状态定义
const loading = ref(false)
const isRefreshing = ref(false)
const interviews = ref<Interview[]>([])
const totalCount = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

// 完成面试对话框相关
const showCompleteDialog = ref(false)
const currentInterviewId = ref<number | null>(null)
const completeForm = ref({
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
const scheduledInterviews = ref(0)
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

// 获取进度颜色
const getProgressColor = (progress: number) => {
  if (progress >= 80) return '#67c23a'
  if (progress >= 60) return '#e6a23c'
  if (progress >= 40) return '#f56c6c'
  return '#909399'
}

const formatMethod = (method: string) => {
  const methodMap: Record<string, string> = {
    'online': '在线面试',
    'offline': '线下面试',
    'phone': '电话面试'
  }
  return methodMap[method] || method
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

// 判断是否可以开始面试
const canStartInterview = (interview: Interview) => {
  // 已安排状态可以开始面试
  return interview.status === InterviewStatus.SCHEDULED
}

// 判断是否可以重新安排面试
const canRescheduleInterview = (interview: Interview) => {
  // 待处理和已安排状态可以重新安排
  return [InterviewStatus.PENDING, InterviewStatus.SCHEDULED].includes(interview.status)
}

// 判断是否可以完成面试
const canCompleteInterview = (interview: Interview) => {
  // 进行中状态可以完成面试
  return interview.status === InterviewStatus.IN_PROGRESS
}

// 判断是否可以取消面试
const canCancelInterview = (interview: Interview) => {
  // 待处理和已安排状态可以取消
  return [InterviewStatus.PENDING, InterviewStatus.SCHEDULED].includes(interview.status)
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
      role: 'interviewer' as const
    }
    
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

// 更新统计数据
const updateStats = () => {
  // 总面试数
  totalInterviews.value = interviews.value.length
  
  // 待处理面试数
  pendingInterviews.value = interviews.value.filter(i => i.status === InterviewStatus.PENDING).length
  
  // 已安排面试数
  scheduledInterviews.value = interviews.value.filter(i => i.status === InterviewStatus.SCHEDULED).length
  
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
  router.push(`/teacher/interviews/${interviewId}`)
}

// 开始面试
const startInterview = async (interviewId: number) => {
  try {
    await interviewAPI.startInterview(interviewId)
    ElMessage.success('面试已开始')
    // 重新加载面试列表
    fetchInterviews(currentPage.value, pageSize.value)
  } catch (error: any) {
    ElMessage.error('操作失败：' + (error.message || '未知错误'))
  }
}

// 重新安排面试
const rescheduleInterview = async (interviewId: number) => {
  // 创建时间选择对话框
  ElMessageBox.prompt(
    '请选择新的面试时间（格式：YYYY-MM-DD HH:mm）',
    '重新安排面试',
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
          reason: '教师重新安排面试时间'
        })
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

// 完成面试
const completeInterview = (interviewId: number) => {
  currentInterviewId.value = interviewId
  // 重置表单
  completeForm.value = {
    result: 'passed',
    notes: '',
    rating: 5
  }
  showCompleteDialog.value = true
}

// 提交完成面试结果
const submitCompleteInterview = async () => {
  if (!currentInterviewId.value) return
  
  try {
    await interviewAPI.completeInterview(currentInterviewId.value, {
      result: completeForm.value.result as InterviewResult,
      notes: completeForm.value.notes,
      rating: completeForm.value.rating
    })
    
    ElMessage.success('面试已完成')
    showCompleteDialog.value = false
    currentInterviewId.value = null
    
    // 重新加载面试列表
    fetchInterviews(currentPage.value, pageSize.value)
  } catch (error: any) {
    ElMessage.error('完成面试失败：' + (error.message || '未知错误'))
  }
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
      inputPlaceholder: '请输入取消原因，学生将收到通知',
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
  background: linear-gradient(135deg, #f5f7fa 0%, #e4e7ed 100%);
  padding: 24px 20px;
  border-radius: 12px;
  border: 1px solid #e4e7ed;

  .stats-container {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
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
      grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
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

/* 完成面试对话框样式 */
.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.el-rate {
  margin-top: 8px;
}
</style>