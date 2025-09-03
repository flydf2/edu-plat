<template>
  <div class="tree-node-item" :style="{ marginLeft: level * 20 + 'px' }">
    <!-- 节点内容 -->
    <div 
      class="node-content"
      :class="{ 'expanded': isExpanded, 'has-children': hasChildren }"
      @click="handleNodeClick"
    >
      <!-- 展开/折叠图标 -->
      <div v-if="hasChildren" class="expand-icon">
        <el-icon :size="16">
          <component :is="isExpanded ? 'ArrowDown' : 'ArrowRight'" />
        </el-icon>
      </div>
      <div v-else class="expand-placeholder"></div>
      
      <!-- Span信息 -->
      <div class="span-info">
        <div class="span-header">
          <el-tag 
            :color="getServiceColor(node.span.serviceName)" 
            effect="plain" 
            size="small"
            class="service-tag"
          >
            {{ node.span.serviceName }}
          </el-tag>
          <span class="operation-name">{{ node.span.operationName }}</span>
          <el-tag 
            :type="getStatusTagType(node.span.status)" 
            size="small"
            class="status-tag"
          >
            {{ getStatusText(node.span.status) }}
          </el-tag>
        </div>
        
        <div class="span-details">
          <span class="span-id">ID: {{ formatSpanId(node.span.spanId) }}</span>
          <span class="duration">{{ formatDuration(node.span.duration) }}</span>
          <span class="time">{{ formatTime(node.span.startTime) }}</span>
        </div>
        
        <!-- 错误信息 -->
        <div v-if="node.span.errorMessage" class="error-message">
          <el-icon color="#F56C6C"><Warning /></el-icon>
          <span>{{ node.span.errorMessage }}</span>
        </div>
      </div>
      
      <!-- 操作按钮 -->
      <div class="node-actions">
        <el-button 
          type="primary" 
          size="small" 
          @click.stop="handleViewDetail"
        >
          查看详情
        </el-button>
      </div>
    </div>
    
    <!-- 子节点 -->
    <div v-if="hasChildren && isExpanded" class="children-container">
      <TreeNode
        v-for="child in node.children"
        :key="child.span.spanId"
        :node="child"
        :level="level + 1"
        :search-text="searchText"
        @span-click="$emit('span-click', $event)"
        @expand="$emit('expand', $event)"
        @collapse="$emit('collapse', $event)"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import { ArrowDown, ArrowRight, Warning } from '@element-plus/icons-vue';
import type { SpanTreeNode } from '@/types';

// Props
interface Props {
  node: SpanTreeNode;
  level: number;
  searchText: string;
}

const props = defineProps<Props>();

// Emits
const emit = defineEmits<{
  'span-click': [span: any];
  'expand': [spanId: string];
  'collapse': [spanId: string];
}>();

// 响应式数据
const isExpanded = ref(false);

// 计算属性
const hasChildren = computed(() => {
  return props.node.children && props.node.children.length > 0;
});

// 方法
const handleNodeClick = () => {
  if (hasChildren.value) {
    isExpanded.value = !isExpanded.value;
    if (isExpanded.value) {
      emit('expand', props.node.span.spanId);
    } else {
      emit('collapse', props.node.span.spanId);
    }
  }
  
  emit('span-click', props.node.span);
};

const handleViewDetail = () => {
  emit('span-click', props.node.span);
};

// 工具方法
const getServiceColor = (serviceName: string) => {
  const colors = ['#409EFF', '#67C23A', '#E6A23C', '#F56C6C', '#909399', '#9C27B0', '#FF9800'];
  const index = serviceName.charCodeAt(0) % colors.length;
  return colors[index];
};

// 定义el-tag组件支持的type类型
type TagType = 'primary' | 'success' | 'warning' | 'info' | 'danger';

const getStatusTagType = (status: string): TagType => {
  const statusMap: Record<string, TagType> = {
    running: 'warning',
    success: 'success',
    error: 'danger',
    timeout: 'info'
  };
  return statusMap[status] || 'info';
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

const formatSpanId = (spanId: string) => {
  if (spanId.length > 16) {
    return spanId.substring(0, 8) + '...' + spanId.substring(spanId.length - 8);
  }
  return spanId;
};

const formatDuration = (duration: number) => {
  // 对于运行中状态的span，duration为0
  if (duration === 0) {
    return '运行中';
  }
  
  if (duration < 1000) {
    return `${duration}ms`;
  } else if (duration < 60000) {
    return `${(duration / 1000).toFixed(2)}s`;
  } else {
    return `${(duration / 60000).toFixed(2)}m`;
  }
};

const formatTime = (timestamp: number) => {
  // 对于运行中状态的span，endTime为0
  if (timestamp === 0) {
    return '运行中';
  }
  
  return new Date(timestamp).toLocaleTimeString('zh-CN', { 
    hour12: false,
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  });
};
</script>

<style scoped>
.tree-node-item {
  margin-bottom: 4px;
}

.node-content {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 12px;
  border: 1px solid #EBEEF5;
  border-radius: 4px;
  background: #fff;
  cursor: pointer;
  transition: all 0.2s;
}

.node-content:hover {
  border-color: #409EFF;
  box-shadow: 0 2px 8px rgba(64, 158, 255, 0.1);
}

.node-content.expanded {
  border-color: #409EFF;
  background: #f0f9ff;
}

.expand-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  color: #909399;
  transition: transform 0.2s;
}

.expand-placeholder {
  width: 20px;
  height: 20px;
}

.span-info {
  flex: 1;
  min-width: 0;
}

.span-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.service-tag {
  font-weight: 600;
}

.operation-name {
  font-weight: 600;
  color: #303133;
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.status-tag {
  flex-shrink: 0;
}

.span-details {
  display: flex;
  gap: 16px;
  font-size: 12px;
  color: #909399;
  margin-bottom: 8px;
}

.span-id {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
}

.duration {
  color: #E6A23C;
  font-weight: 600;
}

.time {
  color: #909399;
}

.error-message {
  display: flex;
  align-items: center;
  gap: 4px;
  color: #F56C6C;
  font-size: 12px;
}

.node-actions {
  flex-shrink: 0;
}

.children-container {
  margin-top: 8px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .node-content {
    flex-direction: column;
    gap: 8px;
  }
  
  .span-header {
    flex-wrap: wrap;
  }
  
  .span-details {
    flex-direction: column;
    gap: 4px;
  }
  
  .node-actions {
    align-self: stretch;
  }
  
  .node-actions .el-button {
    width: 100%;
  }
}
</style>
