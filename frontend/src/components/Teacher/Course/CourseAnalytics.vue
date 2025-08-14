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
      <el-row :gutter="20">
        <el-col :xs="24" :sm="12" :md="12" :lg="12" :xl="12">
          <el-card class="chart-card">
            <template #header>
              <div class="chart-title">学习进度分布</div>
            </template>
            <CourseAnalyticsChart
              chart-type="progress"
              :chart-data="progressData"
              :height="300"
            />
          </el-card>
        </el-col>
        <el-col :xs="24" :sm="12" :md="12" :lg="12" :xl="12">
          <el-card class="chart-card">
            <template #header>
              <div class="chart-title">收入趋势</div>
            </template>
            <CourseAnalyticsChart
              chart-type="earnings"
              :chart-data="earningsData"
              :height="300"
            />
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
  name: string
  value: number
}

const props = defineProps<{
  progressData: ProgressData[]
  earningsData: EarningsData[]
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
}

.chart-title {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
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