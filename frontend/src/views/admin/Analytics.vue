<template>
  <div class="admin-analytics">
    <div class="page-header">
      <h2>平台数据分析</h2>
      <p class="subtitle">全面掌握平台运行状态和用户行为数据</p>
    </div>

    <!-- 时间范围选择器 -->
    <div class="time-range-selector">
      <el-select v-model="timeRange" placeholder="选择时间范围" size="small" @change="fetchAnalyticsData">
        <el-option label="近7天" value="7d"></el-option>
        <el-option label="近30天" value="30d"></el-option>
        <el-option label="近半年" value="6m"></el-option>
        <el-option label="今年" value="year"></el-option>
      </el-select>
    </div>

    <!-- 统计卡片区域 -->
    <div class="stats-cards">
      <el-card class="stat-card">
        <div class="stat-content">
          <p class="stat-label">总用户数</p>
          <h3 class="stat-value">{{ stats.totalUsers }}</h3>
          <p class="stat-change" :class="{ 'positive': stats.userGrowth > 0, 'negative': stats.userGrowth < 0 }">
            {{ stats.userGrowth > 0 ? '+' : '' }}{{ stats.userGrowth }}% 较上期
          </p>
        </div>
        <el-icon class="stat-icon"><User /></el-icon>
      </el-card>

      <el-card class="stat-card">
        <div class="stat-content">
          <p class="stat-label">学生数</p>
          <h3 class="stat-value">{{ stats.studentCount }}</h3>
          <p class="stat-change" :class="{ 'positive': stats.studentCount > 0, 'negative': stats.studentCount < 0 }">
            {{ (stats.studentCount / stats.totalUsers * 100).toFixed(1) }}% 占比
          </p>
        </div>
        <el-icon class="stat-icon"><Users /></el-icon>
      </el-card>

      <el-card class="stat-card">
        <div class="stat-content">
          <p class="stat-label">教师数</p>
          <h3 class="stat-value">{{ stats.teacherCount }}</h3>
          <p class="stat-change" :class="{ 'positive': stats.teacherCount > 0, 'negative': stats.teacherCount < 0 }">
            {{ (stats.teacherCount / stats.totalUsers * 100).toFixed(1) }}% 占比
          </p>
        </div>
        <el-icon class="stat-icon"><Briefcase /></el-icon>
      </el-card>

      <el-card class="stat-card">
        <div class="stat-content">
          <p class="stat-label">总课程数</p>
          <h3 class="stat-value">{{ stats.courseCount }}</h3>
          <p class="stat-change" :class="{ 'positive': stats.courseGrowth > 0, 'negative': stats.courseGrowth < 0 }">
            {{ stats.courseGrowth > 0 ? '+' : '' }}{{ stats.courseGrowth }}% 较上期
          </p>
        </div>
        <el-icon class="stat-icon"><BookOpen /></el-icon>
      </el-card>

      <el-card class="stat-card">
        <div class="stat-content">
          <p class="stat-label">总订单数</p>
          <h3 class="stat-value">{{ stats.orderCount }}</h3>
          <p class="stat-change" :class="{ 'positive': stats.orderCount > 0, 'negative': stats.orderCount < 0 }">
            {{ (stats.orderCount / stats.courseCount).toFixed(1) }} 订单/课程
          </p>
        </div>
        <el-icon class="stat-icon"><ShoppingCart /></el-icon>
      </el-card>

      <el-card class="stat-card">
        <div class="stat-content">
          <p class="stat-label">总收入</p>
          <h3 class="stat-value">¥{{ stats.revenue.toLocaleString() }}</h3>
          <p class="stat-change" :class="{ 'positive': stats.revenueGrowth > 0, 'negative': stats.revenueGrowth < 0 }">
            {{ stats.revenueGrowth > 0 ? '+' : '' }}{{ stats.revenueGrowth }}% 较上期
          </p>
        </div>
        <el-icon class="stat-icon"><Money /></el-icon>
      </el-card>
    </div>

    <!-- 图表区域 -->
    <div class="chart-container">
      <el-card class="chart-card">
        <div class="card-header">
          <h3>平台活跃度趋势</h3>
        </div>
        <div ref="activityChart" class="chart"></div>
      </el-card>

      <el-card class="chart-card">
        <div class="card-header">
          <h3>课程分类分布</h3>
        </div>
        <div ref="categoryChart" class="chart"></div>
      </el-card>

      <el-card class="chart-card">
        <div class="card-header">
          <h3>收入趋势</h3>
        </div>
        <div ref="revenueChart" class="chart"></div>
      </el-card>

      <el-card class="chart-card">
        <div class="card-header">
          <h3>活跃学生分析</h3>
        </div>
        <div ref="studentActivityChart" class="chart"></div>
      </el-card>
    </div>

    <!-- 数据表格区域 -->
    <div class="table-container">
      <el-card class="table-card">
        <div class="card-header">
          <h3>学生活跃度排名</h3>
        </div>
        <el-table v-loading="loading" :data="studentActivity" style="width: 100%">
          <el-table-column prop="rank" label="排名" width="80"></el-table-column>
          <el-table-column prop="name" label="学生姓名" width="120"></el-table-column>
          <el-table-column prop="id" label="学生ID" width="120"></el-table-column>
          <el-table-column prop="courses" label="课程数" width="100"></el-table-column>
          <el-table-column prop="progress" label="完成进度" width="120">
            <template #default="scope">
              <el-progress :percentage="scope.row.progress" :show-text="false" size="small" stroke-width="8" />
              <span class="progress-text">{{ scope.row.progress }}%</span>
            </template>
          </el-table-column>
          <el-table-column prop="lastActive" label="最后活跃时间"></el-table-column>
        </el-table>
      </el-card>

      <el-card class="table-card">
        <div class="card-header">
          <h3>教师活跃度排名</h3>
        </div>
        <el-table v-loading="loading" :data="teacherActivity" style="width: 100%">
          <el-table-column prop="rank" label="排名" width="80"></el-table-column>
          <el-table-column prop="name" label="教师姓名" width="120"></el-table-column>
          <el-table-column prop="id" label="教师ID" width="120"></el-table-column>
          <el-table-column prop="courses" label="课程数" width="100"></el-table-column>
          <el-table-column prop="students" label="学生数" width="100"></el-table-column>
          <el-table-column prop="rating" label="评分" width="100">
            <template #default="scope">
              <div class="rating-container">
                <span class="rating-score">{{ scope.row.rating }}</span>
                <el-rate v-model="scope.row.rating" disabled :max="5" show-score="false" :precision="0.1" class="rating-stars" />
              </div>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue';
