<template>
  <div class="tab-content">
    <div class="content-header">
      <h3>📖 任务详情</h3>
      <p>仔细阅读任务要求，确保完全理解</p>
    </div>
    
    <!-- 加载状态 -->
    <div v-if="loading" class="loading-container">
      <el-skeleton :rows="5" animated />
    </div>
    
    <!-- 任务详情 -->
    <div v-else-if="selectedTask.id" class="detail-section">
      <div class="task-preview">
        <h4>任务详情</h4>
        <div class="task-card">
          <div class="task-header">
            <h5>{{ selectedTask.title }}</h5>
            <div class="task-meta">
              <el-tag :type="selectedTask.task_type === 'tutoring_request' ? 'primary' : 'success'">
                {{ selectedTask.task_type === 'tutoring_request' ? '家教需求' : '教学提供' }}
              </el-tag>
              <el-tag size="small">{{ selectedTask.subject }}</el-tag>
              <el-tag size="small" type="info">{{ selectedTask.grade }}</el-tag>
            </div>
          </div>
          
          <div class="task-body">
            <p class="task-description">{{ selectedTask.description }}</p>
            
            <div class="task-info-grid">
              <div class="info-item">
                <span class="label">价格：</span>
                <span class="value">¥{{ selectedTask.price?.amount }}/{{ selectedTask.price?.unit === 'per_hour' ? '小时' : '次' }}</span>
              </div>
              <div class="info-item">
                <span class="label">地点：</span>
                <span class="value">{{ selectedTask.location?.address }}</span>
              </div>
              <div class="info-item">
                <span class="label">时间：</span>
                <span class="value">{{ formatSchedule(selectedTask.schedule) }}</span>
              </div>
              <div class="info-item">
                <span class="label">要求：</span>
                <span class="value">{{ selectedTask.requirements }}</span>
              </div>
              <div class="info-item">
                <span class="label">学生数量：</span>
                <span class="value">{{ selectedTask.student_count }}人</span>
              </div>
              <div class="info-item">
                <span class="label">申请人数：</span>
                <span class="value">{{ selectedTask.applications_count }}人</span>
              </div>
              <div class="info-item">
                <span class="label">发布时间：</span>
                <span class="value">{{ formatDate(selectedTask.created_at) }}</span>
              </div>
              <div class="info-item">
                <span class="label">发布者：</span>
                <span class="value">{{ selectedTask.user?.nickname || selectedTask.user?.username }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
      
      <!-- 申请资格检查 -->
      <div v-if="eligibilityResult" class="eligibility-section">
        <h4>申请资格</h4>
        <div class="eligibility-card" :class="{ 
          'eligible': eligibilityResult.is_eligible, 
          'not-eligible': !eligibilityResult.is_eligible 
        }">
          <div class="eligibility-status">
            <el-icon :size="24" :color="eligibilityResult.is_eligible ? '#67c23a' : '#f56c6c'">
              <component :is="eligibilityResult.is_eligible ? 'CircleCheck' : 'CircleClose'" />
            </el-icon>
            <span class="status-text">
              {{ eligibilityResult.is_eligible ? '符合申请条件' : '暂不符合申请条件' }}
            </span>
          </div>
          
          <div v-if="eligibilityResult.reasons.length > 0" class="eligibility-reasons">
            <h5>原因说明：</h5>
            <ul>
              <li v-for="reason in eligibilityResult.reasons" :key="reason">{{ reason }}</li>
            </ul>
          </div>
          
          <div class="eligibility-info">
            <p>剩余联系次数：{{ eligibilityResult.remaining_contacts }}/{{ eligibilityResult.max_contact_count }}</p>
          </div>
        </div>
      </div>
      
      <div class="detail-checklist">
        <h4>检查清单</h4>
        <el-checkbox-group v-model="detailChecklist">
          <el-checkbox label="理解任务要求">理解任务要求</el-checkbox>
          <el-checkbox label="确认时间安排">确认时间安排</el-checkbox>
          <el-checkbox label="评估自身能力">评估自身能力</el-checkbox>
          <el-checkbox label="了解价格标准">了解价格标准</el-checkbox>
          <el-checkbox label="确认地点便利性">确认地点便利性</el-checkbox>
        </el-checkbox-group>
      </div>

      <div class="action-buttons">
        <el-button 
          type="primary" 
          @click="proceedToApply" 
          :disabled="detailChecklist.length < 3 || !eligibilityResult?.is_eligible"
        >
          继续申请
        </el-button>
        <el-button 
          type="success" 
          @click="quickApply" 
          :disabled="detailChecklist.length < 3 || !eligibilityResult?.is_eligible"
        >
          快速申请
        </el-button>
        <el-button @click="goBackToBrowse">返回浏览</el-button>
      </div>
    </div>

    <!-- 无任务选择状态 -->
    <div v-else class="no-task-selected">
      <el-empty description="请先选择一个任务查看详情">
        <el-button type="primary" @click="goBackToBrowse">去浏览任务</el-button>
      </el-empty>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue';
