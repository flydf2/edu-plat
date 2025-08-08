<template>
  <div class="admin-messages">
    <h2>消息管理</h2>
    <el-card>
      <div class="placeholder-content">
        <el-icon size="64" color="#C0C4CC"><Message /></el-icon>
        <h3>消息管理页面</h3>
        <p>这里将显示平台的消息管理功能。</p>
      </div>
    </el-card>
  </div>
</template>

<script>
import { Message } from '@element-plus/icons-vue'

export default {
  name: 'AdminMessages',
  components: { Message }
}
</script>

<style scoped>
.admin-messages {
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