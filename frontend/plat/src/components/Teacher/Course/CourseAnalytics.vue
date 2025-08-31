<template>
  <div class="course-analytics">
    <div class="analytics-header">
      <h3>数据分析</h3>
      <el-button 
        type="primary" 
        :loading="refreshing"
        @click="handleRefresh"
      >
        <el-icon><Refresh /></el-icon>
        刷新数据
      </el-button>
    </div>

    <div class="charts-container">
      <el-row :gutter="30">
        <el-col :xs="24" :sm="24" :md="12" :lg="12" :xl="12">
          <el-card class="chart-card">
            <template #header>
              <div class="chart-title">学习进度分布</div>
            </template>
            <CourseAnalyticsChart
              chart-type="progress"
              :chart-data="progressData"
              :height="400"
              style="width: 100%; height: 400px;"
            />
          </el-card>
        </el-col>
        <el-col :xs="24" :sm="24" :md="12" :lg="12" :xl="12">
          <el-card class="chart-card">
            <template #header>
              <div class="chart-title">收入趋势</div>
            </template>
            <CourseAnalyticsChart
              chart-type="earnings"
              :chart-data="earningsData"
              :height="400"
              style="width: 100%; height: 400px;"
            />
          </el-card>
        </el-col>
      </el-row>

      <!-- 学习行为分析 -->
      <el-row :gutter="30" style="margin-top: 30px;">
        <el-col :xs="24" :sm="24" :md="12" :lg="12" :xl="12">
          <el-card class="chart-card">
            <template #header>
              <div class="chart-title">热门章节</div>
            </template>
            <div class="popular-chapters">
              <div 
                v-for="chapter in behaviorData?.popular_chapters || []" 
                :key="chapter.chapter_id"
                class="chapter-item"
              >
                <div class="chapter-info">
                  <div class="chapter-title">{{ chapter.title }}</div>
                  <div class="chapter-stats">
                    <el-tag size="small" type="info">
                      观看: {{ chapter.view_count }}
                    </el-tag>
                    <el-tag size="small" type="success">
                      完成率: {{ chapter.completion_rate }}%
                    </el-tag>
                  </div>
                </div>
              </div>
            </div>
          </el-card>
        </el-col>
        <el-col :xs="24" :sm="24" :md="12" :lg="12" :xl="12">
          <el-card class="chart-card">
            <template #header>
              <div class="chart-title">学习模式分析</div>
            </template>
            <div class="learning-patterns">
              <div 
                v-for="pattern in behaviorData?.learning_patterns || []" 
                :key="pattern.time_slot"
                class="pattern-item"
              >
                <div class="pattern-info">
                  <div class="time-slot">{{ pattern.time_slot }}</div>
                  <div class="pattern-stats">
                    <span>活跃学生: {{ pattern.active_students }}</span>
                    <span>平均进度: {{ pattern.average_progress }}%</span>
                  </div>
                </div>
              </div>
            </div>
          </el-card>
        </el-col>
      </el-row>

      <!-- 总体统计 -->
      <el-row :gutter="30" style="margin-top: 30px;">
        <el-col :xs="24" :sm="12" :md="6" :lg="6" :xl="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-value">{{ behaviorData?.total_views || 0 }}</div>
              <div class="stat-label">总观看次数</div>
            </div>
          </el-card>
        </el-col>
        <el-col :xs="24" :sm="12" :md="6" :lg="6" :xl="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-value">{{ behaviorData?.unique_visitors || 0 }}</div>
              <div class="stat-label">独立访客</div>
            </div>
          </el-card>
        </el-col>
        <el-col :xs="24" :sm="12" :md="6" :lg="6" :xl="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-value">{{ behaviorData?.completion_rate || 0 }}%</div>
              <div class="stat-label">完成率</div>
            </div>
          </el-card>
        </el-col>
        <el-col :xs="24" :sm="12" :md="6" :lg="6" :xl="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-value">{{ behaviorData?.average_session_duration || 0 }}分钟</div>
              <div class="stat-label">平均学习时长</div>
            </div>
          </el-card>
        </el-col>
      </el-row>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Refresh } from '@element-plus/icons-vue'
import CourseAnalyticsChart from '@/components/Charts/CourseAnalyticsChart.vue'

interface ProgressData {
  name: string
  value: number
}

interface EarningsData {
  month: string
  revenue: number
}

interface BehaviorData {
  total_views: number
  unique_visitors: number
  average_session_duration: number
  completion_rate: number
  popular_chapters: Array<{
    chapter_id: number
    title: string
    view_count: number
    completion_rate: number
  }>
  learning_patterns: Array<{
    time_slot: string
    active_students: number
    average_progress: number
  }>
}

defineProps<{
  progressData: ProgressData[]
  earningsData: EarningsData[]
  behaviorData?: BehaviorData | null
}>()

const emit = defineEmits<{
  refresh: []
}>()

const refreshing = ref(false)

const handleRefresh = async () => {
  refreshing.value = true
  try {
    await emit('refresh')
  } finally {
    refreshing.value = false
  }
}
</script>

<style scoped>
.course-analytics {
  background: #fff;
  border-radius: 8px;
  padding: 20px;
}

.analytics-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.analytics-header h3 {
  margin: 0;
  color: #303133;
}

.charts-container {
  margin-top: 20px;
}

.chart-card {
  margin-bottom: 20px;
  min-height: 450px;
}

.chart-card :deep(.el-card__body) {
  padding: 20px;
  min-height: 420px;
}

.chart-title {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.popular-chapters, .learning-patterns {
  display: flex;
  flex-direction: column;
  gap: 15px;
  min-height: 300px;
}

.chapter-item, .pattern-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px 20px;
  background-color: #f5f7fa;
  border-radius: 6px;
  border: 1px solid #e4e7ed;
  transition: all 0.3s ease;
}

.chapter-item:hover, .pattern-item:hover {
  background-color: #ecf5ff;
  border-color: #409eff;
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.1);
}

.chapter-info, .pattern-info {
  display: flex;
  flex-direction: column;
  justify-content: center;
  flex: 1;
}

.chapter-title, .time-slot {
  font-size: 15px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 8px;
}

.chapter-stats, .pattern-stats {
  display: flex;
  gap: 10px;
  align-items: center;
}

.pattern-stats span {
  font-size: 13px;
  color: #606266;
  background-color: #f0f2f5;
  padding: 4px 8px;
  border-radius: 4px;
}

.stat-card {
  text-align: center;
  margin-bottom: 20px;
  min-height: 120px;
}

.stat-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100px;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #409eff;
  margin-bottom: 8px;
}

.stat-label {
  font-size: 14px;
  color: #606266;
  font-weight: 500;
}

@media (max-width: 768px) {
  .charts-container {
    margin-top: 10px;
  }
  
  .chart-card {
    margin-bottom: 15px;
  }
}
</style>