<template>
  <div class="admin-order-management">
    <h2>订单管理</h2>
    <el-card>
      <div class="placeholder-content">
        <el-icon size="64" color="#C0C4CC"><ShoppingCart /></el-icon>
        <h3>订单管理页面</h3>
        <p>这里将显示所有订单信息和管理功能。</p>
      </div>
    </el-card>
  </div>
</template>

<script>
import { ShoppingCart } from '@element-plus/icons-vue'

export default {
  name: 'AdminOrderManagement',
  components: { ShoppingCart }
}
</script>

<style scoped>
.admin-order-management {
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