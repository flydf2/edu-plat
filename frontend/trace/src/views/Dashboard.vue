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

    <!-- 调试信息 -->
    <el-card class="debug-card" v-if="isDevelopment">
      <template #header>
        <div class="card-header">
          <span>调试信息</span>
        </div>
      </template>
      
      <div class="debug-content">
        <p><strong>加载状态:</strong> {{ loading }}</p>
        <p><strong>时间范围:</strong> {{ startTime }} - {{ endTime }}</p>
        <p><strong>时间范围(微秒):</strong> {{ startTime * 1000 }} - {{ endTime * 1000 }}</p>
        <p><strong>概览数据:</strong> {{ analyticsStore.overview ? '有数据' : '无数据' }}</p>
        <p><strong>概览数据详情:</strong> {{ JSON.stringify(analyticsStore.overview) }}</p>
        <p><strong>服务数据:</strong> {{ analyticsStore.services.length }} 条</p>
        <p><strong>服务数据详情:</strong> {{ JSON.stringify(analyticsStore.services.slice(0, 2)) }}</p>
        <p><strong>PV数据:</strong> {{ analyticsStore.pvData ? '有数据' : '无数据' }}</p>
        <p><strong>PV数据详情:</strong> {{ analyticsStore.pvData ? `${analyticsStore.pvData.points?.length || 0} 个数据点` : '无数据' }}</p>
        <p><strong>PV数据点:</strong> {{ analyticsStore.pvData ? JSON.stringify(analyticsStore.pvData.points?.slice(0, 3)) : '无数据' }}</p>
        <p><strong>UV数据:</strong> {{ analyticsStore.uvData ? '有数据' : '无数据' }}</p>
        <p><strong>UV数据详情:</strong> {{ analyticsStore.uvData ? `${analyticsStore.uvData.points?.length || 0} 个数据点` : '无数据' }}</p>
        <p><strong>响应时间数据:</strong> {{ analyticsStore.durationData ? '有数据' : '无数据' }}</p>
        <p><strong>响应时间数据详情:</strong> {{ analyticsStore.durationData ? `${analyticsStore.durationData.points?.length || 0} 个数据点` : '无数据' }}</p>
        <p><strong>响应时间数据点:</strong> {{ analyticsStore.durationData ? JSON.stringify(analyticsStore.durationData.points?.slice(0, 3)) : '无数据' }}</p>
        <p><strong>成功率数据:</strong> {{ analyticsStore.successRateData ? '有数据' : '无数据' }}</p>
        <p><strong>成功率数据详情:</strong> {{ analyticsStore.successRateData ? `${analyticsStore.successRateData.points?.length || 0} 个数据点` : '无数据' }}</p>
        <p><strong>成功率数据点:</strong> {{ analyticsStore.successRateData ? JSON.stringify(analyticsStore.successRateData.points?.slice(0, 3)) : '无数据' }}</p>
        <p><strong>错误率数据:</strong> {{ analyticsStore.errorRateData ? '有数据' : '无数据' }}</p>
        <p><strong>错误率数据详情:</strong> {{ analyticsStore.errorRateData ? `${analyticsStore.errorRateData.points?.length || 0} 个数据点` : '无数据' }}</p>
        <p><strong>错误率数据点:</strong> {{ analyticsStore.errorRateData ? JSON.stringify(analyticsStore.errorRateData.points?.slice(0, 3)) : '无数据' }}</p>
        <p><strong>概览统计计算:</strong> {{ overviewStats.length }} 项</p>
        <p><strong>Store 查询参数:</strong> {{ JSON.stringify(analyticsStore.queryParams) }}</p>
        <p><strong>当前图表指标:</strong> {{ pvUvMetric }}</p>
        <p><strong>图表数据:</strong> {{ chartData ? `${chartData.points?.length || 0} 个数据点` : '无数据' }}</p>
        <p><strong>图表数据详情:</strong> {{ chartData ? JSON.stringify(chartData) : '无数据' }}</p>
        <p><strong>图表配置:</strong> {{ pvUvChartOption ? '已生成' : '未生成' }}</p>
        <p><strong>图表配置详情:</strong> {{ pvUvChartOption ? JSON.stringify(pvUvChartOption) : '无配置' }}</p>
        <p><strong>ECharts 组件状态:</strong> {{ typeof VueECharts !== 'undefined' ? '已加载' : '未加载' }}</p>
        <p><strong>图表容器状态:</strong> {{ chartData && chartData.points && chartData.points.length > 0 ? '有数据，应该显示图表' : '无数据，显示提示信息' }}</p>
      </div>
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
            <div v-if="!chartData" class="no-data">
              <p>图表数据为空</p>
              <p>PV数据: {{ pvData ? '有数据' : '无数据' }}</p>
              <p>UV数据: {{ uvData ? '有数据' : '无数据' }}</p>
              <p>当前指标: {{ pvUvMetric }}</p>
              <p>PV数据详情: {{ JSON.stringify(pvData) }}</p>
              <p>UV数据详情: {{ JSON.stringify(uvData) }}</p>
            </div>
            <div v-else-if="!chartData.points || chartData.points.length === 0" class="no-data">
              <p>图表数据点为空</p>
              <p>数据点数量: {{ chartData.points?.length || 0 }}</p>
              <p>chartData 详情: {{ JSON.stringify(chartData) }}</p>
            </div>
            <VueECharts
              v-else
              :option="pvUvChartOption"
              :style="{ height: '300px' }"
            />
            
            <!-- 测试图表 - 已隐藏 -->
            <!-- <div class="test-chart" style="margin-top: 20px; border: 1px solid #ddd; padding: 20px;">
              <h4>测试图表 - 使用实际数据</h4>
              <div v-if="chartData && chartData.points && chartData.points.length > 0">
                <p>数据点数量: {{ chartData.points.length }}</p>
                <p>第一个数据点: {{ JSON.stringify(chartData.points[0]) }}</p>
                <VueECharts
                  :option="{
                    xAxis: { type: 'category', data: chartData.points.map(p => formatMicroTime(p.timestamp, 'MM-DD HH:mm')) },
                    yAxis: { type: 'value' },
                    series: [{ data: chartData.points.map(p => p.value), type: 'line' }]
                  }"
                  :style="{ height: '200px' }"
                />
              </div>
              <div v-else>
                <p>没有数据可以显示</p>
              </div>
            </div> -->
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
            <div v-if="!servicesData || servicesData.length === 0" class="no-data">
              <p>服务数据为空</p>
              <p>服务数据数量: {{ servicesData ? servicesData.length : 0 }}</p>
            </div>
            <VueECharts
              v-else
              :option="servicesChartOption"
              :style="{ height: '300px' }"
            />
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
            <!-- 数据状态显示 -->
            <!-- <div style="margin-bottom: 20px; padding: 10px; background: #f5f5f5; border-radius: 4px;">
              <h4>响应时间数据状态</h4>
              <p>durationData 存在: {{ !!durationData }}</p>
              <p>durationData.points 存在: {{ !!(durationData && durationData.points) }}</p>
              <p>数据点数量: {{ durationData && durationData.points ? durationData.points.length : 0 }}</p>
              <p>第一个数据点: {{ durationData && durationData.points && durationData.points.length > 0 ? JSON.stringify(durationData.points[0]) : '无数据' }}</p>
              <p>图表配置: {{ durationChartOption ? '已生成' : '未生成' }}</p>
              <p>原始 analyticsStore.durationData: {{ JSON.stringify(analyticsStore.durationData) }}</p>
            </div> -->
            
            <div v-if="!durationData || !durationData.points || durationData.points.length === 0" class="no-data">
              <p>响应时间数据为空</p>
              <p>数据点数量: {{ durationData ? (durationData.points ? durationData.points.length : 0) : 0 }}</p>
            </div>
            <VueECharts
              v-else
              :option="durationChartOption"
              :style="{ height: '300px' }"
            />
            
            <!-- 测试图表 - 已隐藏 -->
            <!-- <div class="test-chart" style="margin-top: 20px; border: 1px solid #ddd; padding: 20px;">
              <h4>响应时间测试图表 - 使用实际数据</h4>
              <div v-if="durationData && durationData.points && durationData.points.length > 0">
                <p>数据点数量: {{ durationData.points.length }}</p>
                <p>第一个数据点: {{ JSON.stringify(durationData.points[0]) }}</p>
                <VueECharts
                  :option="{
                    xAxis: { type: 'category', data: durationData.points.map(p => formatMicroTime(p.timestamp, 'MM-DD HH:mm')) },
                    yAxis: { type: 'value', name: '响应时间(ms)' },
                    series: [{ data: durationData.points.map(p => p.value), type: 'line' }]
                  }"
                  :style="{ height: '200px' }"
                />
              </div>
              <div v-else>
                <p>没有响应时间数据可以显示</p>
              </div>
            </div> -->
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
            <!-- 数据状态显示 -->
            <!-- <div style="margin-bottom: 20px; padding: 10px; background: #f5f5f5; border-radius: 4px;">
              <h4>成功率数据状态</h4>
              <p>successRateData 存在: {{ !!successRateData }}</p>
              <p>successRateData.points 存在: {{ !!(successRateData && successRateData.points) }}</p>
              <p>successRateData 数据点数量: {{ successRateData && successRateData.points ? successRateData.points.length : 0 }}</p>
              <p>errorRateData 存在: {{ !!analyticsStore.errorRateData }}</p>
              <p>errorRateData.points 存在: {{ !!(analyticsStore.errorRateData && analyticsStore.errorRateData.points) }}</p>
              <p>errorRateData 数据点数量: {{ analyticsStore.errorRateData && analyticsStore.errorRateData.points ? analyticsStore.errorRateData.points.length : 0 }}</p>
              <p>图表配置: {{ successRateChartOption ? '已生成' : '未生成' }}</p>
              <p>原始 analyticsStore.successRateData: {{ JSON.stringify(analyticsStore.successRateData) }}</p>
              <p>原始 analyticsStore.errorRateData: {{ JSON.stringify(analyticsStore.errorRateData) }}</p>
            </div> -->
            
            <div v-if="(!successRateData || !successRateData.points || successRateData.points.length === 0) && (!analyticsStore.errorRateData || !analyticsStore.errorRateData.points || analyticsStore.errorRateData.points.length === 0)" class="no-data">
              <p>成功率数据和错误率数据都为空</p>
              <p>成功率数据点数量: {{ successRateData ? (successRateData.points ? successRateData.points.length : 0) : 0 }}</p>
              <p>错误率数据点数量: {{ analyticsStore.errorRateData ? (analyticsStore.errorRateData.points ? analyticsStore.errorRateData.points.length : 0) : 0 }}</p>
            </div>
            <VueECharts
              v-else
              :option="successRateChartOption"
              :style="{ height: '300px' }"
            />
            
            <!-- 测试图表 - 已隐藏 -->
            <!-- <div class="test-chart" style="margin-top: 20px; border: 1px solid #ddd; padding: 20px;">
              <h4>成功率测试图表 - 使用实际数据</h4>
              <div v-if="(successRateData && successRateData.points && successRateData.points.length > 0) || (analyticsStore.errorRateData && analyticsStore.errorRateData.points && analyticsStore.errorRateData.points.length > 0)">
                <p>成功率数据: {{ successRateData ? `${successRateData.points?.length || 0} 个数据点` : '无数据' }}</p>
                <p>错误率数据: {{ analyticsStore.errorRateData ? `${analyticsStore.errorRateData.points?.length || 0} 个数据点` : '无数据' }}</p>
                <p>使用的数据源: {{ successRateData && successRateData.points && successRateData.points.length > 0 ? '成功率数据' : '错误率数据' }}</p>
                
                <div v-if="successRateData && successRateData.points && successRateData.points.length > 0">
                  <p>第一个成功率数据点: {{ JSON.stringify(successRateData.points[0]) }}</p>
                  <VueECharts
                    :option="{
                      xAxis: { type: 'category', data: successRateData.points.map(p => formatMicroTime(p.timestamp, 'MM-DD HH:mm')) },
                      yAxis: { type: 'value', name: '成功率(%)', max: 100 },
                      series: [{ data: successRateData.points.map(p => p.value * 100), type: 'line' }]
                    }"
                    :style="{ height: '200px' }"
                  />
                </div>
                
                <div v-else-if="analyticsStore.errorRateData && analyticsStore.errorRateData.points && analyticsStore.errorRateData.points.length > 0">
                  <p>第一个错误率数据点: {{ JSON.stringify(analyticsStore.errorRateData.points[0]) }}</p>
                  <VueECharts
                    :option="{
                      xAxis: { type: 'category', data: analyticsStore.errorRateData.points.map(p => formatMicroTime(p.timestamp, 'MM-DD HH:mm')) },
                      yAxis: { type: 'value', name: '成功率(%)', max: 100 },
                      series: [{ data: analyticsStore.errorRateData.points.map(p => (1 - p.value) * 100), type: 'line' }]
                    }"
                    :style="{ height: '200px' }"
                  />
                </div>
              </div>
              <div v-else>
                <p>没有成功率或错误率数据可以显示</p>
              </div>
            </div> -->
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
import VueECharts from 'vue-echarts';
import { registerECharts, defaultChartOptions, type EChartsOption } from '@/utils/echarts';
import { useAnalyticsStore } from '@/stores/analytics';
import TimeRangePicker from '@/components/common/TimeRangePicker.vue';
import { formatDuration, formatMicroTime } from '@/utils/time';
import { getServiceColor, getDurationColor } from '@/utils/color';
import { ElMessage } from 'element-plus';
import type { TimeSeriesPoint } from '@/types';

