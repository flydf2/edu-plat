<template>
  <div class="admin-analytics">
    <h2>数据统计</h2>
    <el-card>
      <div class="placeholder-content">
        <el-icon size="64" color="#C0C4CC"><DataAnalysis /></el-icon>
        <h3>数据统计页面</h3>
        <p>这里将显示平台的各项数据统计和分析。</p>
      </div>
    </el-card>
  </div>
</template>

<script>
import { DataAnalysis } from '@element-plus/icons-vue'

export default {
  name: 'AdminAnalytics',
  components: { DataAnalysis }
}
</script>

<style scoped>
.admin-analytics {
  padding: 20px;
}

.placeholder-content {
  text-align: center;
  padding: 60px 20px;
  color: #909399;
}

.placeholder-content h3 {
  margin: 20px 0 10px 0;
  color: #606266;
}
</style> 