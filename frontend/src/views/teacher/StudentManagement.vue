<template>
  <div class="student-management-page">
    <div class="container">
      <div class="page-header">
        <h1>学生管理</h1>
        <p>查看和管理报名您课程的学生</p>
      </div>

      <div class="card-container">
        <el-card title="学生列表" class="student-card">
          <div class="search-bar">
            <el-input
              v-model="searchQuery"
              placeholder="搜索学生姓名或ID"
              class="search-input"
              :prefix-icon="Search"
            />
            <el-button type="primary" @click="searchStudents">搜索</el-button>
            <el-button @click="resetSearch">重置</el-button>
          </div>

          <el-table
            v-loading="loading"
            :data="studentsData"
            style="width: 100%"
            border
          >
            <el-table-column prop="id" label="学生ID" width="80" />
            <el-table-column prop="name" label="姓名" width="120" />
            <el-table-column prop="avatar" label="头像" width="80">
              <template #default="scope">
                <img
                  :src="scope.row.avatar || 'https://picsum.photos/40/40'"                  alt="学生头像"
                  class="avatar"
                />
              </template>
            </el-table-column>
            <el-table-column prop="email" label="邮箱" width="200" />
            <el-table-column prop="phone" label="电话" width="120" />
            <el-table-column prop="courseName" label="课程名称" width="180" />
            <el-table-column prop="enrollDate" label="报名日期" width="150" />
            <el-table-column prop="progress" label="学习进度" width="120">
              <template #default="scope">
                <div class="progress-container">
                  <el-progress
                    :percentage="scope.row.progress"
                    stroke-width="8"
                    text-inside
                    :status="getProgressStatus(scope.row.progress)"
                  />
                </div>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="150" fixed="right">
              <template #default="scope">
                <div class="action-buttons">
                  <el-button
                    type="primary"
                    size="small"
                    @click="viewStudentDetail(scope.row.id)"
                  >
                    查看详情
                  </el-button>
                  <el-button
                    type="success"
                    size="small"
                    @click="sendMessage(scope.row.id)"
                  >
                    发送消息
                  </el-button>
                </div>
              </template>
            </el-table-column>
          </el-table>

          <div class="pagination-container">
            <el-pagination
              v-model:current-page="currentPage"
              v-model:page-size="pageSize"
              :page-sizes="[10, 20, 50, 100]"
              layout="total, sizes, prev, pager, next, jumper"
              :total="totalStudents"
              @size-change="handleSizeChange"
              @current-change="handleCurrentChange"
            />
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'

declare interface Student {
  id: number
  name: string
  avatar: string
  email: string
  phone: string
  courseName: string
  enrollDate: string
  progress: number
}

declare interface Pagination {
  currentPage: number
  pageSize: number
  total: number
}

const router = useRouter()
const searchQuery = ref('')
const loading = ref(false)
const studentsData = ref<Student[]>([])
const pagination = reactive<Pagination>({
  currentPage: 1,
  pageSize: 10,
  total: 0
})

// 获取学生数据
const fetchStudents = () => {
  loading.value = true
  // 实际应用中，这里应该调用API获取学生数据
  // 模拟API请求
  setTimeout(() => {
    const mockData: Student[] = []
    for (let i = 1; i <= pagination.pageSize; i++) {
      const id = (pagination.currentPage - 1) * pagination.pageSize + i
      mockData.push({
        id,
        name: `学生${id}`,
        avatar: id % 3 === 0 ? `https://picsum.photos/40/40?random=${id}` : '',
        email: `student${id}@example.com`,
        phone: `1380013800${id % 10}`,
        courseName: ['数学入门', '高级编程', '英语听力', '物理基础'][id % 4],
        enrollDate: `2023-${(id % 12) + 1}-${(id % 28) + 1}`,
        progress: Math.floor(Math.random() * 100)
      })
    }
    studentsData.value = mockData
    pagination.total = 100 // 模拟总数据量
    loading.value = false
  }, 500)
}

// 搜索学生
const searchStudents = () => {
  pagination.currentPage = 1
  fetchStudents()
  // 实际应用中，这里应该根据searchQuery过滤数据
}

// 重置搜索
const resetSearch = () => {
  searchQuery.value = ''
  pagination.currentPage = 1
  fetchStudents()
}

// 处理页码变化
const handleCurrentChange = (currentPage: number) => {
  pagination.currentPage = currentPage
  fetchStudents()
}

// 处理每页数量变化
const handleSizeChange = (pageSize: number) => {
  pagination.pageSize = pageSize
  pagination.currentPage = 1
  fetchStudents()
}

// 获取进度状态
const getProgressStatus = (progress: number) => {
  if (progress < 30) return 'exception'
  if (progress < 70) return 'warning'
  return 'success'
}

// 查看学生详情
const viewStudentDetail = (id: number) => {
  router.push(`/teacher/students/${id}`)
}

// 发送消息
const sendMessage = (id: number) => {
  ElMessage.info(`发送消息给学生ID: ${id}`)
  // 实际应用中，这里应该打开消息发送对话框
}

// 初始加载数据
onMounted(() => {
  fetchStudents()
})
</script>

<style lang="scss" scoped>
.student-management-page {
  min-height: 100vh;
  background-color: #f5f7fa;
  padding: 20px 0;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.page-header {
  margin-bottom: 30px;

  h1 {
    font-size: 2rem;
    color: #303133;
    margin-bottom: 10px;
  }

  p {
    font-size: 1.1rem;
    color: #606266;
  }
}

.card-container {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  padding: 20px;
}

.student-card {
  margin-bottom: 20px;
}

.search-bar {
  display: flex;
  gap: 10px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.search-input {
  flex: 1;
  min-width: 200px;
}

.avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  object-fit: cover;
}

.progress-container {
  padding: 5px 0;
}

.action-buttons {
  display: flex;
  gap: 5px;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 768px) {
  .search-bar {
    flex-direction: column;
  }

  .search-input {
    width: 100%;
  }

  .pagination-container {
    justify-content: center;
  }
}
</style>