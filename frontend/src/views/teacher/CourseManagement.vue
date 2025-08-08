<template>
  <div class="course-management-page">
    <div class="container">
      <div class="page-header">
        <h1>课程管理</h1>
        <p>管理您的所有课程</p>
      </div>

      <div class="action-bar">
        <el-button type="primary" @click="createCourse"><el-icon><Plus /></el-icon> 创建新课程</el-button>
      </div>

      <div class="search-filter">
        <el-form :model="searchForm" class="search-form">
          <el-form-item>
            <el-input
              v-model="searchForm.keyword"
              placeholder="搜索课程名称"
              :prefix-icon="Search"
              class="search-input"
            />
          </el-form-item>
          <el-form-item>
            <el-select
              v-model="searchForm.status"
              placeholder="选择课程状态"
              class="status-select"
            >
              <el-option label="全部状态" value=""></el-option>
              <el-option label="草稿" value="draft"></el-option>
              <el-option label="已发布" value="published"></el-option>
              <el-option label="已下架" value="unpublished"></el-option>
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="searchCourses">搜索</el-button>
            <el-button @click="resetSearch">重置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <div class="course-table-container">
        <el-table
          v-loading="loading"
          :data="courses"
          border
          style="width: 100%"
          class="course-table"
        >
          <el-table-column prop="id" label="课程ID" width="80" />
          <el-table-column prop="title" label="课程名称" width="200" />
          <el-table-column label="课程封面" width="100">
            <template #default="scope">
              <img :src="scope.row.image" alt="课程封面" class="course-image" />
            </template>
          </el-table-column>
          <el-table-column prop="category" label="分类" width="100" />
          <el-table-column prop="students" label="学生数量" width="100" />
          <el-table-column prop="rating" label="评分" width="100" />
          <el-table-column prop="status" label="状态" width="100" formatter="formatStatus" />
          <el-table-column prop="createdAt" label="创建时间" width="180" formatter="formatDate" />
          <el-table-column label="操作" width="200" fixed="right">
            <template #default="scope">
              <div class="course-actions">
                <el-button type="primary" size="small" @click="editCourse(scope.row.id)">编辑</el-button>
                <el-button
                  v-if="scope.row.status === 'draft' || scope.row.status === 'unpublished'"
                  type="success"
                  size="small"
                  @click="publishCourse(scope.row.id)"
                >
                  发布
                </el-button>
                <el-button
                  v-if="scope.row.status === 'published'"
                  type="warning"
                  size="small"
                  @click="unpublishCourse(scope.row.id)"
                >
                  下架
                </el-button>
                <el-button type="danger" size="small" @click="deleteCourse(scope.row.id)">删除</el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="pagination.currentPage"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="pagination.total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { Search, Plus } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'

declare interface SearchForm {
  keyword: string
  status: string
}

declare interface Course {
  id: number
  title: string
  image: string
  category: string
  students: number
  rating: number
  status: string
  createdAt: string
}

declare interface Pagination {
  currentPage: number
  pageSize: number
  total: number
}

const router = useRouter()
const searchForm = reactive<SearchForm>({
  keyword: '',
  status: ''
})
const courses = ref<Course[]>([])
const pagination = reactive<Pagination>({
  currentPage: 1,
  pageSize: 10,
  total: 0
})
const loading = ref(false)

// 状态名称映射
const statusMap: Record<string, string> = {
  'draft': '草稿',
  'published': '已发布',
  'unpublished': '已下架'
}

// 状态样式映射
const statusStyleMap: Record<string, string> = {
  'draft': 'el-tag--info',
  'published': 'el-tag--success',
  'unpublished': 'el-tag--warning'
}

// 格式化状态
const formatStatus = (row: Course) => {
  const statusName = statusMap[row.status] || row.status
  const statusStyle = statusStyleMap[row.status] || 'el-tag--default'
  return `<span class="el-tag ${statusStyle}">${statusName}</span>`
}

// 格式化日期
const formatDate = (row: Course) => {
  const date = new Date(row.createdAt)
  return date.toLocaleString()
}

