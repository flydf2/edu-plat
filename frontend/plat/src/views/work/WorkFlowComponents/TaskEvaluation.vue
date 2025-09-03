<template>
  <div class="task-evaluation">
    <div class="content-header">
      <h3>⭐ 任务完成</h3>
      <p>任务完成后的总结和反馈</p>
    </div>
    
    <div v-if="loading" class="loading-state">
      <el-skeleton :rows="6" animated />
    </div>
    
    <div v-else class="evaluation-section">
      <!-- 任务完成状态 -->
      <CompletionStatus 
        :status="completionStatus"
        :total_classes="totalClasses"
        :total_earnings="totalEarnings"
      />
      
      <!-- 工作安排总结 -->
      <WorkScheduleSummary 
        :work-schedules="workSchedules"
        :total-hours="totalHours"
      />
      
      <!-- 成就总结 -->
      <AchievementSummary :achievements="achievements" />
    </div>
    
    <!-- 操作结果提示 -->
    <el-dialog
      v-model="showResultDialog"
      :title="resultDialogTitle"
      width="400px"
      center
    >
      <div class="result-content">
        <el-icon :class="resultIconClass" size="48" />
        <p>{{ resultMessage }}</p>
      </div>
      <template #footer>
        <el-button @click="showResultDialog = false">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue';
import CompletionStatus from './components/CompletionStatus.vue';
import WorkScheduleSummary from './components/WorkScheduleSummary.vue';
import AchievementSummary from './components/AchievementSummary.vue';

interface CompletionStatusData {
  status: string;
  completed_at: Date;
  total_classes: number;
  total_earnings: number;
}

interface WorkSchedule {
  id: number;
  task_id: number;
  application_id: number;
  date: string;
  start_time: string;
  end_time: string;
  duration: number;
  status: 'scheduled' | 'in_progress' | 'completed' | 'cancelled';
  notes?: string;
}

interface Achievement {
  icon: string;
  title: string;
  description: string;
}

interface Props {
  taskId: number;
  completionStatus?: CompletionStatusData;
  achievements?: Achievement[];
}

const props = withDefaults(defineProps<Props>(), {
  completionStatus: () => ({
    status: '已完成',
    completed_at: new Date(),
    total_classes: 0,
    total_earnings: 0
  }),
  achievements: () => []
});

// 响应式数据
const loading = ref(false);
const totalClasses = ref(0);
const totalEarnings = ref(0);
const totalHours = ref(0);
const workSchedules = ref<WorkSchedule[]>([]);
const achievements = ref<Achievement[]>([]);

// 结果对话框
const showResultDialog = ref(false);
const resultDialogTitle = ref('');
const resultMessage = ref('');
const resultIconClass = ref('');

// 计算属性
const completionStatus = computed(() => {
  return props.completionStatus;
});

// 方法 - 暂时使用模拟数据，因为原API已删除
const fetchTaskData = async () => {
  if (!props.taskId) return;
  
  try {
    loading.value = true;
    
    // 模拟工作安排数据
    workSchedules.value = [
      {
        id: 1,
        task_id: props.taskId,
        application_id: 1,
        date: '2024-01-15',
        start_time: '14:00',
        end_time: '15:30',
        duration: 90,
        status: 'completed',
        notes: '高中数学辅导'
      },
      {
        id: 2,
        task_id: props.taskId,
        application_id: 1,
        date: '2024-01-17',
        start_time: '14:00',
        end_time: '15:30',
        duration: 90,
        status: 'completed',
        notes: '高中数学辅导'
      },
      {
        id: 3,
        task_id: props.taskId,
        application_id: 1,
        date: '2024-01-19',
        start_time: '14:00',
        end_time: '15:30',
        duration: 90,
        status: 'completed',
        notes: '高中数学辅导'
      }
    ];
    
    // 计算总工时
    totalHours.value = workSchedules.value.reduce((total, schedule) => {
      return total + schedule.duration;
    }, 0);
    
    // 更新完成状态（模拟数据）
    totalClasses.value = workSchedules.value.filter(
      schedule => schedule.status === 'completed'
    ).length;
    totalEarnings.value = totalClasses.value * 200; // 假设每节课200元
    
    // 更新成就
    achievements.value = [
      { icon: '🎯', title: '任务完成', description: '成功完成教学任务' },
      { icon: '💰', title: '收益获得', description: `获得报酬 ¥${totalEarnings.value}` },
      { icon: '📈', title: '经验积累', description: '积累教学经验' },
      { icon: '⏱️', title: '工时统计', description: `总计 ${totalHours.value} 小时` }
    ];
    
  } catch (error) {
    console.error('获取任务数据失败:', error);
    // 使用默认数据
    achievements.value = [
      { icon: '🎯', title: '任务完成', description: '成功完成教学任务' },
      { icon: '💰', title: '收益获得', description: '获得相应报酬' },
      { icon: '📈', title: '经验积累', description: '积累教学经验' }
    ];
  } finally {
    loading.value = false;
  }
};

const showResult = (type: 'success' | 'error', title: string, message: string) => {
  resultDialogTitle.value = title;
  resultMessage.value = message;
  resultIconClass.value = type === 'success' ? 'el-icon-success' : 'el-icon-error';
  showResultDialog.value = true;
};

// 生命周期
onMounted(() => {
  fetchTaskData();
});
</script>

<style scoped>
.task-evaluation {
  padding: 20px;
}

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

.loading-state {
  padding: 40px;
}

.evaluation-section {
  display: grid;
  gap: 30px;
}

.result-content {
  text-align: center;
  padding: 20px 0;
}

.result-content .el-icon {
  margin-bottom: 15px;
}

.result-content .el-icon-success {
  color: #67c23a;
}

.result-content .el-icon-error {
  color: #f56c6c;
}

.result-content p {
  margin: 0;
  font-size: 16px;
  color: #333;
}

@media (max-width: 768px) {
  .task-evaluation {
    padding: 15px;
  }
  
  .content-header h3 {
    font-size: 20px;
  }
  
  .content-header p {
    font-size: 14px;
  }
  
  .evaluation-section {
    gap: 20px;
  }
}
</style>
