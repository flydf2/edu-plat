<template>
  <div class="trace-detail">
    <!-- 页面标题和导航 -->
    <div class="page-header">
      <div class="header-left">
        <el-button @click="$router.back()" icon="ArrowLeft" text>
          返回
        </el-button>
        <h1>链路详情</h1>
      </div>
      <div class="header-actions">
        <el-button @click="handleRefresh" :loading="loading">
          <el-icon><Refresh /></el-icon>
          刷新
        </el-button>
        <el-button @click="handleExport">
          <el-icon><Download /></el-icon>
          导出
        </el-button>
      </div>
    </div>

    <!-- 调试信息 -->
    <el-card class="debug-card" style="margin-bottom: 20px;">
      <template #header>
        <span>调试信息</span>
      </template>
      <div>
        <p><strong>Loading:</strong> {{ loading }}</p>
        <p><strong>CurrentTrace:</strong> {{ currentTrace ? '存在' : 'null' }}</p>
        <p><strong>TraceDetail:</strong> {{ traceDetail ? '存在' : 'null' }}</p>
        <p><strong>TraceId:</strong> {{ traceId }}</p>
        <div v-if="currentTrace">
          <p><strong>Trace ID:</strong> {{ currentTrace.traceId }}</p>
          <p><strong>Service Name:</strong> {{ currentTrace.serviceName }}</p>
          <p><strong>Status:</strong> {{ currentTrace.status }}</p>
        </div>
      </div>
    </el-card>

    <!-- 链路概览信息 -->
    <el-card class="overview-card" v-if="currentTrace">
      <template #header>
        <div class="card-header">
          <span>链路概览</span>
          <el-tag :type="getStatusTagType(currentTrace.status)" size="large">
            {{ getStatusText(currentTrace.status) }}
          </el-tag>
        </div>
      </template>
      
      <el-descriptions :column="3" border>
        <el-descriptions-item label="链路ID">
          <el-tag type="info" class="trace-id-tag">
            {{ currentTrace.traceId }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="根Span ID">
          {{ currentTrace.rootSpanId }}
        </el-descriptions-item>
        <el-descriptions-item label="服务名称">
          <el-tag :color="getServiceColor(currentTrace.serviceName)" effect="plain">
            {{ currentTrace.serviceName }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="操作名称">
          {{ currentTrace.operationName }}
        </el-descriptions-item>
        <el-descriptions-item label="开始时间">
          {{ formatTime(currentTrace.startTime) }}
        </el-descriptions-item>
        <el-descriptions-item label="结束时间">
          {{ formatTime(currentTrace.endTime) }}
        </el-descriptions-item>
        <el-descriptions-item label="持续时间">
          <el-tag :type="getDurationTagType(currentTrace.duration)" size="large">
            {{ formatDuration(currentTrace.duration) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="创建时间">
          {{ formatTime(currentTrace.createdAt) }}
        </el-descriptions-item>
        <el-descriptions-item label="更新时间">
          {{ formatTime(currentTrace.updatedAt) }}
        </el-descriptions-item>
      </el-descriptions>
      
      <!-- 错误信息 -->
      <div v-if="currentTrace.errorMessage" class="error-message">
        <el-alert
          :title="'错误信息'"
          :description="currentTrace.errorMessage"
          type="error"
          show-icon
        />
      </div>
      
      <!-- 标签信息 -->
      <div v-if="currentTrace.tags && Object.keys(currentTrace.tags).length > 0" class="tags-section">
        <h4>标签信息</h4>
        <el-tag
          v-for="(value, key) in currentTrace.tags"
          :key="key"
          class="tag-item"
          effect="plain"
        >
          {{ key }}: {{ value }}
        </el-tag>
      </div>
    </el-card>

    <!-- 加载状态 -->
    <el-card v-else-if="loading" class="loading-card">
      <el-skeleton :rows="8" animated />
    </el-card>

    <!-- 错误状态 -->
    <el-card v-else-if="errorState.hasError" class="error-card">
      <div class="error-container">
        <div class="error-icon">
          <el-icon size="80" color="#F56C6C">
            <Warning />
          </el-icon>
        </div>
        <div class="error-content">
          <h2 class="error-title">{{ errorState.errorMessage }}</h2>
          <p class="error-description">
            抱歉，无法加载链路详情信息。请检查网络连接或稍后重试。
          </p>
          <div v-if="errorState.errorDetails" class="error-details">
            <details>
              <summary>错误详情</summary>
              <pre>{{ errorState.errorDetails }}</pre>
            </details>
          </div>
          <div class="error-actions">
            <el-button type="primary" @click="handleRefresh" :loading="loading">
              <el-icon><Refresh /></el-icon>
              重新加载
            </el-button>
            <el-button @click="$router.back()">
              <el-icon><ArrowLeft /></el-icon>
              返回上一页
            </el-button>
            <el-button @click="handleGoHome">
              <el-icon><House /></el-icon>
              返回首页
            </el-button>
          </div>
        </div>
      </div>
    </el-card>

    <!-- 空数据状态 -->
    <el-card v-else class="empty-card">
      <div class="empty-container">
        <el-empty description="暂无链路信息">
          <template #image>
            <el-icon size="80" color="#C0C4CC">
              <Document />
            </el-icon>
          </template>
          <template #description>
            <p>当前链路可能已被删除或不存在</p>
          </template>
          <el-button type="primary" @click="$router.back()">
            <el-icon><ArrowLeft /></el-icon>
            返回上一页
          </el-button>
        </el-empty>
      </div>
    </el-card>

    <!-- Span树形结构 -->
    <el-card class="span-tree-card" v-if="traceDetail">
      <template #header>
        <div class="card-header">
          <span>Span树形结构 ({{ traceDetail.spans?.length || 0 }} 个Span)</span>
          <div class="tree-controls">
            <el-button-group>
              <el-button @click="expandAll" size="small">展开全部</el-button>
              <el-button @click="collapseAll" size="small">折叠全部</el-button>
            </el-button-group>
            <el-switch
              v-model="showTimeline"
              active-text="显示时间线"
              inactive-text="隐藏时间线"
            />
          </div>
        </div>
      </template>
      
      <div v-if="loading" class="loading-container">
        <el-skeleton :rows="10" animated />
      </div>
      
      <div v-else-if="!traceDetail.spans || traceDetail.spans.length === 0" class="empty-container">
        <el-empty description="暂无Span数据" />
      </div>
      
      <div v-else class="span-tree-container">
        <!-- 时间线视图 -->
        <div v-if="showTimeline" class="timeline-view">
          <TimelineView
            :spans="traceDetail.spans"
            :trace="currentTrace"
            @span-click="handleSpanClick"
          />
        </div>
        
        <!-- 树形视图 -->
        <div v-else class="tree-view">
          <SpanTree
            :spans="traceDetail.spans"
            :trace="currentTrace"
            @span-click="handleSpanClick"
            ref="spanTreeRef"
          />
        </div>
      </div>
    </el-card>

    <!-- Span详情面板 -->
    <el-drawer
      v-model="spanDetailVisible"
      title="Span详情"
      size="500px"
      :with-header="true"
    >
      <div v-if="selectedSpan" class="span-detail-panel">
        <el-descriptions :column="1" border>
          <el-descriptions-item label="Span ID">
            {{ selectedSpan.spanId }}
          </el-descriptions-item>
          <el-descriptions-item label="父Span ID">
            {{ selectedSpan.parentSpanId || '无' }}
          </el-descriptions-item>
          <el-descriptions-item label="服务名称">
            <el-tag :color="getServiceColor(selectedSpan.serviceName)" effect="plain">
              {{ selectedSpan.serviceName }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="操作名称">
            {{ selectedSpan.operationName }}
          </el-descriptions-item>
          <el-descriptions-item label="开始时间">
            {{ formatTime(selectedSpan.startTime) }}
          </el-descriptions-item>
          <el-descriptions-item label="结束时间">
            {{ formatTime(selectedSpan.endTime) }}
          </el-descriptions-item>
          <el-descriptions-item label="持续时间">
            <el-tag :type="getDurationTagType(selectedSpan.duration)">
              {{ formatDuration(selectedSpan.duration) }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="getStatusTagType(selectedSpan.status)">
              {{ getStatusText(selectedSpan.status) }}
            </el-tag>
          </el-descriptions-item>
        </el-descriptions>
        
        <!-- Span标签 -->
        <div v-if="selectedSpan.tags && Object.keys(selectedSpan.tags).length > 0" class="span-tags">
          <h4>标签</h4>
          <el-tag
            v-for="(value, key) in selectedSpan.tags"
            :key="key"
            class="tag-item"
            effect="plain"
          >
            {{ key }}: {{ value }}
          </el-tag>
        </div>
        
        <!-- Span日志 -->
        <div v-if="selectedSpan.logs && Object.keys(selectedSpan.logs).length > 0" class="span-logs">
          <h4>日志</h4>
          <el-timeline>
            <el-timeline-item
              v-for="(log, index) in selectedSpan.logs"
              :key="index"
              :timestamp="formatTime(log.timestamp || Date.now())"
              size="normal"
            >
              <div class="log-content">
                <div class="log-level">{{ log.level || 'INFO' }}</div>
                <div class="log-message">{{ log.message || JSON.stringify(log) }}</div>
              </div>
            </el-timeline-item>
          </el-timeline>
        </div>
        
        <!-- 错误信息 -->
        <div v-if="selectedSpan.errorMessage" class="span-error">
          <el-alert
            :title="'错误信息'"
            :description="selectedSpan.errorMessage"
            type="error"
            show-icon
          />
        </div>
      </div>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, nextTick } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { ElMessage } from 'element-plus';
import { Refresh, Download, ArrowLeft, Warning, House, Document } from '@element-plus/icons-vue';
import { useTraceStore } from '@/stores/trace';
import TimelineView from '@/components/TimelineView.vue';
import SpanTree from '@/components/SpanTree.vue';
import type { Span } from '@/types';

const route = useRoute();
const router = useRouter();
const traceStore = useTraceStore();

// 响应式数据
const loading = computed(() => traceStore.loading);
const currentTrace = computed(() => traceStore.currentTrace);
const traceDetail = computed(() => traceStore.traceDetail);

// 本地状态
const showTimeline = ref(false);
const spanDetailVisible = ref(false);
const selectedSpan = ref<Span | null>(null);
const spanTreeRef = ref();
const errorState = ref<{
  hasError: boolean;
  errorMessage: string;
  errorDetails?: string;
}>({
  hasError: false,
  errorMessage: '',
  errorDetails: ''
});

// 调试信息 - 实时监控数据变化
import { watch } from 'vue';
watch([loading, currentTrace, traceDetail], ([newLoading, newCurrentTrace, newTraceDetail]) => {
  console.log('TraceDetail 组件状态变化:', {
    loading: newLoading,
    currentTrace: newCurrentTrace,
    traceDetail: newTraceDetail
  });
}, { immediate: true });

// 计算属性
const traceId = computed(() => route.params.traceId as string);

// 方法
const handleRefresh = async () => {
  try {
    await traceStore.fetchTraceDetail(traceId.value);
    // 清除错误状态
    errorState.value = {
      hasError: false,
      errorMessage: '',
      errorDetails: ''
    };
    ElMessage.success('刷新成功');
  } catch (error) {
    console.error('刷新失败:', error);
    // 设置错误状态
    errorState.value = {
      hasError: true,
      errorMessage: '刷新失败',
      errorDetails: error instanceof Error ? error.message : String(error)
    };
    ElMessage.error('刷新失败');
  }
};

const handleExport = () => {
  // TODO: 实现导出功能
  ElMessage.success('导出功能开发中');
};

const handleGoHome = () => {
  // 跳转到首页
  router.push('/');
};

const expandAll = () => {
  if (spanTreeRef.value) {
    spanTreeRef.value.expandAll();
  }
};

const collapseAll = () => {
  if (spanTreeRef.value) {
    spanTreeRef.value.collapseAll();
  }
};

const handleSpanClick = (span: Span) => {
  selectedSpan.value = span;
  spanDetailVisible.value = true;
};

// 导入工具函数
import { formatMicroTime, formatDuration as formatMicroDuration, microToMilli } from '@/utils/time';

// 工具方法
const getStatusTagType = (status: string) => {
  const statusMap = {
    running: 'warning' as const,
    success: 'success' as const,
    error: 'danger' as const,
    timeout: 'info' as const
  };
  return statusMap[status as keyof typeof statusMap] || 'info' as const;
};

const getStatusText = (status: string) => {
  const statusMap = {
    running: '运行中',
    success: '成功',
    error: '错误',
    timeout: '超时'
  };
  return statusMap[status as keyof typeof statusMap] || status;
};

const getServiceColor = (serviceName?: string) => {
  // 简单的服务颜色生成
  const colors = ['#409EFF', '#67C23A', '#E6A23C', '#F56C6C', '#909399'];
  
  // 如果 serviceName 为空，返回默认颜色
  if (!serviceName) {
    return colors[0];
  }
  
  const index = serviceName.charCodeAt(0) % colors.length;
  return colors[index];
};

const getDurationTagType = (duration: number) => {
  // 注意：这里的duration是微秒
  const durationMs = microToMilli(duration);
  if (durationMs < 100) return 'success' as const;
  if (durationMs < 1000) return 'warning' as const;
  return 'danger' as const;
};

const formatTime = (timestamp: number) => {
  // API返回的时间戳处理：
  // - startTime, endTime: 微秒级时间戳
  // - createdAt, updatedAt: 秒级时间戳
  // - 对于运行中状态的span，endTime为0
  
  if (timestamp === 0) {
    return '运行中';
  }
  
  // 判断是否为秒级时间戳（10位数字）
  if (timestamp < 10000000000) {
    // 秒级时间戳，转换为毫秒
    return formatMicroTime(timestamp * 1000000, 'YYYY-MM-DD HH:mm:ss.SSS');
  } else {
    // 微秒级时间戳
    return formatMicroTime(timestamp, 'YYYY-MM-DD HH:mm:ss.SSS');
  }
};

const formatDuration = (duration: number) => {
  // API返回的duration是微秒，对于运行中状态的span，duration为0
  if (duration === 0) {
    return '运行中';
  }
  
  return formatMicroDuration(duration);
};

// 生命周期
onMounted(async () => {
  if (traceId.value) {
    try {
      await traceStore.fetchTraceDetail(traceId.value);
      // 清除错误状态
      errorState.value = {
        hasError: false,
        errorMessage: '',
        errorDetails: ''
      };
    } catch (error) {
      console.error('获取链路详情失败:', error);
      // 设置错误状态
      errorState.value = {
        hasError: true,
        errorMessage: '获取链路详情失败',
        errorDetails: error instanceof Error ? error.message : String(error)
      };
      ElMessage.error('获取链路详情失败');
    }
  }
});
</script>

<style scoped>
.trace-detail {
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.header-left h1 {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
  color: #303133;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.overview-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.trace-id-tag {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 12px;
}

.error-message {
  margin-top: 20px;
}

.tags-section {
  margin-top: 20px;
}

.tags-section h4 {
  margin: 0 0 12px 0;
  color: #606266;
}

.tag-item {
  margin-right: 8px;
  margin-bottom: 8px;
}

.span-tree-card {
  margin-bottom: 20px;
}

.tree-controls {
  display: flex;
  align-items: center;
  gap: 16px;
}

.span-tree-container {
  margin-top: 20px;
}

.timeline-view,
.tree-view {
  min-height: 400px;
}

.loading-container {
  padding: 40px 0;
}

.empty-container {
  padding: 60px 0;
}

.span-detail-panel {
  padding: 20px;
}

.span-tags,
.span-logs,
.span-error {
  margin-top: 20px;
}

.span-tags h4,
.span-logs h4 {
  margin: 0 0 12px 0;
  color: #606266;
}

.log-content {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.log-level {
  font-weight: 600;
  color: #409EFF;
}

.log-message {
  color: #606266;
  word-break: break-word;
}

.error-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 40px 20px;
}

.error-icon {
  margin-bottom: 20px;
}

.error-content {
  text-align: center;
  color: #606266;
}

.error-title {
  color: #F56C6C;
  margin-bottom: 10px;
  font-size: 24px;
  font-weight: 600;
}

.error-description {
  margin-bottom: 20px;
  font-size: 16px;
  line-height: 1.6;
}

.error-details {
  margin-top: 20px;
  padding: 15px;
  background-color: #FDE2E2;
  border: 1px solid #F56C6C;
  border-radius: 4px;
  overflow-x: auto;
  max-width: 100%;
}

.error-details summary {
  font-weight: 600;
  cursor: pointer;
  color: #F56C6C;
  margin-bottom: 10px;
}

.error-details pre {
  white-space: pre-wrap;
  word-break: break-all;
  font-size: 0.9em;
  color: #F56C6C;
  background-color: #FFF5F5;
  padding: 10px;
  border-radius: 4px;
  margin: 0;
}

.error-actions {
  display: flex;
  gap: 10px;
  margin-top: 20px;
  justify-content: center;
  flex-wrap: wrap;
}

.empty-container {
  padding: 40px 20px;
  text-align: center;
}

.loading-card {
  margin-bottom: 20px;
}

.error-card {
  margin-bottom: 20px;
}

.empty-card {
  margin-bottom: 20px;
}
</style>
