<template>
  <div class="task-detail-page">
    <div class="container">
      <!-- 页面头部 -->
      <div class="page-header">
        <el-button @click="goBack" type="primary" icon="el-icon-arrow-left">返回列表</el-button>
        <h1>{{ task?.title || '任务详情' }}</h1>
      </div>

      <!-- 加载状态 -->
      <div v-if="loading" class="loading-container">
        <el-loading-spinner size="large"></el-loading-spinner>
        <p>加载中...</p>
      </div>

      <!-- 错误状态 -->
      <div v-else-if="error" class="error-container">
        <el-alert title="加载失败" :message="error" type="error" show-icon></el-alert>
        <el-button @click="fetchTaskDetail" type="primary">重试</el-button>
      </div>

      <!-- 任务详情内容 -->
      <div v-else>
        <!-- 任务基本信息卡片 -->
        <el-card class="task-info-card">
          <div class="task-meta">
            <div class="task-title-section">
              <h2>{{ task.title }}</h2>
              <div class="task-status-badge" :class="task.status">{{ statusMap[task.status] || task.status }}</div>
            </div>
            
            <div class="task-basic-info">
              <div class="info-item">
                <span class="label">学科：</span>
                <span class="value">{{ subjectMap[task.subject] || task.subject }}</span>
              </div>
              <div class="info-item">
                <span class="label">年级：</span>
                <span class="value">{{ gradeMap[task.grade] || task.grade }}</span>
              </div>
              <div class="info-item">
                <span class="label">价格：</span>
                <span class="value price">{{ formatPrice(task.price) }}</span>
              </div>
              <div class="info-item">
                <span class="label">发布时间：</span>
                <span class="value">{{ formatDate(task.created_at) }}</span>
              </div>
            </div>
          </div>

          <!-- 任务操作按钮 -->
          <div class="task-actions">
            <el-button v-if="task.status === 'active'" @click="toggleTaskStatus('pause')" type="warning">暂停任务</el-button>
            <el-button v-else-if="task.status === 'paused'" @click="toggleTaskStatus('active')" type="success">恢复任务</el-button>
            <el-button v-if="['active', 'paused'].includes(task.status)" @click="editTask" type="primary">编辑任务</el-button>
            <el-button v-if="['active', 'paused'].includes(task.status)" @click="deleteTask" type="danger">删除任务</el-button>
          </div>
        </el-card>

        <!-- 任务描述 -->
        <el-card class="task-description-card">
          <h3>任务描述</h3>
          <div class="description-content" v-html="formatDescription(task.description)"></div>
        </el-card>

        <!-- 教学地点 -->
        <el-card class="task-location-card">
          <h3>教学地点</h3>
          <div class="location-info">
            <div class="info-item">
              <span class="label">地址：</span>
              <span class="value">{{ task.location.address }}</span>
            </div>
            <div class="info-item">
              <span class="label">区域：</span>
              <span class="value">{{ task.location.area || '未指定' }}</span>
            </div>
            <div class="map-preview">
              <!-- 这里可以放地图预览，暂时用占位符 -->
              <div class="map-placeholder">{{ task.location.address }} 地图预览</div>
            </div>
          </div>
        </el-card>

        <!-- 任务详情信息 -->
        <div class="task-details-row">
          <!-- 教学安排 -->
          <el-card class="task-schedule-card">
            <h3>教学安排</h3>
            <div class="schedule-info">
              <div class="info-item">
                <span class="label">开始日期：</span>
                <span class="value">{{ formatDate(task.schedule.start_date) }}</span>
              </div>
              <div class="info-item">
                <span class="label">结束日期：</span>
                <span class="value">{{ formatDate(task.schedule.end_date) }}</span>
              </div>
              <div class="info-item">
                <span class="label">每节课时长：</span>
                <span class="value">{{ task.schedule.duration }}分钟</span>
              </div>
              <div class="info-item">
                <span class="label">频率：</span>
                <span class="value">{{ frequencyMap[task.schedule.frequency] || task.schedule.frequency }}</span>
              </div>
              <div class="info-item">
                <span class="label">首选时间：</span>
                <span class="value">{{ task.schedule.preferred_times.join('、') }}</span>
              </div>
            </div>
          </el-card>

          <!-- 学生信息 -->
          <el-card class="student-info-card">
            <h3>学生信息</h3>
            <div class="student-info">
              <div class="info-item">
                <span class="label">学生人数：</span>
                <span class="value">{{ task.student_count }}人</span>
              </div>
              <div class="info-item">
                <span class="label">学生年级：</span>
                <span class="value">{{ gradeMap[task.grade] || task.grade }}</span>
              </div>
              <div class="info-item">
                <span class="label">学习目标：</span>
                <span class="value">{{ task.learning_objectives || '未指定' }}</span>
              </div>
            </div>
          </el-card>
        </div>

        <!-- 申请人列表 -->
        <el-card class="applications-card">
          <div class="card-header">
            <h3>申请者列表 ({{ applications.length }})</h3>
            <el-select v-model="applicationStatusFilter" placeholder="筛选状态" @change="filterApplications">
              <el-option label="全部" value=""></el-option>
              <el-option v-for="status in applicationStatuses" :key="status" :label="statusMap[status] || status" :value="status"></el-option>
            </el-select>
          </div>
          
          <el-table v-loading="loadingApplications" :data="filteredApplications" style="width: 100%">
            <el-table-column prop="applicant.display_name" label="申请人" width="180">
              <template slot-scope="scope">
                <div class="applicant-info">
                  <img :src="scope.row.applicant.avatar" alt="头像" class="avatar">
                  <span class="name">{{ scope.row.applicant.display_name }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column prop="message" label="申请说明">
              <template slot-scope="scope">
                <div class="application-message" :title="scope.row.message">{{ truncate(scope.row.message, 50) }}</div>
              </template>
            </el-table-column>
            <el-table-column prop="price_offer" label="价格报价" width="120">
              <template slot-scope="scope">
                <span v-if="scope.row.price_offer">¥{{ scope.row.price_offer }}/{{ priceUnitMap[task.price.unit] }}</span>
                <span v-else class="no-offer">未报价</span>
              </template>
            </el-table-column>
            <el-table-column prop="status" label="状态" width="100">
              <template slot-scope="scope">
                <el-tag :type="getStatusTagType(scope.row.status)">{{ statusMap[scope.row.status] || scope.row.status }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="created_at" label="申请时间" width="160">
              <template slot-scope="scope">
                {{ formatDateTime(scope.row.created_at) }}
              </template>
            </el-table-column>
            <el-table-column label="操作" width="180" fixed="right">
              <template slot-scope="scope">
                <el-button v-if="scope.row.status === 'pending'" @click="acceptApplication(scope.row.id)" type="primary" size="small">接受</el-button>
                <el-button v-if="scope.row.status === 'pending'" @click="rejectApplication(scope.row.id)" type="danger" size="small">拒绝</el-button>
                <el-button @click="viewStudentProfile(scope.row.applicant.id)" type="text" size="small">查看资料</el-button>
                <el-button @click="contactStudent(scope.row.id)" type="text" size="small">联系</el-button>
              </template>
            </el-table-column> 
          </el-table>
        </el-card>

        <!-- 面试安排 -->
        <el-card v-if="interviews.length > 0" class="interviews-card">
          <h3>面试安排</h3>
          <el-table v-loading="loadingInterviews" :data="interviews" style="width: 100%">
            <el-table-column prop="student.display_name" label="学生" width="180">
              <template slot-scope="scope">
                <div class="student-info">
                  <img :src="scope.row.student.avatar" alt="头像" class="avatar">
                  <span class="name">{{ scope.row.student.display_name }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column prop="scheduled_time" label="面试时间" width="180">
              <template slot-scope="scope">
                {{ formatDateTime(scope.row.scheduled_time) }}
              </template>
            </el-table-column>
            <el-table-column prop="duration" label="时长" width="80">
              <template slot-scope="scope">
                {{ scope.row.duration }}分钟
              </template>
            </el-table-column>
            <el-table-column prop="status" label="状态" width="100">
              <template slot-scope="scope">
                <el-tag :type="getStatusTagType(scope.row.status)">{{ interviewStatusMap[scope.row.status] || scope.row.status }}</el-tag?>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="180" fixed="right">
              <template slot-scope="scope">
                <el-button v-if="scope.row.status === 'scheduled'" @click="startInterview(scope.row.id)" type="primary" size="small">开始面试</el-button>
                <el-button @click="viewInterviewDetail(scope.row.id)" type="text" size="small">详情</el-button>
                <el-button v-if="scope.row.status === 'scheduled'" @click="cancelInterview(scope.row.id)" type="danger" size="small">取消</el-button>
            </template> 	d
          </el-table>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script lang="ts">
import { defineComponent, ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import taskAPIWrapper from '@/api/task-mock'
import applicationAPIWrapper from '@/api/application-mock'
import interviewAPIWrapper from '@/api/interview-mock'
import { ElMessage, ElConfirm, ElPrompt } from 'element-plus'

// 类型定义
interface Task {
  id: number
  title: string
  description: string
  subject: string
  grade: string
  status: string
  price: {
    amount: number
    unit: string
  }
  created_at: string
  location: {
    address: string
    area?: string
  }
  schedule: {
    start_date: string
    end_date: string
    duration: number
    frequency: string
    preferred_times: string[]
  }
  student_count: number
  learning_objectives?: string
}

interface Application {
  id: number
  task_id: number
  applicant_id: number
  applicant_type: string
  message: string
  price_offer?: number
  status: string
  created_at: string
  applicant: {
    id: number
    display_name: string
    avatar: string
  }
}

interface Interview {
  id: number
  student: {
    id: number
    display_name: string
    avatar: string
  }
  scheduled_time: string
  duration: number
  status: string
}

// 映射表
export default defineComponent({
  name: 'TaskDetail',
  setup() {
    const route = useRoute()
    const router = useRouter()
    const taskId = Number(route.params.id)

    // 状态变量
    const loading = ref(false)
    const error = ref('')
    const task = ref<Task | null>(null)
    const applications = ref<Application[]>([])
    const interviews = ref<Interview[]>([])
    const loadingApplications = ref(false)
    const loadingInterviews = ref(false)
    const applicationStatusFilter = ref('')

    // 映射表
    const statusMap = {
      active: '进行中',
      paused: '已暂停',
      completed: '已完成',
      cancelled: '已取消',
      pending: '待处理',
      accepted: '已接受',
      rejected: '已拒绝'
    }

    const subjectMap = {
      math: '数学',
      chinese: '语文',
      english: '英语',
      physics: '物理',
      chemistry: '化学',
      biology: '生物',
      history: '历史',
      geography: '地理',
      politics: '政治'
    }

    const gradeMap = {
      grade_one: '一年级',
      grade_two: '二年级',
      grade_three: '三年级',
      grade_four: '四年级',
      grade_five: '五年级',
      grade_six: '六年级',
      grade_seven: '初一',
      grade_eight: '初二',
      grade_nine: '初三',
      grade_ten: '高一',
      grade_eleven: '高二',
      grade_twelve: '高三'
    }

    const frequencyMap = {
      weekly: '每周一次',
      twice_weekly: '每周两次',
      three_times_weekly: '每周三次',
      flexible: '灵活安排'
    }

    const priceUnitMap = {
      per_hour: '小时',
      per_session: '课时',
      total: '总计'
    }

    const interviewStatusMap = {
      scheduled: '已安排',
      in_progress: '进行中',
      completed: '已完成',
      cancelled: '已取消'
    }

    const applicationStatuses = ['pending', 'accepted', 'rejected']

    // 格式化函数
    const formatDate = (dateString: string) => {
      const date = new Date(dateString)
      return date.toLocaleDateString('zh-CN', { year: 'numeric', month: 'long', day: 'numeric' })
    }

    const formatDateTime = (dateString: string) => {
      const date = new Date(dateString)
      return date.toLocaleString('zh-CN', { year: 'numeric', month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit' })
    }

    const formatPrice = (price: { amount: number, unit: string }) => {
      return `¥${price.amount}/${priceUnitMap[price.unit as keyof typeof priceUnitMap] || price.unit}`
    }

    const formatDescription = (description: string) => {
      return description.replace(/\n/g, '<br>')
    }

    const truncate = (text: string, maxLength: number) => {
      if (text.length <= maxLength) return text
      return text.slice(0, maxLength) + '...'
    }

    const getStatusTagType = (status: string) => {
      const tagTypes: Record<string, string> = {
        active: 'success',
        paused: 'warning',
        completed: 'primary',
        cancelled: 'danger',
        pending: 'info',
        accepted: 'success',
        rejected: 'danger',
        scheduled: 'info',
        in_progress: 'primary',
        no_show: 'danger'
      }
      return tagTypes[status] || 'default'
    }

    // 计算属性
    const filteredApplications = computed(() => {
      if (!applicationStatusFilter.value) {
        return applications.value
      }
      return applications.value.filter(app => app.status === applicationStatusFilter.value)
    })

    // 功能函数
    const fetchTaskDetail = async () => {
      loading.value = true
      error.value = ''
      try {
        const response = await taskAPIWrapper.getTaskDetail(taskId)
        task.value = response
        
        // 获取申请列表
        await fetchApplications()
        
        // 获取面试安排
        await fetchInterviews()
      } catch (err) {
        error.value = err instanceof Error ? err.message : '获取任务详情失败'
        ElMessage.error(error.value)
      } finally {
        loading.value = false
      }
    }

    const fetchApplications = async () => {
      loadingApplications.value = true
      try {
        const response = await applicationAPIWrapper.getTaskApplications(taskId)
        applications.value = response
      } catch (err) {
        ElMessage.error('获取申请列表失败')
      } finally {
        loadingApplications.value = false
      }
    }

    const fetchInterviews = async () => {
      loadingInterviews.value = true
      try {
        const response = await interviewAPIWrapper.getMyInterviews({ page: 1, pageSize: 10, task_id: taskId, role: 'interviewer' })
        interviews.value = response.list
      } catch (err) {
        ElMessage.error('获取面试安排失败')
      } finally {
        loadingInterviews.value = false
      }
    }

    const editTask = () => {
      router.push(`/teacher/tasks/edit/${taskId}`)
    }

    const deleteTask = () => {
      ElConfirm('确定要删除此任务吗？删除后无法恢复。', '确认删除', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(async () => {
        try {
          await taskAPIWrapper.deleteTask(taskId)
          ElMessage.success('任务删除成功')
          router.push('/teacher/tasks')
        } catch (err) {
          ElMessage.error('任务删除失败')
        }
      }).catch(() => {
        // 用户取消操作
      })
    }

    const toggleTaskStatus = async (status: 'active' | 'pause') => {
      try {
        await taskAPIWrapper.updateTaskStatus(taskId, status)
        ElMessage.success(`任务已${status === 'active' ? '恢复' : '暂停'}`)
        // 重新获取任务详情
        await fetchTaskDetail()
      } catch (err) {
        ElMessage.error(`任务${status === 'active' ? '恢复' : '暂停'}失败`)
      }
    }

    const viewStudentProfile = (studentId: number) => {
      router.push(`/teacher/students/${studentId}`)
    }

    const acceptApplication = async (applicationId: number) => {
      ElConfirm('确定要接受此申请吗？', '确认接受', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'primary'
      }).then(async () => {
        try {
          await applicationAPIWrapper.handleApplication(applicationId, 'accept')
          ElMessage.success('申请接受成功')
          // 重新获取申请列表
          await fetchApplications()
        } catch (err) {
          ElMessage.error('申请接受失败')
        }
      }).catch(() => {
        // 用户取消操作
      })
    }

    const rejectApplication = async (applicationId: number) => {
      ElPrompt('请输入拒绝理由', '拒绝申请', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        inputValidator: (value: string) => {
          if (!value.trim()) {
            return '请输入拒绝理由'
          }
        }
      }).then(async (reason) => {
        try {
          await applicationAPIWrapper.handleApplication(applicationId, 'reject', reason)
          ElMessage.success('申请拒绝成功')
          // 重新获取申请列表
          await fetchApplications()
        } catch (err) {
          ElMessage.error('申请拒绝失败')
        }
      }).catch(() => {
        // 用户取消操作
      })
    }

    const contactStudent = async (applicationId: number) => {
      ElPrompt('请输入联系信息', '联系学生', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        inputValidator: (value: string) => {
          if (!value.trim()) {
            return '请输入联系信息'
          }
        }
      }).then(async (message) => {
        try {
          await applicationAPIWrapper.contactApplicant(applicationId, { message, contact_type: 'message' })
          ElMessage.success('联系信息已发送')
        } catch (err) {
          ElMessage.error('发送失败')
        }
      }).catch(() => {
        // 用户取消操作
      })
    }

    const filterApplications = () => {
      // 计算属性会自动更新筛选结果
    }

    const viewInterviewDetail = (interviewId: number) => {
      router.push(`/teacher/interviews/${interviewId}`)
    }

    const startInterview = async (interviewId: number) => {
      try {
        await interviewAPIWrapper.startInterview(interviewId)
        ElMessage.success('面试已开始')
        // 这里可以打开会议链接
      } catch (err) {
        ElMessage.error('启动面试失败')
      }
    }

    const cancelInterview = async (interviewId: number) => {
      ElPrompt('请输入取消理由', '取消面试', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        inputValidator: (value: string) => {
          if (!value.trim()) {
            return '请输入取消理由'
          }
        }
      }).then(async (reason) => {
        try {
          await interviewAPIWrapper.cancelInterview(interviewId, { reason })
          ElMessage.success('面试已取消')
          // 重新获取面试安排
          await fetchInterviews()
        } catch (err) {
          ElMessage.error('取消面试失败')
        }
      }).catch(() => {
        // 用户取消操作
      })
    }

    const goBack = () => {
      router.push('/teacher/tasks')
    }

    // 生命周期钩子
    onMounted(() => {
      fetchTaskDetail()
    })

    return {
      taskId,
      loading,
      error,
      task,
      applications,
      interviews,
      loadingApplications,
      loadingInterviews,
      applicationStatusFilter,
      statusMap,
      subjectMap,
      gradeMap,
      frequencyMap,
      priceUnitMap,
      interviewStatusMap,
      applicationStatuses,
      filteredApplications,
      fetchTaskDetail,
      fetchApplications,
      fetchInterviews,
      editTask,
      deleteTask,
      toggleTaskStatus,
      viewStudentProfile,
      acceptApplication,
      rejectApplication,
      contactStudent,
      filterApplications,
      viewInterviewDetail,
      startInterview,
      cancelInterview,
      goBack,
      formatDate,
      formatDateTime,
      formatPrice,
      formatDescription,
      truncate,
      getStatusTagType
    }
  }
})
</script>

<style lang="scss" scoped>
.task-detail-page {
  min-height: 100vh;
  background-color: #f5f7fa;
  padding: 20px 0;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.page-header {
  display: flex;
  align-items: center;
  margin-bottom: 20px;
  gap: 20px;
}

.page-header h1 {
  margin: 0;
  font-size: 24px;
  font-weight: 500;
}

.loading-container,
.error-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px 0;
}

.error-container .el-button {
  margin-top: 20px;
}

.task-info-card {
  margin-bottom: 20px;
}

.task-meta {
  margin-bottom: 20px;
}

.task-title-section {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  margin-bottom: 15px;
}

.task-title-section h2 {
  margin: 0;
  font-size: 20px;
  font-weight: 500;
}

.task-status-badge {
  padding: 4px 12px;
  border-radius: 12px;
  font-size: 12px;
  color: #fff;
}

.task-status-badge.active {
  background-color: #67c23a;
}

.task-status-badge.paused {
  background-color: #e6a23c;
}

.task-status-badge.completed {
  background-color: #409eff;
}

.task-status-badge.cancelled {
  background-color: #f56c6c;
}

.task-basic-info {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
}

.info-item {
  display: flex;
  align-items: center;
}

.info-item .label {
  color: #606266;
  margin-right: 8px;
  white-space: nowrap;
}

.info-item .value {
  color: #303133;
}

.info-item .price {
  color: #f56c6c;
  font-weight: 500;
}

.task-actions {
  display: flex;
  gap: 10px;
}

.task-description-card,
.task-location-card,
.task-schedule-card,
.student-info-card,
.applications-card,
.interviews-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.card-header h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 500;
}

.description-content {
  line-height: 1.8;
  color: #303133;
}

.location-info,
.schedule-info,
.student-info {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.map-placeholder {
  margin-top: 15px;
  width: 100%;
  height: 200px;
  background-color: #f0f0f0;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #909399;
  border-radius: 4px;
}

.task-details-row {
  display: flex;
  gap: 20px;
  margin-bottom: 20px;
}

.task-schedule-card,
.student-info-card {
  flex: 1;
  min-width: 0;
}

.applicant-info,
.student-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
}

.application-message {
  line-height: 1.4;
  color: #606266;
}

.no-offer {
  color: #909399;
  font-style: italic;
}

/* 响应式适配 */
@media (max-width: 768px) {
  .task-details-row {
  flex:direction:  column;
  }
  
  .task-basic-info {
    flex-direction:  column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .task-actions {
    flex-wrap: wrap;
  }
}
</style>