import { ElCard, ElTable, ElTableColumn, ElSelect, ElOption, ElProgress, ElRate, ElLoading } from 'element-plus';
import * as echarts from 'echarts';
import { User, Users, Briefcase, BookOpen, ShoppingCart, Money, DataAnalysis } from '@element-plus/icons-vue';
import adminAnalyticsMockAPI from '@/api/mock/admin-analytics-mock';
import type { AnalyticsResponse, AdminAnalyticsStats, ActivityData, CategoryDistribution, RevenueTrend, StudentActivityRank, TeacherActivityRank } from '@/api/mock/admin-analytics-mock';

// 时间范围选择
const timeRange = ref('30d');

// 加载状态
const loading = ref(false);

// 统计数据
const stats = ref<AdminAnalyticsStats>({
  totalUsers: 0,
  studentCount: 0,
  teacherCount: 0,
  courseCount: 0,
  orderCount: 0,
  revenue: 0,
  activeStudents: 0,
  completionRate: 0,
  userGrowth: 0,
  courseGrowth: 0,
  revenueGrowth: 0
});

// 平台活跃度数据
const activityData = ref<ActivityData[]>([]);

// 课程分类分布数据
const categoryDistribution = ref<CategoryDistribution[]>([]);

// 收入趋势数据
const revenueTrend = ref<RevenueTrend[]>([]);

// 学生活跃度排名数据
const studentActivity = ref<StudentActivityRank[]>([]);

// 教师活跃度排名数据
const teacherActivity = ref<TeacherActivityRank[]>([]);

// 图表实例
let activityChart: any = null;
let categoryChart: any = null;
let revenueChart: any = null;
let studentActivityChart: any = null;

// 获取数据分析数据
const fetchAnalyticsData = async () => {
  loading.value = true;
  try {
    const response: AnalyticsResponse = await adminAnalyticsMockAPI.getAnalyticsData({ timeRange: timeRange.value });
    
    // 更新统计数据
    stats.value = response.stats;
    
    // 更新各类数据
    activityData.value = response.activityData;
    categoryDistribution.value = response.categoryDistribution;
    revenueTrend.value = response.revenueTrend;
    studentActivity.value = response.studentActivity;
    teacherActivity.value = response.teacherActivity;
    
    // 更新图表
    updateActivityChart();
    updateCategoryChart();
    updateRevenueChart();
    updateStudentActivityChart();
  } catch (error) {
    console.error('获取分析数据失败:', error);
  } finally {
    loading.value = false;
  }
};

