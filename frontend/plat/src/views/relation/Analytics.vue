<template>
  <div class="relation-analytics">
    <div class="page-header">
      <h1>关系管理统计/分析</h1>
      <p>查看平台用户关系数据的统计和分析报告</p>
    </div>

    <div class="stats-overview">
      <div class="stat-card">
        <div class="stat-number">{{ totalFollows }}</div>
        <div class="stat-label">总关注数</div>
        <div class="stat-change" :class="{ positive: followGrowth > 0, negative: followGrowth < 0 }">
          {{ followGrowth > 0 ? '+' : '' }}{{ followGrowth }}% 较上周
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-number">{{ totalBlocks }}</div>
        <div class="stat-label">总拉黑数</div>
        <div class="stat-change" :class="{ positive: blockGrowth > 0, negative: blockGrowth < 0 }">
          {{ blockGrowth > 0 ? '+' : '' }}{{ blockGrowth }}% 较上周
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-number">{{ avgFollowsPerUser.toFixed(1) }}</div>
        <div class="stat-label">用户平均关注数</div>
        <div class="stat-change" :class="{ positive: avgFollowGrowth > 0, negative: avgFollowGrowth < 0 }">
          {{ avgFollowGrowth > 0 ? '+' : '' }}{{ avgFollowGrowth }}% 较上周
        </div>
      </div>
    </div>

    <div class="analytics-content">
      <div class="chart-section">
        <h2>关系趋势</h2>
        <div class="chart-container">
          <div class="chart-placeholder">
            <div class="chart-line-wrapper">
              <!-- 关注趋势线 -->
              <div class="chart-line follow-line" :style="{ 'stroke-dasharray': lineLength, 'stroke-dashoffset': lineOffset }">
                <template v-for="(item, index) in relationTrend" :key="index + '-follow'">
                  <circle
                    :cx="index * (100 / (relationTrend.length - 1)) + '%'"
                    :cy="100 - (item.follows * 100 / maxTrendValue) + '%'"
                    r="4"
                    fill="#2196f3"
                  />
                </template>
              </div>
              <!-- 拉黑趋势线 -->
              <div class="chart-line block-line" :style="{ 'stroke-dasharray': lineLength, 'stroke-dashoffset': lineOffset }">
                <template v-for="(item, index) in relationTrend" :key="index + '-block'">
                  <circle
                    :cx="index * (100 / (relationTrend.length - 1)) + '%'"
                    :cy="100 - (item.blocks * 100 / maxTrendValue) + '%'"
                    r="4"
                    fill="#f44336"
                  />
                </template>
              </div>
              <div class="chart-x-axis">
                <template v-for="(item, index) in relationTrend" :key="index">
                  <div
                    class="axis-label"
                    :style="{ left: index * (100 / (relationTrend.length - 1)) + '%' }"
                  >
                    {{ item.date }}
                  </div>
                </template>
              </div>
              <div class="chart-legend">
                <div class="legend-item">
                  <span class="legend-color follow-color"></span>
                  <span>关注</span>
                </div>
                <div class="legend-item">
                  <span class="legend-color block-color"></span>
                  <span>拉黑</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="user-section">
        <h2>热门关注用户</h2>
        <div class="user-table">
          <table>
            <thead>
              <tr>
                <th>排名</th>
                <th>用户名</th>
                <th>用户类型</th>
                <th>粉丝数</th>
                <th>增长率</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(user, index) in topFollowedUsers" :key="index">
                <td>{{ index + 1 }}</td>
                <td>{{ user.username }}</td>
                <td>{{ user.userType }}</td>
                <td>{{ user.followerCount }}</td>
                <td>
                  <span :class="{ positive: user.growth > 0, negative: user.growth < 0 }">
                    {{ user.growth > 0 ? '+' : '' }}{{ user.growth }}%
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <div class="user-section">
        <h2>拉黑用户统计</h2>
        <div class="user-table">
          <table>
            <thead>
              <tr>
                <th>排名</th>
                <th>用户名</th>
                <th>用户类型</th>
                <th>被拉黑次数</th>
                <th>增长率</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(user, index) in topBlockedUsers" :key="index">
                <td>{{ index + 1 }}</td>
                <td>{{ user.username }}</td>
                <td>{{ user.userType }}</td>
                <td>{{ user.blockedCount }}</td>
                <td>
                  <span :class="{ positive: user.growth > 0, negative: user.growth < 0 }">
                    {{ user.growth > 0 ? '+' : '' }}{{ user.growth }}%
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <div class="type-distribution-section">
        <h2>用户关系分布</h2>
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
                  stroke="#f44336"
                  stroke-width="10"
                  stroke-dasharray="283"
                  stroke-dashoffset="283 - (283 * blockPercentage / 100)"
                  :style="{ transform: 'rotate(-90deg)', transformOrigin: '50% 50%' }"
                />
                <text x="50" y="45" text-anchor="middle" font-size="14">关注</text>
                <text x="50" y="60" text-anchor="middle" font-size="24" font-weight="bold">{{ followPercentage }}%</text>
              </svg>
            </div>
            <div class="distribution-legend">
              <div class="legend-item">
                <span class="legend-color follow-color"></span>
                <span>关注关系: {{ totalFollows }}</span>
              </div>
              <div class="legend-item">
                <span class="legend-color block-color"></span>
                <span>拉黑关系: {{ totalBlocks }}</span>
              </div>
              <div class="legend-item">
                <span class="legend-color mutual-color"></span>
                <span>互相关注: {{ mutualFollows }}</span>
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
const totalFollows = ref(18542);
const totalBlocks = ref(1256);
const avgFollowsPerUser = ref(4.2);
const followGrowth = ref(9.8);
const blockGrowth = ref(3.2);
const avgFollowGrowth = ref(5.5);
const mutualFollows = ref(6482);
const followPercentage = ref(93.5);
const blockPercentage = ref(6.5);

