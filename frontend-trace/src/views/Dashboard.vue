<template>
  <div class="dashboard">
    <!-- 页面标题 -->
    <div class="page-header">
      <h1>统计仪表板</h1>
      <p>查看链路追踪的统计信息和性能指标</p>
    </div>

    <!-- 时间选择器 -->
    <el-card class="time-filter-card">
      <template #header>
        <div class="card-header">
          <span>时间范围</span>
        </div>
      </template>
      
      <TimeRangePicker
        :start-time="startTime"
        :end-time="endTime"
        :loading="loading"
        @change="handleTimeChange"
        @apply="handleTimeApply"
      />
    </el-card>

    <!-- 概览统计卡片 -->
    <el-row :gutter="20" class="stats-row">
      <el-col :span="6" v-for="stat in overviewStats" :key="stat.label">
        <el-card class="stat-card" :class="stat.type">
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

    <!-- 图表区域 -->
    <el-row :gutter="20" class="charts-row">
      <!-- PV/UV趋势图 -->
      <el-col :span="12">
        <el-card class="chart-card">
          <template #header>
            <div class="card-header">
              <span>PV/UV趋势</span>
              <el-radio-group v-model="pvUvMetric" size="small">
                <el-radio-button label="pv">PV</el-radio-button>
                <el-radio-button label="uv">UV</el-radio-button>
              </el-radio-group>
            </div>
          </template>
          
          <div class="chart-container">
            <ECharts
              v-if="chartData"
              :option="pvUvChartOption"
              :style="{ height: '300px' }"
            />
            <el-empty v-else description="暂无数据" />
          </div>
        </el-card>
      </el-col>

      <!-- 服务分布图 -->
      <el-col :span="12">
        <el-card class="chart-card">
          <template #header>
            <div class="card-header">
              <span>服务分布</span>
            </div>
          </template>
          
          <div class="chart-container">
            <ECharts
              v-if="servicesData"
              :option="servicesChartOption"
              :style="{ height: '300px' }"
            />
            <el-empty v-else description="暂无数据" />
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" class="charts-row">
      <!-- 响应时间分布 -->
      <el-col :span="12">
        <el-card class="chart-card">
          <template #header>
            <div class="card-header">
              <span>响应时间分布</span>
            </div>
          </template>
          
          <div class="chart-container">
            <ECharts
              v-if="durationData"
              :option="durationChartOption"
              :style="{ height: '300px' }"
            />
            <el-empty v-else description="暂无数据" />
          </div>
        </el-card>
      </el-col>

      <!-- 成功率趋势 -->
      <el-col :span="12">
        <el-card class="chart-card">
          <template #header>
            <div class="card-header">
              <span>成功率趋势</span>
            </div>
          </template>
          
          <div class="chart-container">
            <ECharts
              v-if="successRateData"
              :option="successRateChartOption"
              :style="{ height: '300px' }"
            />
            <el-empty v-else description="暂无数据" />
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 服务统计表格 -->
    <el-card class="services-table-card">
      <template #header>
        <div class="card-header">
          <span>服务统计详情</span>
          <el-button type="primary" size="small" @click="refreshData">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>
      
      <el-table
        :data="servicesData"
        :loading="loading"
        stripe
        style="width: 100%"
      >
        <el-table-column prop="serviceName" label="服务名称" width="200">
          <template #default="{ row }">
            <el-tag :color="getServiceColor(row.serviceName)">
              {{ row.serviceName }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="totalSpans" label="总跨度数" width="120" />
        <el-table-column prop="successSpans" label="成功数" width="120">
          <template #default="{ row }">
            <el-tag type="success">{{ row.successSpans }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="errorSpans" label="错误数" width="120">
          <template #default="{ row }">
            <el-tag type="danger">{{ row.errorSpans }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="successRate" label="成功率" width="120">
          <template #default="{ row }">
            <el-progress
              :percentage="Math.round(row.successRate * 100)"
              :color="getSuccessRateColor(row.successRate)"
            />
          </template>
        </el-table-column>
        <el-table-column prop="averageDuration" label="平均响应时间" width="150">
          <template #default="{ row }">
            <span :style="{ color: getDurationColor(row.averageDuration) }">
              {{ formatDuration(row.averageDuration) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120">
          <template #default="{ row }">
            <el-button
              type="primary"
              size="small"
              @click="viewServiceTraces(row.serviceName)"
            >
              查看链路
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue';
import { useRouter } from 'vue-router';
import { 
  View, 
  Timer, 
  SuccessFilled, 
  WarningFilled,
  Refresh
} from '@element-plus/icons-vue';
import { ECharts } from 'vue-echarts';
import { useAnalyticsStore } from '@/stores/analytics';
import TimeRangePicker from '@/components/common/TimeRangePicker.vue';
import { formatDuration } from '@/utils/time';
import { getServiceColor, getDurationColor } from '@/utils/color';
import type { ChartOption } from 'echarts';

const router = useRouter();
const analyticsStore = useAnalyticsStore();

// 状态
const loading = ref(false);
const startTime = ref(0);
const endTime = ref(0);
const pvUvMetric = ref('pv');

// 计算属性
const overviewStats = computed(() => {
  const overview = analyticsStore.overview;
  if (!overview) return [];
  
  return [
    {
      label: '总链路数',
      value: overview.totalTraces.toLocaleString(),
      icon: View,
      type: 'primary'
    },
    {
      label: '成功率',
      value: `${(overview.successRate * 100).toFixed(1)}%`,
      icon: SuccessFilled,
      type: 'success'
    },
    {
      label: '平均响应时间',
      value: formatDuration(overview.averageDuration),
      icon: Timer,
      type: 'warning'
    },
    {
      label: '错误率',
      value: `${(overview.errorRate * 100).toFixed(1)}%`,
      icon: WarningFilled,
      type: 'danger'
    }
  ];
});

const servicesData = computed(() => analyticsStore.filteredServices);
const pvData = computed(() => analyticsStore.pvData);
const uvData = computed(() => analyticsStore.uvData);
const durationData = computed(() => analyticsStore.durationData);
const successRateData = computed(() => analyticsStore.successRateData);

const chartData = computed(() => pvUvMetric.value === 'pv' ? pvData.value : uvData.value);

// 图表配置
const pvUvChartOption = computed<ChartOption>(() => {
  if (!chartData.value) return {};
  
  return {
    tooltip: {
      trigger: 'axis'
    },
    xAxis: {
      type: 'category',
      data: chartData.value.points.map(p => formatMicroTime(p.timestamp, 'MM-DD HH:mm'))
    },
    yAxis: {
      type: 'value'
    },
    series: [
      {
        name: pvUvMetric.value === 'pv' ? 'PV' : 'UV',
        type: 'line',
        data: chartData.value.points.map(p => p.value),
        smooth: true,
        lineStyle: {
          color: '#1890ff'
        },
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: 'rgba(24, 144, 255, 0.3)' },
              { offset: 1, color: 'rgba(24, 144, 255, 0.1)' }
            ]
          }
        }
      }
    ]
  };
});

const servicesChartOption = computed<ChartOption>(() => {
  if (!servicesData.value || servicesData.value.length === 0) return {};
  
  return {
    tooltip: {
      trigger: 'item',
      formatter: '{b}: {c} ({d}%)'
    },
    series: [
      {
        type: 'pie',
        radius: '60%',
        data: servicesData.value.map(service => ({
          name: service.serviceName,
          value: service.totalSpans,
          itemStyle: {
            color: getServiceColor(service.serviceName)
          }
        }))
      }
    ]
  };
});

const durationChartOption = computed<ChartOption>(() => {
  if (!durationData.value) return {};
  
  return {
    tooltip: {
      trigger: 'axis'
    },
    xAxis: {
      type: 'category',
      data: durationData.value.points.map(p => formatMicroTime(p.timestamp, 'MM-DD HH:mm'))
    },
    yAxis: {
      type: 'value',
      name: '响应时间(ms)'
    },
    series: [
      {
        name: '响应时间',
        type: 'line',
        data: durationData.value.points.map(p => p.value / 1000),
        smooth: true,
        lineStyle: {
          color: '#fa8c16'
        }
      }
    ]
  };
});

const successRateChartOption = computed<ChartOption>(() => {
  if (!successRateData.value) return {};
  
  return {
    tooltip: {
      trigger: 'axis'
    },
    xAxis: {
      type: 'category',
      data: successRateData.value.points.map(p => formatMicroTime(p.timestamp, 'MM-DD HH:mm'))
    },
    yAxis: {
      type: 'value',
      name: '成功率(%)',
      max: 100
    },
    series: [
      {
        name: '成功率',
        type: 'line',
        data: successRateData.value.points.map(p => p.value * 100),
        smooth: true,
        lineStyle: {
          color: '#52c41a'
        }
      }
    ]
  };
});

// 方法
const handleTimeChange = (start: number, end: number) => {
  startTime.value = start;
  endTime.value = end;
};

const handleTimeApply = async (start: number, end: number) => {
  startTime.value = start;
  endTime.value = end;
  
  try {
    loading.value = true;
    analyticsStore.setTimeRange(start, end);
    await analyticsStore.refreshAllData(true);
  } catch (error) {
    console.error('获取数据失败:', error);
  } finally {
    loading.value = false;
  }
};

const refreshData = async () => {
  if (!startTime.value || !endTime.value) return;
  
  try {
    loading.value = true;
    await analyticsStore.refreshAllData(true);
  } catch (error) {
    console.error('刷新数据失败:', error);
  } finally {
    loading.value = false;
  }
};

const viewServiceTraces = (serviceName: string) => {
  router.push({
    path: '/traces',
    query: { service: serviceName }
  });
};

const getSuccessRateColor = (rate: number) => {
  if (rate >= 0.95) return '#52c41a';
  if (rate >= 0.9) return '#faad14';
  return '#f5222d';
};

// 初始化
onMounted(async () => {
  // 设置默认时间范围（最近24小时）
  const now = Date.now();
  const start = now - 24 * 60 * 60 * 1000;
  handleTimeApply(start, now);
});
</script>

<style lang="scss" scoped>
.dashboard {
  .page-header {
    margin-bottom: 24px;
    
    h1 {
      margin: 0 0 8px 0;
      font-size: 24px;
      font-weight: 600;
      color: #262626;
    }
    
    p {
      margin: 0;
      color: #8c8c8c;
      font-size: 14px;
    }
  }

  .time-filter-card {
    margin-bottom: 24px;
  }

  .stats-row {
    margin-bottom: 24px;
    
    .stat-card {
      .stat-content {
        display: flex;
        align-items: center;
        
        .stat-icon {
          margin-right: 16px;
          padding: 12px;
          border-radius: 8px;
          background-color: #f5f5f5;
          
          .el-icon {
            color: #1890ff;
          }
        }
        
        .stat-info {
          .stat-value {
            font-size: 24px;
            font-weight: 600;
            color: #262626;
            margin-bottom: 4px;
          }
          
          .stat-label {
            font-size: 14px;
            color: #8c8c8c;
          }
        }
      }
      
      &.primary .stat-icon {
        background-color: #e6f7ff;
        .el-icon { color: #1890ff; }
      }
      
      &.success .stat-icon {
        background-color: #f6ffed;
        .el-icon { color: #52c41a; }
      }
      
      &.warning .stat-icon {
        background-color: #fffbe6;
        .el-icon { color: #faad14; }
      }
      
      &.danger .stat-icon {
        background-color: #fff2f0;
        .el-icon { color: #f5222d; }
      }
    }
  }

  .charts-row {
    margin-bottom: 24px;
    
    .chart-card {
      .card-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
      }
      
      .chart-container {
        min-height: 300px;
        display: flex;
        align-items: center;
        justify-content: center;
      }
    }
  }

  .services-table-card {
    .card-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
    }
  }
}

// 深色主题
.dark {
  .dashboard {
    .page-header {
      h1 {
        color: #fff;
      }
      
      p {
        color: #a6a6a6;
      }
    }
    
    .stat-card {
      .stat-content {
        .stat-info {
          .stat-value {
            color: #fff;
          }
          
          .stat-label {
            color: #a6a6a6;
          }
        }
      }
    }
  }
}

// 响应式设计
@media (max-width: 768px) {
  .dashboard {
    .stats-row {
      .el-col {
        margin-bottom: 16px;
      }
    }
    
    .charts-row {
      .el-col {
        margin-bottom: 16px;
      }
    }
  }
}
</style>
