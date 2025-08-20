<template>
  <div class="time-range-picker">
    <el-row :gutter="16" align="middle">
      <el-col :span="8">
        <el-select
          v-model="selectedPreset"
          placeholder="选择时间预设"
          @change="handlePresetChange"
          style="width: 100%"
        >
          <el-option
            v-for="preset in timePresets"
            :key="preset.label"
            :label="preset.label"
            :value="preset.label"
          />
        </el-select>
      </el-col>
      
      <el-col :span="6">
        <el-date-picker
          v-model="startDate"
          type="datetime"
          placeholder="开始时间"
          format="YYYY-MM-DD HH:mm:ss"
          value-format="x"
          @change="handleStartDateChange"
          style="width: 100%"
        />
      </el-col>
      
      <el-col :span="6">
        <el-date-picker
          v-model="endDate"
          type="datetime"
          placeholder="结束时间"
          format="YYYY-MM-DD HH:mm:ss"
          value-format="x"
          @change="handleEndDateChange"
          style="width: 100%"
        />
      </el-col>
      
      <el-col :span="4">
        <el-button type="primary" @click="handleApply" :loading="loading">
          应用
        </el-button>
      </el-col>
    </el-row>
    
    <div class="quick-actions" v-if="showQuickActions">
      <el-button-group size="small">
        <el-button @click="setQuickTime('1h')">1小时</el-button>
        <el-button @click="setQuickTime('6h')">6小时</el-button>
        <el-button @click="setQuickTime('24h')">24小时</el-button>
        <el-button @click="setQuickTime('7d')">7天</el-button>
        <el-button @click="setQuickTime('30d')">30天</el-button>
      </el-button-group>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue';
import { getTimePresets, milliToMicro } from '@/utils/time';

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

const timePresets = getTimePresets();
const selectedPreset = ref('');
const startDate = ref<number>(0);
const endDate = ref<number>(0);

// 初始化时间
onMounted(() => {
  if (props.startTime && props.endTime) {
    startDate.value = props.startTime;
    endDate.value = props.endTime;
    updateSelectedPreset();
  } else {
    // 默认选择最近24小时
    setQuickTime('24h');
  }
});

// 监听props变化
watch(() => [props.startTime, props.endTime], ([start, end]) => {
  if (start && end) {
    startDate.value = start;
    endDate.value = end;
    updateSelectedPreset();
  }
});

// 更新选中的预设
const updateSelectedPreset = () => {
  const start = startDate.value;
  const end = endDate.value;
  
  const preset = timePresets.find(p => {
    const [presetStart, presetEnd] = p.value;
    return Math.abs(start - presetStart) < 60000 && Math.abs(end - presetEnd) < 60000;
  });
  
  selectedPreset.value = preset ? preset.label : '';
};

// 处理预设变化
const handlePresetChange = (preset: string) => {
  const found = timePresets.find(p => p.label === preset);
  if (found) {
    const [start, end] = found.value;
    startDate.value = start;
    endDate.value = end;
    emit('change', start, end);
  }
};

// 处理开始时间变化
const handleStartDateChange = (date: number) => {
  if (date && endDate.value && date < endDate.value) {
    emit('change', date, endDate.value);
  }
  selectedPreset.value = '';
};

// 处理结束时间变化
const handleEndDateChange = (date: number) => {
  if (date && startDate.value && startDate.value < date) {
    emit('change',startDate.value, date);
  }
  selectedPreset.value = '';
};

// 设置快速时间
const setQuickTime = (type: string) => {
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
  selectedPreset.value = '';
  
  emit('change', start, now);
};

// 应用时间范围
const handleApply = () => {
  if (startDate.value && endDate.value && startDate.value < endDate.value) {
    const startMicro = milliToMicro(startDate.value);
    const endMicro = milliToMicro(endDate.value);
    emit('apply', startMicro, endMicro);
  }
};
</script>

<style lang="scss" scoped>
.time-range-picker {
  .quick-actions {
    margin-top: 12px;
    text-align: center;
    
    .el-button-group {
      .el-button {
        font-size: 12px;
        padding: 4px 8px;
      }
    }
  }
}

// 响应式设计
@media (max-width: 768px) {
  .time-range-picker {
    .el-row {
      .el-col {
        margin-bottom: 8px;
      }
    }
    
    .quick-actions {
      .el-button-group {
        display: flex;
        flex-wrap: wrap;
        justify-content: center;
        
        .el-button {
          margin: 2px;
        }
      }
    }
  }
}
</style>
