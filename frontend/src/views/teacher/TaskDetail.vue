<template>
  <div class="task-detail-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>任务详情</h1>
          <div class="header-actions">
            <el-button type="primary" @click="editTask" v-if="task.status !== 'closed'">
              <el-icon><Edit /></el-icon> 编辑任务
            </el-button>
            <el-button type="info" @click="toggleTaskStatus" v-if="task.status !== 'draft'">
              {{ task.status === 'active' ? '关闭' : '开启' }}任务
            </el-button>
            <el-button type="danger" @click="deleteTask" v-if="task.status !== 'closed'">
              <el-icon><Delete /></el-icon> 删除任务
            </el-button>
          </div>
        </div>
        <p>查看任务的详细信息和处理申请</p>
      </div>

      <!-- 加载状态 -->
      <div v-if="loading" class="loading-container">
        <el-loading :fullscreen="false" />
        <p>加载中...</p>
      </div>

      <!-- 任务详情 -->
      <div v-else class="task-detail-content">
        <!-- 基本信息卡片 -->
        <el-card class="task-basic-info">
          <template #header>
            <span>基本信息</span>
          </template>
          <div class="task-basic-info-content">
            <div class="task-title-section">
              <h2>{{ task.title }}</h2>
              <span class="task-status-tag" :class="task.status">
                {{ statusMap[task.status] || task.status }}
              </span>
            </div>
            <div class="task-meta">
              <div class="meta-item">
                <span class="meta-label">教学科目：</span>
                <span class="meta-value">{{ subjectMap[task.subject] || task.subject }}</span>
              </div>
              <div class="meta-item">
                <span class="meta-label">课程类型：</span>
                <span class="meta-value">{{ typeMap[task.type] || task.type }}</span>
              </div>
              <div class="meta-item">
                <span class="meta-label">难度级别：</span>
                <span class="meta-value">{{ difficultyMap[task.difficulty] || task.difficulty }}</span>
              </div>
              <div class="meta-item">
                <span class="meta-label">总课时：</span>
                <span class="meta-value">{{ task.total_hours }} 课时</span>
              </div>
              <div class="meta-item">
                <span class="meta-label">课时费：</span>
                <span class="meta-value price">¥{{ task.hourly_price }}/课时</span>
              </div>
              <div class="meta-item">
                <span class="meta-label">发布时间：</span>
                <span class="meta-value">{{ formatDate(task.created_at) }}</span>
              </div>
            </div>
          </div>
        </el-card>

        <!-- 详细描述 -->
        <el-card class="task-description">
          <template #header>
            <span>任务描述</span>
          </template>
          <div v-html="task.description" class="description-content"></div>
        </el-card>

        <!-- 教学地点 -->
        <el-card class="task-location" v-if="task.location">
          <template #header>
            <span>教学地点</span>
          </template>
          <div class="location-content">
            <div class="location-info">
              <div class="location-name">{{ task.location.name }}</div>
              <div class="location-address">{{ task.location.address }}</div>
              <div class="location-distance" v-if="task.location.distance">
                距离您约 {{ task.location.distance }} 公里
              </div>
            </div>
            <div class="location-map" v-if="task.location.latitude && task.location.longitude">
              <!-- 地图组件将在这里渲染 -->
              <div class="map-placeholder">
                <span>地图加载中...</span>
              </div>
            </div>
          </div>
        </el-card>

        <!-- 申请者列表 -->
        <el-card class="applications-list">
          <template #header>
            <div class="applications-header">
              <span>申请者列表 ({{ applications.length }})</span>
              <el-select
                v-model="applicationStatusFilter"
                placeholder="筛选状态"
                class="status-select"
                @change="filterApplications"
              >
                <el-option label="全部" value=""></el-option>
                <el-option label="待处理" value="pending"></el-option>
                <el-option label="已接受" value="accepted"></el-option>
                <el-option label="已拒绝" value="rejected"></el-option>
              </el-select>
            </div>
          </template>

          <!-- 无申请者状态 -->
          <div v-if="applications.length === 0" class="empty-applications">
            <el-empty description="暂无申请" />
          </div>

          <!-- 申请者列表 -->
          <div v-else class="applications-table-container">
            <el-table
              :data="filteredApplications"
              style="width: 100%"
              border
              size="medium"
            >
              <el-table-column prop="student_name" label="申请人" width="120" />
              <el-table-column prop="student_age" label="年龄" width="80" />
              <el-table-column prop="student_gender" label="性别" width="80" :formatter="formatGender" />
              <el-table-column prop="student_school" label="学校" width="180" />
              <el-table-column prop="application_reason" label="申请理由" min-width="200" show-overflow-tooltip />
              <el-table-column prop="applied_at" label="申请时间" width="160" :formatter="formatDate" />
              <el-table-column prop="status" label="状态" width="100" :formatter="formatApplicationStatus" />
              <el-table-column label="操作" width="180" fixed="right">
                <template #default="scope">
                  <div class="action-buttons">
                    <el-button type="primary" size="small" @click="viewStudentProfile(scope.row.student_id)">查看资料</el-button>
                    <el-button type="success" size="small" @click="acceptApplication(scope.row.id)" v-if="scope.row.status === 'pending'">接受</el-button>
                    <el-button type="danger" size="small" @click="rejectApplication(scope.row.id)" v-if="scope.row.status === 'pending'">拒绝</el-button>
                    <el-button type="info" size="small" @click="contactStudent(scope.row.student_id)" v-if="scope.row.status === 'accepted'">联系</el-button>
                  </div>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-card>

        <!-- 面试安排 -->
        <el-card class="interviews-section" v-if="interviews.length > 0">
          <template #header>
            <span>面试安排</span>
          </template>
          <div class="interviews-container">
            <div v-for="interview in interviews" :key="interview.id" class="interview-item">
              <div class="interview-info">
                <div class="interview-student">学生：{{ interview.student_name }}</div>
                <div class="interview-time">时间：{{ formatDateTime(interview.start_time) }}</div>
                <div class="interview-platform">平台：{{ platformMap[interview.platform] || interview.platform }}</div>
                <div class="interview-status" :class="interview.status">
                  状态：{{ interviewStatusMap[interview.status] || interview.status }}
                </div>
              </div>
              <div class="interview-actions">
                <el-button type="primary" size="small" @click="viewInterviewDetail(interview.id)">详情</el-button>
                <el-button type="success" size="small" @click="startInterview(interview.id)" v-if="interview.status === 'scheduled'">开始面试</el-button>
              </div>
            </div>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Edit, Delete } from '@element-plus/icons-vue'
