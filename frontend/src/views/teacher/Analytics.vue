<template>
  <div class="teacher-analytics">
    <div class="page-header">
      <h2>课程分析</h2>
      <p class="subtitle">深入了解您的课程数据和学生表现</p>
    </div>

    <div class="analytics-content">
      <el-card>
        <div class="placeholder-content">
          <el-icon size="64" color="#C0C4CC"><DataAnalysis /></el-icon>
          <h3>课程分析功能</h3>
          <p>这里将显示详细的课程数据分析，包括学生学习进度、完成率、评分趋势等信息。</p>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script>
import { DataAnalysis } from '@element-plus/icons-vue'

export default {
  name: 'TeacherAnalytics',
  components: { DataAnalysis }
}
</script>

<style scoped>
.teacher-analytics {
  padding: 20px;
}

.page-header {
  margin-bottom: 30px;
}

.page-header h2 {
  margin: 0 0 8px 0;
  color: #303133;
  font-size: 24px;
}

.subtitle {
  margin: 0;
  color: #909399;
  font-size: 14px;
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

.placeholder-content p {
  margin: 0;
  line-height: 1.6;
}
</style> 