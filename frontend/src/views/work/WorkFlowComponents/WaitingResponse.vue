<template>
  <div class="tab-content">
    <div class="content-header">
      <h3>⏳ 等待回复</h3>
      <p>耐心等待任务发布者的回复和决定</p>
    </div>
    
    <div v-if="applicationId && currentApplication" class="waiting-section">
      <!-- 申请状态卡片 -->
      <div class="application-status-card">
        <div class="status-header">
          <h4>申请状态</h4>
          <el-tag :type="getApplicationStatusType(currentApplication.status)" size="large">
            {{ getApplicationStatusText(currentApplication.status) }}
          </el-tag>
        </div>
        
        <div class="status-timeline">
          <div class="timeline-item" :class="{ active: currentApplication.status === 'pending' }">
            <div class="timeline-dot"></div>
            <div class="timeline-content">
              <div class="timeline-title">申请提交成功</div>
              <div class="timeline-desc">您的申请已成功提交，等待审核中</div>
              <div class="timeline-time">{{ formatDate(currentApplication.created_at) }}</div>
            </div>
          </div>
          
          <div class="timeline-item" :class="{ active: currentApplication.status === 'reviewing' }">
            <div class="timeline-dot"></div>
            <div class="timeline-content">
              <div class="timeline-title">任务发布者查看</div>
              <div class="timeline-desc">任务发布者正在查看您的申请</div>
              <div class="timeline-time">
                {{ currentApplication.status === 'reviewing' ? '正在查看中' : '预计1-3天' }}
              </div>
            </div>
          </div>
          
          <div class="timeline-item" :class="{ active: currentApplication.status === 'accepted' || currentApplication.status === 'rejected' }">
            <div class="timeline-dot"></div>
            <div class="timeline-content">
              <div class="timeline-title">收到回复</div>
              <div class="timeline-desc">
                {{ currentApplication.status === 'accepted' ? '申请已被接受！' : 
                   currentApplication.status === 'rejected' ? '申请未被接受' : '等待中...' }}
              </div>
              <div class="timeline-time">
                {{ currentApplication.status === 'accepted' || currentApplication.status === 'rejected' ? 
                   formatDate(currentApplication.updated_at) : '等待中...' }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 任务信息展示 -->
      <div class="task-info-section">
        <h4>任务信息</h4>
        <div class="task-card">
          <div class="task-header">
            <h5>{{ currentApplication.task?.title || '任务标题' }}</h5>
            <div class="task-meta">
              <el-tag size="small" type="primary">{{ currentApplication.task?.subject || '学科' }}</el-tag>
              <el-tag size="small" type="success">{{ currentApplication.task?.grade || '年级' }}</el-tag>
              <el-tag size="small" type="info">{{ currentApplication.task?.task_type === 'tutoring_request' ? '家教需求' : '教学提供' }}</el-tag>
            </div>
          </div>
          
          <div class="task-body">
            <p class="task-description">{{ currentApplication.task?.description || '任务描述' }}</p>
            
            <div class="task-details-grid">
              <div class="detail-item">
                <span class="label">任务价格：</span>
                <span class="value">¥{{ currentApplication.task?.price?.amount || '0' }}/{{ currentApplication.task?.price?.unit === 'per_hour' ? '小时' : '次' }}</span>
              </div>
              <div class="detail-item">
                <span class="label">任务地点：</span>
                <span class="value">{{ currentApplication.task?.location?.address || '线上' }}</span>
              </div>
              <div class="detail-item">
                <span class="label">学生数量：</span>
                <span class="value">{{ currentApplication.task?.student_count || '1' }}人</span>
              </div>
              <div class="detail-item">
                <span class="label">发布时间：</span>
                <span class="value">{{ formatDate(currentApplication.task?.created_at) }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 申请详情展示 -->
      <div class="application-details-section">
        <h4>申请详情</h4>
        <div class="application-card">
          <div class="application-header">
            <h5>我的申请内容</h5>
            <span class="application-time">申请时间：{{ formatDate(currentApplication.created_at) }}</span>
          </div>
          
          <div class="application-content">
            <div class="content-item">
              <span class="label">申请理由：</span>
              <p class="content-text">{{ currentApplication.message || '暂无内容' }}</p>
            </div>
            
            <div class="content-item">
              <span class="label">相关经验：</span>
              <p class="content-text">{{ currentApplication.experience || '暂无内容' }}</p>
            </div>
            
            <div class="content-item">
              <span class="label">教学方案：</span>
              <p class="content-text">{{ currentApplication.plan || '暂无内容' }}</p>
            </div>
            
            <div class="content-item">
              <span class="label">期望价格：</span>
              <span class="content-value">¥{{ currentApplication.price_offer || '面议' }}</span>
            </div>
            
            <div class="content-item">
              <span class="label">联系方式：</span>
              <span class="content-value">{{ currentApplication.contact || '未提供' }}</span>
            </div>
          </div>
          
          <div class="application-actions">
            <el-button 
              type="danger" 
              v-if="currentApplication.status === 'pending'"
              @click="cancelApplication"
              :loading="cancelling"
            >
              取消申请
            </el-button>
            <el-button @click="viewTaskDetail">查看任务详情</el-button>
            <el-button type="primary" @click="refreshApplication">刷新状态</el-button>
          </div>
        </div>
      </div>

      <!-- 等待期间的建议 -->
      <div class="waiting-tips">
        <h4>等待期间的建议</h4>
        <ul>
          <li>保持耐心，不要频繁催促</li>
          <li>可以继续浏览其他任务机会</li>
          <li>完善个人资料，提高竞争力</li>
          <li>准备相关教学材料</li>
          <li>关注申请状态更新</li>
        </ul>
      </div>
    </div>

    <!-- 无申请ID时的提示 -->
    <div v-else-if="!applicationId" class="no-application">
      <el-empty description="请先选择要查看的申请">
        <el-button type="primary" @click="goToSubmit">去提交申请</el-button>
      </el-empty>
    </div>

    <!-- 加载状态 -->
    <div v-else class="loading-container">
      <el-skeleton :rows="5" animated />
    </div>

    <!-- 全局通知 -->
    <el-loading v-model:visible="loading" />
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, watch } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';

const props = defineProps({
  applicationId: {
    type: [Number, String],
    default: null
  },
  applicationSubmitTime: {
    type: Date,
    default: () => new Date()
  }
});

const emit = defineEmits([
  'refresh-applications',
  'export-applications',
  'view-application-detail',
  'cancel-application',
  'view-task-detail',
  'go-to-submit'
]);

// 响应式数据
const loading = ref(false);
const cancelling = ref(false);
const currentApplication = ref(null);

// 组件挂载时获取数据
onMounted(() => {
  if (props.applicationId) {
    fetchApplicationData();
  }
});

// 监听申请ID变化
watch(() => props.applicationId, (newId) => {
  if (newId) {
    fetchApplicationData();
  } else {
    currentApplication.value = null;
  }
});

// 获取申请数据
const fetchApplicationData = async () => {
  if (!props.applicationId) return;
  
  try {
    loading.value = true;
    
    // 模拟API调用 - 实际项目中应该调用真实的API
    const mockData = await mockFetchApplication(props.applicationId);
    currentApplication.value = mockData;
    
  } catch (error) {
    console.error('获取申请数据失败:', error);
    ElMessage.error('获取申请数据失败，请重试');
  } finally {
    loading.value = false;
  }
};

// 模拟获取申请数据的API
const mockFetchApplication = async (id) => {
  // 模拟网络延迟
  await new Promise(resolve => setTimeout(resolve, 500));
  
  // 返回模拟数据
  return {
    id: id,
    status: 'pending', // pending, reviewing, accepted, rejected
    message: '我对这个任务很感兴趣，有丰富的教学经验。我擅长数学教学，有3年以上的教学经验，熟悉教学大纲和考试要求。',
    experience: '有3年以上高中数学教学经验，熟悉教学大纲和考试要求，曾帮助多名学生提高成绩。',
    plan: '根据学生情况制定个性化教学方案，注重基础巩固和能力提升，采用互动式教学方法。',
    price_offer: 150,
    contact: '微信：teacher123，电话：138****5678',
    created_at: new Date(Date.now() - 2 * 24 * 60 * 60 * 1000), // 2天前
    updated_at: null,
    task: {
      id: 1,
      title: '高中数学辅导 - 函数与导数专题',
      subject: '数学',
      grade: '高中',
      task_type: 'tutoring_request',
      description: '需要一位有经验的数学老师帮助辅导函数与导数专题，学生基础一般，需要系统性的讲解和练习。',
      price: {
        amount: 120,
        unit: 'per_hour'
      },
      location: {
        address: '北京市朝阳区'
      },
      student_count: 1,
      created_at: new Date(Date.now() - 5 * 24 * 60 * 60 * 1000) // 5天前
    }
  };
};

// 取消申请
const cancelApplication = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要取消这个申请吗？取消后无法恢复。',
      '取消申请确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    );
    
    cancelling.value = true;
    
    // 模拟API调用
    await new Promise(resolve => setTimeout(resolve, 1000));
    
    ElMessage.success('申请已取消');
    
    // 更新状态
    currentApplication.value.status = 'cancelled';
    currentApplication.value.updated_at = new Date();
    
    emit('cancel-application', currentApplication.value.id);
    
  } catch (error) {
    if (error !== 'cancel') {
      console.error('取消申请失败:', error);
      ElMessage.error('取消申请失败，请重试');
    }
  } finally {
    cancelling.value = false;
  }
};

