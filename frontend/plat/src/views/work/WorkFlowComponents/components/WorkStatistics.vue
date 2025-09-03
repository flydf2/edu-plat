<template>
  <div class="work-statistics">
    <div class="section-header">
      <h4>📊 工作统计</h4>
      <div class="section-actions">
        <el-select v-model="timeRange" placeholder="时间范围" size="small" @change="handleTimeRangeChange">
          <el-option label="最近7天" value="7d" />
          <el-option label="最近30天" value="30d" />
          <el-option label="最近90天" value="90d" />
          <el-option label="本年度" value="year" />
        </el-select>
        <el-button size="small" @click="refreshStatistics" :loading="refreshing">
          <el-icon><Refresh /></el-icon>
          刷新
        </el-button>
        <el-button size="small" @click="exportStatistics">
          <el-icon><Download /></el-icon>
          导出
        </el-button>
      </div>
    </div>
    
    <div v-if="loading" class="loading-container">
      <el-skeleton :rows="4" animated />
    </div>
    
    <div v-else class="statistics-content">
      <!-- 核心指标卡片 -->
      <div class="core-metrics">
        <div class="metric-card primary">
          <div class="metric-icon">📚</div>
          <div class="metric-content">
            <div class="metric-value">{{ statistics.totalCourses }}</div>
            <div class="metric-label">总课程数</div>
            <div class="metric-change" :class="getChangeClass(statistics.courseChange)">
              {{ formatChange(statistics.courseChange) }}
            </div>
          </div>
        </div>
        
        <div class="metric-card success">
          <div class="metric-icon">✅</div>
          <div class="metric-content">
            <div class="metric-value">{{ statistics.completedCourses }}</div>
            <div class="metric-label">已完成课程</div>
            <div class="metric-change" :class="getChangeClass(statistics.completionChange)">
              {{ formatChange(statistics.completionChange) }}
            </div>
          </div>
        </div>
        
        <div class="metric-card warning">
          <div class="metric-icon">⏱️</div>
          <div class="metric-content">
            <div class="metric-value">{{ statistics.totalHours }}</div>
            <div class="metric-label">总教学时长</div>
            <div class="metric-change" :class="getChangeClass(statistics.hoursChange)">
              {{ formatChange(statistics.hoursChange) }}
            </div>
          </div>
        </div>
        
        <div class="metric-card info">
          <div class="metric-icon">⭐</div>
          <div class="metric-content">
            <div class="metric-value">{{ statistics.avgRating }}</div>
            <div class="metric-label">平均评分</div>
            <div class="metric-change" :class="getChangeClass(statistics.ratingChange)">
              {{ formatChange(statistics.ratingChange) }}
            </div>
          </div>
        </div>
      </div>
      
      <!-- 图表区域 -->
      <div class="charts-section">
        <div class="chart-container">
          <h5>课程完成趋势</h5>
          <div class="chart-placeholder">
            <el-empty description="图表功能开发中">
              <el-button size="small" @click="showChartDemo">查看示例</el-button>
            </el-empty>
          </div>
        </div>
        
        <div class="chart-container">
          <h5>工作时间分布</h5>
          <div class="chart-placeholder">
            <el-empty description="图表功能开发中">
              <el-button size="small" @click="showChartDemo">查看示例</el-button>
            </el-empty>
          </div>
        </div>
      </div>
      
      <!-- 详细统计表格 -->
      <div class="detailed-stats">
        <h5>详细统计</h5>
        <el-table :data="detailedStats" stripe style="width: 100%">
          <el-table-column prop="category" label="分类" width="120" />
          <el-table-column prop="count" label="数量" width="100" />
          <el-table-column prop="percentage" label="占比" width="100">
            <template #default="scope">
              <el-progress 
                :percentage="scope.row.percentage" 
                :stroke-width="8"
                :show-text="false"
              />
              <span class="progress-text">{{ scope.row.percentage }}%</span>
            </template>
          </el-table-column>
          <el-table-column prop="change" label="变化" width="100">
            <template #default="scope">
              <span :class="getChangeClass(scope.row.change)">
                {{ formatChange(scope.row.change) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column prop="trend" label="趋势" width="120">
            <template #default="scope">
              <el-tag :type="getTrendType(scope.row.trend)" size="small">
                {{ getTrendText(scope.row.trend) }}
              </el-tag>
            </template>
          </el-table-column>
        </el-table>
      </div>
      
      <!-- 排行榜 -->
      <div class="leaderboard-section">
        <h5>本月排行榜</h5>
        <div class="leaderboard-list">
          <div 
            v-for="(item, index) in leaderboard" 
            :key="item.user_id"
            class="leaderboard-item"
            :class="{ 'top3': index < 3 }"
          >
            <div class="rank">{{ index + 1 }}</div>
            <div class="user-info">
              <el-avatar :size="32" :src="item.avatar_url" />
              <span class="username">{{ item.username }}</span>
            </div>
            <div class="score">{{ item.score }}分</div>
            <div class="achievements">{{ item.achievements }}个成就</div>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 图表示例对话框 -->
    <el-dialog
      v-model="chartDemoVisible"
      title="图表示例"
      width="800px"
      :close-on-click-modal="false"
    >
      <div class="chart-demo">
        <p>这里将展示实际的图表内容，包括：</p>
        <ul>
          <li>课程完成趋势折线图</li>
          <li>工作时间分布饼图</li>
          <li>评分分布柱状图</li>
          <li>收入统计面积图</li>
        </ul>
        <p>建议使用 ECharts 或 Chart.js 等图表库来实现。</p>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue';
import { Refresh, Download } from '@element-plus/icons-vue';
import { ElMessage } from 'element-plus';

interface WorkStatistics {
  totalCourses: number;
  completedCourses: number;
  totalHours: number;
  avgRating: number;
  courseChange: number;
  completionChange: number;
  hoursChange: number;
  ratingChange: number;
}

interface DetailedStat {
  category: string;
  count: number;
  percentage: number;
  change: number;
  trend: 'up' | 'down' | 'stable';
}

interface LeaderboardItem {
  user_id: number;
  username: string;
  avatar_url?: string;
  score: number;
  achievements: number;
}

interface Props {
  userId?: number;
  autoLoad?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  autoLoad: true
});

const emit = defineEmits([
  'statistics-loaded',
  'export-statistics'
]);

// 响应式数据
const loading = ref(false);
const refreshing = ref(false);
const timeRange = ref('30d');
const chartDemoVisible = ref(false);

const statistics = reactive<WorkStatistics>({
  totalCourses: 0,
  completedCourses: 0,
  totalHours: 0,
  avgRating: 0,
  courseChange: 0,
  completionChange: 0,
  hoursChange: 0,
  ratingChange: 0
});

const detailedStats = ref<DetailedStat[]>([]);
const leaderboard = ref<LeaderboardItem[]>([]);

// 模拟统计数据
const mockStatistics: WorkStatistics = {
  totalCourses: 156,
  completedCourses: 142,
  totalHours: 2840,
  avgRating: 4.8,
  courseChange: 12.5,
  completionChange: 8.3,
  hoursChange: 15.2,
  ratingChange: 2.1
};

const mockDetailedStats: DetailedStat[] = [
  { category: '数学', count: 45, percentage: 28.8, change: 15.2, trend: 'up' },
  { category: '物理', count: 38, percentage: 24.4, change: 8.7, trend: 'up' },
  { category: '化学', count: 32, percentage: 20.5, change: -2.1, trend: 'down' },
  { category: '英语', count: 25, percentage: 16.0, change: 5.3, trend: 'up' },
  { category: '其他', count: 16, percentage: 10.3, change: 1.2, trend: 'stable' }
];

const mockLeaderboard: LeaderboardItem[] = [
  { user_id: 1, username: '张老师', score: 95, achievements: 12 },
  { user_id: 2, username: '李老师', score: 92, achievements: 10 },
  { user_id: 3, username: '王老师', score: 89, achievements: 9 },
  { user_id: 4, username: '赵老师', score: 87, achievements: 8 },
  { user_id: 5, username: '孙老师', score: 85, achievements: 7 }
];

// 组件挂载时加载数据
onMounted(() => {
  if (props.autoLoad) {
    loadStatistics();
  }
});

// 加载统计数据
const loadStatistics = async () => {
  try {
    loading.value = true;
    
    // 模拟API调用
    await new Promise(resolve => setTimeout(resolve, 1000));
    
    // 这里应该调用实际的API
    // const response = await statisticsAPI.getWorkStatistics({
    //   userId: props.userId,
    //   timeRange: timeRange.value
    // });
    
    Object.assign(statistics, mockStatistics);
    detailedStats.value = mockDetailedStats;
    leaderboard.value = mockLeaderboard;
    
    emit('statistics-loaded', statistics);
    
  } catch (error) {
    console.error('加载统计数据失败:', error);
    ElMessage.error('加载统计数据失败，请重试');
  } finally {
    loading.value = false;
  }
};

// 刷新统计数据
const refreshStatistics = async () => {
  refreshing.value = true;
  await loadStatistics();
  refreshing.value = false;
  ElMessage.success('统计数据已刷新');
};

// 导出统计数据
const exportStatistics = () => {
  try {
    // 这里应该调用实际的导出API
    ElMessage.info('导出功能开发中...');
    emit('export-statistics', { timeRange: timeRange.value, statistics });
  } catch (error) {
    console.error('导出失败:', error);
    ElMessage.error('导出失败，请重试');
  }
};

// 时间范围变化处理
const handleTimeRangeChange = () => {
  loadStatistics();
};

// 显示图表示例
const showChartDemo = () => {
  chartDemoVisible.value = true;
};

// 获取变化样式类
const getChangeClass = (change: number) => {
  if (change > 0) return 'positive';
  if (change < 0) return 'negative';
  return 'neutral';
};

// 格式化变化值
const formatChange = (change: number) => {
  if (change > 0) return `+${change}%`;
  if (change < 0) return `${change}%`;
  return '0%';
};

// 获取趋势类型
const getTrendType = (trend: string) => {
  const typeMap = {
    'up': 'success',
    'down': 'danger',
    'stable': 'info'
  };
  return typeMap[trend as keyof typeof typeMap] || 'info';
};

// 获取趋势文本
const getTrendText = (trend: string) => {
  const textMap = {
    'up': '上升',
    'down': '下降',
    'stable': '稳定'
  };
  return textMap[trend as keyof typeof textMap] || '未知';
};
</script>

<style scoped>
.work-statistics {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 25px;
}

.section-header h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin: 0;
}

