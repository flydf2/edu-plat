<template>
  <div class="applications-container">
    <div class="page-header">
      <h2>申请详情</h2>
    </div>
    
    <!-- 加载状态 -->
    <div v-if="loading" class="loading-container">
      <el-loading v-loading="loading" element-loading-text="正在加载申请详情..."></el-loading>
    </div>
    
    <!-- 申请详情内容 -->
    <div v-else-if="selectedApplication" class="application-detail">
      <!-- 时间线组件 -->
      <div class="timeline-section">
        <h3>任务流程</h3>
        <el-timeline>
          <!-- 1. 任务创建 -->
          <el-timeline-item :timestamp="formatDate(selectedApplication.task?.created_at || '')" placement="top">
            <div class="timeline-item">
              <div class="timeline-header">
                <span class="timeline-title">任务创建</span>
                <span class="timeline-tag">已完成</span>
              </div>
              <div class="timeline-content">
                <p><strong>任务标题：</strong>{{ selectedApplication.task?.title || '未知任务' }}</p>
                <p><strong>任务类型：</strong>{{ formatSubject(selectedApplication.task?.subject || '') }} - {{ formatGrade(selectedApplication.task?.grade || '') }}</p>
                <p><strong>发布人：</strong>{{ selectedApplication.task?.user?.nickname || selectedApplication.task?.user?.username || '未知' }}</p>
              </div>
            </div>
          </el-timeline-item>

          <!-- 2. 申请记录 -->
          <el-timeline-item :timestamp="formatDate(selectedApplication.created_at)" placement="top">
            <div class="timeline-item">
              <div class="timeline-header">
                <span class="timeline-title">申请提交</span>
                <span class="timeline-tag">已完成</span>
              </div>
              <div class="timeline-content">
                <p><strong>申请人：</strong>{{ selectedApplication.applicant?.nickname || selectedApplication.applicant?.username || '未知' }}</p>
                <p><strong>申请留言：</strong>{{ selectedApplication.message || '无留言' }}</p>
                <p v-if="selectedApplication.price_offer"><strong>价格报价：</strong>¥{{ selectedApplication.price_offer }}</p>
              </div>
            </div>
          </el-timeline-item>

          <!-- 3. 发布人审批 -->
          <el-timeline-item v-if="selectedApplication.status !== 'pending'" :timestamp="formatDate(selectedApplication.updated_at || '')" placement="top">
            <div class="timeline-item">
              <div class="timeline-header">
                <span class="timeline-title">申请审批</span>
                <span class="timeline-tag" :class="getStatusType(selectedApplication.status)">{{ formatApplicationStatus(selectedApplication.status) }}</span>
              </div>
              <div class="timeline-content">
                <p><strong>审批结果：</strong>{{ selectedApplication.status === 'accepted' ? '已通过' : '已拒绝' }}</p>
                <p v-if="selectedApplication.reason"><strong>审批意见：</strong>{{ selectedApplication.reason }}</p>
              </div>
            </div>
          </el-timeline-item>

          <!-- 4. 邀约面试 -->
          <el-timeline-item v-if="selectedApplication.interview_invitation_time" :timestamp="formatDate(selectedApplication.interview_invitation_time)" placement="top">
            <div class="timeline-item">
              <div class="timeline-header">
                <span class="timeline-title">邀约面试</span>
                <span class="timeline-tag">已完成</span>
              </div>
              <div class="timeline-content">
                <p><strong>面试时间：</strong>{{ selectedApplication.interview_time ? formatDate(selectedApplication.interview_time) : '待确认' }}</p>
                <p><strong>面试方式：</strong>{{ selectedApplication.interview_method || '在线视频' }}</p>
              </div>
            </div>
          </el-timeline-item>

          <!-- 5. 进行面试 -->
          <el-timeline-item v-if="selectedApplication.interview_completed_time" :timestamp="formatDate(selectedApplication.interview_completed_time)" placement="top">
            <div class="timeline-item">
              <div class="timeline-header">
                <span class="timeline-title">面试完成</span>
                <span class="timeline-tag" :class="selectedApplication.interview_result === 'passed' ? 'success' : 'danger'">{{ selectedApplication.interview_result === 'passed' ? '通过' : '未通过' }}</span>
              </div>
              <div class="timeline-content">
                <p v-if="selectedApplication.interview_feedback"><strong>面试反馈：</strong>{{ selectedApplication.interview_feedback }}</p>
              </div>
            </div>
          </el-timeline-item>

          <!-- 6. 合作达成 -->
          <el-timeline-item v-if="selectedApplication.cooperation_agreed_time" :timestamp="formatDate(selectedApplication.cooperation_agreed_time)" placement="top">
            <div class="timeline-item">
              <div class="timeline-header">
                <span class="timeline-title">合作达成</span>
                <span class="timeline-tag success">已确认</span>
              </div>
              <div class="timeline-content">
                <p><strong>合作金额：</strong>¥{{ selectedApplication.final_price || selectedApplication.price_offer }}</p>
                <p><strong>服务周期：</strong>{{ selectedApplication.service_period || '待定' }}</p>
              </div>
            </div>
          </el-timeline-item>

          <!-- 7. 任务开始 -->
          <el-timeline-item v-if="selectedApplication.task_start_time" :timestamp="formatDate(selectedApplication.task_start_time)" placement="top">
            <div class="timeline-item">
              <div class="timeline-header">
                <span class="timeline-title">任务开始</span>
                <span class="timeline-tag warning">进行中</span>
              </div>
              <div class="timeline-content">
                <p><strong>开始时间：</strong>{{ formatDate(selectedApplication.task_start_time) }}</p>
                <p><strong>预计完成：</strong>{{ selectedApplication.expected_completion_time ? formatDate(selectedApplication.expected_completion_time) : '待定' }}</p>
              </div>
            </div>
          </el-timeline-item>

          <!-- 8. 执行过程 -->
          <template v-for="(execution, index) in selectedApplication.execution_records || []" :key="index">
            <el-timeline-item :timestamp="formatDate(execution.time)" placement="top">
              <div class="timeline-item">
                <div class="timeline-header">
                  <span class="timeline-title">执行记录 #{{ index + 1 }}</span>
                  <span class="timeline-tag info">已完成</span>
                </div>
                <div class="timeline-content">
                  <p><strong>执行内容：</strong>{{ execution.content }}</p>
                  <p><strong>执行结果：</strong>{{ execution.result }}</p>
                  <p v-if="execution.feedback"><strong>反馈：</strong>{{ execution.feedback }}</p>
                </div>
              </div>
            </el-timeline-item>
          </template>

          <!-- 9. 任务结束 -->
          <el-timeline-item v-if="selectedApplication.task_end_time" :timestamp="formatDate(selectedApplication.task_end_time)" placement="top">
            <div class="timeline-item">
              <div class="timeline-header">
                <span class="timeline-title">任务结束</span>
                <span class="timeline-tag success">已完成</span>
              </div>
              <div class="timeline-content">
                <p><strong>结束时间：</strong>{{ formatDate(selectedApplication.task_end_time) }}</p>
                <div v-if="selectedApplication.evaluations">
                  <p><strong>服务评价：</strong></p>
                  <p><strong>发布人评价：</strong>{{ selectedApplication.evaluations.publisher_comment }}</p>
                  <p><strong>申请人评价：</strong>{{ selectedApplication.evaluations.applicant_comment }}</p>
                </div>
              </div>
            </div>
          </el-timeline-item>
        </el-timeline>
      </div>

      <!-- 基础信息区域 -->
      <div class="detail-section">
        <h3>申请详情</h3>
        <div class="info-grid">
          <div class="info-item">
            <p><strong>申请ID：</strong>{{ selectedApplication.id }}</p>
            <p><strong>任务ID：</strong>{{ selectedApplication.task_id }}</p>
            <p><strong>申请时间：</strong>{{ formatDate(selectedApplication.created_at) }}</p>
            <p v-if="selectedApplication.updated_at && selectedApplication.status !== 'pending'"><strong>状态更新时间：</strong>{{ formatDate(selectedApplication.updated_at) }}</p>
          </div>
          <div class="info-item">
            <p><strong>申请状态：</strong><el-tag :type="getStatusType(selectedApplication.status)">{{ formatApplicationStatus(selectedApplication.status) }}</el-tag></p>
            <p v-if="selectedApplication.price_offer"><strong>价格报价：</strong>¥{{ selectedApplication.price_offer }}</p>
            <p v-if="selectedApplication.final_price"><strong>最终价格：</strong>¥{{ selectedApplication.final_price }}</p>
          </div>
        </div>
      </div>
      
      <!-- 任务详情区域 -->
      <div class="detail-section">
        <h3>任务详情</h3>
        <div class="info-grid">
          <div class="info-item">
            <p><strong>任务标题：</strong>{{ selectedApplication.task?.title || '未知任务' }}</p>
            <p><strong>任务类型：</strong>{{ formatSubject(selectedApplication.task?.subject || '') }} - {{ formatGrade(selectedApplication.task?.grade || '') }}</p>
            <p><strong>发布时间：</strong>{{ formatDate(selectedApplication.task?.created_at || '') }}</p>
          </div>
          <div class="info-item">
            <p><strong>发布人：</strong>{{ selectedApplication.task?.user?.nickname || selectedApplication.task?.user?.username || '未知' }}</p>
            <p><strong>服务周期：</strong>{{ selectedApplication.service_period || '待定' }}</p>
            <p><strong>合作金额：</strong>¥{{ selectedApplication.final_price || selectedApplication.price_offer }}</p>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 无数据提示 -->
    <div v-else class="no-data-container">
      <div class="no-data-content">
        <el-empty description="暂无申请详情数据"></el-empty>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElEmpty } from 'element-plus'