// 查看任务详情
const viewTaskDetail = () => {
  emit('view-task-detail', currentApplication.value.task);
};

// 刷新申请状态
const refreshApplication = async () => {
  await fetchApplicationData();
  ElMessage.success('状态已刷新');
};

// 去提交申请
const goToSubmit = () => {
  emit('go-to-submit');
};

// 工具函数
const formatDate = (date) => {
  if (!date) return '';
  const d = new Date(date);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
};

const getApplicationStatusText = (status) => {
  const statusMap = {
    'pending': '等待中',
    'reviewing': '审核中',
    'accepted': '已接受',
    'rejected': '已拒绝',
    'cancelled': '已取消'
  };
  return statusMap[status] || status;
};

const getApplicationStatusType = (status) => {
  const typeMap = {
    'pending': 'warning',
    'reviewing': 'info',
    'accepted': 'success',
    'rejected': 'danger',
    'cancelled': 'info'
  };
  return typeMap[status] || 'default';
};
</script>

<style scoped>
.content-header {
  text-align: center;
  margin-bottom: 30px;
}

.content-header h3 {
  font-size: 24px;
  font-weight: bold;
  color: #333;
  margin-bottom: 10px;
}

.content-header p {
  font-size: 16px;
  color: #666;
}

.waiting-section {
  display: grid;
  gap: 30px;
}

