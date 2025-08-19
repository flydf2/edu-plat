<template>
  <div class="collect-analytics">
    <div class="page-header">
      <h1>收藏统计/分析</h1>
      <p>查看平台用户收藏内容的统计数据和分析报告</p>
    </div>

    <div class="stats-overview">
      <div class="stat-card">
        <div class="stat-number">{{ totalCollects }}</div>
        <div class="stat-label">总收藏数</div>
        <div class="stat-change" :class="{ positive: collectGrowth > 0, negative: collectGrowth < 0 }">
          {{ collectGrowth > 0 ? '+' : '' }}{{ collectGrowth }}% 较上周
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-number">{{ uniqueUsers }}</div>
        <div class="stat-label">收藏用户数</div>
        <div class="stat-change" :class="{ positive: userGrowth > 0, negative: userGrowth < 0 }">
          {{ userGrowth > 0 ? '+' : '' }}{{ userGrowth }}% 较上周
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-number">{{ avgCollectsPerUser.toFixed(1) }}</div>
        <div class="stat-label">用户平均收藏数</div>
        <div class="stat-change" :class="{ positive: avgGrowth > 0, negative: avgGrowth < 0 }">
          {{ avgGrowth > 0 ? '+' : '' }}{{ avgGrowth }}% 较上周
        </div>
      </div>
    </div>

    <div class="analytics-content">
      <div class="chart-section">
        <h2>收藏趋势</h2>
        <div class="chart-container">
          <div class="chart-placeholder">
            <div class="chart-bar-wrapper">
              <div v-for="(item, index) in collectTrend" :key="index" class="chart-bar-item">
                <div class="chart-bar" :style="{ height: `${item.value * 100 / maxTrendValue}%` }"></div>
                <div class="chart-label">{{ item.date }}</div>
                <div class="chart-value">{{ item.value }}</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="content-section">
        <h2>热门收藏内容</h2>
        <div class="content-table">
          <table>
            <thead>
              <tr>
                <th>排名</th>
                <th>内容标题</th>
                <th>类型</th>
                <th>收藏数</th>
                <th>增长率</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(item, index) in topCollections" :key="index">
                <td>{{ index + 1 }}</td>
                <td>{{ item.title }}</td>
                <td>{{ item.type }}</td>
                <td>{{ item.count }}</td>
                <td>
                  <span :class="{ positive: item.growth > 0, negative: item.growth < 0 }">
                    {{ item.growth > 0 ? '+' : '' }}{{ item.growth }}%
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <div class="user-section">
        <h2>收藏活跃用户</h2>
        <div class="user-table">
          <table>
            <thead>
              <tr>
                <th>排名</th>
                <th>用户名</th>
                <th>用户类型</th>
                <th>收藏数</th>
                <th>活跃度</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(user, index) in activeUsers" :key="index">
                <td>{{ index + 1 }}</td>
                <td>{{ user.username }}</td>
                <td>{{ user.userType }}</td>
                <td>{{ user.collectCount }}</td>
                <td>
                  <div class="activity-bar">
                    <div class="activity-fill" :style="{ width: `${user.activityLevel}%` }"></div>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <div class="type-distribution-section">
        <h2>收藏类型分布</h2>
        <div class="distribution-container">
          <div class="distribution-chart">
            <div class="distribution-circle">
              <svg viewBox="0 0 100 100" class="pie-chart">
                <circle cx="50" cy="50" r="45" fill="none" stroke="#e0e0e0" stroke-width="10" />
                <circle
                  cx="50"
                  cy="50"
                  r="45"
                  fill="none"
                  stroke="#2196f3"
                  stroke-width="10"
                  stroke-dasharray="283"
                  stroke-dashoffset="0"
                  :style="{ transform: 'rotate(-90deg)', transformOrigin: '50% 50%' }"
                />
                <circle
                  cx="50"
                  cy="50"
                  r="45"
                  fill="none"
                  stroke="#4caf50"
                  stroke-width="10"
                  stroke-dasharray="283"
                  stroke-dashoffset="283 - (283 * articlePercentage / 100)"
                  :style="{ transform: 'rotate(-90deg)', transformOrigin: '50% 50%' }"
                />
                <circle
                  cx="50"
                  cy="50"
                  r="45"
                  fill="none"
                  stroke="#ff9800"
                  stroke-width="10"
                  stroke-dasharray="283"
                  stroke-dashoffset="283 - ((coursePercentage + articlePercentage) * 283 / 100)"
                  :style="{ transform: 'rotate(-90deg)', transformOrigin: '50% 50%' }"
                />
                <text x="50" y="45" text-anchor="middle" font-size="14">课程</text>
                <text x="50" y="60" text-anchor="middle" font-size="24" font-weight="bold">{{ coursePercentage }}%</text>
              </svg>
            </div>
            <div class="distribution-legend">
              <div class="legend-item">
                <span class="legend-color course-color"></span>
                <span>课程: {{ courseCount }}</span>
              </div>
              <div class="legend-item">
                <span class="legend-color article-color"></span>
                <span>文章: {{ articleCount }}</span>
              </div>
              <div class="legend-item">
                <span class="legend-color video-color"></span>
                <span>视频: {{ videoCount }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue';

// 模拟数据
const totalCollects = ref(12856);
const uniqueUsers = ref(4321);
const avgCollectsPerUser = ref(2.98);
const collectGrowth = ref(7.5);
const userGrowth = ref(3.2);
const avgGrowth = ref(4.1);

// 收藏趋势数据
const collectTrend = ref([
  { date: '周一', value: 1850 },
  { date: '周二', value: 1720 },
  { date: '周三', value: 2100 },
  { date: '周四', value: 1980 },
  { date: '周五', value: 2250 },
  { date: '周六', value: 2530 },
  { date: '周日', value: 2320 },
]);

// 热门收藏内容
const topCollections = ref([
  { title: 'JavaScript高级编程技巧', type: '课程', count: 1240, growth: 12.5 },
  { title: 'Vue3组件设计指南', type: '文章', count: 1080, growth: 8.3 },
  { title: 'React Hooks实战案例', type: '课程', count: 950, growth: 15.2 },
  { title: 'TypeScript类型系统深入解析', type: '文章', count: 870, growth: 5.7 },
  { title: '前端性能优化实战', type: '课程', count: 790, growth: -2.1 },
  { title: 'Node.js微服务架构', type: '文章', count: 750, growth: 9.8 },
  { title: 'WebAssembly入门教程', type: '课程', count: 680, growth: 22.4 },
  { title: 'CSS Grid布局完全指南', type: '文章', count: 620, growth: 3.5 },
  { title: 'PWA应用开发实战', type: '课程', count: 590, growth: 7.1 },
  { title: 'GraphQL实战教程', type: '文章', count: 540, growth: 14.2 },
]);

// 活跃用户数据
const activeUsers = ref([
  { username: '张小明', userType: '学生', collectCount: 156, activityLevel: 95 },
  { username: '李华', userType: '教师', collectCount: 128, activityLevel: 88 },
  { username: '王芳', userType: '学生', collectCount: 105, activityLevel: 82 },
  { username: '赵伟', userType: '学生', collectCount: 92, activityLevel: 76 },
  { username: '陈静', userType: '教师', collectCount: 88, activityLevel: 79 },
  { username: '刘强', userType: '学生', collectCount: 76, activityLevel: 68 },
  { username: '周雪', userType: '教师', collectCount: 65, activityLevel: 71 },
  { username: '吴强', userType: '学生', collectCount: 58, activityLevel: 63 },
  { username: '郑丽', userType: '教师', collectCount: 52, activityLevel: 59 },
  { username: '孙军', userType: '学生', collectCount: 48, activityLevel: 55 },
]);

// 收藏类型分布数据
const courseCount = ref(5842);
const articleCount = ref(4310);
const videoCount = ref(2704);
const coursePercentage = ref(45.4);
const articlePercentage = ref(33.5);
const videoPercentage = ref(21.1);

// 计算最大趋势值用于图表高度比例计算
const maxTrendValue = computed(() => {
  return Math.max(...collectTrend.value.map(item => item.value)) * 1.1;
});
</script>

<style scoped>
.collect-analytics {
  padding: 20px;
  background-color: #f5f5f5;
  min-height: 100vh;
}

.page-header {
  margin-bottom: 30px;
  padding-bottom: 20px;
  border-bottom: 1px solid #e0e0e0;
}

.page-header h1 {
  font-size: 28px;
  color: #333;
  margin-bottom: 8px;
}

.page-header p {
  font-size: 16px;
  color: #666;
}

.stats-overview {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.stat-card {
  background: white;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  transition: transform 0.2s ease;
}

.stat-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.stat-number {
  font-size: 32px;
  font-weight: bold;
  color: #333;
  margin-bottom: 8px;
}

.stat-label {
  font-size: 16px;
  color: #666;
  margin-bottom: 4px;
}

.stat-change {
  font-size: 14px;
  font-weight: 500;
}

.stat-change.positive {
  color: #4caf50;
}

.stat-change.negative {
  color: #f44336;
}

.analytics-content {
  display: grid;
  grid-template-columns: 1fr;
  gap: 30px;
}

@media (min-width: 768px) {
  .analytics-content {
    grid-template-columns: 1fr 1fr;
  }
}

.chart-section,
.content-section,
.user-section {
  background: white;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.chart-section h2,
.content-section h2,
.user-section h2 {
  font-size: 20px;
  color: #333;
  margin-bottom: 20px;
  padding-bottom: 10px;
  border-bottom: 1px solid #e0e0e0;
}

.chart-container {
  height: 300px;
  display: flex;
  align-items: flex-end;
  justify-content: space-around;
}

.chart-bar-wrapper {
  display: flex;
  align-items: flex-end;
  justify-content: space-around;
  width: 100%;
  height: 250px;
}

.chart-bar-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 10%;
  height: 100%;
}

.chart-bar {
  background: linear-gradient(180deg, #2196f3, #0b7dda);
  border-radius: 4px 4px 0 0;
  width: 100%;
  transition: height 0.5s ease;
}

.chart-label {
  margin-top: 8px;
  font-size: 14px;
  color: #666;
}

.chart-value {
  margin-top: 4px;
  font-size: 14px;
  font-weight: 500;
  color: #333;
}

.content-table,
.user-table {
  overflow-x: auto;
}

.content-table table,
.user-table table {
  width: 100%;
  border-collapse: collapse;
}

.content-table th,
.user-table th,
.content-table td,
.user-table td {
  padding: 12px;
  text-align: left;
  border-bottom: 1px solid #e0e0e0;
}

.content-table th,
.user-table th {
  background-color: #f9f9f9;
  font-weight: 600;
  color: #333;
}

.content-table td,
.user-table td {
  color: #666;
}

.content-table tr:hover,
.user-table tr:hover {
  background-color: #f5f5f5;
}

.positive {
  color: #4caf50;
}

.negative {
  color: #f44336;
}

.activity-bar {
  width: 100%;
  height: 8px;
  background-color: #e0e0e0;
  border-radius: 4px;
  overflow: hidden;
}

.activity-fill {
  height: 100%;
  background: linear-gradient(90deg, #ff9800, #f57c00);
  transition: width 0.5s ease;
}

.type-distribution-section {
  background: white;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.type-distribution-section h2 {
  font-size: 20px;
  color: #333;
  margin-bottom: 20px;
  padding-bottom: 10px;
  border-bottom: 1px solid #e0e0e0;
}

.distribution-container {
  display: flex;
  justify-content: center;
  align-items: center;
}

.distribution-chart {
  display: flex;
  align-items: center;
  gap: 40px;
}

.distribution-circle {
  width: 200px;
  height: 200px;
}

.pie-chart {
  width: 100%;
  height: 100%;
}

.distribution-legend {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.course-color {
  background-color: #2196f3;
}

.article-color {
  background-color: #4caf50;
}

.video-color {
  background-color: #ff9800;
}

@media (max-width: 768px) {
  .distribution-chart {
    flex-direction: column;
    gap: 20px;
  }
  
  .distribution-legend {
    align-items: center;
  }
}
</style>