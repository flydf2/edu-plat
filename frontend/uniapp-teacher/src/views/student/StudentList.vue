<template>
  <div class="student-list-container">
    <h1>学生管理</h1>
    
    <!-- 搜索和筛选 -->
    <el-card class="search-card">
      <el-row :gutter="20">
        <el-col :span="12">
          <el-input v-model="searchQuery" placeholder="搜索学生" prefix-icon="el-icon-search">
            <template #append>
              <el-button type="primary" @click="handleSearch">搜索</el-button>
            </template>
          </el-input>
        </el-col>
        <el-col :span="8">
          <el-select v-model="courseFilter" placeholder="筛选课程">
            <el-option label="全部" value="" />
            <el-option label="Vue 3 实战" value="Vue 3 实战" />
            <el-option label="TypeScript 入门" value="TypeScript 入门" />
            <el-option label="Node.js 高级" value="Node.js 高级" />
            <el-option label="React 基础" value="React 基础" />
          </el-select>
        </el-col>
      </el-row>
    </el-card>
    
    <!-- 学生列表 -->
    <el-card class="students-card">
      <!-- 卡片布局 -->
      <div class="card-list">
        <el-card v-for="student in students" :key="student.id" class="student-card">
          <div class="student-card-content">
            <div class="student-header">
              <h4>{{ student.name }}</h4>
              <span class="student-id">ID: {{ student.id }}</span>
            </div>
            <div class="student-body">
              <div class="student-info">
                <span class="info-label">邮箱:</span>
                <span class="info-value">{{ student.email }}</span>
              </div>
              <div class="student-info">
                <span class="info-label">电话:</span>
                <span class="info-value">{{ student.phone }}</span>
              </div>
              <div class="student-info">
                <span class="info-label">年级:</span>
                <span class="info-value">{{ student.grade }}</span>
              </div>
              <div class="student-info">
                <span class="info-label">学校:</span>
                <span class="info-value">{{ student.school }}</span>
              </div>
              <div class="student-info">
                <span class="info-label">科目:</span>
                <span class="info-value">{{ student.subjects }}</span>
              </div>
              <div class="student-actions">
                <el-button type="primary" size="small" @click="navigateTo(`/teacher/students/${student.id}`)">
                  查看
                </el-button>
              </div>
            </div>
          </div>
        </el-card>
      </div>
      
      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { userAPI } from '../../api/user'

const router = useRouter()
const searchQuery = ref('')
const courseFilter = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(100)
const loading = ref(false)

// 学生数据
const students = reactive<any[]>([])

// 加载学生列表
const loadStudents = async () => {
  try {
    loading.value = true
    const response = await userAPI.getStudentList({
      page: currentPage.value,
      pageSize: pageSize.value,
      search: searchQuery.value
    })
    console.log('学生列表数据:', response)
    if (response.data && Array.isArray(response.data.list)) {
      // 清空现有数据
      students.length = 0
      // 添加新数据
      response.data.list.forEach((student: any) => {
        students.push({
          id: student.id,
          name: student.real_name || student.name || `学生${student.id}`,
          email: student.email || '',
          phone: student.phone || '',
          grade: student.grade || '未设置',
          school: (student as any).school || '未设置',
          subjects: (student as any).learning_subjects ? (student as any).learning_subjects.join('、') : '未设置'
        })
      })
      // 更新总数
      total.value = response.data.total || 0
    } else {
      console.error('学生列表数据格式错误:', response)
      ElMessage.error('获取学生列表失败：数据格式错误')
    }
  } catch (error) {
    console.error('获取学生列表失败:', error)
    ElMessage.error('获取学生列表失败')
  } finally {
    loading.value = false
  }
}

// 搜索学生
const handleSearch = async () => {
  currentPage.value = 1
  await loadStudents()
}

// 分页处理
const handleSizeChange = async (size: number) => {
  pageSize.value = size
  await loadStudents()
}

const handleCurrentChange = async (current: number) => {
  currentPage.value = current
  await loadStudents()
}

// 导航到指定页面
const navigateTo = (path: string) => {
  router.push(path)
}

// 初始加载
onMounted(async () => {
  await loadStudents()
})
</script>

<style scoped>
.student-list-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.student-list-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.search-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.students-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

/* 卡片布局样式 */
.card-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 15px;
  margin-bottom: 20px;
}

.student-card {
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.student-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.student-card-content {
  padding: 15px;
}

.student-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 15px;
}

.student-header h4 {
  margin: 0;
  color: #303133;
  font-size: 16px;
  flex: 1;
  margin-right: 10px;
}

.student-id {
  font-size: 12px;
  color: #909399;
  background-color: #f5f7fa;
  padding: 2px 8px;
  border-radius: 4px;
}

.student-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.student-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.info-label {
  font-size: 14px;
  color: #606266;
  min-width: 80px;
}

.info-value {
  font-size: 14px;
  color: #303133;
  word-break: break-word;
}

.student-progress {
  margin-top: 5px;
}

.student-progress .info-label {
  display: block;
  margin-bottom: 5px;
}

.student-actions {
  margin-top: 15px;
  padding-top: 10px;
  border-top: 1px solid #f0f0f0;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .student-list-container {
    padding: 10px;
  }
  
  .student-list-container h1 {
    font-size: 20px;
    margin-bottom: 20px;
  }
  
  .search-card {
    margin-bottom: 15px;
  }
  
  .card-list {
    grid-template-columns: 1fr;
    gap: 10px;
  }
  
  .student-card-content {
    padding: 12px;
  }
  
  .student-header h4 {
    font-size: 14px;
  }
  
  .info-label {
    font-size: 13px;
    min-width: 70px;
  }
  
  .info-value {
    font-size: 13px;
  }
}

@media (min-width: 769px) and (max-width: 1024px) {
  .card-list {
    grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
  }
}
</style>