.section-actions {
  display: flex;
  gap: 10px;
}

.loading-container {
  padding: 20px;
  text-align: center;
}

.statistics-content {
  display: flex;
  flex-direction: column;
  gap: 30px;
}

/* 核心指标卡片 */
.core-metrics {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.metric-card {
  background-color: white;
  border-radius: 12px;
  padding: 25px;
  display: flex;
  align-items: center;
  gap: 20px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.1);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.metric-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 16px rgba(0,0,0,0.15);
}

.metric-card.primary {
  border-left: 4px solid #1890ff;
}

.metric-card.success {
  border-left: 4px solid #52c41a;
}

.metric-card.warning {
  border-left: 4px solid #faad14;
}

.metric-card.info {
  border-left: 4px solid #722ed1;
}

.metric-icon {
  font-size: 48px;
  flex-shrink: 0;
}

.metric-content {
  flex: 1;
}

.metric-value {
  font-size: 32px;
  font-weight: bold;
  color: #333;
  margin-bottom: 5px;
}

.metric-label {
  font-size: 16px;
  color: #666;
  margin-bottom: 8px;
}

.metric-change {
  font-size: 14px;
  font-weight: bold;
}

.metric-change.positive {
  color: #52c41a;
}

.metric-change.negative {
  color: #ff4d4f;
}

