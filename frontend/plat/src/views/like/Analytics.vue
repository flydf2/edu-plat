<template>
  <div class="like-analytics">
    <div class="page-header">
      <h1>点赞统计/分析</h1>
      <p>查看平台用户点赞内容的统计数据和分析报告</p>
    </div>

    <div class="stats-overview">
      <div class="stat-card">
        <div class="stat-number">{{ totalLikes }}</div>
        <div class="stat-label">总点赞数</div>
        <div class="stat-change" :class="{ positive: likeGrowth > 0, negative: likeGrowth < 0 }">
          {{ likeGrowth > 0 ? '+' : '' }}{{ likeGrowth }}% 较上周
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-number">{{ uniqueUsers }}</div>
        <div class="stat-label">点赞用户数</div>
        <div class="stat-change" :class="{ positive: userGrowth > 0, negative: userGrowth < 0 }">
          {{ userGrowth > 0 ? '+' : '' }}{{ userGrowth }}% 较上周
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-number">{{ avgLikesPerUser.toFixed(1) }}</div>
        <div class="stat-label">用户平均点赞数</div>
        <div class="stat-change" :class="{ positive: avgGrowth > 0, negative: avgGrowth < 0 }">
          {{ avgGrowth > 0 ? '+' : '' }}{{ avgGrowth }}% 较上周
        </div>
      </div>
    </div>

    <div class="analytics-content">
      <div class="chart-section">
        <h2>点赞趋势</h2>
        <div class="chart-container">
          <div class="chart-placeholder">
            <div class="chart-line-wrapper">
              <div class="chart-line" :style="{ 'stroke-dasharray': lineLength, 'stroke-dashoffset': lineOffset }">
                <template v-for="(item, index) in likeTrend" :key="index">
                  <circle
                    :cx="index * (100 / (likeTrend.length - 1)) + '%'"
                    :cy="100 - (item.value * 100 / maxTrendValue) + '%'"
                    r="4"
                    fill="#e91e63"
                  />
                </template>
              </div>
              <div class="chart-x-axis">
                <template v-for="(item, index) in likeTrend" :key="index">
                  <div
                    class="axis-label"
                    :style="{ left: index * (100 / (likeTrend.length - 1)) + '%' }"
                  >
                    {{ item.date }}
                  </div>
                </template>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="content-section">
        <h2>热门点赞内容</h2>
        <div class="content-table">
          <table>
            <thead>
              <tr>
                <th>排名</th>
                <th>内容标题</th>
                <th>类型</th>
                <th>点赞数</th>
                <th>增长率</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(item, index) in topLikes" :key="index">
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
        <h2>点赞活跃用户</h2>
        <div class="user-table">
          <table>
            <thead>
              <tr>
                <th>排名</th>
                <th>用户名</th>
                <th>用户类型</th>
                <th>点赞数</th>
                <th>活跃度</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(user, index) in activeUsers" :key="index">
                <td>{{ index + 1 }}</td>
                <td>{{ user.username }}</td>
                <td>{{ user.userType }}</td>
                <td>{{ user.likeCount }}</td>
                <td>
                  <div class="activity-bar">
                    <div class="activity-fill" :style="{ width: `${user.activityLevel}%` }" :class="getActivityClass(user.activityLevel)"></div>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <div class="type-distribution-section">
        <h2>点赞类型分布</h2>
        <div class="distribution-chart">
          <div class="distribution-item" v-for="(item, index) in likeTypeDistribution" :key="index">
            <div class="distribution-label">
              <span class="type-color" :class="getTypeColorClass(item.type)"></span>
              {{ item.type }}
            </div>
            <div class="distribution-bar">
              <div
                class="distribution-fill"
                :style="{ width: `${item.percentage}%` }"
                :class="getTypeColorClass(item.type)
              "
              ></div>
            </div>
            <div class="distribution-percentage">{{ item.percentage }}%</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue';

// 模拟数据
const totalLikes = ref(25734);
const uniqueUsers = ref(8942);
const avgLikesPerUser = ref(2.88);
const likeGrowth = ref(12.3);
const userGrowth = ref(8.7);
const avgGrowth = ref(3.2);

// 点赞趋势数据
const likeTrend = ref([
  { date: '周一', value: 3240 },
  { date: '周二', value: 3120 },
  { date: '周三', value: 3560 },
  { date: '周四', value: 3450 },
  { date: '周五', value: 3890 },
  { date: '周六', value: 4230 },
  { date: '周日', value: 4244 },
]);