// 注册 ECharts 组件
registerECharts();

const router = useRouter();
const analyticsStore = useAnalyticsStore();

// 状态
const loading = ref(false);
const startTime = ref(0);
const endTime = ref(0);
const pvUvMetric = ref('pv');
// 环境变量状态 - 使用Vite提供的import.meta.env替代process.env以避免TypeScript错误
const isDevelopment = ref(import.meta.env.MODE === 'development');

// 计算属性
const overviewStats = computed(() => {
  const overview = analyticsStore.overview;
  
  // 添加调试信息
  console.log('计算 overviewStats, overview:', overview);
  console.log('overview 类型:', typeof overview);
  console.log('overview 是否为 null:', overview === null);
  console.log('overview 是否为 undefined:', overview === undefined);
  
  if (!overview) {
    console.log('overview 为空，返回空数组');
    return [];
  }
  
  // 处理边界情况：当总链路数为0时
  const isEmptyData = overview.totalTraces === 0;
  
  const stats = [
    {
      label: '总链路数',
      value: overview.totalTraces.toLocaleString(),
      icon: View,
      type: 'primary'
    },
    {
      label: '成功率',
      value: isEmptyData ? '0.0%' : `${(overview.successRate * 100).toFixed(1)}%`,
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
      value: isEmptyData ? '0.0%' : `${(overview.errorRate * 100).toFixed(1)}%`,
      icon: WarningFilled,
      type: 'danger'
    }
  ];
  
  console.log('计算出的 stats:', stats);
  return stats;
});

