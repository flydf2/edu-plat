<template>
  <div class="admin-system-settings">
    <h2>系统设置</h2>
    <el-card>
      <div class="placeholder-content">
        <el-icon size="64" color="#C0C4CC"><Setting /></el-icon>
        <h3>系统设置页面</h3>
        <p>这里将显示系统配置和设置选项。</p>
      </div>
    </el-card>
  </div>
</template>

<script>
import { Setting } from '@element-plus/icons-vue'

export default {
  name: 'AdminSystemSettings',
  components: { Setting }
}
</script>

<style scoped>
.admin-system-settings {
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