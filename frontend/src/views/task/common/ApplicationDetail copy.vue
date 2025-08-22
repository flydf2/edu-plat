<template>
  <div class="applications-container">
    <div class="page-header">
      <h2>申请详情</h2>
    </div>

    <!-- 横向时间轴 -->
    <div v-if="selectedApplication" class="horizontal-timeline">
      <div class="timeline-track">
        <div class="timeline-item completed">
          <div class="timeline-dot"></div>
          <div class="timeline-label">任务创建</div>
          <div class="timeline-time">
            <span>创建: {{ formatDate(selectedApplication.task?.created_at || '') }}</span>
          </div>
        </div>
        <div class="timeline-connector completed"></div>
        <div class="timeline-item completed">
          <div class="timeline-dot"></div>
          <div class="timeline-label">申请提交</div>
          <div class="timeline-time">
            <span>提交: {{ formatDate(selectedApplication.created_at) }}</span>
          </div>
        </div>
          <div class="timeline-connector" :class="selectedApplication.status !== 'pending' ? 'completed' : 'pending'"></div>
          <div class="timeline-item" :class="selectedApplication.status !== 'pending' ? 'completed' : 'pending'"><div v-if="selectedApplication.status !== 'pending'"><div class="timeline-dot"></div>
            <div class="timeline-label">申请审批</div>
            <div class="timeline-time">
              <span>更新: {{ formatDate(selectedApplication.updated_at || '') }}</span>
              <span class="timeline-status">
                {{ selectedApplication.status === 'accepted' ? '已通过' : '已拒绝' }}
              </span>
            </div>
          </div>
          <div v-else>
            <div class="timeline-dot"></div>
            <div class="timeline-label">申请审批</div>
            <div class="timeline-time">
              <span>待处理</span>
            </div>
          </div></div>
        <div class="timeline-connector" :class="selectedApplication.interview_invitation_time ? 'completed' : 'pending'"></div>
        <div class="timeline-item" :class="selectedApplication.interview_invitation_time ? 'completed' : 'pending'">
          <div v-if="selectedApplication.interview_invitation_time">
            <div class="timeline-dot"></div>
            <div class="timeline-label">邀约面试</div>
            <div class="timeline-time">
              <span>邀请: {{ formatDate(selectedApplication.interview_invitation_time) }}</span>
            </div>
          </div>
          <div v-else>
            <div class="timeline-dot"></div>
            <div class="timeline-label">邀约面试</div>
            <div class="timeline-time">
              <span>待处理</span>
            </div>
          </div>
        </div>
        <div class="timeline-connector" :class="selectedApplication.interview_completed_time ? 'completed' : 'pending'"></div>
        <div class="timeline-item" :class="selectedApplication.interview_completed_time ? 'completed' : 'pending'">
          <div v-if="selectedApplication.interview_completed_time">
            <div class="timeline-dot"></div>
            <div class="timeline-label">面试完成</div>
            <div class="timeline-time">
              <span>完成: {{ formatDate(selectedApplication.interview_completed_time) }}</span>
              <span class="timeline-status">
                {{ selectedApplication.interview_result === 'passed' ? '通过' : '未通过' }}
              </span>
            </div>
          </div>
          <div v-else>
            <div class="timeline-dot"></div>
            <div class="timeline-label">面试完成</div>
            <div class="timeline-time">
              <span>待处理</span>
            </div>
          </div>
        </div>
        <div class="timeline-connector" :class="selectedApplication.cooperation_agreed_time ? 'completed' : 'pending'"></div>
        <div class="timeline-item" :class="selectedApplication.cooperation_agreed_time ? 'completed' : 'pending'">
          <div v-if="selectedApplication.cooperation_agreed_time">
            <div class="timeline-dot"></div>
            <div class="timeline-label">合作达成</div>
            <div class="timeline-time">
              <span>确认: {{ formatDate(selectedApplication.cooperation_agreed_time) }}</span>
            </div>
          </div>
          <div v-else>
            <div class="timeline-dot"></div>
            <div class="timeline-label">合作达成</div>
            <div class="timeline-time">
              <span>待处理</span>
            </div>
          </div>
        </div>
        <div class="timeline-connector" :class="selectedApplication.task_start_time ? 'completed' : 'pending'"></div>
        <div class="timeline-item" :class="selectedApplication.task_start_time ? (selectedApplication.task_end_time ? 'completed' : 'in-progress') : 'pending'">
          <div v-if="selectedApplication.task_start_time">
            <div class="timeline-dot"></div>
            <div class="timeline-label">任务开始</div>
            <div class="timeline-time">
              <span>开始: {{ formatDate(selectedApplication.task_start_time) }}</span>
              <span class="timeline-status">
                {{ selectedApplication.task_end_time ? '已完成' : '进行中' }}
              </span>
            </div>
          </div>
          <div v-else>
            <div class="timeline-dot"></div>
            <div class="timeline-label">任务开始</div>
            <div class="timeline-time">
              <span>待处理</span>
            </div>
          </div>
        </div>
        <div class="timeline-connector" :class="selectedApplication.execution_records && selectedApplication.execution_records.length > 0 ? 'completed' : 'pending'"></div>
        <div class="timeline-item" :class="selectedApplication.execution_records && selectedApplication.execution_records.length > 0 ? 'in-progress' : 'pending'">
          <div v-if="selectedApplication.execution_records && selectedApplication.execution_records.length > 0">
            <div class="timeline-dot"></div>
            <div class="timeline-label">执行记录</div>
            <div class="timeline-time">
              <span>共 {{ selectedApplication.execution_records.length }} 条记录</span>
              <span class="timeline-status">
                {{ selectedApplication.task_end_time ? '已完成' : '进行中' }}
              </span>
            </div>
          </div>
          <div v-else>
            <div class="timeline-dot"></div>
            <div class="timeline-label">执行记录</div>
            <div class="timeline-time">
              <span>待处理</span>
            </div>
          </div>
        </div>
        <div class="timeline-connector" :class="selectedApplication.evaluations ? 'completed' : 'pending'"></div>
        <div class="timeline-item" :class="selectedApplication.evaluations ? 'completed' : 'pending'">
          <div v-if="selectedApplication.evaluations">
            <div class="timeline-dot"></div>
            <div class="timeline-label">服务评价</div>
            <div class="timeline-time">
              <span>已完成</span>
            </div>
          </div>
          <div v-else>
            <div class="timeline-dot"></div>
            <div class="timeline-label">服务评价</div>
            <div class="timeline-time">
              <span>待处理</span>
            </div>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 加载状态 -->
    <div v-if="loading" class="loading-container">
      <el-loading v-loading="loading" element-loading-text="正在加载申请详情..."></el-loading>
    </div>
    
    <!-- 申请详情内容 -->
    <div v-else-if="selectedApplication" class="application-detail">
      <!-- 基础信息卡片 -->
      <div class="info-card">
        <div class="info-card-header">
          <h3>基础信息</h3>
        </div>
        <div class="info-grid">
          <div class="info-item">
            <p><strong>申请ID：</strong>{{ selectedApplication.id }}</p>
            <p><strong>任务ID：</strong>{{ selectedApplication.task_id }}</p>
            <p><strong>申请时间：</strong>{{ formatDate(selectedApplication.created_at) }}</p>
            <p v-if="selectedApplication.updated_at && selectedApplication.status !== 'pending'">
              <strong>状态更新时间：</strong>{{ formatDate(selectedApplication.updated_at) }}
            </p>
          </div>
          <div class="info-item">
            <p><strong>申请状态：</strong><el-tag :type="getStatusType(selectedApplication.status)">
              {{ formatApplicationStatus(selectedApplication.status) }}
            </el-tag></p>
            <p v-if="selectedApplication.price_offer"><strong>价格报价：</strong>¥{{ selectedApplication.price_offer }}</p>
            <p v-if="selectedApplication.final_price"><strong>最终价格：</strong>¥{{ selectedApplication.final_price }}</p>
          </div>
        </div>
      </div>

      <!-- 任务详情卡片 -->
      <div class="info-card">
        <div class="info-card-header">
          <h3>任务详情</h3>
        </div>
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

      <!-- 任务流程环节卡片 -->
      <div class="process-card-container">
        <!-- 1. 任务创建环节 -->
        <div class="process-card completed">
          <div class="process-header">
            <div class="process-title">
              <h4>任务创建</h4>
            </div>
            <div class="process-status completed">
              <span>已完成</span>
            </div>
          </div>
          <div class="process-content">
            <p>任务已由用户创建并发布到平台，等待合适的申请人提交申请。</p>
            <div class="process-details">
              <p><strong>创建时间：</strong>{{ formatDate(selectedApplication.task?.created_at || '') }}</p>
              <p><strong>任务标题：</strong>{{ selectedApplication.task?.title || '未知任务' }}</p>
            </div>
          </div>
        </div>

        <!-- 2. 申请提交环节 -->
        <div class="process-card completed">
          <div class="process-header">
            <div class="process-title">
              <h4>申请提交</h4>
            </div>
            <div class="process-status completed">
              <span>已完成</span>
            </div>
          </div>
          <div class="process-content">
            <p>申请人已成功提交申请，等待发布人审核。</p>
            <div class="process-details">
              <p><strong>申请时间：</strong>{{ formatDate(selectedApplication.created_at) }}</p>
              <p><strong>申请人：</strong>{{ selectedApplication.applicant?.nickname || selectedApplication.applicant?.username || '未知' }}</p>
              <p><strong>申请留言：</strong>{{ selectedApplication.message || '无留言' }}</p>
              <p v-if="selectedApplication.price_offer"><strong>价格报价：</strong>¥{{ selectedApplication.price_offer }}</p>
            </div>
          </div>
        </div>

        <!-- 3. 申请审批环节 -->
        <div v-if="selectedApplication.status !== 'pending'" class="process-card completed">
          <div class="process-header">
            <div class="process-title">
              <h4>申请审批</h4>
            </div>
            <div class="process-status" :class="selectedApplication.status === 'accepted' ? 'completed' : 'rejected'">
              <span>{{ selectedApplication.status === 'accepted' ? '已通过' : '已拒绝' }}</span>
            </div>
          </div>
          <div class="process-content">
            <p>发布人已完成对申请的审核工作。</p>
            <div class="process-details">
              <p><strong>审批时间：</strong>{{ formatDate(selectedApplication.updated_at || '') }}</p>
              <p><strong>审批结果：</strong>{{ selectedApplication.status === 'accepted' ? '通过' : '拒绝' }}</p>
              <p v-if="selectedApplication.reason"><strong>审批意见：</strong>{{ selectedApplication.reason }}</p>
            </div>
          </div>
        </div>

        <!-- 4. 邀约面试环节 -->
        <div v-if="selectedApplication.interview_invitation_time" class="process-card completed">
          <div class="process-header">
            <div class="process-title">
              <h4>邀约面试</h4>
            </div>
            <div class="process-status completed">
              <span>已完成</span>
            </div>
          </div>
          <div class="process-content">
            <p>发布人已向申请人发送面试邀请。</p>
            <div class="process-details">
              <p><strong>邀请时间：</strong>{{ formatDate(selectedApplication.interview_invitation_time) }}</p>
              <p><strong>面试时间：</strong>{{ selectedApplication.interview_time ? formatDate(selectedApplication.interview_time) : '待确认' }}</p>
              <p><strong>面试方式：</strong>{{ selectedApplication.interview_method || '在线视频' }}</p>
            </div>
          </div>
        </div>

        <!-- 5. 进行面试环节 -->
        <div v-if="selectedApplication.interview_completed_time" class="process-card completed">
          <div class="process-header">
            <div class="process-title">
              <h4>面试完成</h4>
            </div>
            <div class="process-status" :class="selectedApplication.interview_result === 'passed' ? 'completed' : 'rejected'"><span>{{ selectedApplication.interview_result === 'passed' ? '通过' : '未通过' }}</span></div>
          </div>
          <div class="process-content">
            <p>面试已完成，双方可查看面试结果。</p>
            <div class="process-details">
              <p><strong>面试时间：</strong>{{ formatDate(selectedApplication.interview_completed_time) }}</p>
              <p><strong>面试结果：</strong>{{ selectedApplication.interview_result === 'passed' ? '通过' : '未通过' }}</p>
              <p v-if="selectedApplication.interview_feedback"><strong>面试反馈：</strong>{{ selectedApplication.interview_feedback }}</p>
            </div>
          </div>
        </div>

        <!-- 6. 合作达成环节 -->
        <div v-if="selectedApplication.cooperation_agreed_time" class="process-card completed">
          <div class="process-header">
            <div class="process-title">
              <h4>合作达成</h4>
            </div>
            <div class="process-status completed">
              <span>已确认</span>
            </div>
          </div>
          <div class="process-content">
            <p>双方已就合作细节达成一致，即将开始服务。</p>
            <div class="process-details">
              <p><strong>确认时间：</strong>{{ formatDate(selectedApplication.cooperation_agreed_time) }}</p>
              <p><strong>合作金额：</strong>¥{{ selectedApplication.final_price || selectedApplication.price_offer }}</p>
              <p><strong>服务周期：</strong>{{ selectedApplication.service_period || '待定' }}</p>
            </div>
          </div>
        </div>

        <!-- 7. 任务开始环节 -->
        <div v-if="selectedApplication.task_start_time" :class="['process-card', selectedApplication.task_end_time ? 'completed' : 'in-progress']">
          <div class="process-header">
            <div class="process-title">
              <h4>任务开始</h4>
            </div>
            <div class="process-status" :class="selectedApplication.task_end_time ? 'completed' : 'in-progress'">
              <span>{{ selectedApplication.task_end_time ? '已完成' : '进行中' }}</span>
            </div>
          </div>
          <div class="process-content">
            <p>服务已开始，申请人正在为用户提供相关服务。</p>
            <div class="process-details">
              <p><strong>开始时间：</strong>{{ formatDate(selectedApplication.task_start_time) }}</p>
              <p><strong>预计完成：</strong>{{ selectedApplication.expected_completion_time ? formatDate(selectedApplication.expected_completion_time) : '待定' }}</p>
              <p v-if="selectedApplication.task_end_time"><strong>结束时间：</strong>{{ formatDate(selectedApplication.task_end_time) }}</p>
            </div>
          </div>
        </div>

        <!-- 8. 执行记录环节 -->
        <div v-if="selectedApplication.execution_records && selectedApplication.execution_records.length > 0" class="process-card in-progress">
          <div class="process-header">
            <div class="process-title">
              <h4>执行记录</h4>
            </div>
            <div class="process-status in-progress">
              <span>进行中</span>
            </div>
          </div>
          <div class="process-content">
            <p>以下是服务执行过程中的记录：</p>
            <div class="execution-records">
              <div v-for="(execution, index) in selectedApplication.execution_records" :key="index" class="execution-record">
                <div class="record-header">
                  <span class="record-index">#{{ index + 1 }}</span>
                  <span class="record-time">{{ formatDate(execution.time) }}</span>
                </div>
                <div class="record-content">
                  <p><strong>执行内容：</strong>{{ execution.content }}</p>
                  <p><strong>执行结果：</strong>{{ execution.result }}</p>
                  <p v-if="execution.feedback"><strong>反馈：</strong>{{ execution.feedback }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 9. 服务评价环节 -->
        <div v-if="selectedApplication.evaluations" class="process-card completed">
          <div class="process-header">
            <div class="process-title">
              <h4>服务评价</h4>
            </div>
            <div class="process-status completed">
              <span>已完成</span>
            </div>
          </div>
          <div class="process-content">
            <p>服务已完成，双方已进行评价。</p>
            <div class="evaluations">
              <p v-if="selectedApplication.evaluations.publisher_comment"><strong>发布人评价：</strong>{{ selectedApplication.evaluations.publisher_comment }}</p>
              <p v-if="selectedApplication.evaluations.applicant_comment"><strong>申请人评价：</strong>{{ selectedApplication.evaluations.applicant_comment }}</p>
            </div>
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
import { TaskType, TaskStatus, PriceUnit } from '@/api/task';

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
  execution_records?: Array<{time: string;
    content: string;
    result: string;
    feedback?: string;
  }>;
  task_end_time?: string;
  evaluations?: {
    publisher_comment?: string;
    applicant_comment?: string;
  };
  // 明确任务相关的类型定义
  task?: {
    id: number;
    user_id: number;
    task_type: TaskType;
    title: string;
    description: string;
    subject: string;
    grade: string;
    location: {
      address: string;
      latitude: number;
      longitude: number;
    };
    schedule: {
      start_date: string;
      end_date: string;
      duration: number;
      frequency: string;
      preferred_times: string[];
    };
    price: {
      amount: number;
      unit: PriceUnit;
    };
    student_count: number;
    requirements: string;
    status: TaskStatus;
    applications_count: number;
    created_at: string;
    updated_at: string;
    user: {
      id: number;
      nickname: string;
      username: string;
      role: string;
    };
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
      user_id: 1001,
      task_type: 'tutoring_request' as TaskType,
      title: '高中数学家教辅导',
      description: '为高中学生提供数学辅导，提高考试成绩',
      subject: 'math',
      grade: 'high_school',
      location: {
        address: '北京市海淀区',
        latitude: 39.9042,
        longitude: 116.4074
      },
      schedule: {
        start_date: '2023-05-16',
        end_date: '2023-06-16',
        duration: 60,
        frequency: 'weekly',
        preferred_times: ['19:00-20:00', '20:00-21:00']
      },
      price: {
        amount: 800,
        unit: 'per_session' as PriceUnit
      },
      student_count: 1,
      requirements: '有高中数学教学经验',
      status: 'active' as TaskStatus,
      applications_count: 5,
      created_at: threeDaysAgo.toISOString(),
      updated_at: oneDayAgo.toISOString(),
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

.application-detail {
  padding: 20px;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.loading-container,
.no-data-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 400px;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

/* 基础信息卡片样式 */
.info-card {
  margin-bottom: 20px;
  padding: 16px;
  background-color: #f8f9fa;
  border-radius: 8px;
}

.info-card-header h3 {
  margin-bottom: 12px;
  color: #333;
  font-size: 16px;
  border-bottom: 1px solid #e9ecef;
  padding-bottom: 8px;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 16px;
}

.info-item p {
  margin-bottom: 8px;
  color: #666;
  font-size: 14px;
}

/* 横向时间轴样式 */
.horizontal-timeline {
  margin: 20px 0;
  padding: 16px;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  overflow-x: auto;
}

.timeline-track {
  display: flex;
  align-items: center;
  padding: 10px 0;
  min-width: max-content;
}

.timeline-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  min-width: 120px;
}

.timeline-dot {
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background-color: #ced4da;
  position: relative;
  z-index: 2;
}

.timeline-connector {
  width: 40px;
  height: 2px;
  background-color: #ced4da;
  margin: 0 8px;
  flex-shrink: 0;
}

.timeline-label {
  margin: 8px 0;
  font-size: 12px;
  color: #666;
  text-align: center;
  white-space: nowrap;
}

.timeline-time {
  font-size: 11px;
  color: #999;
  text-align: center;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.timeline-status {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 10px;
  font-size: 10px;
  margin-top: 2px;
}

/* 已完成状态 */
.timeline-item.completed .timeline-dot {
  background-color: #28a745;
  border: 2px solid #28a745;
}

.timeline-item.completed .timeline-label {
  color: #28a745;
  font-weight: 500;
}

.timeline-connector.completed {
  background-color: #28a745;
}

/* 进行中状态 */
.timeline-item.in-progress .timeline-dot {
  background-color: #ffc107;
  border: 2px solid #ffc107;
}

.timeline-item.in-progress .timeline-label {
  color: #ffc107;
  font-weight: 500;
}

/* 待处理状态 */
.timeline-item.pending .timeline-dot {
  background-color: #6c757d;
  border: 2px solid #6c757d;
}

.timeline-item.pending .timeline-label {
  color: #6c757d;
}

.timeline-connector.pending {
  background-color: #6c757d;
}

/* 状态标签样式 */
.timeline-status {
  background-color: #28a745;
  color: white;
}

.timeline-item.completed .timeline-status {
  background-color: #28a745;
}

.timeline-item.in-progress .timeline-status {
  background-color: #ffc107;
}

/* 流程卡片容器 */
.process-card-container {
  margin-top: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

/* 流程卡片基础样式 */
.process-card {
  padding: 16px;
  border-radius: 8px;
  border-left: 4px solid #dee2e6;
  background-color: #f8f9fa;
}

/* 已完成状态 */
.process-card.completed {
  border-left-color: #28a745;
  background-color: #f0fdf4;
}

/* 进行中状态 */
.process-card.in-progress {
  border-left-color: #ffc107;
  background-color: #fffbeb;
}

/* 未完成/去完成状态 */
.process-card.pending {
  border-left-color: #17a2b8;
  background-color: #e3f2fd;
}

/* 流程卡片头部 */
.process-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.process-title h4 {
  margin: 0;
  font-size: 16px;
  color: #333;
}

/* 状态标签 */
.process-status {
  padding: 4px 12px;
  border-radius: 16px;
  font-size: 12px;
  font-weight: 500;
  text-align: center;
}

.process-status.completed {
  background-color: #28a745;
  color: white;
}

.process-status.in-progress {
  background-color: #ffc107;
  color: #856404;
}

.process-status.pending {
  background-color: #17a2b8;
  color: white;
}

.process-status.rejected {
  background-color: #dc3545;
  color: white;
}

/* 流程内容 */
.process-content {
  margin-top: 8px;
}

.process-content p {
  margin: 0 0 12px 0;
  color: #666;
  font-size: 14px;
}

/* 流程详情 */
.process-details p {
  margin: 8px 0;
  color: #555;
  font-size: 13px;
}

/* 执行记录 */
.execution-records {
  margin-top: 8px;
}

.execution-record {
  padding: 12px;
  background-color: rgba(255, 255, 255, 0.6);
  border-radius: 6px;
  margin-bottom: 8px;
}

.record-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.record-index {
  font-weight: bold;
  color: #333;
  font-size: 12px;
}

.record-time {
  color: #999;
  font-size: 11px;
}

.record-content p {
  margin: 6px 0;
  color: #666;
  font-size: 13px;
}

/* 评价内容 */
.evaluations p {
  margin: 8px 0;
  padding: 8px;
  background-color: rgba(255, 255, 255, 0.6);
  border-radius: 4px;
  color: #555;
  font-size: 13px;
}
</style>