.metric-change.neutral {
  color: #999;
}

/* 图表区域 */
.charts-section {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(400px, 1fr));
  gap: 25px;
}

.chart-container {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  border: 1px solid #e9ecef;
}

.chart-container h5 {
  font-size: 18px;
  font-weight: bold;
  color: #333;
  margin: 0 0 20px 0;
}

.chart-placeholder {
  height: 200px;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* 详细统计表格 */
.detailed-stats {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  border: 1px solid #e9ecef;
}

.detailed-stats h5 {
  font-size: 18px;
  font-weight: bold;
  color: #333;
  margin: 0 0 20px 0;
}

.progress-text {
  margin-left: 10px;
  font-size: 12px;
  color: #1890ff;
  font-weight: bold;
}

/* 排行榜 */
.leaderboard-section {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  border: 1px solid #e9ecef;
}

.leaderboard-section h5 {
  font-size: 18px;
  font-weight: bold;
  color: #333;
  margin: 0 0 20px 0;
}

.leaderboard-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.leaderboard-item {
  display: flex;
  align-items: center;
  gap: 20px;
  padding: 15px;
  border-radius: 8px;
  background-color: #f8f9fa;
  transition: background-color 0.2s ease;
}

.leaderboard-item:hover {
  background-color: #e9ecef;
}

.leaderboard-item.top3 {
  background: linear-gradient(135deg, #fff7e6 0%, #fff2d9 100%);
  border: 1px solid #ffd591;
}

.rank {
  font-size: 20px;
  font-weight: bold;
  color: #1890ff;
  min-width: 30px;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 12px;
  flex: 1;
}

.username {
  font-weight: bold;
  color: #333;
}

.score {
  font-size: 18px;
  font-weight: bold;
  color: #52c41a;
  min-width: 60px;
  text-align: center;
}

.achievements {
  font-size: 14px;
  color: #666;
  min-width: 80px;
  text-align: center;
}

/* 图表示例对话框 */
.chart-demo {
  padding: 20px;
}

.chart-demo ul {
  margin: 15px 0;
  padding-left: 20px;
}

.chart-demo li {
  margin-bottom: 8px;
  color: #666;
}

@media (max-width: 768px) {
  .work-statistics {
    padding: 20px;
  }
  
  .section-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 15px;
  }
  
  .core-metrics {
    grid-template-columns: 1fr;
    gap: 15px;
  }
  
  .metric-card {
    padding: 20px;
  }
  
  .metric-icon {
    font-size: 36px;
  }
  
  .metric-value {
    font-size: 24px;
  }
  
  .charts-section {
    grid-template-columns: 1fr;
    gap: 20px;
  }
  
  .leaderboard-item {
    flex-direction: column;
    text-align: center;
    gap: 10px;
  }
  
  .user-info {
    flex-direction: column;
    gap: 8px;
  }
}
</style>
