<template>
  <div class="time-range-picker">
    <!-- 快速时间选择 -->
    <div class="quick-time-section">
      <el-radio-group v-model="selectedQuickTime" @change="handleQuickTimeChange" size="large">
        <el-radio-button label="1h">最近1小时</el-radio-button>
        <el-radio-button label="6h">最近6小时</el-radio-button>
        <el-radio-button label="24h">最近24小时</el-radio-button>
        <el-radio-button label="7d">最近7天</el-radio-button>
        <el-radio-button label="30d">最近30天</el-radio-button>
        <el-radio-button label="custom">自定义</el-radio-button>
      </el-radio-group>
    </div>

    <!-- 自定义时间选择 -->
    <div class="custom-time-section" v-if="selectedQuickTime === 'custom'">
      <el-row :gutter="16" align="middle">
        <el-col :span="10">
          <el-date-picker
            v-model="startDate"
            type="datetime"
            placeholder="开始时间"
            format="YYYY-MM-DD HH:mm:ss"
            value-format="x"
            @change="handleStartDateChange"
            style="width: 100%"
            :disabled-date="disabledStartDate"
            :disabled-hours="disabledStartHours"
            :disabled-minutes="disabledStartMinutes"
          />
        </el-col>
        
        <el-col :span="10">
          <el-date-picker
            v-model="endDate"
            type="datetime"
            placeholder="结束时间"
            format="YYYY-MM-DD HH:mm:ss"
            value-format="x"
            @change="handleEndDateChange"
            style="width: 100%"
            :disabled-date="disabledEndDate"
            :disabled-hours="disabledEndHours"
            :disabled-minutes="disabledEndMinutes"
          />
        </el-col>
        
        <el-col :span="4">
          <el-button type="primary" @click="handleApply" :loading="loading" :disabled="!isValidTimeRange">
            应用
          </el-button>
        </el-col>
      </el-row>
    </div>

    <!-- 时间范围显示 -->
    <div class="time-display" v-if="startDate && endDate">
      <el-tag type="info" size="large">
        <el-icon><Clock /></el-icon>
        时间范围: {{ formatDisplayTime(startDate) }} 至 {{ formatDisplayTime(endDate) }}
        <span class="duration">({{ formatDuration(endDate - startDate) }})</span>
      </el-tag>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue';
import { Clock } from '@element-plus/icons-vue';
import { milliToMicro } from '@/utils/time';

interface Props {
  startTime?: number;
  endTime?: number;
  loading?: boolean;
  showQuickActions?: boolean;
}

interface Emits {
  (e: 'change', startTime: number, endTime: number): void;
  (e: 'apply', startTime: number, endTime: number): void;
}

const props = withDefaults(defineProps<Props>(), {
  startTime: 0,
  endTime: 0,
  loading: false,
  showQuickActions: true
});

const emit = defineEmits<Emits>();

const selectedQuickTime = ref('24h');
const startDate = ref<number>(0);
const endDate = ref<number>(0);

// 计算属性
const isValidTimeRange = computed(() => {
  return startDate.value && endDate.value && startDate.value < endDate.value;
});

// 时间验证函数
const disabledStartDate = (time: Date) => {
  if (!endDate.value) return false;
  return time.getTime() >= endDate.value;
};

const disabledEndDate = (time: Date) => {
  if (!startDate.value) return false;
  return time.getTime() <= startDate.value;
};

const disabledStartHours = () => {
  if (!endDate.value) return [];
  const endHour = new Date(endDate.value).getHours();
  return Array.from({ length: 24 }, (_, i) => i).filter(h => h >= endHour);
};

const disabledEndHours = () => {
  if (!startDate.value) return [];
  const startHour = new Date(startDate.value).getHours();
  return Array.from({ length: 24 }, (_, i) => i).filter(h => h <= startHour);
};

const disabledStartMinutes = () => {
  if (!endDate.value) return [];
  const endMinute = new Date(endDate.value).getMinutes();
  return Array.from({ length: 60 }, (_, i) => i).filter(m => m >= endMinute);
};

const disabledEndMinutes = () => {
  if (!startDate.value) return [];
  const startMinute = new Date(startDate.value).getMinutes();
  return Array.from({ length: 60 }, (_, i) => i).filter(m => m <= startMinute);
};

// 格式化显示时间
const formatDisplayTime = (timestamp: number) => {
  const date = new Date(timestamp);
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  });
};

// 格式化持续时间
const formatDuration = (duration: number) => {
  const hours = Math.floor(duration / (1000 * 60 * 60));
  const minutes = Math.floor((duration % (1000 * 60 * 60)) / (1000 * 60));
  
  if (hours > 0) {
    return `${hours}小时${minutes}分钟`;
  }
  return `${minutes}分钟`;
};

// 处理快速时间选择
const handleQuickTimeChange = (type: string | number | boolean | undefined) => {
  if (typeof type !== 'string' || type === 'custom') {
    // 切换到自定义模式，保持当前时间范围
    return;
  }
  
  const now = Date.now();
  let start: number;
  
  switch (type) {
    case '1h':
      start = now - 60 * 60 * 1000;
      break;
    case '6h':
      start = now - 6 * 60 * 60 * 1000;
      break;
    case '24h':
      start = now - 24 * 60 * 60 * 1000;
      break;
    case '7d':
      start = now - 7 * 24 * 60 * 60 * 1000;
      break;
    case '30d':
      start = now - 30 * 24 * 60 * 60 * 1000;
      break;
    default:
      start = now - 24 * 60 * 60 * 1000;
  }
  
  startDate.value = start;
  endDate.value = now;
  
  // 触发 change 事件
  emit('change', start, now);
};

