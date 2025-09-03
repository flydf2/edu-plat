<template>
  <div class="service-topology">
    <!-- 页面标题 -->
    <div class="page-header">
      <h1>服务拓扑</h1>
      <p>查看服务之间的依赖关系和调用链路</p>
    </div>

    <!-- 控制面板 -->
    <el-card class="control-card">
      <template #header>
        <div class="card-header">
          <span>拓扑图控制</span>
          <div class="controls">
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
      </template>
      
      <el-form :model="controlForm" label-width="100px" class="control-form">
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="时间范围">
              <TimeRangePicker
                :start-time="controlForm.startTimeFrom"
                :end-time="controlForm.startTimeTo"
                @change="handleTimeChange"
              />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="最小调用次数">
              <el-input-number
                v-model="controlForm.minCallCount"
                :min="1"
                placeholder="过滤最小调用次数"
              />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="布局算法">
              <el-select v-model="controlForm.layout">
                <el-option label="力导向布局" value="force" />
                <el-option label="层次布局" value="hierarchical" />
                <el-option label="圆形布局" value="circular" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="显示标签">
              <el-switch
                v-model="controlForm.showLabels"
                active-text="显示"
                inactive-text="隐藏"
              />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="显示指标">
              <el-switch
                v-model="controlForm.showMetrics"
                active-text="显示"
                inactive-text="隐藏"
              />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="自动布局">
              <el-switch
                v-model="controlForm.autoLayout"
                active-text="开启"
                inactive-text="关闭"
              />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
    </el-card>

    <!-- 统计信息 -->
    <el-row :gutter="20" class="stats-row" v-if="topologyData">
      <el-col :span="6" v-for="stat in topologyStats" :key="stat.label">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon">
              <el-icon :size="24">
                <component :is="stat.icon" />
              </el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stat.value }}</div>
              <div class="stat-label">{{ stat.label }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 拓扑图 -->
    <el-card class="topology-card">
      <template #header>
        <div class="card-header">
          <span>服务依赖关系图</span>
          <div class="view-controls">
            <el-button-group>
              <el-button @click="zoomIn" size="small">
                <el-icon><ZoomIn /></el-icon>
              </el-button>
              <el-button @click="zoomOut" size="small">
                <el-icon><ZoomOut /></el-icon>
              </el-button>
              <el-button @click="resetZoom" size="small">
                <el-icon><FullScreen /></el-icon>
              </el-button>
            </el-button-group>
            <el-button @click="fitView" size="small">适应视图</el-button>
          </div>
        </div>
      </template>
      
      <div v-if="loading" class="loading-container">
        <el-skeleton :rows="10" animated />
      </div>
      
      <div v-else-if="!topologyData || !topologyData.services.length" class="empty-container">
        <el-empty description="暂无拓扑数据" />
      </div>
      
      <div v-else class="topology-container">
        <div ref="topologyChart" class="topology-chart"></div>
      </div>
    </el-card>

    <!-- 服务详情面板 -->
    <el-drawer
      v-model="serviceDetailVisible"
      title="服务详情"
      size="600px"
      :with-header="true"
    >
      <div v-if="selectedService" class="service-detail-panel">
        <el-descriptions :column="1" border>
          <el-descriptions-item label="服务名称">
            <el-tag :color="getServiceColor(selectedService)" effect="plain" size="large">
              {{ selectedService }}
            </el-tag>
          </el-descriptions-item>
      </el-descriptions>
        
        <!-- 调用统计 -->
        <div class="call-stats">
          <h4>调用统计</h4>
          <el-row :gutter="20">
            <el-col :span="12">
              <div class="stat-item">
                <div class="stat-number">{{ getIncomingCalls(selectedService) }}</div>
                <div class="stat-label">入站调用</div>
              </div>
            </el-col>
            <el-col :span="12">
              <div class="stat-item">
                <div class="stat-number">{{ getOutgoingCalls(selectedService) }}</div>
                <div class="stat-label">出站调用</div>
              </div>
            </el-col>
          </el-row>
        </div>
        
        <!-- 依赖服务 -->
        <div class="dependencies">
          <h4>依赖服务</h4>
          <div v-if="getDependencies(selectedService).length === 0" class="no-deps">
            无依赖服务
          </div>
          <el-tag
            v-else
            v-for="dep in getDependencies(selectedService)"
            :key="dep.target"
            :color="getServiceColor(dep.target)"
            effect="plain"
            class="dep-tag"
            @click="selectService(dep.target)"
          >
            {{ dep.target }}
            <span class="dep-metrics">
              ({{ dep.callCount }}次, {{ dep.successRate.toFixed(1) }}%)
            </span>
          </el-tag>
        </div>
        
        <!-- 被依赖服务 -->
        <div class="dependents">
          <h4>被依赖服务</h4>
          <div v-if="getDependents(selectedService).length === 0" class="no-deps">
            无被依赖服务
          </div>
          <el-tag
            v-else
            v-for="dep in getDependents(selectedService)"
            :key="dep.source"
            :color="getServiceColor(dep.source)"
            effect="plain"
            class="dep-tag"
            @click="selectService(dep.source)"
          >
            {{ dep.source }}
            <span class="dep-metrics">
              ({{ dep.callCount }}次, {{ dep.successRate.toFixed(1) }}%)
            </span>
          </el-tag>
        </div>
      </div>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted, nextTick, watch } from 'vue';
