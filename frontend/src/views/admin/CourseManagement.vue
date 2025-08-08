<template>
  <div class="admin-course-management">
    <div class="page-header">
      <h2>课程管理</h2>
      <p class="subtitle">管理平台所有课程</p>
    </div>

    <el-card>
      <template #header>
        <div class="card-header">
          <span>课程列表</span>
          <el-input
            v-model="searchKeyword"
            placeholder="搜索课程"
            style="width: 200px"
            clearable
          />
        </div>
      </template>

      <el-table :data="courses" style="width: 100%">
        <el-table-column prop="title" label="课程名称" width="200" />
        <el-table-column prop="teacher" label="教师" width="120" />
        <el-table-column prop="price" label="价格" width="100">
          <template #default="scope">¥{{ scope.row.price }}</template>
        </el-table-column>
        <el-table-column prop="students" label="学生数" width="100" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.status === 'published' ? 'success' : 'warning'">
              {{ scope.row.status === 'published' ? '已发布' : '草稿' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="创建时间" width="150" />
        <el-table-column label="操作">
          <template #default="scope">
            <el-button size="small" @click="viewCourse(scope.row)">查看</el-button>
            <el-button size="small" type="warning" @click="editCourse(scope.row)">编辑</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script>
import { ref } from 'vue'

export default {
  name: 'AdminCourseManagement',
  setup() {
    const searchKeyword = ref('')
    const courses = ref([
      {
        id: 1,
        title: '高中数学进阶',
        teacher: '李老师',
        price: 299,
        students: 156,
        status: 'published',
        createdAt: '2024-01-10'
      }
    ])

    const viewCourse = (course) => {
      console.log('查看课程', course)
    }

    const editCourse = (course) => {
      console.log('编辑课程', course)
    }

    return {
      searchKeyword,
      courses,
      viewCourse,
      editCourse
    }
  }
}
</script>

<style scoped>
.admin-course-management {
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

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style> 