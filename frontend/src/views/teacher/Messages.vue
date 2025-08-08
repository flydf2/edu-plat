<template>
  <div class="teacher-messages">
    <div class="page-header">
      <h2>消息中心</h2>
      <p class="subtitle">查看和管理您的消息</p>
    </div>

    <el-card>
      <div class="placeholder-content">
        <el-icon size="64" color="#C0C4CC"><Message /></el-icon>
        <h3>消息中心</h3>
        <p>这里将显示您的所有消息，包括学生咨询、系统通知等。</p>
      </div>
    </el-card>
  </div>
</template>

<script>
import { Message } from '@element-plus/icons-vue'

export default {
  name: 'TeacherMessages',
  components: { Message }
}
</script>

<style scoped>
.teacher-messages {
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