import { ElMessage } from 'element-plus';
import { Refresh, Download, ZoomIn, ZoomOut, FullScreen, Service, Connection, DataAnalysis, Check } from '@element-plus/icons-vue';
import { useTraceStore } from '@/stores/trace';
import TimeRangePicker from '@/components/TimeRangePicker.vue';
import type { ServiceTopologyResponse, ServiceDependencyResponse } from '@/types';
// 导入echarts（自动包含渲染器，避免TypeScript类型冲突）
import * as echarts from 'echarts';

// 注意：在当前TypeScript配置下，无需单独导入和注册CanvasRenderer，
// echarts 5.4.3的默认导入已包含必要的渲染器支持

const traceStore = useTraceStore();

// 响应式数据
const loading = computed(() => traceStore.loading);

// 本地状态
const topologyData = ref<ServiceTopologyResponse | null>(null);
const topologyChart = ref<HTMLElement>();
const serviceDetailVisible = ref(false);
const selectedService = ref<string>('');

// 控制表单
const controlForm = reactive({
  startTimeFrom: Date.now() - 24 * 60 * 60 * 1000,
  startTimeTo: Date.now(),
  minCallCount: 1,
  layout: 'force',
  showLabels: true,
  showMetrics: true,
  autoLayout: true
});

// 图表实例
let chart: any = null;

// 计算属性
const topologyStats = computed(() => {
  if (!topologyData.value) return [];
  
  return [
    {
      label: '服务总数',
      value: topologyData.value.services.length,
      icon: Service
    },
    {
      label: '依赖关系',
      value: topologyData.value.dependencies.length,
      icon: Connection
    },
    {
      label: '平均调用次数',
      value: topologyData.value.dependencies.length > 0 
        ? Math.round(topologyData.value.dependencies.reduce((sum, dep) => sum + dep.callCount, 0) / topologyData.value.dependencies.length)
        : 0,
      icon: DataAnalysis
    },
    {
      label: '平均成功率',
      value: topologyData.value.dependencies.length > 0
        ? Math.round(topologyData.value.dependencies.reduce((sum, dep) => sum + dep.successRate, 0) / topologyData.value.dependencies.length)
        : 0,
      icon: Check
    }
  ];
});

// 方法
const handleRefresh = async () => {
  try {
    await fetchTopologyData();
    ElMessage.success('刷新成功');
  } catch (error) {
    ElMessage.error('刷新失败');
  }
};