// 热门点赞内容
const topLikes = ref([
  { title: 'Python数据分析实战', type: '课程', count: 2480, growth: 18.5 },
  { title: '机器学习入门指南', type: '文章', count: 2150, growth: 15.2 },
  { title: '深度学习基础', type: '课程', count: 1980, growth: 22.4 },
  { title: '数据结构与算法进阶', type: '文章', count: 1750, growth: 12.8 },
  { title: '人工智能应用案例', type: '课程', count: 1620, growth: 8.7 },
  { title: '大数据处理技术', type: '文章', count: 1540, growth: 14.3 },
  { title: '云计算平台搭建', type: '课程', count: 1380, growth: 6.5 },
  { title: '区块链技术解析', type: '文章', count: 1290, growth: 28.6 },
  { title: '网络安全防护', type: '课程', count: 1150, growth: 9.2 },
  { title: '物联网应用开发', type: '文章', count: 1080, growth: 16.7 },
]);

// 活跃用户数据
const activeUsers = ref([
  { username: '李小强', userType: '学生', likeCount: 256, activityLevel: 98 },
  { username: '王小花', userType: '教师', likeCount: 218, activityLevel: 92 },
  { username: '张明', userType: '学生', likeCount: 185, activityLevel: 87 },
  { username: '赵丽', userType: '教师', likeCount: 172, activityLevel: 84 },
  { username: '陈刚', userType: '学生', likeCount: 156, activityLevel: 79 },
  { username: '刘芳', userType: '学生', likeCount: 142, activityLevel: 76 },
  { username: '周明', userType: '教师', likeCount: 138, activityLevel: 73 },
  { username: '吴霞', userType: '学生', likeCount: 125, activityLevel: 69 },
  { username: '郑强', userType: '教师', likeCount: 118, activityLevel: 65 },
  { username: '孙丽', userType: '学生', likeCount: 105, activityLevel: 62 },
]);

// 点赞类型分布数据
const likeTypeDistribution = ref([
  { type: '课程', percentage: 45 },
  { type: '文章', percentage: 30 },
  { type: '评论', percentage: 15 },
  { type: '讨论', percentage: 10 },
]);

// 计算最大趋势值用于图表高度比例计算
const maxTrendValue = computed(() => {
  return Math.max(...likeTrend.value.map(item => item.value)) * 1.1;
});

// 计算线图长度和偏移量（用于动画效果）
const lineLength = ref('500');
const lineOffset = ref('0');

// 根据活跃度获取不同颜色
const getActivityClass = (level) => {
  if (level >= 80) return 'high-activity';
  if (level >= 60) return 'medium-activity';
  return 'low-activity';
};

// 根据类型获取不同颜色
const getTypeColorClass = (type) => {
  switch (type) {
    case '课程':
      return 'course-color';
    case '文章':
      return 'article-color';
    case '评论':
      return 'comment-color';
    case '讨论':
      return 'discussion-color';
    default:
      return 'default-color';
  }
};
</script>

<style scoped>
.like-analytics {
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
.user-section,
.type-distribution-section {
  background: white;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.chart-section h2,
.content-section h2,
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
  stroke: #e91e63;
  stroke-width: 3;
  fill: none;
  stroke-dasharray: var(--line-length, 500);
  stroke-dashoffset: var(--line-offset, 0);
  transition: stroke-dashoffset 1s ease;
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
  transition: width 0.5s ease;
}

.activity-fill.high-activity {
  background: linear-gradient(90deg, #e91e63, #c2185b);
}

.activity-fill.medium-activity {
  background: linear-gradient(90deg, #9c27b0, #7b1fa2);
}

.activity-fill.low-activity {
  background: linear-gradient(90deg, #673ab7, #512da8);
}

.distribution-chart {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.distribution-item {
  display: flex;
  align-items: center;
  gap: 15px;
}

.distribution-label {
  width: 80px;
  font-size: 14px;
  color: #333;
  display: flex;
  align-items: center;
  gap: 5px;
}

.type-color {
  width: 12px;
  height: 12px;
  border-radius: 50%;
}

.course-color {
  background-color: #ff9800;
}

.article-color {
  background-color: #2196f3;
}

.comment-color {
  background-color: #4caf50;
}

.discussion-color {
  background-color: #e91e63;
}

.default-color {
  background-color: #9e9e9e;
}

.distribution-bar {
  flex: 1;
  height: 20px;
  background-color: #e0e0e0;
  border-radius: 10px;
  overflow: hidden;
}

.distribution-fill {
  height: 100%;
  transition: width 0.5s ease;
  border-radius: 10px;
}

.distribution-fill.course-color {
  background-color: #ff9800;
}

.distribution-fill.article-color {
  background-color: #2196f3;
}

.distribution-fill.comment-color {
  background-color: #4caf50;
}

.distribution-fill.discussion-color {
  background-color: #e91e63;
}

.distribution-fill.default-color {
  background-color: #9e9e9e;
}

.distribution-percentage {
  width: 60px;
  font-size: 14px;
  font-weight: 500;
  color: #333;
  text-align: right;
}
</style>