import { ElMessage } from 'element-plus';
import { CircleCheck, CircleClose } from '@element-plus/icons-vue';
import { workflowAPI } from '@/api/workflow';
import { useUserStore } from '@/store/modules/user';

const props = defineProps({
  selectedTask: {
    type: Object,
    default: () => ({})
  }
});

const emit = defineEmits([
  'proceed-to-apply',
  'quick-apply',
  'go-back-to-browse'
]);

const userStore = useUserStore();
const detailChecklist = ref([]);
const loading = ref(false);
const eligibilityResult = ref(null);

// 监听选中的任务变化
watch(() => props.selectedTask, async (newTask) => {
  if (newTask && newTask.id) {
    await loadTaskDetail(newTask.id);
    await checkEligibility(newTask.id);
  }
}, { immediate: true });

// 加载任务详情
const loadTaskDetail = async (taskId) => {
  try {
    loading.value = true;
    // 这里可以调用API获取更详细的任务信息
    // const response = await workflowAPI.getTaskDetail(taskId);
    // 目前使用props中的数据
  } catch (error) {
    console.error('加载任务详情失败:', error);
    ElMessage.error('加载任务详情失败');
  } finally {
    loading.value = false;
  }
};

// 检查申请资格
const checkEligibility = async (taskId) => {
  try {
    const response = await workflowAPI.checkEligibility(taskId);
    eligibilityResult.value = response;
  } catch (error) {
    console.error('检查申请资格失败:', error);
    ElMessage.error('检查申请资格失败');
    eligibilityResult.value = null;
  }
};

const proceedToApply = () => {
  if (detailChecklist.value.length >= 3) {
    if (eligibilityResult.value?.is_eligible) {
      emit('proceed-to-apply');
    } else {
      ElMessage.warning('您暂不符合申请条件，请查看资格说明');
    }
  } else {
    ElMessage.warning('请至少完成3项检查项');
  }
};

const quickApply = () => {
  if (detailChecklist.value.length >= 3) {
    if (eligibilityResult.value?.is_eligible) {
      emit('quick-apply');
    } else {
      ElMessage.warning('您暂不符合申请条件，请查看资格说明');
    }
  } else {
    ElMessage.warning('请至少完成3项检查项');
  }
};

const goBackToBrowse = () => {
  emit('go-back-to-browse');
};

const formatSchedule = (schedule) => {
  if (!schedule) return '灵活安排';
  return `${schedule.start_date} 至 ${schedule.end_date}，${schedule.duration}分钟/次，${schedule.frequency}`;
};

const formatDate = (date) => {
  if (!date) return '';
  const d = new Date(date);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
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

.loading-container {
  padding: 40px;
  text-align: center;
}

.detail-section {
  display: grid;
  gap: 30px;
}

.task-preview {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
  border: 1px solid #e9ecef;
}

.task-preview h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 15px;
}

.task-card {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
  border: 1px solid #e9ecef;
}

.task-header {
  margin-bottom: 20px;
}

.task-header h5 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 15px;
}

.task-meta {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.task-body {
  color: #666;
}

.task-description {
  line-height: 1.6;
  margin-bottom: 20px;
}

.task-info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 15px;
}

.info-item {
  display: flex;
  justify-content: space-between;
}

.info-item .label {
  font-weight: 500;
  color: #333;
}

.info-item .value {
  color: #666;
}

.eligibility-section {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.eligibility-section h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 15px;
}

.eligibility-card {
  padding: 20px;
  border-radius: 8px;
  border: 2px solid;
}

.eligibility-card.eligible {
  background-color: #f0f9ff;
  border-color: #67c23a;
}

.eligibility-card.not-eligible {
  background-color: #fef0f0;
  border-color: #f56c6c;
}

.eligibility-status {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 15px;
}

.status-text {
  font-size: 16px;
  font-weight: bold;
}

.eligibility-card.eligible .status-text {
  color: #67c23a;
}

.eligibility-card.not-eligible .status-text {
  color: #f56c6c;
}

.eligibility-reasons {
  margin-bottom: 15px;
}

.eligibility-reasons h5 {
  font-size: 14px;
  font-weight: bold;
  color: #333;
  margin-bottom: 8px;
}

.eligibility-reasons ul {
  margin: 0;
  padding-left: 20px;
}

.eligibility-reasons li {
  color: #666;
  margin-bottom: 5px;
}

.eligibility-info {
  font-size: 14px;
  color: #666;
}

.detail-checklist {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.detail-checklist h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 15px;
}

.action-buttons {
  display: flex;
  gap: 15px;
  justify-content: center;
  margin-top: 30px;
}

.no-task-selected {
  text-align: center;
  padding: 60px 20px;
}

@media (max-width: 768px) {
  .task-info-grid {
    grid-template-columns: 1fr;
  }
  
  .action-buttons {
    flex-direction: column;
    align-items: center;
  }
}
</style>
