<template>
  <div class="timeline-view">
    <!-- 时间轴控制 -->
    <div class="timeline-controls">
      <el-button-group>
        <el-button @click="zoomIn" size="small">
          <el-icon><ZoomIn /></el-icon>
          放大
        </el-button>
        <el-button @click="zoomOut" size="small">
          <el-icon><ZoomOut /></el-icon>
          缩小
        </el-button>
        <el-button @click="resetZoom" size="small">
          <el-icon><FullScreen /></el-icon>
          重置
        </el-button>
      </el-button-group>
      <el-button @click="fitView" size="small">适应视图</el-button>
    </div>
    
    <!-- 时间轴容器 -->
    <div class="timeline-container" ref="timelineContainer">
      <!-- 时间刻度 -->
      <div class="time-scale">
        <div 
          v-for="tick in timeTicks" 
          :key="tick.time"
          class="time-tick"
          :style="{ left: getTimePosition(tick.time) + '%' }"
        >
          <div class="tick-line"></div>
          <div class="tick-label">{{ formatTime(tick.time) }}</div>
        </div>
      </div>
      
      <!-- 服务行 -->
      <div class="service-rows">
        <div 
          v-for="service in serviceRows" 
          :key="service.name"
          class="service-row"
        >
          <!-- 服务标签 -->
          <div class="service-label">
            <el-tag :color="getServiceColor(service.name)" effect="plain">
              {{ service.name }}
            </el-tag>
          </div>
          
          <!-- 服务时间轴 -->
          <div class="service-timeline">
            <div 
              v-for="span in service.spans"
              :key="span.spanId"
              class="span-block"
              :class="{ 
                'error': span.status === 'error',
                'timeout': span.status === 'timeout',
                'running': span.status === 'running'
              }"
              :style="getSpanStyle(span)"
              @click="handleSpanClick(span)"
              :title="getSpanTooltip(span)"
            >
              <div class="span-content">
                <div class="span-name">{{ span.operationName }}</div>
                <div class="span-duration">{{ formatDuration(span.duration) }}</div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 图例 -->
    <div class="timeline-legend">
      <div class="legend-item">
        <div class="legend-color success"></div>
        <span>成功</span>
      </div>
      <div class="legend-item">
        <div class="legend-color error"></div>
        <span>错误</span>
      </div>
      <div class="legend-item">
        <div class="legend-color timeout"></div>
        <span>超时</span>
      </div>
      <div class="legend-item">
        <div class="legend-color running"></div>
        <span>运行中</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, nextTick } from 'vue';
import { ZoomIn, ZoomOut, FullScreen } from '@element-plus/icons-vue';
import type { Span, Trace } from '@/types';

// Props
interface Props {
  spans: Span[];
  trace: Trace | null;
}

const props = defineProps<Props>();

// Emits
const emit = defineEmits<{
  'span-click': [span: Span];
}>();

// 响应式数据
const timelineContainer = ref<HTMLElement>();
const zoomLevel = ref(1);
const timeOffset = ref(0);

// 计算属性
const timeRange = computed(() => {
  if (!props.trace || props.spans.length === 0) return { start: 0, end: 0 };
  
  const start = Math.min(...props.spans.map(s => s.startTime));
  const end = Math.max(...props.spans.map(s => s.endTime));
  
  return { start, end };
});

const duration = computed(() => {
  return timeRange.value.end - timeRange.value.start;
});

const serviceRows = computed(() => {
  if (!props.spans || props.spans.length === 0) return [];
  
  // 按服务分组
  const serviceMap = new Map<string, Span[]>();
  props.spans.forEach(span => {
    if (!serviceMap.has(span.serviceName)) {
      serviceMap.set(span.serviceName, []);
    }
    serviceMap.get(span.serviceName)!.push(span);
  });
  
  // 转换为数组并按服务名称排序
  return Array.from(serviceMap.entries())
    .map(([name, spans]) => ({
      name,
      spans: spans.sort((a, b) => a.startTime - b.startTime)
    }))
    .sort((a, b) => a.name.localeCompare(b.name));
});

const timeTicks = computed(() => {
  const ticks = [];
  const { start, end } = timeRange.value;
  const step = Math.max(1000, Math.floor(duration.value / 10)); // 至少1秒间隔
  
  for (let time = start; time <= end; time += step) {
    ticks.push({ time });
  }
  
  return ticks;
});

// 方法
const handleSpanClick = (span: Span) => {
  emit('span-click', span);
};

const zoomIn = () => {
  zoomLevel.value = Math.min(zoomLevel.value * 1.2, 5);
  updateTimeline();
};

const zoomOut = () => {
  zoomLevel.value = Math.max(zoomLevel.value / 1.2, 0.2);
  updateTimeline();
};