/* 申请状态卡片 */
.application-status-card {
  background: linear-gradient(135deg, #e6f7ff 0%, #f0f9ff 100%);
  border: 1px solid #d9ecff;
  border-radius: 12px;
  padding: 25px;
}

.status-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.status-header h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin: 0;
}

.status-timeline {
  position: relative;
  padding-left: 30px;
}

.timeline-item {
  position: relative;
  margin-bottom: 30px;
}

.timeline-item::before {
  content: '';
  position: absolute;
  left: -30px;
  top: 0;
  width: 2px;
  height: 100%;
  background-color: #e9ecef;
}

.timeline-item:last-child::before {
  display: none;
}

.timeline-dot {
  position: absolute;
  left: -36px;
  top: 5px;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background-color: #e9ecef;
  border: 3px solid white;
}

.timeline-item.active .timeline-dot {
  background-color: #409eff;
}

.timeline-content {
  margin-left: 20px;
}

.timeline-title {
  font-size: 16px;
  font-weight: bold;
  color: #333;
  margin-bottom: 5px;
}

.timeline-desc {
  font-size: 14px;
  color: #666;
  margin-bottom: 5px;
}

.timeline-time {
  font-size: 12px;
  color: #999;
}

/* 任务信息展示 */
.task-info-section {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.task-info-section h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 20px;
}

.task-card {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  border: 1px solid #e9ecef;
}

.task-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 15px;
}

.task-header h5 {
  font-size: 18px;
  font-weight: bold;
  color: #333;
  margin: 0;
  flex: 1;
  margin-right: 15px;
}

.task-meta {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.task-body {
  color: #666;
}

.task-description {
  line-height: 1.6;
  margin-bottom: 20px;
  color: #555;
}

.task-details-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 15px;
}

.detail-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.detail-item .label {
  font-weight: 500;
  color: #333;
}

.detail-item .value {
  color: #666;
}

/* 申请详情展示 */
.application-details-section {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.application-details-section h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 20px;
}

.application-card {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  border: 1px solid #e9ecef;
}

.application-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding-bottom: 15px;
  border-bottom: 1px solid #f0f0f0;
}

.application-header h5 {
  font-size: 18px;
  font-weight: bold;
  color: #333;
  margin: 0;
}

.application-time {
  font-size: 14px;
  color: #999;
}

.application-content {
  margin-bottom: 20px;
}

.content-item {
  margin-bottom: 15px;
}

.content-item .label {
  font-weight: 500;
  color: #333;
  display: block;
  margin-bottom: 5px;
}

.content-text {
  color: #666;
  line-height: 1.5;
  margin: 0;
  padding: 10px;
  background-color: #f8f9fa;
  border-radius: 6px;
  border-left: 3px solid #409eff;
}

.content-value {
  color: #409eff;
  font-weight: 500;
}

.application-actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
  padding-top: 15px;
  border-top: 1px solid #f0f0f0;
}

/* 等待建议 */
.waiting-tips {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.waiting-tips h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 15px;
}

.waiting-tips ul {
  margin: 0;
  padding-left: 20px;
}

.waiting-tips li {
  margin-bottom: 10px;
  color: #666;
}

/* 其他状态 */
.no-application {
  text-align: center;
  padding: 60px 20px;
}

.loading-container {
  padding: 40px 20px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .status-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .task-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .task-meta {
    justify-content: flex-start;
  }
  
  .task-details-grid {
    grid-template-columns: 1fr;
  }
  
  .application-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .application-actions {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