const servicesData = computed(() => {
  const data = analyticsStore.filteredServices;
  console.log('计算 servicesData:', data);
  return data;
});

const pvData = computed(() => {
  const data = analyticsStore.pvData;
  console.log('计算 pvData:', data);
  
  // 如果数据是数组格式，取第一个元素
  if (Array.isArray(data) && data.length > 0) {
    console.log('pvData 是数组，取第一个元素:', data[0]);
    return data[0];
  }
  
  // 如果数据是对象格式，直接返回
  if (data && typeof data === 'object' && data.points) {
    console.log('pvData 是对象，直接返回:', data);
    return data;
  }
  
  console.log('pvData 格式无效:', data);
  return null;
});

const uvData = computed(() => {
  const data = analyticsStore.uvData;
  console.log('计算 uvData:', data);
  
  // 如果数据是数组格式，取第一个元素
  if (Array.isArray(data) && data.length > 0) {
    console.log('uvData 是数组，取第一个元素:', data[0]);
    return data[0];
  }
  
  // 如果数据是对象格式，直接返回
  if (data && typeof data === 'object' && data.points) {
    console.log('uvData 是对象，直接返回:', data);
    return data;
  }
  
  console.log('uvData 格式无效:', data);
  return null;
});

const durationData = computed(() => {
  const data = analyticsStore.durationData;
  console.log('计算 durationData:', data);
  
  // 如果数据是数组格式，取第一个元素
  if (Array.isArray(data) && data.length > 0) {
    console.log('durationData 是数组，取第一个元素:', data[0]);
    return data[0];
  }
  
  // 如果数据是对象格式，直接返回
  if (data && typeof data === 'object' && data.points) {
    console.log('durationData 是对象，直接返回:', data);
    return data;
  }
  
  console.log('durationData 格式无效:', data);
  return null;
});

