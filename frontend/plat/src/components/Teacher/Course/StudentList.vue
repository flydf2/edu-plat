<template>
  <div class="student-list">
    <div class="student-header">
      <h3>学生列表</h3>
      <el-input
        v-model="searchQuery"
        placeholder="搜索学生姓名或邮箱"
        class="search-input"
        clearable
        @clear="handleSearch"
        @input="handleSearch"
      >
        <template #prefix>
          <el-icon><Search /></el-icon>
        </template>
      </el-input>
    </div>

    <el-table :data="filteredStudents" style="width: 100%">
      <el-table-column prop="name" label="姓名" min-width="120">
        <template #default="{ row }">
          <div class="student-info">
            <el-avatar :size="32" :src="row.avatar" />
            <span class="student-name">{{ row.name }}</span>
          </div>
        </template>
      </el-table-column>
      <el-table-column prop="email" label="邮箱" min-width="180" />
      <el-table-column prop="enrollmentDate" label="报名时间" min-width="120">
        <template #default="{ row }">
          {{ formatDate(row.enrollmentDate) }}
        </template>
      </el-table-column>
      <el-table-column prop="progress" label="学习进度" min-width="120">
        <template #default="{ row }">
          <el-progress 
            :percentage="row.progress" 
            :color="getProgressColor(row.progress)"
          />
        </template>
      </el-table-column>
      <el-table-column label="操作" width="100">
        <template #default="{ row }">
          <el-button 
            type="primary" 
            link 
            @click="$emit('view-progress', row)"
          >
            查看详情
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pagination-container">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :total="totalStudents"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { Search } from '@element-plus/icons-vue'

interface Student {
  id: number
  name: string
  email: string
  avatar?: string
  enrollmentDate: string
  progress: number
}

const props = defineProps<{
  students: Student[]
}>()

defineEmits<{
  'view-progress': [student: Student]
}>()

const searchQuery = ref('')
const currentPage = ref(1)
const pageSize = ref(10)

const filteredStudents = computed(() => {
  let filtered = props.students
  
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(
      student => 
        student.name.toLowerCase().includes(query) ||
        student.email.toLowerCase().includes(query)
    )
  }
  
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  
  return filtered.slice(start, end)
})

const totalStudents = computed(() => {
  let filtered = props.students
  
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(
      student => 
        student.name.toLowerCase().includes(query) ||
        student.email.toLowerCase().includes(query)
    )
  }
  
  return filtered.length
})

const handleSearch = () => {
  currentPage.value = 1
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
  currentPage.value = 1
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
}

const formatDate = (date: string) => {
  return new Date(date).toLocaleDateString('zh-CN')
}

const getProgressColor = (progress: number) => {
  if (progress >= 80) return '#67C23A'
  if (progress >= 60) return '#409EFF'
  if (progress >= 40) return '#E6A23C'
  return '#F56C6C'
}
</script>

<style scoped>
.student-list {
  background: #fff;
  border-radius: 8px;
  padding: 20px;
}

.student-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.student-header h3 {
  margin: 0;
  color: #303133;
}

.search-input {
  width: 300px;
}

.student-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.student-name {
  font-weight: 500;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 768px) {
  .student-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .search-input {
    width: 100%;
  }
}
</style>