const handleExport = () => {
  // TODO: 实现导出功能
  ElMessage.success('导出功能开发中');
};

const handleTimeChange = (startTime: number, endTime: number) => {
  controlForm.startTimeFrom = startTime;
  controlForm.startTimeTo = endTime;
  fetchTopologyData();
};

const zoomIn = () => {
  if (chart) {
    chart.zoom(1.2);
  }
};

const zoomOut = () => {
  if (chart) {
    chart.zoom(0.8);
  }
};

const resetZoom = () => {
  if (chart) {
    chart.zoom(1);
  }
};

const fitView = () => {
  if (chart) {
    chart.fitView();
  }
};

const selectService = (serviceName: string) => {
  selectedService.value = serviceName;
  serviceDetailVisible.value = true;
};

// 数据获取
const fetchTopologyData = async () => {
  try {
    // TODO: 实现从API获取拓扑数据
    // const response = await traceApi.getServiceTopology({
    //   startTimeFrom: controlForm.startTimeFrom,
    //   startTimeTo: controlForm.startTimeTo,
    //   minCallCount: controlForm.minCallCount
    // });
    // topologyData.value = response;
    
    // 模拟数据
    topologyData.value = {
      services: ['user-service', 'auth-service', 'course-service', 'payment-service', 'file-service'],
      dependencies: [
        { source: 'user-service', target: 'auth-service', callCount: 150, errorCount: 5, successRate: 96.7, avgDuration: 45 },
        { source: 'course-service', target: 'user-service', callCount: 80, errorCount: 2, successRate: 97.5, avgDuration: 32 },
        { source: 'payment-service', target: 'user-service', callCount: 60, errorCount: 1, successRate: 98.3, avgDuration: 28 },
        { source: 'file-service', target: 'user-service', callCount: 40, errorCount: 0, successRate: 100, avgDuration: 15 }
      ]
    };
    
    nextTick(() => {
      renderTopologyChart();
    });
  } catch (error) {
    ElMessage.error('获取拓扑数据失败');
  }
};

// 图表渲染
const renderTopologyChart = () => {
  if (!topologyChart.value || !topologyData.value) return;
  
  // 这里使用ECharts实现拓扑图
  // 实际项目中可以使用D3.js、G6等专业图形库
  const option = {
    title: {
      text: '服务依赖关系图',
      left: 'center'
    },
    tooltip: {
      trigger: 'item',
      formatter: (params: any) => {
        if (params.dataType === 'node') {
          return `服务: ${params.name}<br/>类型: 节点`;
        } else if (params.dataType === 'edge') {
          return `调用: ${params.data.source} → ${params.data.target}<br/>次数: ${params.data.callCount}<br/>成功率: ${params.data.successRate.toFixed(1)}%`;
        }
        return '';
      }
    },
    legend: {
      data: ['服务', '依赖关系'],
      bottom: 10
    },
    series: [
      {
        type: 'graph',
        layout: controlForm.layout === 'force' ? 'force' : 'none',
        data: topologyData.value.services.map(service => ({
          name: service,
          value: service,
          symbolSize: 50,
          category: 0,
          itemStyle: {
            color: getServiceColor(service)
          }
        })),
        links: topologyData.value.dependencies.map(dep => ({
          source: dep.source,
          target: dep.target,
          value: dep.callCount,
          callCount: dep.callCount,
          successRate: dep.successRate,
          avgDuration: dep.avgDuration,
          lineStyle: {
            width: Math.max(1, dep.callCount / 10),
            color: getDependencyColor(dep.successRate)
          }
        })),
        categories: [
          { name: '服务' },
          { name: '依赖关系' }
        ],
        roam: true,
        label: {
          show: controlForm.showLabels,
          position: 'right'
        },
        force: {
          repulsion: 100,
          edgeLength: 200
        },
        emphasis: {
          focus: 'adjacency'
        }
      }
    ]
  };
  
  // 初始化图表
  if (!chart) {
    chart = echarts.init(topologyChart.value);
  }
  
  chart.setOption(option);
  
  // 绑定点击事件
  chart.on('click', (params: any) => {
    if (params.dataType === 'node') {
      selectService(params.name);
    }
  });
};

