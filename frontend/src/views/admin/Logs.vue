<template>
  <div class="admin-logs">
    <h2>系统日志</h2>
    <el-card>
      <div class="placeholder-content">
        <el-icon size="64" color="#C0C4CC"><Document /></el-icon>
        <h3>系统日志页面</h3>
        <p>这里将显示系统的各种日志信息。</p>
      </div>
    </el-card>
  </div>
</template>

<script>
import { Document } from '@element-plus/icons-vue'

export default {
  name: 'AdminLogs',
  components: { Document }
}
</script>

<style scoped>
.admin-logs {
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