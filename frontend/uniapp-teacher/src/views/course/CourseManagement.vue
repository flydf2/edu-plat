<template>
  <div class="course-management-container">
    <h1>课程管理</h1>
    
    <!-- 操作栏 -->
    <el-card class="action-card">
      <el-row :gutter="20">
        <el-col :span="12">
          <el-input v-model="searchQuery" placeholder="搜索课程" prefix-icon="el-icon-search">
            <template #append>
              <el-button type="primary" @click="handleSearch">搜索</el-button>
            </template>
          </el-input>
        </el-col>
        <el-col :span="12" style="text-align: right;">
          <el-button type="primary" @click="navigateTo('/teacher/courses/create')">
            <el-icon><Plus /></el-icon>
            创建课程
          </el-button>
        </el-col>
      </el-row>
    </el-card>
    
    <!-- 课程列表 -->
    <el-card class="courses-card">
      <!-- 卡片布局 -->
      <div class="card-list">
        <el-card v-for="course in courses" :key="course.id" class="course-card">
          <div class="course-card-content">
            <div class="course-header">
              <h4>{{ course.title }}</h4>
              <span class="course-id">ID: {{ course.id }}</span>
            </div>
            <div class="course-body">
              <div class="course-info">
                <span class="info-label">分类:</span>
                <span class="info-value">{{ course.category }}</span>
              </div>
              <div class="course-info">
                <span class="info-label">难度:</span>
                <span class="info-value">{{ course.level }}</span>
              </div>
              <div class="course-info">
                <span class="info-label">价格:</span>
                <span class="info-value price">¥{{ course.price }}</span>
              </div>
              <div class="course-info">
                <span class="info-label">学生数:</span>
                <span class="info-value">{{ course.students }}</span>
              </div>
              <div class="course-info">
                <span class="info-label">评分:</span>
                <span class="info-value rating">{{ course.rating }}</span>
              </div>
              <div class="course-actions">
                <el-button type="primary" size="small" @click="navigateTo(`/teacher/courses/${course.id}`)">
                  查看
                </el-button>
                <el-button type="warning" size="small" @click="navigateTo(`/teacher/courses/${course.id}/edit`)">
                  编辑
                </el-button>
                <el-button type="success" size="small" @click="navigateTo(`/teacher/courses/${course.id}/content`)">
                  内容管理
                </el-button>
                <el-button type="danger" size="small" @click="handleDelete(course.id)">
                  删除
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
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { courseAPI } from '../../api/course'

const router = useRouter()
const searchQuery = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(100)
const loading = ref(false)

// 课程数据
const courses = reactive<any[]>([])

// 加载课程列表
const loadCourses = async () => {
  try {
    loading.value = true
    const response = await courseAPI.getCourses({
      page: currentPage.value,
      pageSize: pageSize.value,
      keyword: searchQuery.value
    })
    const data = response.data
    console.log('课程列表数据:', data)
    if (data.list && Array.isArray(data.list)) {
      // 清空现有数据
      courses.length = 0
      // 添加新数据
      data.list.forEach((course: any) => {
        courses.push({
          id: course.id,
          title: course.title,
          category: course.category,
          level: course.level,
          price: course.price,
          students: course.student_count || 0,
          rating: course.rating || 0
        })
      })
      // 更新总数
      total.value = data.total || 0
    } else {
      console.error('课程列表数据格式错误:', data)
      ElMessage.error('获取课程列表失败：数据格式错误')
    }
  } catch (error) {
    console.error('获取课程列表失败:', error)
    ElMessage.error('获取课程列表失败')
  } finally {
    loading.value = false
  }
}

// 搜索课程
const handleSearch = async () => {
  currentPage.value = 1
  await loadCourses()
}

// 分页处理
const handleSizeChange = async (size: number) => {
  pageSize.value = size
  await loadCourses()
}

const handleCurrentChange = async (current: number) => {
  currentPage.value = current
  await loadCourses()
}

// 导航到指定页面
const navigateTo = (path: string) => {
  router.push(path)
}

// 删除课程
const handleDelete = async (id: string) => {
  try {
    await ElMessageBox.confirm('确定要删除这个课程吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    // 调用 API 删除课程
    await courseAPI.deleteCourse(id)
    ElMessage.success('课程删除成功')
    // 重新加载课程列表
    await loadCourses()
  } catch (error) {
    // 取消删除
    if (error !== 'cancel') {
      console.error('删除课程失败:', error)
      ElMessage.error('删除课程失败')
    }
  }
}

// 组件挂载时获取课程列表
onMounted(async () => {
  await loadCourses()
})
</script>

<style scoped>
.course-management-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.course-management-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.action-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.courses-card {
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

.course-card {
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.course-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.course-card-content {
  padding: 15px;
}

.course-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 15px;
}

.course-header h4 {
  margin: 0;
  color: #303133;
  font-size: 16px;
  flex: 1;
  margin-right: 10px;
}

.course-id {
  font-size: 12px;
  color: #909399;
  background-color: #f5f7fa;
  padding: 2px 8px;
  border-radius: 4px;
}

.course-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.course-info {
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
}

.info-value.price {
  color: #f56c6c;
  font-weight: 500;
}

.info-value.rating {
  color: #e6a23c;
  font-weight: 500;
}

.course-actions {
  display: flex;
  gap: 8px;
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid #f0f0f0;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .course-management-container {
    padding: 10px;
  }
  
  .course-management-container h1 {
    font-size: 20px;
    margin-bottom: 20px;
  }
  
  .action-card {
    margin-bottom: 15px;
  }
  
  .card-list {
    grid-template-columns: 1fr;
    gap: 10px;
  }
  
  .course-card-content {
    padding: 12px;
  }
  
  .course-header h4 {
    font-size: 14px;
  }
  
  .info-label {
    font-size: 13px;
    min-width: 70px;
  }
  
  .info-value {
    font-size: 13px;
  }
  
  .course-actions {
    flex-wrap: wrap;
  }
  
  .course-actions .el-button {
    flex: 1;
    min-width: 80px;
  }
}

@media (min-width: 769px) and (max-width: 1024px) {
  .card-list {
    grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
  }
}
</style>