const successRateData = computed(() => {
  const data = analyticsStore.successRateData;
  console.log('计算 successRateData:', data);
  
  // 如果数据是数组格式，取第一个元素
  if (Array.isArray(data) && data.length > 0) {
    console.log('successRateData 是数组，取第一个元素:', data[0]);
    return data[0];
  }
  
  // 如果数据是对象格式，直接返回
  if (data && typeof data === 'object' && data.points) {
    console.log('successRateData 是对象，直接返回:', data);
    return data;
  }
  
  console.log('successRateData 格式无效:', data);
  return null;
});

const chartData = computed(() => {
  const data = pvUvMetric.value === 'pv' ? pvData.value : uvData.value;
  console.log('计算 chartData:', {
    metric: pvUvMetric.value,
    pvData: pvData.value,
    uvData: uvData.value,
    result: data
  });
  return data;
});

// 图表配置
const pvUvChartOption = computed<EChartsOption>(() => {
  console.log('计算 pvUvChartOption, chartData:', chartData.value);
  
  if (!chartData.value) {
    console.log('chartData 为空，返回空配置');
    return {};
  }
  
  console.log('chartData 详情:', {
    metricName: chartData.value.metricName,
    pointsCount: chartData.value.points?.length || 0,
    points: chartData.value.points
  });
  
  if (!chartData.value.points || chartData.value.points.length === 0) {
    console.log('chartData.points 为空，返回空配置');
    return {};
  }
  
  const xAxisData = chartData.value.points.map((p: TimeSeriesPoint) => {
    const formatted = formatMicroTime(p.timestamp, 'MM-DD HH:mm');
    console.log('时间格式化:', { timestamp: p.timestamp, formatted });
    return formatted;
  });
  
  const seriesData = chartData.value.points.map((p: TimeSeriesPoint) => {
    console.log('数据点:', { timestamp: p.timestamp, value: p.value });
    return p.value;
  });
  
  console.log('图表数据:', { xAxisData, seriesData });
  
  const option = {
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    tooltip: {
      trigger: 'axis'
    },
    xAxis: {
      type: 'category',
      data: xAxisData
    },
    yAxis: {
      type: 'value'
    },
    series: [
      {
        name: pvUvMetric.value === 'pv' ? 'PV' : 'UV',
        type: 'line',
        data: seriesData
      }
    ]
  };
  
  console.log('生成的图表配置:', option);
  return option;
});