// 工具方法
const getServiceColor = (serviceName: string) => {
  const colors = ['#409EFF', '#67C23A', '#E6A23C', '#F56C6C', '#909399', '#9C27B0', '#FF9800'];
  const index = serviceName.charCodeAt(0) % colors.length;
  return colors[index];
};

const getDependencyColor = (successRate: number) => {
  if (successRate >= 95) return '#67C23A';
  if (successRate >= 80) return '#E6A23C';
  return '#F56C6C';
};

const getIncomingCalls = (serviceName: string) => {
  if (!topologyData.value) return 0;
  return topologyData.value.dependencies
    .filter(dep => dep.target === serviceName)
    .reduce((sum, dep) => sum + dep.callCount, 0);
};

const getOutgoingCalls = (serviceName: string) => {
  if (!topologyData.value) return 0;
  return topologyData.value.dependencies
    .filter(dep => dep.source === serviceName)
    .reduce((sum, dep) => sum + dep.callCount, 0);
};

const getDependencies = (serviceName: string) => {
  if (!topologyData.value) return [];
  return topologyData.value.dependencies.filter(dep => dep.source === serviceName);
};

const getDependents = (serviceName: string) => {
  if (!topologyData.value) return [];
  return topologyData.value.dependencies.filter(dep => dep.target === serviceName);
};

// 监听控制表单变化
watch(controlForm, () => {
  if (topologyData.value) {
    nextTick(() => {
      renderTopologyChart();
    });
  }
}, { deep: true });

// 生命周期
onMounted(() => {
  fetchTopologyData();
});

onUnmounted(() => {
  if (chart) {
    chart.dispose();
  }
});
</script>

<style scoped>
.service-topology {
  padding: 20px;
}

.page-header {
  margin-bottom: 20px;
}

.page-header h1 {
  margin: 0 0 8px 0;
  font-size: 24px;
  font-weight: 600;
  color: #303133;
}

.page-header p {
  margin: 0;
  color: #909399;
  font-size: 14px;
}

.control-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.controls {
  display: flex;
  gap: 10px;
}

.control-form {
  margin-top: 20px;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  height: 100%;
}

.stat-content {
  display: flex;
  align-items: center;
  gap: 16px;
}

.stat-icon {
  color: #409EFF;
}

.stat-info {
  flex: 1;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
  line-height: 1;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-top: 4px;
}

.topology-card {
  margin-bottom: 20px;
}

.view-controls {
  display: flex;
  gap: 10px;
}

.topology-container {
  margin-top: 20px;
}

.topology-chart {
  width: 100%;
  height: 600px;
  border: 1px solid #EBEEF5;
  border-radius: 4px;
}

.loading-container {
  padding: 40px 0;
}

.empty-container {
  padding: 60px 0;
}

.service-detail-panel {
  padding: 20px;
}

.call-stats {
  margin-top: 20px;
}

.call-stats h4 {
  margin: 0 0 16px 0;
  color: #606266;
}

.stat-item {
  text-align: center;
  padding: 16px;
  background: #f5f7fa;
  border-radius: 4px;
}

.stat-number {
  font-size: 24px;
  font-weight: 600;
  color: #409EFF;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-top: 4px;
}

.dependencies,
.dependents {
  margin-top: 20px;
}

.dependencies h4,
.dependents h4 {
  margin: 0 0 12px 0;
  color: #606266;
}

.no-deps {
  color: #909399;
  font-style: italic;
}

.dep-tag {
  margin-right: 8px;
  margin-bottom: 8px;
  cursor: pointer;
}

.dep-metrics {
  font-size: 12px;
  opacity: 0.8;
}
</style>