// 关系趋势数据
const relationTrend = ref([
  { date: '周一', follows: 2450, blocks: 156 },
  { date: '周二', follows: 2580, blocks: 142 },
  { date: '周三', follows: 2780, blocks: 163 },
  { date: '周四', follows: 2650, blocks: 158 },
  { date: '周五', follows: 2980, blocks: 172 },
  { date: '周六', follows: 3240, blocks: 185 },
  { date: '周日', follows: 3150, blocks: 174 },
]);

// 热门关注用户
const topFollowedUsers = ref([
  { username: '王教授', userType: '教师', followerCount: 12560, growth: 15.2 },
  { username: '李讲师', userType: '教师', followerCount: 10870, growth: 12.5 },
  { username: '张博士', userType: '教师', followerCount: 9450, growth: 8.7 },
  { username: '赵助教', userType: '教师', followerCount: 7890, growth: 14.3 },
  { username: '陈学者', userType: '教师', followerCount: 6540, growth: 9.2 },
  { username: '刘同学', userType: '学生', followerCount: 5890, growth: 22.4 },
  { username: '吴讲师', userType: '教师', followerCount: 4780, growth: 7.8 },
  { username: '郑同学', userType: '学生', followerCount: 4230, growth: 18.5 },
  { username: '钱教授', userType: '教师', followerCount: 3890, growth: 5.6 },
  { username: '孙助教', userType: '教师', followerCount: 3560, growth: 10.3 },
]);

// 被拉黑最多的用户
const topBlockedUsers = ref([
  { username: '周某人', userType: '学生', blockedCount: 128, growth: 4.2 },
  { username: '吴某人', userType: '学生', blockedCount: 105, growth: 2.1 },
  { username: '郑某人', userType: '学生', blockedCount: 92, growth: -1.5 },
  { username: '王某人', userType: '学生', blockedCount: 87, growth: 3.8 },
  { username: '李某人', userType: '学生', blockedCount: 76, growth: 1.2 },
  { username: '张某人', userType: '学生', blockedCount: 68, growth: -0.8 },
  { username: '赵某人', userType: '学生', blockedCount: 62, growth: 2.5 },
  { username: '陈某', userType: '教师', blockedCount: 58, growth: -3.2 },
  { username: '刘某', userType: '学生', blockedCount: 54, growth: 1.8 },
  { username: '周某', userType: '学生', blockedCount: 48, growth: 0.5 },
]);

// 计算最大趋势值用于图表高度比例计算
const maxTrendValue = computed(() => {
  const maxFollows = Math.max(...relationTrend.value.map(item => item.follows));
  const maxBlocks = Math.max(...relationTrend.value.map(item => item.blocks));
  // 为了让两条线都能在图表中清晰显示，取较大值的1.1倍
  return Math.max(maxFollows, maxBlocks * 10) * 1.1;
});

// 计算线图长度和偏移量（用于动画效果）
const lineLength = ref('500');
const lineOffset = ref('0');

// 计算饼图圆周长
const circumference = 2 * Math.PI * 45; // 45是半径
</script>

<style scoped>
.relation-analytics {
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
.user-section,
.type-distribution-section {
  background: white;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.chart-section h2,
.user-section h2,
.type-distribution-section h2 {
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
  position: relative;
}

.chart-line-wrapper {
  width: 100%;
  height: 250px;
  position: relative;
}

.chart-line {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  stroke-width: 3;
  fill: none;
  stroke-dasharray: var(--line-length, 500);
  stroke-dashoffset: var(--line-offset, 0);
  transition: stroke-dashoffset 1s ease;
}

.follow-line {
  stroke: #2196f3;
}

.block-line {
  stroke: #f44336;
}

.chart-x-axis {
  position: absolute;
  bottom: -20px;
  left: 0;
  width: 100%;
  height: 20px;
}

.axis-label {
  position: absolute;
  bottom: 0;
  transform: translateX(-50%);
  font-size: 14px;
  color: #666;
}

.chart-legend {
  position: absolute;
  top: -20px;
  right: 0;
  display: flex;
  gap: 15px;
}

.legend-item {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 14px;
  color: #666;
}

.legend-color {
  width: 12px;
  height: 12px;
  border-radius: 50%;
}

.follow-color {
  background-color: #2196f3;
}

.block-color {
  background-color: #f44336;
}

.mutual-color {
  background-color: #4caf50;
}

.user-table {
  overflow-x: auto;
}

.user-table table {
  width: 100%;
  border-collapse: collapse;
}

.user-table th,
.user-table td {
  padding: 12px;
  text-align: left;
  border-bottom: 1px solid #e0e0e0;
}

.user-table th {
  background-color: #f9f9f9;
  font-weight: 600;
  color: #333;
}

.user-table td {
  color: #666;
}

.user-table tr:hover {
  background-color: #f5f5f5;
}

.positive {
  color: #4caf50;
}

.negative {
  color: #f44336;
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