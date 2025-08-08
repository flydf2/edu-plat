<template>
  <div class="admin-finance">
    <h2>财务管理</h2>
    <el-card>
      <div class="placeholder-content">
        <el-icon size="64" color="#C0C4CC"><Money /></el-icon>
        <h3>财务管理页面</h3>
        <p>这里将显示平台的财务数据和管理功能。</p>
      </div>
    </el-card>
  </div>
</template>

<script>
import { Money } from '@element-plus/icons-vue'

export default {
  name: 'AdminFinance',
  components: { Money }
}
</script>

<style scoped>
.admin-finance {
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