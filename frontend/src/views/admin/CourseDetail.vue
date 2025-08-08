<template>
  <div class="admin-course-detail">
    <h2>课程详情</h2>
    <el-card>
      <div class="placeholder-content">
        <el-icon size="64" color="#C0C4CC"><Reading /></el-icon>
        <h3>课程详情页面</h3>
        <p>课程ID: {{ $route.params.id }}</p>
      </div>
    </el-card>
  </div>
</template>

<script>
import { Reading } from '@element-plus/icons-vue'

export default {
  name: 'AdminCourseDetail',
  components: { Reading }
}
</script>

<style scoped>
.admin-course-detail {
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