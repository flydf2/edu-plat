<template>
  <div class="admin-order-detail">
    <h2>订单详情</h2>
    <el-card>
      <div class="placeholder-content">
        <el-icon size="64" color="#C0C4CC"><Document /></el-icon>
        <h3>订单详情页面</h3>
        <p>订单ID: {{ $route.params.id }}</p>
      </div>
    </el-card>
  </div>
</template>

<script>
import { Document } from '@element-plus/icons-vue'

export default {
  name: 'AdminOrderDetail',
  components: { Document }
}
</script>

<style scoped>
.admin-order-detail {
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