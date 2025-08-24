<template>
  <el-dialog 
    title="申请详情" 
    v-model="dialogVisible" 
    width="600px" 
    :before-close="handleClose"
    :destroy-on-close="true"
  >
    <div class="test-content">
      <!-- 如果有申请数据，显示详细信息 -->
      <div v-if="application" class="application-detail">
        <div class="detail-section">
          <h3>任务信息</h3>
          <p><strong>任务标题：</strong>{{ application.task?.title || '未知任务' }}</p>
          <p><strong>任务ID：</strong>{{ application.task_id }}</p>
          <p><strong>申请状态：</strong><el-tag :type="getStatusType(application.status)">{{ formatApplicationStatus(application.status) }}</el-tag></p>
          <p><strong>申请留言：</strong>{{ application.message }}</p>
          <p v-if="application.price_offer"><strong>价格报价：</strong>¥{{ application.price_offer }}</p>
        </div>
        <div class="detail-section">
          <h3>申请信息</h3>
          <p><strong>申请时间：</strong>{{ formatDate(application.created_at) }}</p>
          <p><strong>申请状态：</strong><el-tag :type="getStatusType(application.status)">{{ formatApplicationStatus(application.status) }}</el-tag></p>
          <p><strong>申请留言：</strong>{{ application.message }}</p>
          <p v-if="application.price_offer"><strong>价格报价：</strong>¥{{ application.price_offer }}</p>
        </div>
        
        <div v-if="isReceivedApplication && application.applicant" class="detail-section">
          <h3>申请人信息</h3>
          <div class="applicant-detail">
            <img :src="application.applicant.avatar_url || '/default-avatar.png'" alt="头像" class="avatar-large" />
            <div class="applicant-info">
              <p><strong>姓名：</strong>{{ application.applicant.nickname || application.applicant.username }}</p>
              <el-button type="primary" size="small" @click="contactApplicant(application.id)">联系申请人</el-button>
            </div>
          </div>
        </div>
        
        <div v-else-if="isReceivedApplication" class="detail-section">
          <h3>申请人信息</h3>
          <div class="applicant-detail">
            <img src="/default-avatar.svg" alt="默认头像" class="avatar-large" />
            <div class="applicant-info">
              <p><strong>状态：</strong><el-tag type="info">此人未上线</el-tag></p>
              <p><strong>说明：</strong>申请人信息暂时不可用</p>
            </div>
          </div>
        </div>
      </div>
      
      <!-- 如果没有申请数据，显示提示 -->
      <div v-else class="no-data">
        <p>暂无申请数据</p>
        <p>请先选择要查看的申请</p>
      </div>
    </div>
    
    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handleClose">关闭</el-button>
        <el-button 
          type="primary" 
          @click="goToApplicationFlow(application?.id)"
          :disabled="!application?.id"
        >
          跳转到流程页面
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ElMessage } from 'element-plus'
import type { Application } from '@/api/application'

// Props
interface Props {
  modelValue: boolean
  application: Application | null
  isReceivedApplication?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  isReceivedApplication: false
})

// Emits
const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  'contact-applicant': [applicationId: number]
  'join-interview': [interviewId: number]
}>()

// 计算属性
const dialogVisible = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
})

// 格式化函数
const formatDate = (dateString: string) => {
  try {
    return new Date(dateString).toLocaleString('zh-CN')
  } catch (error) {
    return dateString || '未知时间'
  }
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

// 联系申请人
const contactApplicant = (applicationId: number) => {
  console.log('联系申请人:', applicationId)
  emit('contact-applicant', applicationId)
}

// 加入面试
const joinInterview = (interviewId: number) => {
  console.log('加入面试:', interviewId)
  emit('join-interview', interviewId)
}

// 跳转到申请流程页面
const goToApplicationFlow = (applicationId: number | undefined) => {
  if (!applicationId) {
    ElMessage.warning('申请ID无效')
    return
  }
  
  // 关闭弹窗
  dialogVisible.value = false
  
  // 跳转到申请流程页面
  window.open(`/application/${applicationId}`, '_blank')
}

// 关闭弹窗
const handleClose = () => {
  dialogVisible.value = false
}
</script>

<style scoped>
.application-detail {
  max-height: 500px;
  overflow-y: auto;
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

/* 面试列表样式 */
.interviews-list {
  margin-top: 10px;
}

.meeting-link {
  color: #1890ff;
  text-decoration: underline;
}

.no-interviews {
  color: #909399;
  text-align: center;
  padding: 20px;
  background-color: #f5f5f5;
  border-radius: 4px;
}

.interview-actions {
  margin-top: 10px;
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

/* 时间线组件样式 */
.timeline-section {
  margin-bottom: 24px;
}

.el-timeline {
  padding-left: 20px;
}

.timeline-item {
  background-color: #fff;
  padding: 16px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.timeline-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.timeline-title {
  font-weight: 600;
  font-size: 14px;
  color: #303133;
}

.timeline-content {
  padding-top: 8px;
  border-top: 1px solid #f0f0f0;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

.test-content {
  padding: 20px;
}

.test-content h3 {
  color: #409eff;
  margin-bottom: 15px;
}

.test-content p {
  margin-bottom: 10px;
  color: #666;
}

.debug-info {
  padding: 20px;
  background-color: #f5f5f5;
  border-radius: 8px;
  margin: 20px 0;
}

.debug-info p {
  margin-bottom: 10px;
  color: #666;
}

.debug-info ul {
  margin: 0;
  padding-left: 20px;
}

.debug-info li {
  margin-bottom: 5px;
  color: #333;
}

.no-data {
  text-align: center;
  padding: 40px;
  color: #909399;
}

.no-data p {
  margin-bottom: 10px;
}
</style>
