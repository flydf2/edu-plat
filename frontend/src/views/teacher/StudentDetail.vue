<template>
  <div class="teacher-student-detail">
    <h2>学生详情</h2>
    <el-card>
      <div class="placeholder-content">
        <el-icon size="64" color="#C0C4CC"><User /></el-icon>
        <h3>学生详情页面</h3>
        <p>学生ID: {{ $route.params.id }}</p>
      </div>
    </el-card>
  </div>
</template>

<script>
import { User } from '@element-plus/icons-vue'

export default {
  name: 'TeacherStudentDetail',
  components: { User }
}
</script>

<style scoped>
.teacher-student-detail {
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