const servicesChartOption = computed<EChartsOption>(() => {
  if (!servicesData.value || servicesData.value.length === 0) return {};
  
  return {
    ...defaultChartOptions,
    tooltip: {
      ...defaultChartOptions.tooltip,
      trigger: 'item',
      formatter: '{b}: {c} ({d}%)'
    },
    legend: {
      orient: 'vertical',
      left: 'left',
      textStyle: { color: '#666' }
    },
    series: [
      {
        type: 'pie',
        radius: '60%',
        center: ['50%', '50%'],
        data: servicesData.value.map(service => ({
          name: service.serviceName,
          value: service.totalSpans,
          itemStyle: {
            color: getServiceColor(service.serviceName)
          }
        })),
        label: {
          show: true,
          formatter: '{b}\n{d}%'
        },
        emphasis: {
          itemStyle: {
            shadowBlur: 10,
            shadowOffsetX: 0,
            shadowColor: 'rgba(0, 0, 0, 0.5)'
          }
        }
      }
    ]
  };
});

const durationChartOption = computed<EChartsOption>(() => {
  if (!durationData.value || !durationData.value.points || durationData.value.points.length === 0) {
    console.log('响应时间数据为空或无效');
    return {};
  }
  
  console.log('生成响应时间图表配置，数据:', durationData.value);
  
  const xAxisData = durationData.value.points.map((p: TimeSeriesPoint) => formatMicroTime(p.timestamp, 'MM-DD HH:mm'));
  const seriesData = durationData.value.points.map((p: TimeSeriesPoint) => p.value); // 直接使用值，因为已经是毫秒单位
  
  console.log('响应时间图表数据:', { xAxisData, seriesData });
  console.log('原始数据点:', durationData.value.points);
  
  return {
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    tooltip: {
      trigger: 'axis',
      formatter: function(params: any) {
        const data = params[0];
        return `${data.name}<br/>响应时间: ${data.value.toFixed(2)}ms`;
      }
    },
    xAxis: {
      type: 'category',
      data: xAxisData
    },
    yAxis: {
      type: 'value',
      name: '响应时间(ms)'
    },
    series: [
      {
        name: '响应时间',
        type: 'line',
        data: seriesData
      }
    ]
  };
});