import { applicationAPI, ApplicationStatus } from '@/api/application'
import type { Application } from '@/api/application'

// 加载状态
const loading = ref(false)

// 扩展Application类型以包含时间线中使用的所有属性
interface EnhancedApplication extends Application {
  reason?: string;
  interview_invitation_time?: string;
  interview_time?: string;
  interview_method?: string;
  interview_completed_time?: string;
  interview_result?: string;
  interview_feedback?: string;
  cooperation_agreed_time?: string;
  final_price?: number;
  service_period?: string;
  task_start_time?: string;
  expected_completion_time?: string;
  execution_records?: Array<{
    time: string;
    content: string;
    result: string;
    feedback?: string;
  }>;
  task_end_time?: string;
  evaluations?: {
    publisher_comment?: string;
    applicant_comment?: string;
  };
}

const selectedApplication = ref<EnhancedApplication | null>(null)

// 格式化函数
const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleString('zh-CN')
}

const formatSubject = (subject: string) => {
  const subjectMap: Record<string, string> = {
    chinese: '语文',
    math: '数学',
    english: '英语',
    physics: '物理',
    chemistry: '化学',
    biology: '生物',
    history: '历史',
    geography: '地理',
    politics: '政治'
  }
  return subjectMap[subject] || subject
}

const formatGrade = (grade: string) => {
  const gradeMap: Record<string, string> = {
    primary_school: '小学',
    middle_school: '初中',
    high_school: '高中'
  }
  return gradeMap[grade] || grade
}