// 模拟数据加载
const loadCourses = () => {
  loading.value = true
  // 实际应用中，这里应该调用API获取数据
  setTimeout(() => {
    courses.value = [
      {
        id: 1,
        title: '高等数学基础',
        image: 'https://picsum.photos/id/1/100/100',
        category: '数学',
        students: 35,
        rating: 4.8,
        status: 'published',
        createdAt: '2023-05-15T10:30:00Z'
      },
      {
        id: 2,
        title: '线性代数',
        image: 'https://picsum.photos/id/20/100/100',
        category: '数学',
        students: 28,
        rating: 4.6,
        status: 'published',
        createdAt: '2023-05-20T14:15:00Z'
      },
      {
        id: 3,
        title: '概率论与数理统计',
        image: 'https://picsum.photos/id/48/100/100',
        category: '数学',
        students: 32,
        rating: 4.7,
        status: 'published',
        createdAt: '2023-05-25T09:45:00Z'
      },
      {
        id: 4,
        title: '复变函数',
        image: 'https://picsum.photos/id/96/100/100',
        category: '数学',
        students: 0,
        rating: 0,
        status: 'draft',
        createdAt: '2023-06-01T16:20:00Z'
      },
      {
        id: 5,
        title: '微积分进阶',
        image: 'https://picsum.photos/id/225/100/100',
        category: '数学',
        students: 15,
        rating: 4.5,
        status: 'unpublished',
        createdAt: '2023-06-10T11:05:00Z'
      }
    ]
    pagination.total = 12 // 模拟总数据量
    loading.value = false
  }, 500)
}

// 搜索课程
const searchCourses = () => {
  ElMessage.info('搜索课程: ' + JSON.stringify(searchForm))
  // 实际应用中，这里应该调用API搜索课程
  pagination.currentPage = 1
  loadCourses() // 模拟重新加载数据
}

// 重置搜索
const resetSearch = () => {
  searchForm.keyword = ''
  searchForm.status = ''
  searchCourses()
}

// 创建新课程
const createCourse = () => {
  router.push('/teacher/courses/create')
}

// 编辑课程
const editCourse = (courseId: number) => {
  router.push(`/teacher/courses/${courseId}/edit`)
}

// 发布课程
const publishCourse = (courseId: number) => {
  ElMessageBox.confirm('确定要发布此课程吗？', '发布课程', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'success'
  }).then(() => {
    // 实际应用中，这里应该调用API发布课程
    ElMessage.success('课程已发布')
    loadCourses() // 重新加载课程数据
  }).catch(() => {
    // 取消操作
  })
}

// 下架课程
const unpublishCourse = (courseId: number) => {
  ElMessageBox.confirm('确定要下架此课程吗？', '下架课程', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(() => {
    // 实际应用中，这里应该调用API下架课程
    ElMessage.success('课程已下架')
    loadCourses() // 重新加载课程数据
  }).catch(() => {
    // 取消操作
  })
}

// 删除课程
const deleteCourse = (courseId: number) => {
  ElMessageBox.confirm('确定要删除此课程吗？删除后将无法恢复！', '删除课程', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'danger'
  }).then(() => {
    // 实际应用中，这里应该调用API删除课程
    ElMessage.success('课程已删除')
    loadCourses() // 重新加载课程数据
  }).catch(() => {
    // 取消操作
  })
}

// 分页大小变化
const handleSizeChange = (size: number) => {
  pagination.pageSize = size
  loadCourses() // 模拟重新加载数据
}

// 当前页码变化
const handleCurrentChange = (current: number) => {
  pagination.currentPage = current
  loadCourses() // 模拟重新加载数据
}

// 初始加载数据
loadCourses()
</script>

<style lang="scss" scoped>
.course-management-page {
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

.action-bar {
  margin-bottom: 20px;
  text-align: right;
}

.search-filter {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 30px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
}

.search-form {
  display: flex;
  flex-wrap: wrap;
  gap: 15px;
  align-items: center;
}

.search-input {
  width: 300px;
}

.status-select {
  width: 180px;
}

.course-table-container {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  overflow: hidden;
  margin-bottom: 30px;
}

.course-table {
  .course-image {
    width: 60px;
    height: 60px;
    object-fit: cover;
    border-radius: 4px;
  }

  .course-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 5px;
  }
}

.pagination-container {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  text-align: center;
}

@media (max-width: 768px) {
  .search-form {
    flex-direction: column;
    align-items: stretch;
  }

  .search-input,
  .status-select {
    width: 100%;
  }

  .course-table {
    display: block;
    overflow-x: auto;
  }
}
</style>