import { taskAPI } from '@/api/task'
import { applicationAPI } from '@/api/application'
import { interviewAPI } from '@/api/interview'
import type { Task } from '@/api/task'
import type { Application } from '@/api/application'
import type { Interview } from '@/api/interview'
import  { InterviewStatus } from '@/api/interview'


const router = useRouter()
const route = useRoute()
const taskId = Number(route.params.id)

// 状态定义
const loading = ref(false)
const task = ref<Task>({
  id: 0,
  title: '',
  subject: '',
  type: '',
  difficulty: '',
  total_hours: 0,
  hourly_price: 0,
  description: '',
  status: 'draft',
  created_at: '',
  location: null
})
const applications = ref<Application[]>([])
const interviews = ref<Interview[]>([])
const applicationStatusFilter = ref('')

// 映射表
const statusMap: Record<string, string> = {
  'active': '招募中',
  'closed': '已关闭',
  'draft': '草稿'
}

const typeMap: Record<string, string> = {
  'subject_coaching': '学科辅导',
  'exam_preparation': '考试备考',
  'interest_development': '兴趣培养',
  'language_learning': '语言学习',
  'skill_training': '技能培训',
  'other': '其他'
}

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

const difficultyMap: Record<string, string> = {
  'beginner': '初级',
  'intermediate': '中级',
  'advanced': '高级',
  'expert': '专家级'
}

const applicationStatusMap: Record<string, string> = {
  'pending': '<span style="color: #e6a23c;">待处理</span>',
  'accepted': '<span style="color: #67c23a;">已接受</span>',
  'rejected': '<span style="color: #f56c6c;">已拒绝</span>'
}

const interviewStatusMap: Record<string, string> = {
  'scheduled': '已安排',
  'ongoing': '进行中',
  'completed': '已完成',
  'canceled': '已取消'
}

const platformMap: Record<string, string> = {
  'tencent_meeting': '腾讯会议',
  'zoom': 'Zoom',
  'other': '其他'
}

// 格式化函数
const formatDate = (dateString: string) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit'
  }).format(date)
}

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

const formatGender = (gender: string) => {
  return gender === 'male' ? '男' : gender === 'female' ? '女' : '其他'
}

const formatApplicationStatus = (status: string) => {
  return applicationStatusMap[status] || status
}

// 过滤后的申请列表
const filteredApplications = computed(() => {
  if (!applicationStatusFilter.value) {
    return applications.value
  }
  return applications.value.filter(app => app.status === applicationStatusFilter.value)
})