const formatApplicationStatus = (status: string) => {
  const statusMap: Record<string, string> = {
    pending: '待处理',
    accepted: '已通过',
    rejected: '已拒绝',
    cancelled: '已取消'
  }
  return statusMap[status] || status
}

const getStatusType = (status: string) => {
  const typeMap: Record<string, string> = {
    pending: 'warning',
    accepted: 'success',
    rejected: 'danger',
    cancelled: 'info'
  }
  return typeMap[status] || 'default'
}

// 创建模拟数据
const createMockApplicationData = (): EnhancedApplication => {
  const now = new Date();
  const threeDaysAgo = new Date(now.getTime() - 3 * 24 * 60 * 60 * 1000);
  const twoDaysAgo = new Date(now.getTime() - 2 * 24 * 60 * 60 * 1000);
  const oneDayAgo = new Date(now.getTime() - 1 * 24 * 60 * 60 * 1000);
  const twelveHoursAgo = new Date(now.getTime() - 12 * 60 * 60 * 1000);
  const sixHoursAgo = new Date(now.getTime() - 6 * 60 * 60 * 1000);
  const threeHoursAgo = new Date(now.getTime() - 3 * 60 * 60 * 1000);
  const oneHourAgo = new Date(now.getTime() - 1 * 60 * 60 * 1000);
  const tomorrow = new Date(now.getTime() + 1 * 24 * 60 * 60 * 1000);
  
  return {
    id: 20230515001,
    task_id: 20230512001,
    created_at: threeDaysAgo.toISOString(),
    updated_at: oneHourAgo.toISOString(),
    status: ApplicationStatus.ACCEPTED,
    message: '我有丰富的高中数学教学经验，能够帮助学生提高成绩',
    price_offer: 800,
    final_price: 850,
    reason: '申请人具有丰富的教学经验，符合我们的需求',
    interview_invitation_time: twoDaysAgo.toISOString(),
    interview_time: oneDayAgo.toISOString(),
    interview_method: '在线视频',
    interview_completed_time: twelveHoursAgo.toISOString(),
    interview_result: 'passed',
    interview_feedback: '申请人专业知识扎实，表达清晰',
    cooperation_agreed_time: sixHoursAgo.toISOString(),
    service_period: '2023-05-16 至 2023-06-16',
    task_start_time: threeHoursAgo.toISOString(),
    expected_completion_time: tomorrow.toISOString(),
    task_end_time: undefined, // 未完成，所以为undefined
    task: {
      id: 20230512001,
      title: '高中数学家教辅导',
      subject: 'math',
      grade: 'high_school',
      created_at: threeDaysAgo.toISOString(),
      user: {
        id: 1001,
        nickname: '李家长',
        username: 'user123',
        role: 'student'
      }
    },
    applicant: {
      id: 2001,
      nickname: '王老师',
      username: 'teacher456',
      avatar_url: 'https://via.placeholder.com/150',
      role: 'teacher'
    },
    execution_records: [
      {
        time: oneHourAgo.toISOString(),
        content: '完成了函数部分的基础知识讲解',
        result: '学生掌握良好',
        feedback: '学生学习态度积极'
      },
      {
        time: new Date(now.getTime() - 30 * 60 * 1000).toISOString(),
        content: '进行了习题演练和答疑',
        result: '学生能够独立完成基础题目',
        feedback: '需要加强综合应用题的练习'
      }
    ],
    evaluations: {
      publisher_comment: '教学效果很好，孩子成绩有明显提升',
      applicant_comment: '家长配合度高，学生学习认真'
    }
  };
};