// 初始化平台活跃度图表
const initActivityChart = () => {
  const chartDom = document.querySelector('.chart-container .chart-card:nth-child(1) .chart');
  if (chartDom) {
    activityChart = echarts.init(chartDom);
  }
};

// 初始化课程分类分布图表
const initCategoryChart = () => {
  const chartDom = document.querySelector('.chart-container .chart-card:nth-child(2) .chart');
  if (chartDom) {
    categoryChart = echarts.init(chartDom);
  }
};

// 初始化收入趋势图表
const initRevenueChart = () => {
  const chartDom = document.querySelector('.chart-container .chart-card:nth-child(3) .chart');
  if (chartDom) {
    revenueChart = echarts.init(chartDom);
  }
};

// 初始化学生活跃度分析图表
const initStudentActivityChart = () => {
  const chartDom = document.querySelector('.chart-container .chart-card:nth-child(4) .chart');
  if (chartDom) {
    studentActivityChart = echarts.init(chartDom);
  }
};

// 更新平台活跃度图表
const updateActivityChart = () => {
  if (!activityChart || activityData.value.length === 0) return;
  
  const option = {
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'cross',
        label: {
          backgroundColor: '#6a7985'
        }
      }
    },
    legend: {
      data: ['活跃用户数', '新增课程数', '订单数']
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    xAxis: [
      {
        type: 'category',
        boundaryGap: false,
        data: activityData.value.map(item => item.date.slice(5)) // 只显示月-日
      }
    ],
    yAxis: [
      {
        type: 'value',
        name: '用户/订单',
        min: 0
      }
    ],
    series: [
      {
        name: '活跃用户数',
        type: 'line',
        stack: '总量',
        areaStyle: {},
        emphasis: {
          focus: 'series'
        },
        data: activityData.value.map(item => item.users)
      },
      {
        name: '新增课程数',
        type: 'line',
        stack: '总量',
        areaStyle: {},
        emphasis: {
          focus: 'series'
        },
        data: activityData.value.map(item => item.courses)
      },
      {
        name: '订单数',
        type: 'line',
        stack: '总量',
        areaStyle: {},
        emphasis: {
          focus: 'series'
        },
        data: activityData.value.map(item => item.orders)
      }
    ]
  };
  
  activityChart.setOption(option);
};

// 更新课程分类分布图表
const updateCategoryChart = () => {
  if (!categoryChart || categoryDistribution.value.length === 0) return;
  
  const option = {
    tooltip: {
      trigger: 'item',
      formatter: '{a} <br/>{b}: {c} ({d}%)'
    },
    legend: {
      orient: 'vertical',
      left: 10,
      data: categoryDistribution.value.map(item => item.name)
    },
    series: [
      {
        name: '课程分类',
        type: 'pie',
        radius: ['40%', '70%'],
        avoidLabelOverlap: false,
        itemStyle: {
          borderRadius: 10,
          borderColor: '#fff',
          borderWidth: 2
        },
        label: {
          show: false,
          position: 'center'
        },
        emphasis: {
          label: {
            show: true,
            fontSize: '18',
            fontWeight: 'bold'
          }
        },
        labelLine: {
          show: false
        },
        data: categoryDistribution.value
      }
    ]
  };
  
  categoryChart.setOption(option);
};

// 更新收入趋势图表
const updateRevenueChart = () => {
  if (!revenueChart || revenueTrend.value.length === 0) return;
  
  const option = {
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'shadow'
      },
      formatter: function(params: any) {
        const data = params[0];
        return `${data.name}: ¥${data.value.toLocaleString()}`;
      }
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      data: revenueTrend.value.map(item => item.month)
    },
    yAxis: {
      type: 'value',
      axisLabel: {
        formatter: function(value: number) {
          return `¥${value / 10000}w`;
        }
      }
    },
    series: [
      {
        data: revenueTrend.value.map(item => item.revenue),
        type: 'bar',
        itemStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: '#3b82f6' },
            { offset: 1, color: '#93c5fd' }
          ])
        }
      }
    ]
  };
  
  revenueChart.setOption(option);
};