// 处理开始时间变化
const handleStartDateChange = (date: number) => {
  if (date && endDate.value && date < endDate.value) {
    emit('change', date, endDate.value);
  }
  selectedQuickTime.value = 'custom';
};

// 处理结束时间变化
const handleEndDateChange = (date: number) => {
  if (date && startDate.value && startDate.value < date) {
    emit('change', startDate.value, date);
  }
  selectedQuickTime.value = 'custom';
};

// 应用时间范围
const handleApply = () => {
  if (isValidTimeRange.value) {
    const startMicro = milliToMicro(startDate.value);
    const endMicro = milliToMicro(endDate.value);
    emit('apply', startMicro, endMicro);
  }
};

// 初始化时间
onMounted(() => {
  console.log('TimeRangePicker 初始化, props:', { startTime: props.startTime, endTime: props.endTime });
  
  if (props.startTime && props.endTime) {
    console.log('使用传入的时间值');
    startDate.value = props.startTime;
    endDate.value = props.endTime;
    
    // 判断是否匹配预设时间
    const now = Date.now();
    const diff = now - props.startTime;
    
    if (Math.abs(diff - 60 * 60 * 1000) < 60000) {
      selectedQuickTime.value = '1h';
    } else if (Math.abs(diff - 6 * 60 * 60 * 1000) < 60000) {
      selectedQuickTime.value = '6h';
    } else if (Math.abs(diff - 24 * 60 * 60 * 1000) < 60000) {
      selectedQuickTime.value = '24h';
    } else if (Math.abs(diff - 7 * 24 * 60 * 60 * 1000) < 60000) {
      selectedQuickTime.value = '7d';
    } else if (Math.abs(diff - 30 * 24 * 60 * 60 * 1000) < 60000) {
      selectedQuickTime.value = '30d';
    } else {
      selectedQuickTime.value = 'custom';
    }
  } else {
    console.log('使用默认时间值');
    // 默认选择最近24小时
    handleQuickTimeChange('24h');
  }
  
  console.log('初始化后的时间值:', { startDate: startDate.value, endDate: endDate.value });
});

// 监听props变化
watch(() => [props.startTime, props.endTime], ([start, end]) => {
  if (start && end) {
    startDate.value = start;
    endDate.value = end;
    
    // 更新选中的快速时间
    const diff = end - start;
    if (Math.abs(diff - 60 * 60 * 1000) < 60000) {
      selectedQuickTime.value = '1h';
    } else if (Math.abs(diff - 6 * 60 * 60 * 1000) < 60000) {
      selectedQuickTime.value = '6h';
    } else if (Math.abs(diff - 24 * 60 * 60 * 1000) < 60000) {
      selectedQuickTime.value = '24h';
    } else if (Math.abs(diff - 7 * 24 * 60 * 60 * 1000) < 60000) {
      selectedQuickTime.value = '7d';
    } else if (Math.abs(diff - 30 * 24 * 60 * 60 * 1000) < 60000) {
      selectedQuickTime.value = '30d';
    } else {
      selectedQuickTime.value = 'custom';
    }
  }
});
</script>

<style lang="scss" scoped>
.time-range-picker {
  .quick-time-section {
    margin-bottom: 16px;
    text-align: center;
    
    .el-radio-group {
      .el-radio-button {
        margin: 0 4px;
        
        &:first-child {
          margin-left: 0;
        }
        
        &:last-child {
          margin-right: 0;
        }
      }
    }
  }

  .custom-time-section {
    margin-bottom: 16px;
    padding: 16px;
    background-color: #f8f9fa;
    border-radius: 8px;
    border: 1px solid #e9ecef;
    
    .el-row {
      align-items: center;
    }
    
    .el-date-picker {
      width: 100%;
    }
    
    .el-button {
      width: 100%;
      height: 40px;
    }
  }

  .time-display {
    text-align: center;
    margin-top: 16px;
    
    .el-tag {
      padding: 8px 16px;
      font-size: 14px;
      
      .el-icon {
        margin-right: 8px;
      }
      
      .duration {
        margin-left: 8px;
        color: #909399;
        font-size: 12px;
      }
    }
  }
}

// 响应式设计
@media (max-width: 768px) {
  .time-range-picker {
    .quick-time-section {
      .el-radio-group {
        .el-radio-button {
          margin: 2px;
          font-size: 12px;
        }
      }
    }
    
    .custom-time-section {
      .el-row {
        .el-col {
          margin-bottom: 12px;
          
          &:last-child {
            margin-bottom: 0;
          }
        }
      }
    }
  }
}

// 深色主题
.dark {
  .time-range-picker {
    .custom-time-section {
      background-color: #2b2b2b;
      border-color: #404040;
    }
    
    .time-display {
      .el-tag {
        .duration {
          color: #a6a6a6;
        }
      }
    }
  }
}
</style>