// 获取任务详情
const fetchTaskDetail = async () => {
  try {
    loading.value = true
    const taskResponse = await taskAPI.getTaskDetail(taskId)
    task.value = taskResponse.data
    // 获取申请列表
      const applicationsResponse = await applicationAPI.getTaskApplications(taskId, {
        page: 1,
        pageSize: 10,
        status: applicationStatusFilter.value
      })
      applications.value = applicationsResponse.data.list
  
      try {
        // 获取面试安排
        const interviewsResponse = await interviewAPI.getMyInterviews({
          page: 1,
          pageSize: 10,
          task_id: taskId,
          status: 'interviewer' as InterviewStatus
        })
        interviews.value = interviewsResponse.data.list
      } catch (error: any) {
        ElMessage.error('获取面试安排失败：' + (error.message || '未知错误'))
      }

    
  } catch (error: any) {
    ElMessage.error('获取任务详情失败：' + (error.message || '未知错误'))
    // 如果获取失败，跳转到任务列表页面
    router.push('/teacher/tasks')
  } finally {
    loading.value = false
  }
}

// 编辑任务
const editTask = () => {
  router.push(`/teacher/tasks/edit/${taskId}`)
}

// 删除任务
const deleteTask = () => {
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
        await taskAPI.deleteTask(taskId)
        ElMessage.success('任务删除成功')
        router.push('/teacher/tasks')
      } catch (error: any) {
        ElMessage.error('任务删除失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消删除
    })
}

