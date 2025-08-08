<template>
  <div class="admin-user-detail">
    <div class="page-header">
      <h2>用户详情</h2>
      <p class="subtitle">用户ID: {{ $route.params.id }}</p>
    </div>

    <el-card>
      <div class="placeholder-content">
        <el-icon size="64" color="#C0C4CC"><User /></el-icon>
        <h3>用户详情页面</h3>
        <p>这里将显示用户的详细信息和操作历史。</p>
      </div>
    </el-card>
  </div>
</template>

<script>
import { User } from '@element-plus/icons-vue'

export default {
  name: 'AdminUserDetail',
  components: { User }
}
</script>

<style scoped>
.admin-user-detail {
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