// 查看申请详情
const viewApplicationDetail = async () => {
  loading.value = true
  try {
    // 使用模拟数据代替API请求
    // 模拟网络延迟
    await new Promise(resolve => setTimeout(resolve, 500));
    selectedApplication.value = createMockApplicationData();
  } catch (error) {
    ElMessage.error('获取申请详情失败')
    console.error('获取申请详情失败:', error)
  } finally {
    loading.value = false
  }
}

// 初始加载
onMounted(() => {
  viewApplicationDetail()
})
</script>

<style scoped>
.applications-container {
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.tab-section {
  margin-bottom: 20px;
}

.filter-section {
  margin-bottom: 20px;
}

.stats-section {
  margin-bottom: 20px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
}

.stat-card {
  text-align: center;
}

.stat-content {
  padding: 20px;
}

.stat-number {
  font-size: 24px;
  font-weight: bold;
  margin-bottom: 10px;
}

.stat-label {
  color: #666;
}

.applications-list-section {
  margin-bottom: 20px;
  overflow-x: auto;
}

.applications-list-section .el-table {
  width: 100%;
  min-width: 800px;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.action-buttons {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.action-buttons .el-button {
  margin: 0;
  padding: 4px 8px;
  font-size: 12px;
}

.task-title {
  color: #1890ff;
  cursor: pointer;
}

.application-detail {
  padding: 20px;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  margin-bottom: 20px;
}

.loading-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 400px;
}

.no-data-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 400px;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.detail-section {
  margin-bottom: 20px;
}

.detail-section h3 {
  margin-bottom: 10px;
  border-bottom: 1px solid #eee;
  padding-bottom: 5px;
}

.detail-section p {
  margin-bottom: 5px;
}

.applicant-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
}

.applicant-detail {
  display: flex;
  align-items: center;
  gap: 20px;
  padding: 10px;
  background-color: #f5f5f5;
  border-radius: 5px;
}

.avatar-large {
  width: 64px;
  height: 64px;
  border-radius: 50%;
}
</style>