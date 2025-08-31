<template>
  <div class="work-schedule-summary">
    <h4>工作安排总结</h4>
    
    <div class="schedule-overview">
      <div class="overview-item">
        <div class="overview-icon">📅</div>
        <div class="overview-content">
          <div class="overview-value">{{ workSchedules.length }}</div>
          <div class="overview-label">总安排数</div>
        </div>
      </div>
      
      <div class="overview-item">
        <div class="overview-icon">⏱️</div>
        <div class="overview-content">
          <div class="overview-value">{{ totalHours }}h</div>
          <div class="overview-label">总工时</div>
        </div>
      </div>
      
      <div class="overview-item">
        <div class="overview-icon">✅</div>
        <div class="overview-content">
          <div class="overview-value">{{ completedCount }}</div>
          <div class="overview-label">已完成</div>
        </div>
      </div>
      
      <div class="overview-item">
        <div class="overview-icon">🔄</div>
        <div class="overview-content">
          <div class="overview-value">{{ inProgressCount }}</div>
          <div class="overview-label">进行中</div>
        </div>
      </div>
    </div>
    
    <div v-if="workSchedules.length > 0" class="schedule-list">
      <h5>详细安排</h5>
      <div class="schedule-items">
        <div 
          v-for="schedule in sortedSchedules" 
          :key="schedule.id"
          class="schedule-item"
          :class="getStatusClass(schedule.status)"
        >
          <div class="schedule-date">
            <div class="date-day">{{ formatDate(schedule.date) }}</div>
            <div class="date-time">{{ schedule.start_time }} - {{ schedule.end_time }}</div>
          </div>
          
          <div class="schedule-info">
            <div class="schedule-duration">{{ schedule.duration }}小时</div>
            <div class="schedule-status">
              <el-tag :type="getStatusType(schedule.status)" size="small">
                {{ getStatusText(schedule.status) }}
              </el-tag>
            </div>
          </div>
          
          <div v-if="schedule.notes" class="schedule-notes">
            {{ schedule.notes }}
          </div>
        </div>
      </div>
    </div>
    
    <div v-else class="empty-schedule">
      <el-empty description="暂无工作安排" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';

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

interface Props {
  workSchedules: WorkSchedule[];
  totalHours: number;
}

defineProps<Props>();

// 计算属性
const completedCount = computed(() => {
  return props.workSchedules.filter(s => s.status === 'completed').length;
});

const inProgressCount = computed(() => {
  return props.workSchedules.filter(s => s.status === 'in_progress').length;
});

const sortedSchedules = computed(() => {
  return [...props.workSchedules].sort((a, b) => {
    return new Date(a.date).getTime() - new Date(b.date).getTime();
  });
});

// 方法
const formatDate = (dateString: string): string => {
  const date = new Date(dateString);
  return date.toLocaleDateString('zh-CN', { 
    month: 'short', 
    day: 'numeric' 
  });
};

const getStatusClass = (status: string): string => {
  switch (status) {
    case 'completed':
      return 'status-completed';
    case 'in_progress':
      return 'status-in-progress';
    case 'cancelled':
      return 'status-cancelled';
    default:
      return 'status-scheduled';
  }
};

const getStatusType = (status: string): string => {
  switch (status) {
    case 'completed':
      return 'success';
    case 'in_progress':
      return 'warning';
    case 'cancelled':
      return 'danger';
    default:
      return 'info';
  }
};

const getStatusText = (status: string): string => {
  switch (status) {
    case 'completed':
      return '已完成';
    case 'in_progress':
      return '进行中';
    case 'cancelled':
      return '已取消';
    default:
      return '已安排';
  }
};
</script>

<style scoped>
.work-schedule-summary {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.work-schedule-summary h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 20px;
}

.schedule-overview {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 20px;
  margin-bottom: 25px;
}

.overview-item {
  display: flex;
  align-items: center;
  padding: 15px;
  background-color: white;
  border-radius: 8px;
  border: 1px solid #e9ecef;
}

.overview-icon {
  font-size: 24px;
  margin-right: 15px;
}

.overview-content {
  flex: 1;
}

.overview-value {
  font-size: 18px;
  font-weight: bold;
  color: #333;
  margin-bottom: 4px;
}

.overview-label {
  font-size: 14px;
  color: #666;
}

.schedule-list h5 {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin-bottom: 15px;
}

.schedule-items {
  display: grid;
  gap: 15px;
}

.schedule-item {
  display: flex;
  align-items: center;
  padding: 15px;
  background-color: white;
  border-radius: 8px;
  border: 1px solid #e9ecef;
  transition: all 0.2s ease;
}

.schedule-item:hover {
  box-shadow: 0 2px 8px rgba(0,0,0,0.1);
}

.schedule-item.status-completed {
  border-left: 4px solid #67c23a;
}

.schedule-item.status-in-progress {
  border-left: 4px solid #e6a23c;
}

.schedule-item.status-cancelled {
  border-left: 4px solid #f56c6c;
}

.schedule-item.status-scheduled {
  border-left: 4px solid #409eff;
}

.schedule-date {
  flex: 1;
  margin-right: 20px;
}

.date-day {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin-bottom: 4px;
}

.date-time {
  font-size: 14px;
  color: #666;
}

.schedule-info {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin-right: 20px;
  min-width: 80px;
}

.schedule-duration {
  font-size: 14px;
  color: #666;
  margin-bottom: 8px;
}

.schedule-notes {
  flex: 1;
  font-size: 14px;
  color: #666;
  font-style: italic;
}

.empty-schedule {
  padding: 40px 20px;
  text-align: center;
}

@media (max-width: 768px) {
  .work-schedule-summary {
    padding: 20px;
  }
  
  .schedule-overview {
    grid-template-columns: repeat(2, 1fr);
    gap: 15px;
  }
  
  .overview-item {
    padding: 12px;
  }
  
  .schedule-item {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .schedule-date,
  .schedule-info {
    margin-right: 0;
    margin-bottom: 10px;
  }
  
  .schedule-info {
    align-items: flex-start;
  }
}
</style>