const successRateChartOption = computed<EChartsOption>(() => {
  // 首先尝试使用成功率数据
  let dataSource = successRateData.value;
  let dataType = 'success_rate';
  
  // 如果成功率数据为空，尝试使用错误率数据计算成功率
  if (!dataSource || !dataSource.points || dataSource.points.length === 0) {
    console.log('成功率数据为空，尝试使用错误率数据');
    dataSource = analyticsStore.errorRateData;
    dataType = 'error_rate';
  }
  
  if (!dataSource || !dataSource.points || dataSource.points.length === 0) {
    console.log('成功率数据和错误率数据都为空');
    return {};
  }
  
  console.log('生成成功率图表配置，数据源:', dataSource);
  console.log('数据类型:', dataType);
  
  const xAxisData = dataSource.points.map((p: TimeSeriesPoint) => formatMicroTime(p.timestamp, 'MM-DD HH:mm'));
  let seriesData;
  
  if (dataType === 'success_rate') {
    // 成功率数据：转换为百分比
    seriesData = dataSource.points.map((p: TimeSeriesPoint) => p.value * 100);
    console.log('使用成功率数据，转换为百分比');
  } else {
    // 错误率数据：计算成功率 (1 - 错误率) * 100
    seriesData = dataSource.points.map((p: TimeSeriesPoint) => (1 - p.value) * 100);
    console.log('使用错误率数据，计算成功率');
  }
  
  console.log('成功率图表数据:', { xAxisData, seriesData });
  console.log('原始数据点:', dataSource.points);
  console.log('转换后的百分比数据:', seriesData);
  
  return {
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    tooltip: {
      trigger: 'axis',
      formatter: function(params: any) {
        const data = params[0];
        return `${data.name}<br/>成功率: ${data.value.toFixed(1)}%`;
      }
    },
    xAxis: {
      type: 'category',
      data: xAxisData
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
        data: seriesData
      }
    ]
  };
});

// 方法
const handleTimeChange = (start: number, end: number) => {
  console.log('handleTimeChange 被调用:', { start, end });
  console.log('当前时间值:', { startTime: startTime.value, endTime: endTime.value });
  
  // 只有在时间值真正改变时才更新
  if (start !== startTime.value || end !== endTime.value) {
    startTime.value = start;
    endTime.value = end;
    console.log('时间值已更新');
  } else {
    console.log('时间值未改变，跳过更新');
  }
};