const resetZoom = () => {
  zoomLevel.value = 1;
  timeOffset.value = 0;
  updateTimeline();
};

const fitView = () => {
  zoomLevel.value = 1;
  timeOffset.value = 0;
  updateTimeline();
};

const updateTimeline = () => {
  // 这里可以添加时间轴更新逻辑
  // 比如重新计算位置、触发重绘等
};

const getTimePosition = (time: number) => {
  const { start } = timeRange.value;
  const relativeTime = time - start;
  return (relativeTime / duration.value) * 100;
};

const getSpanStyle = (span: Span) => {
  const left = getTimePosition(span.startTime);
  const width = (span.duration / duration.value) * 100;
  
  return {
    left: `${left}%`,
    width: `${Math.max(width, 0.5)}%`, // 最小宽度0.5%
    minWidth: '60px'
  };
};

const getSpanTooltip = (span: Span) => {
  return `${span.serviceName} - ${span.operationName}\n` +
         `开始时间: ${formatTime(span.startTime)}\n` +
         `持续时间: ${formatDuration(span.duration)}\n` +
         `状态: ${getStatusText(span.status)}`;
};

// 工具方法
const getServiceColor = (serviceName: string) => {
  const colors = ['#409EFF', '#67C23A', '#E6A23C', '#F56C6C', '#909399', '#9C27B0', '#FF9800'];
  const index = serviceName.charCodeAt(0) % colors.length;
  return colors[index];
};

const getStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    running: '运行中',
    success: '成功',
    error: '错误',
    timeout: '超时'
  };
  return statusMap[status] || status;
};

const formatTime = (timestamp: number) => {
  return new Date(timestamp).toLocaleTimeString('zh-CN', { 
    hour12: false,
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  });
};

const formatDuration = (duration: number) => {
  if (duration < 1000) {
    return `${duration}ms`;
  } else if (duration < 60000) {
    return `${(duration / 1000).toFixed(2)}s`;
  } else {
    return `${(duration / 60000).toFixed(2)}m`;
  }
};

// 生命周期
onMounted(() => {
  nextTick(() => {
    updateTimeline();
  });
});
</script>

<style scoped>
.timeline-view {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.timeline-controls {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
  align-items: center;
}

.timeline-container {
  flex: 1;
  position: relative;
  border: 1px solid #EBEEF5;
  border-radius: 4px;
  overflow: hidden;
  background: #fff;
}

.time-scale {
  position: relative;
  height: 40px;
  border-bottom: 1px solid #EBEEF5;
  background: #fafafa;
}

.time-tick {
  position: absolute;
  top: 0;
  transform: translateX(-50%);
}

.tick-line {
  width: 1px;
  height: 20px;
  background: #DCDFE6;
}

.tick-label {
  position: absolute;
  top: 20px;
  left: 50%;
  transform: translateX(-50%);
  font-size: 12px;
  color: #909399;
  white-space: nowrap;
}

.service-rows {
  flex: 1;
}

.service-row {
  display: flex;
  border-bottom: 1px solid #F0F0F0;
  min-height: 60px;
}

.service-row:last-child {
  border-bottom: none;
}

.service-label {
  width: 120px;
  padding: 12px;
  background: #fafafa;
  border-right: 1px solid #EBEEF5;
  display: flex;
  align-items: center;
  justify-content: center;
}

.service-timeline {
  flex: 1;
  position: relative;
  padding: 8px 0;
}

.span-block {
  position: absolute;
  height: 40px;
  background: #67C23A;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.2s;
  border: 1px solid rgba(255, 255, 255, 0.3);
  overflow: hidden;
}

.span-block:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  z-index: 10;
}

.span-block.error {
  background: #F56C6C;
}

.span-block.timeout {
  background: #E6A23C;
}

.span-block.running {
  background: #409EFF;
}

.span-content {
  padding: 8px;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
  color: white;
  font-size: 12px;
}

.span-name {
  font-weight: 600;
  margin-bottom: 2px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.span-duration {
  font-size: 11px;
  opacity: 0.9;
}

.timeline-legend {
  display: flex;
  gap: 20px;
  margin-top: 16px;
  padding: 12px;
  background: #fafafa;
  border-radius: 4px;
  justify-content: center;
}

.legend-item {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  color: #606266;
}

.legend-color {
  width: 16px;
  height: 16px;
  border-radius: 2px;
}

.legend-color.success {
  background: #67C23A;
}

.legend-color.error {
  background: #F56C6C;
}

.legend-color.timeout {
  background: #E6A23C;
}

.legend-color.running {
  background: #409EFF;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .service-label {
    width: 100px;
    padding: 8px;
  }
  
  .span-content {
    padding: 4px;
    font-size: 11px;
  }
  
  .timeline-legend {
    flex-wrap: wrap;
    gap: 12px;
  }
}
</style>
