<template>
  <div class="process-overview">
    <div class="process-header">
      <h3>任务流程进度</h3>
      <p>当前进度：{{ currentStepTitle }}</p>
    </div>
    
    <el-steps 
      :active="activeStepIndex" 
      finish-status="success" 
      align-center 
      size="large"
    >
      <el-step 
        v-for="(step, index) in displaySteps" 
        :key="step.id"
        :title="step.title" 
        :description="step.description"
        :icon="step.icon"
        :status="step.status"
      />
    </el-steps>
    
    <!-- 流程统计信息 -->
    <div v-if="showStats && workStats" class="process-stats">
      <div class="stat-card">
        <div class="stat-icon">📊</div>
        <div class="stat-content">
          <div class="stat-value">{{ workStats.in_progress_tasks }}</div>
          <div class="stat-label">进行中任务</div>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon">💰</div>
        <div class="stat-content">
          <div class="stat-value">¥{{ formatNumber(workStats.total_earnings) }}</div>
          <div class="stat-label">总收益</div>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon">⏱️</div>
        <div class="stat-content">
          <div class="stat-value">{{ workStats.total_hours }}h</div>
          <div class="stat-label">总工时</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue';

// 定义工作流程状态枚举，因为原workflow.ts已删除
enum WorkflowStatus {
  BROWSE = 'browse',           // 浏览任务
  APPLY = 'apply',             // 申请任务
  WAITING = 'waiting',         // 等待回复
  CONFIRM = 'confirm',         // 确认合作
  WORKING = 'working',         // 开始工作
  COMPLETED = 'completed'      // 完成任务
}

interface Props {
  activeStep: WorkflowStatus;
  showStats?: boolean;
  taskId?: number;
}

const props = withDefaults(defineProps<Props>(), {
  showStats: false
});

// 默认流程步骤
const defaultSteps = [
  { id: WorkflowStatus.BROWSE, title: '浏览任务', description: '发现机会', icon: 'View', status: 'pending' },
  { id: WorkflowStatus.APPLY, title: '申请任务', description: '表达意向', icon: 'Edit', status: 'pending' },
  { id: WorkflowStatus.WAITING, title: '等待回复', description: '耐心等待', icon: 'Clock', status: 'pending' },
  { id: WorkflowStatus.CONFIRM, title: '确认合作', description: '达成协议', icon: 'Check', status: 'pending' },
  { id: WorkflowStatus.WORKING, title: '开始工作', description: '提供服务', icon: 'Play', status: 'pending' },
  { id: WorkflowStatus.COMPLETED, title: '完成任务', description: '收获反馈', icon: 'Star', status: 'pending' }
];

// 响应式数据
const workStats = ref<{
  total_tasks: number;
  completed_tasks: number;
  in_progress_tasks: number;
  total_hours: number;
  total_earnings: number;
  success_rate: number;
} | null>(null);
const loading = ref(false);

// 计算属性
const displaySteps = computed(() => {
  return defaultSteps;
});

const currentStepTitle = computed(() => {
  const step = displaySteps.value.find(s => s.id === props.activeStep);
  return step ? step.title : '未知步骤';
});

const activeStepIndex = computed(() => {
  return displaySteps.value.findIndex(s => s.id === props.activeStep);
});

// 方法 - 暂时使用模拟数据，因为原API已删除
const fetchWorkStats = async () => {
  if (!props.showStats) return;
  
  try {
    // 模拟工作统计数据
    workStats.value = {
      total_tasks: 15,
      completed_tasks: 8,
      in_progress_tasks: 4,
      total_hours: 120,
      total_earnings: 3600,
      success_rate: 85
    };
  } catch (error) {
    console.error('获取工作统计失败:', error);
  }
};

const formatNumber = (num: number): string => {
  if (num >= 10000) {
    return (num / 10000).toFixed(1) + '万';
  }
  return num.toLocaleString();
};

// 生命周期
onMounted(async () => {
  await fetchWorkStats();
});
</script>

<style scoped>
.process-overview {
  background-color: #f8f9fa;
  padding: 30px;
  border-radius: 12px;
  margin-bottom: 30px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
}

.process-header {
  text-align: center;
  margin-bottom: 25px;
}

.process-header h3 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 8px;
}

.process-header p {
  color: #666;
  font-size: 14px;
}

.process-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
  margin-top: 25px;
  padding-top: 25px;
  border-top: 1px solid #e9ecef;
}

.stat-card {
  display: flex;
  align-items: center;
  padding: 15px;
  background-color: white;
  border-radius: 8px;
  border: 1px solid #e9ecef;
}

.stat-icon {
  font-size: 24px;
  margin-right: 15px;
}

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 18px;
  font-weight: bold;
  color: #333;
  margin-bottom: 4px;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

@media (max-width: 768px) {
  .process-overview {
    padding: 20px;
  }
  
  .process-stats {
    grid-template-columns: 1fr;
    gap: 15px;
  }
  
  .stat-card {
    padding: 12px;
  }
}
</style>