// 更新学生活跃度分析图表
const updateStudentActivityChart = () => {
  if (!studentActivityChart || studentActivity.value.length === 0) return;
  
  const topStudents = studentActivity.value.slice(0, 5); // 只显示前5名
  
  const option = {
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'shadow'
      }
    },
    legend: {
      data: ['完成进度(%)', '课程数']
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    xAxis: {
      type: 'value',
      axisLabel: {
        formatter: function(value: number) {
          if (value <= 100) return `${value}%`;
          return value;
        }
      },
      max: 120
    },
    yAxis: {
      type: 'category',
      data: topStudents.map(item => item.name)
    },
    series: [
      {
        name: '完成进度(%)',
        type: 'bar',
        stack: 'total',
        emphasis: {
          focus: 'series'
        },
        data: topStudents.map(item => item.progress),
        itemStyle: {
          color: '#4ade80'
        }
      },
      {
        name: '课程数',
        type: 'bar',
        stack: 'total',
        emphasis: {
          focus: 'series'
        },
        data: topStudents.map(item => {
          // 将课程数映射到适当的数值范围
          return item.courses * 12;
        }),
        itemStyle: {
          color: '#a3a3a3'
        }
      }
    ]
  };
  
  studentActivityChart.setOption(option);
};

// 监听窗口大小变化，调整图表大小
const handleResize = () => {
  if (activityChart) activityChart.resize();
  if (categoryChart) categoryChart.resize();
  if (revenueChart) revenueChart.resize();
  if (studentActivityChart) studentActivityChart.resize();
};

// 组件挂载时初始化
onMounted(() => {
  // 初始化图表
  initActivityChart();
  initCategoryChart();
  initRevenueChart();
  initStudentActivityChart();
  
  // 获取数据
  fetchAnalyticsData();
  
  // 添加窗口大小变化监听
  window.addEventListener('resize', handleResize);
});

// 组件卸载时清理
onUnmounted(() => {
  // 销毁图表实例
  if (activityChart) activityChart.dispose();
  if (categoryChart) categoryChart.dispose();
  if (revenueChart) revenueChart.dispose();
  if (studentActivityChart) studentActivityChart.dispose();
  
  // 移除窗口大小变化监听
  window.removeEventListener('resize', handleResize);
});
</script>

<style scoped>
.admin-analytics {
  padding: 20px;
}

.page-header {
  margin-bottom: 24px;
}

.page-header h2 {
  margin: 0;
  font-size: 24px;
  color: #1f2937;
}

.subtitle {
  margin: 8px 0 0 0;
  color: #6b7280;
  font-size: 14px;
}

.time-range-selector {
  margin-bottom: 20px;
}

.stats-cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.stat-card {
  position: relative;
  height: 120px;
}

.stat-content {
  padding: 16px;
}

.stat-label {
  margin: 0;
  color: #6b7280;
  font-size: 14px;
}

.stat-value {
  margin: 8px 0;
  color: #303133;
  font-size: 24px;
  font-weight: bold;
}

.stat-change {
  margin: 0;
  font-size: 12px;
}

.positive {
  color: #67C23A;
}

.negative {
  color: #F56C6C;
}

.stat-icon {
  position: absolute;
  top: 16px;
  right: 16px;
  color: #E4E7ED;
  font-size: 24px;
}

.chart-container {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(500px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.chart-card {
  min-width: 500px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  padding: 0 16px;
}

.card-header h3 {
  margin: 0;
  color: #303133;
  font-size: 16px;
}

.chart {
  width: 100%;
  height: 300px;
}

.table-container {
  display: grid;
  grid-template-columns: 1fr;
  gap: 20px;
}

.table-card {
  overflow-x: auto;
}

.progress-text {
  margin-left: 8px;
  font-size: 12px;
  color: #6b7280;
}

.rating-container {
  display: flex;
  align-items: center;
}

.rating-score {
  margin-right: 8px;
  font-weight: bold;
  color: #f59e0b;
}

.rating-stars {
  transform: scale(0.8);
}

/* 响应式调整 */
@media (max-width: 1200px) {
  .chart-container {
    grid-template-columns: 1fr;
  }
  
  .chart-card {
    min-width: auto;
  }
}

@media (max-width: 768px) {
  .stats-cards {
    grid-template-columns: 1fr;
  }
  
  .admin-analytics {
    padding: 10px;
  }
  
  .chart {
    height: 250px;
  }
}
</style>