const handleTimeApply = async (start: number, end: number) => {
  startTime.value = start;
  endTime.value = end;
  
  try {
    loading.value = true;
    
    // 转换时间戳：前端使用毫秒，后端期望微秒
    const startMicroseconds = start * 1000;
    const endMicroseconds = end * 1000;
    
    analyticsStore.setTimeRange(startMicroseconds, endMicroseconds);
    
    // 添加调试信息
    console.log('开始获取数据...');
    console.log('时间范围 (毫秒):', { start, end });
    console.log('时间范围 (微秒):', { startMicroseconds, endMicroseconds });
    console.log('Store 查询参数:', analyticsStore.queryParams);
    
    // 使用综合数据获取方法，避免多次API调用
    const result = await analyticsStore.fetchComprehensiveData(true);
    console.log('API 调用结果:', result);
    
    // 添加调试信息
    console.log('数据获取完成');
    console.log('概览数据:', analyticsStore.overview);
    console.log('服务数据:', analyticsStore.services);
    console.log('PV数据:', analyticsStore.pvData);
    console.log('PV数据详情:', JSON.stringify(analyticsStore.pvData));
    console.log('UV数据:', analyticsStore.uvData);
    console.log('UV数据详情:', JSON.stringify(analyticsStore.uvData));
    console.log('响应时间数据:', analyticsStore.durationData);
    console.log('成功率数据:', analyticsStore.successRateData);
    
    // 验证数据是否正确设置
    if (!analyticsStore.overview) {
      console.warn('概览数据未设置');
    }
    if (!analyticsStore.services || analyticsStore.services.length === 0) {
      console.warn('服务数据未设置');
    }
    
  } catch (error) {
    console.error('获取数据失败:', error);
    // 显示错误提示
    ElMessage.error(`获取数据失败: ${error instanceof Error ? error.message : '未知错误'}`);
  } finally {
    loading.value = false;
  }
};

const refreshData = async () => {
  if (!startTime.value || !endTime.value) return;
  
  try {
    loading.value = true;
    // 使用综合数据获取方法
    await analyticsStore.fetchComprehensiveData(true);
  } catch (error) {
    console.error('刷新数据失败:', error);
    ElMessage.error('刷新数据失败，请重试');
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
  // 当总链路数为0时，即使成功率为0也不应该显示为红色
  const overview = analyticsStore.overview;
  if (overview && overview.totalTraces === 0) return '#d9d9d9';
  return '#f5222d';
};

// 初始化
onMounted(async () => {
  // 设置默认时间范围（最近24小时）
  const now = Date.now();
  const start = now - 24 * 60 * 60 * 1000;
  
  startTime.value = start;
  endTime.value = now;
  
  // 转换时间戳：前端使用毫秒，后端期望微秒
  const startMicroseconds = start * 1000;
  const endMicroseconds = now * 1000;
  
  analyticsStore.setTimeRange(startMicroseconds, endMicroseconds);
  
  try {
    loading.value = true;
    console.log('初始化开始获取数据...');
    console.log('初始时间范围 (毫秒):', { start, end: now });
    console.log('初始时间范围 (微秒):', { startMicroseconds, endMicroseconds });
    
    // 使用综合数据获取方法
    await analyticsStore.fetchComprehensiveData(true);
    
    console.log('初始化数据获取完成');
    console.log('概览数据:', analyticsStore.overview);
    console.log('服务数据:', analyticsStore.services);
    
  } catch (error) {
    console.error('初始化数据失败:', error);
    ElMessage.error('初始化数据失败，请重试');
  } finally {
    loading.value = false;
  }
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

  .debug-card {
    margin-bottom: 24px;
    
    .debug-content {
      font-family: monospace;
      font-size: 12px;
      
      p {
        margin: 4px 0;
        padding: 2px 0;
        border-bottom: 1px solid #f0f0f0;
      }
    }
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
        
        .no-data {
          text-align: center;
          color: #909399;
          
          p {
            margin: 8px 0;
            font-size: 14px;
          }
        }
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
