<template>
  <el-row :gutter="20" class="stats-row">
    <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
      <el-card class="stat-card">
        <div class="stat-icon">
          <el-icon><User /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.studentCount }}</div>
          <div class="stat-label">学生数</div>
        </div>
      </el-card>
    </el-col>
    <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
      <el-card class="stat-card">
        <div class="stat-icon">
          <el-icon><Money /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">¥{{ stats.totalEarnings }}</div>
          <div class="stat-label">总收入</div>
        </div>
      </el-card>
    </el-col>
    <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
      <el-card class="stat-card">
        <div class="stat-icon">
          <el-icon><Star /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.averageRating || '-' }}</div>
          <div class="stat-label">平均评分</div>
        </div>
      </el-card>
    </el-col>
    <el-col :xs="12" :sm="6" :md="6" :lg="6" :xl="6">
      <el-card class="stat-card">
        <div class="stat-icon">
          <el-icon><View /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.viewCount }}</div>
          <div class="stat-label">浏览量</div>
        </div>
      </el-card>
    </el-col>
  </el-row>
</template>

<script setup lang="ts">
import { User, Money, Star, View } from '@element-plus/icons-vue'

interface Stats {
  studentCount: number
  totalEarnings: number
  averageRating: number | null
  viewCount: number
}

const props = defineProps<{
  stats: Stats
}>()
</script>

<style scoped>
.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  text-align: center;
  transition: transform 0.2s;
}

.stat-card:hover {
  transform: translateY(-2px);
}

.stat-icon {
  margin-bottom: 10px;
}

.stat-icon .el-icon {
  font-size: 32px;
  color: #409eff;
}

.stat-number {
  font-size: 24px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 5px;
}

.stat-label {
  font-size: 14px;
  color: #909399;
}

@media (max-width: 768px) {
  .stats-row {
    margin-bottom: 10px;
  }
  
  .stat-card {
    margin-bottom: 10px;
  }
  
  .stat-number {
    font-size: 20px;
  }
}
</style>