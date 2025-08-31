<template>
  <div class="time-range-picker">
    <el-popover
      placement="bottom-start"
      :width="400"
      trigger="click"
      v-model:visible="visible"
    >
      <template #reference>
        <el-input
          :value="displayText"
          placeholder="选择时间范围"
          readonly
          :disabled="disabled"
          class="time-input"
        >
          <template #prefix>
            <el-icon><Clock /></el-icon>
          </template>
          <template #suffix>
            <el-icon><ArrowDown /></el-icon>
          </template>
        </el-input>
      </template>
      
      <div class="time-picker-content">
        <!-- 预设时间范围 -->
        <div class="preset-section">
          <h4>预设时间范围</h4>
          <div class="preset-buttons">
            <el-button
              v-for="preset in timePresets"
              :key="preset.label"
              size="small"
              :type="isPresetActive(preset) ? 'primary' : 'default'"
              @click="selectPreset(preset)"
            >
              {{ preset.label }}
            </el-button>
          </div>
        </div>
        
        <!-- 自定义时间范围 -->
        <div class="custom-section">
          <h4>自定义时间范围</h4>
          <div class="datetime-inputs">
            <el-date-picker
              v-model="customStartTime"
              type="datetime"
              placeholder="开始时间"
              format="YYYY-MM-DD HH:mm:ss"
              value-format="x"
              :disabled-date="disabledStartDate"
              style="width: 100%"
            />
            <div class="separator">至</div>
            <el-date-picker
              v-model="customEndTime"
              type="datetime"
              placeholder="结束时间"
              format="YYYY-MM-DD HH:mm:ss"
              value-format="x"
              :disabled-date="disabledEndDate"
              style="width: 100%"
            />
          </div>
        </div>
        
        <!-- 操作按钮 -->
        <div class="actions">
          <el-button @click="handleCancel">取消</el-button>
          <el-button type="primary" @click="handleApply" :disabled="!isValidCustomTime">
            应用
          </el-button>
        </div>
      </div>
    </el-popover>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import { Clock, ArrowDown } from '@element-plus/icons-vue';

// Props
interface Props {
  startTime?: number;
  endTime?: number;
  disabled?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  startTime: 0,
  endTime: 0,
  disabled: false
});

// Emits
const emit = defineEmits<{
  change: [startTime: number, endTime: number];
  apply: [startTime: number, endTime: number];
}>();

// 响应式数据
const visible = ref(false);
const customStartTime = ref<number>(0);
const customEndTime = ref<number>(0);

// 预设时间范围接口定义
export interface TimePreset {
  label: string;
  value: [number, number];
}

// 预设时间范围
const timePresets: TimePreset[] = [
  { label: '最近1小时', value: [Date.now() - 60 * 60 * 1000, Date.now()] },
  { label: '最近6小时', value: [Date.now() - 6 * 60 * 60 * 1000, Date.now()] },
  { label: '最近24小时', value: [Date.now() - 24 * 60 * 60 * 1000, Date.now()] },
  { label: '最近7天', value: [Date.now() - 7 * 24 * 60 * 60 * 1000, Date.now()] },
  { label: '最近30天', value: [Date.now() - 30 * 24 * 60 * 60 * 1000, Date.now()] },
  { label: '今天', value: [getStartOfDay(), getEndOfDay()] },
  { label: '昨天', value: [getStartOfDay(-1), getEndOfDay(-1)] },
  { label: '本周', value: [getStartOfWeek(), getEndOfWeek()] },
  { label: '本月', value: [getStartOfMonth(), getEndOfMonth()] }
];

// 计算属性
const displayText = computed(() => {
  if (!props.startTime || !props.endTime) {
    return '选择时间范围';
  }
  
  const start = new Date(props.startTime);
  const end = new Date(props.endTime);
  
  // 检查是否为预设时间
  const preset = timePresets.find(p => 
    Math.abs(p.value[0] - props.startTime) < 1000 && 
    Math.abs(p.value[1] - props.endTime) < 1000
  );
  
  if (preset) {
    return preset.label;
  }
  
  // 自定义时间范围
  const startStr = start.toLocaleDateString('zh-CN') + ' ' + start.toLocaleTimeString('zh-CN', { hour12: false });
  const endStr = end.toLocaleDateString('zh-CN') + ' ' + end.toLocaleTimeString('zh-CN', { hour12: false });
  
  return `${startStr} - ${endStr}`;
});

const isValidCustomTime = computed(() => {
  return customStartTime.value > 0 && 
         customEndTime.value > 0 && 
         customStartTime.value < customEndTime.value;
});

// 方法
const selectPreset = (preset: { label: string; value: [number, number] }) => {
  const [start, end] = preset.value;
  emit('change', start, end);
  emit('apply', start, end);
  visible.value = false;
};

const handleApply = () => {
  if (isValidCustomTime.value) {
    emit('change', customStartTime.value, customEndTime.value);
    emit('apply', customStartTime.value, customEndTime.value);
    visible.value = false;
  }
};

const handleCancel = () => {
  visible.value = false;
};

const isPresetActive = (preset: { label: string; value: [number, number] }) => {
  const [start, end] = preset.value;
  return Math.abs(start - props.startTime) < 1000 && Math.abs(end - props.endTime) < 1000;
};

const disabledStartDate = (time: Date) => {
  return time.getTime() > (customEndTime.value || Date.now());
};

const disabledEndDate = (time: Date) => {
  return time.getTime() < (customStartTime.value || 0);
};

// 工具函数
function getStartOfDay(offset = 0): number {
  const date = new Date();
  date.setDate(date.getDate() + offset);
  date.setHours(0, 0, 0, 0);
  return date.getTime();
}

function getEndOfDay(offset = 0): number {
  const date = new Date();
  date.setDate(date.getDate() + offset);
  date.setHours(23, 59, 59, 999);
  return date.getTime();
}

function getStartOfWeek(): number {
  const date = new Date();
  const day = date.getDay();
  const diff = date.getDate() - day + (day === 0 ? -6 : 1);
  date.setDate(diff);
  date.setHours(0, 0, 0, 0);
  return date.getTime();
}

function getEndOfWeek(): number {
  const date = new Date();
  const day = date.getDay();
  const diff = date.getDate() - day + (day === 0 ? 0 : 7);
  date.setDate(diff);
  date.setHours(23, 59, 59, 999);
  return date.getTime();
}

function getStartOfMonth(): number {
  const date = new Date();
  date.setDate(1);
  date.setHours(0, 0, 0, 0);
  return date.getTime();
}

function getEndOfMonth(): number {
  const date = new Date();
  date.setMonth(date.getMonth() + 1);
  date.setDate(0);
  date.setHours(23, 59, 59, 999);
  return date.getTime();
}

// 监听props变化
watch(() => [props.startTime, props.endTime], ([start, end]) => {
  if (start && end) {
    customStartTime.value = start;
    customEndTime.value = end;
  }
}, { immediate: true });
</script>

<style scoped>
.time-range-picker {
  width: 100%;
}

.time-input {
  cursor: pointer;
}

.time-input:hover {
  border-color: #409EFF;
}

.time-picker-content {
  padding: 16px;
}

.preset-section,
.custom-section {
  margin-bottom: 20px;
}

.preset-section h4,
.custom-section h4 {
  margin: 0 0 12px 0;
  font-size: 14px;
  color: #606266;
}

.preset-buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.datetime-inputs {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.separator {
  text-align: center;
  color: #909399;
  font-size: 14px;
}

.actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid #EBEEF5;
}
</style>