// 切换任务状态
const toggleTaskStatus = () => {
  const newStatus = task.value.status === 'active' ? 'closed' : 'active'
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
        await taskAPI.updateTaskStatus(taskId, newStatus)
        ElMessage.success(`任务${statusText}成功`)
        task.value.status = newStatus
      } catch (error: any) {
        ElMessage.error(`任务${statusText}失败：` + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 查看学生资料
const viewStudentProfile = (studentId: number) => {
  router.push(`/teacher/students/${studentId}`)
}

// 接受申请
const acceptApplication = (applicationId: number) => {
  ElMessageBox.confirm(
    '确定要接受这个申请吗？',
    '确认接受',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'success'
    }
  )
    .then(async () => {
      try {
        await applicationAPI.processApplication(applicationId, 'accepted')
        ElMessage.success('申请已接受')
        // 更新本地申请状态
        const application = applications.value.find(app => app.id === applicationId)
        if (application) {
          application.status = 'accepted'
        }
      } catch (error: any) {
        ElMessage.error('操作失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 拒绝申请
const rejectApplication = (applicationId: number) => {
  ElMessageBox.prompt(
    '请输入拒绝理由：',
    '确认拒绝',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputType: 'textarea'
    }
  )
    .then(async ({ value }) => {
      try {
        await applicationAPI.processApplication(applicationId, 'rejected', value)
        ElMessage.success('申请已拒绝')
        // 更新本地申请状态
        const application = applications.value.find(app => app.id === applicationId)
        if (application) {
          application.status = 'rejected'
        }
      } catch (error: any) {
        ElMessage.error('操作失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消操作
    })
}

// 联系学生
const contactStudent = (studentId: number) => {
  router.push(`/teacher/messages/${studentId}`)
}

// 筛选申请
const filterApplications = () => {
  // 已通过computed属性处理筛选逻辑
}

// 查看面试详情
const viewInterviewDetail = (interviewId: number) => {
  router.push(`/teacher/interviews/${interviewId}`)
}

// 开始面试
const startInterview = async (interviewId: number) => {
  try {
    const interview = interviews.value.find(i => i.id === interviewId)
    if (!interview) return

    if (interview.platform === 'tencent_meeting') {
      // 获取腾讯会议Token
      const tokenResponse = await interviewAPI.getTencentMeetingToken(interviewId)
      if (tokenResponse.url) {
        window.open(tokenResponse.url, '_blank')
      }
    } else {
      // 其他平台直接跳转
      if (interview.meeting_url) {
        window.open(interview.meeting_url, '_blank')
      }
    }

    // 更新面试状态为进行中
    await interviewAPI.updateInterviewStatus(interviewId, 'ongoing')
    ElMessage.success('面试已开始')
    // 更新本地面试状态
    const updatedInterview = interviews.value.find(i => i.id === interviewId)
    if (updatedInterview) {
      updatedInterview.status = 'ongoing'
    }
  } catch (error: any) {
    ElMessage.error('开始面试失败：' + (error.message || '未知错误'))
  }
}

// 组件挂载时加载数据
onMounted(() => {
  fetchTaskDetail()
})
</script>

<style scoped lang="scss">
.task-detail-page {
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
    .header-actions {
      display: flex;
      gap: 10px;
    }
  }
  p {
    font-size: 14px;
    color: #606266;
  }
}

.loading-container {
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

.task-detail-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

/* 基本信息卡片 */
.task-basic-info {
  background-color: white;
  border-radius: 8px;
  .task-basic-info-content {
    .task-title-section {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      margin-bottom: 20px;
      h2 {
        font-size: 20px;
        font-weight: 600;
        color: #303133;
        margin: 0;
        flex: 1;
      }
      .task-status-tag {
        padding: 4px 12px;
        border-radius: 4px;
        font-size: 12px;
        font-weight: 500;
        &.active {
          background-color: #f0f9eb;
          color: #67c23a;
          border: 1px solid #e1f3d8;
        }
        &.closed {
          background-color: #f5f5f5;
          color: #909399;
          border: 1px solid #dcdfe6;
        }
        &.draft {
          background-color: #fdf6ec;
          color: #e6a23c;
          border: 1px solid #faecd8;
        }
      }
    }
    .task-meta {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
      gap: 15px;
      .meta-item {
        display: flex;
        .meta-label {
          color: #909399;
          font-size: 14px;
          min-width: 80px;
        }
        .meta-value {
          color: #303133;
          font-size: 14px;
          flex: 1;
        }
        .price {
          color: #f56c6c;
          font-weight: 500;
        }
      }
    }
  }
}

/* 任务描述 */
.task-description {
  background-color: white;
  border-radius: 8px;
  .description-content {
    padding: 10px 0;
    line-height: 1.8;
    color: #303133;
    font-size: 14px;
    /* 富文本内容样式 */
    h1, h2, h3, h4, h5, h6 {
      margin: 16px 0 8px 0;
      font-weight: 600;
    }
    p {
      margin-bottom: 12px;
    }
    ul, ol {
      margin-left: 24px;
      margin-bottom: 12px;
    }
    li {
      margin-bottom: 4px;
    }
    img {
      max-width: 100%;
      margin: 10px 0;
    }
  }
}

/* 教学地点 */
.task-location {
  background-color: white;
  border-radius: 8px;
  .location-content {
    display: flex;
    gap: 20px;
    .location-info {
      flex: 1;
      .location-name {
        font-size: 16px;
        font-weight: 500;
        color: #303133;
        margin-bottom: 8px;
      }
      .location-address {
        font-size: 14px;
        color: #606266;
        margin-bottom: 8px;
        line-height: 1.6;
      }
      .location-distance {
        font-size: 12px;
        color: #909399;
      }
    }
    .location-map {
      width: 300px;
      height: 200px;
      background-color: #f5f7fa;
      border-radius: 4px;
      display: flex;
      align-items: center;
      justify-content: center;
      .map-placeholder {
        color: #909399;
        font-size: 14px;
      }
    }
  }
}

/* 申请者列表 */
.applications-list {
  background-color: white;
  border-radius: 8px;
  .applications-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  .status-select {
    width: 150px;
  }
  .empty-applications {
    padding: 40px 20px;
    display: flex;
    justify-content: center;
  }
  .applications-table-container {
    .action-buttons {
      display: flex;
      gap: 5px;
      flex-wrap: wrap;
    }
  }
}

/* 面试安排 */
.interviews-section {
  background-color: white;
  border-radius: 8px;
  .interviews-container {
    display: flex;
    flex-direction: column;
    gap: 15px;
    .interview-item {
      padding: 15px;
      border: 1px solid #ebeef5;
      border-radius: 4px;
      display: flex;
      justify-content: space-between;
      align-items: center;
      .interview-info {
        .interview-student {
          font-size: 16px;
          font-weight: 500;
          color: #303133;
          margin-bottom: 8px;
        }
        .interview-time,
        .interview-platform,
        .interview-status {
          font-size: 14px;
          color: #606266;
          margin-bottom: 4px;
        }
        .interview-status {
          font-weight: 500;
        }
        .interview-status.scheduled {
          color: #4096ff;
        }
        .interview-status.ongoing {
          color: #e6a23c;
        }
        .interview-status.completed {
          color: #67c23a;
        }
        .interview-status.canceled {
          color: #909399;
        }
      }
      .interview-actions {
        display: flex;
        gap: 10px;
      }
    }
  }
}

@media (max-width: 768px) {
  .page-header .header-content {
    flex-direction: column;
    align-items: stretch;
    gap: 15px;
  }
  .header-actions {
    justify-content: center !important;
  }
  .task-meta {
    grid-template-columns: 1fr !important;
  }
  .location-content {
    flex-direction: column;
  }
  .location-map {
    width: 100% !important;
  }
  .interview-item {
    flex-direction: column !important;
    align-items: stretch !important;
    gap: 15px;
  }
  .interview-actions {
    justify-content: center;
  }
  .applications-table {
    display: block;
    overflow-x: auto;
  }
}
</style>