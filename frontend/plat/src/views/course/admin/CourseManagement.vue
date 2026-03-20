<template>
  <div class="admin-course-management">
    <div class="page-header">
      <h2>课程管理</h2>
      <p class="subtitle">管理平台所有课程</p>
    </div>

    <el-card>
      <template #header>
        <div class="card-header">
          <div class="batch-actions">
            <span>课程列表</span>
            <div class="action-buttons">
              <el-button size="small" @click="handleSelectAll">全选</el-button>
              <el-button size="small" @click="handleClearSelection">清空选择</el-button>
              <el-button size="small" type="success" @click="batchPublish" :disabled="selectedCourses.length === 0">批量发布</el-button>
              <el-button size="small" type="info" @click="batchUnpublish" :disabled="selectedCourses.length === 0">批量下架</el-button>
              <el-button size="small" type="danger" @click="batchDelete" :disabled="selectedCourses.length === 0">批量删除</el-button>
            </div>
          </div>
        </div>
      </template>

      <div class="filter-container">
        <el-form :inline="true" :model="filterForm" class="filter-form">
          <el-form-item label="搜索">
            <el-input
              v-model="searchKeyword"
              placeholder="课程名称"
              style="width: 200px"
              clearable
              @clear="handleSearch"
              @keyup.enter="handleSearch"
            />
          </el-form-item>
          <el-form-item label="状态">
            <el-select style="width: 100px" v-model="filterForm.status" placeholder="全部状态" clearable>
              <el-option label="已发布" value="published" />
              <el-option label="草稿" value="draft" />
              <el-option label="未发布" value="unpublished" />
              <el-option label="已归档" value="archived" />
            </el-select>
          </el-form-item>
          <el-form-item label="难度">
            <el-select style="width: 100px"  v-model="filterForm.level" placeholder="全部难度" clearable>
              <el-option label="初级" value="beginner" />
              <el-option label="中级" value="intermediate" />
              <el-option label="高级" value="advanced" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">查询</el-button>
            <el-button @click="resetFilter">重置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <div v-loading="loading" class="table-container">
        <el-table :data="courses" style="width: 100%" border @selection-change="handleSelectionChange">
          <el-table-column type="selection" width="55" />
          <el-table-column prop="id" label="课程ID" width="80" />
          <el-table-column prop="title" label="课程名称" width="250" show-overflow-tooltip sortable />
          <el-table-column prop="teacher_name" label="教师" width="120" show-overflow-tooltip />
          <el-table-column label="价格" width="150" align="right">
            <template #default="scope">
              <div>
                <span class="current-price">¥{{ scope.row.price }}</span>
                <span v-if="scope.row.original_price && scope.row.original_price > scope.row.price" class="original-price">¥{{ scope.row.original_price }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="level" label="难度" width="100" align="center" sortable>
            <template #default="scope">
              <el-tag size="small" type="info">{{ scope.row.level || '暂无' }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="duration" label="时长(课时)" width="120" align="center" sortable />
          <el-table-column prop="student_count" label="学生数" width="100" align="center" sortable />
          <el-table-column prop="rating" label="评分" width="100" align="center">
            <template #default="scope">
              <div v-if="scope.row.rating">
                <el-rate v-model="scope.row.rating" disabled allow-half :max="5" />
                <span class="rating-text">{{ scope.row.rating.toFixed(1) }}</span>
              </div>
              <span v-else class="no-rating">暂无</span>
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100" align="center">
            <template #default="scope">
              <el-tag :type="getStatusTagType(scope.row.status)">
                {{ getStatusText(scope.row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="创建时间" width="180" sortable />
          <el-table-column label="操作" width="200" align="center">
            <template #default="scope">
              <el-button size="small" @click="viewCourse(scope.row)">查看</el-button>
              <el-button size="small" :type="scope.row.status === 'published' ? 'info' : 'success'" @click="toggleCourseStatus(scope.row)">
                {{ scope.row.status === 'published' ? '下架' : '发布' }}
              </el-button>
              <el-button size="small" type="danger" @click="deleteCourse(scope.row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>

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
import { ref, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRouter } from 'vue-router'
import { courseAPI } from '@/api/course'
import type { Course, SearchCourseParams } from '@/api/course'
import { userAPI } from '@/api/user'
import type { TeacherInfo } from '@/api/user'

// 扩展Course接口添加teacher_name属性
declare module '@/api/course' {
  interface Course {
    teacher_name?: string
  }
}

// 搜索关键词
const searchKeyword = ref('')
// 筛选表单
const filterForm = ref({
  status: '',
  level: ''
})
// 课程列表数据
const courses = ref<Course[]>([])
// 选中的课程
const selectedCourses = ref<Course[]>([])
// 教师信息映射
const teacherMap = ref<Record<number, TeacherInfo>>({})
// 分页数据
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
// 加载状态
const loading = ref(false)
// 路由
const router = useRouter()

/**
 * 获取教师信息
 * @param teacherId 教师ID
 * @returns 教师信息
 */
const getTeacherInfo = async (teacherId: number) => {
  if (!teacherMap.value[teacherId]) {
    try {
      const response = await userAPI.getTeacherInfo(teacherId)
      teacherMap.value[teacherId] = response.data
    } catch (error) {
      console.error(`获取教师${teacherId}信息失败`, error)
      // 提供默认值，确保UI不会崩溃
      teacherMap.value[teacherId] = {
        id: teacherId,
        user_id: teacherId,
        real_name: '未知教师',
        education: '',
        major: '',
        university: '',
        experience_years: 0,
        subjects: [],
        certificate_urls: [],
        introduction: '',
        hourly_rate: 0,
        location: '',
        verification_status: '',
        rating: 0,
        total_students: 0,
        total_hours: 0,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString()
      }
    }
  }
  return teacherMap.value[teacherId]
}

/**
 * 获取课程列表
 */
const fetchCourses = async () => {
  loading.value = true
  try {
    const params: SearchCourseParams = {
      keyword: searchKeyword.value,
      page: currentPage.value,
      pageSize: pageSize.value,
      status: filterForm.value.status || undefined,
      level: filterForm.value.level || undefined
    }

    const response = await courseAPI.getCourseList(params)
    const courseList = response.data.list || []

    // 使用Promise.all并行获取教师信息，提高性能
    const coursePromises = courseList.map(async (course) => {
      const teacher = await getTeacherInfo(course.teacher_id)
      course.teacher_name = teacher.real_name || '未知教师'
      return course
    })

    const processedCourses = await Promise.all(coursePromises)
    courses.value = processedCourses
    total.value = response.data.total || 0
  } catch (error) {
    console.error('获取课程列表失败:', error)
    ElMessage.error('获取课程列表失败，请稍后重试')
    // 提供模拟数据以展示界面功能
    courses.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

/**
 * 根据状态获取标签类型
 */
const getStatusTagType = computed(() => (status: string) => {
  switch (status) {
    case 'published':
      return 'success'
    case 'draft':
    case 'unpublished':
      return 'warning'
    default:
      return 'info'
  }
})

/**
 * 根据状态获取文本
 */
const getStatusText = computed(() => (status: string) => {
  switch (status) {
    case 'published':
      return '已发布'
    case 'draft':
      return '草稿'
    case 'unpublished':
      return '未发布'
    default:
      return status
  }
})

/**
 * 搜索课程
 */
const handleSearch = () => {
  currentPage.value = 1
  fetchCourses()
}

/**
 * 重置筛选条件
 */
const resetFilter = () => {
  searchKeyword.value = ''
  filterForm.value = {
    status: '',
    level: ''
  }
  currentPage.value = 1
  fetchCourses()
}

/**
 * 分页大小变化
 */
const handleSizeChange = (size: number) => {
  pageSize.value = size
  fetchCourses()
}

/**
 * 当前页码变化
 */
const handleCurrentChange = (current: number) => {
  currentPage.value = current
  fetchCourses()
}

/**
 * 查看课程详情
 */
const viewCourse = (course: Course) => {
  window.location.href = `http://localhost:3000/courses/${course.id}`
}

/**
   * 切换课程状态（发布/下架）
   */
const toggleCourseStatus = async (course: Course) => {
  const newStatus = course.status === 'published' ? 'unpublished' : 'published'
  const confirmMessage = newStatus === 'published' 
    ? `确定要发布课程《${course.title}》吗？` 
    : `确定要下架课程《${course.title}》吗？`
  
  try {
    await ElMessageBox.confirm(
      confirmMessage,
      '状态确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning' as const
      }
    )
    
    loading.value = true
    if (newStatus === 'published') {
      await courseAPI.publishCourse(course.id)
    } else {
      await courseAPI.unpublishCourse(course.id)
    }
    
    ElMessage.success(`课程${newStatus === 'published' ? '发布' : '下架'}成功`)
    fetchCourses() // 刷新列表
  } catch (error) {
    if (error !== 'cancel') {
      console.error('切换课程状态失败:', error)
      ElMessage.error(`课程${newStatus === 'published' ? '发布' : '下架'}失败`)
    }
  } finally {
    loading.value = false
  }
}

/**
   * 删除课程
   */
const deleteCourse = async (course: Course) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除课程《${course.title}》吗？此操作不可撤销。`,
      '删除确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    loading.value = true
    await courseAPI.deleteCourse(course.id)
    ElMessage.success('课程删除成功')
    fetchCourses() // 刷新列表
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除课程失败:', error)
      ElMessage.error('课程删除失败')
    }
  } finally {
    loading.value = false
  }
}

/**
 * 处理选择变化
 */
const handleSelectionChange = (selection: Course[]) => {
  selectedCourses.value = selection
}

/**
 * 全选
 */
const handleSelectAll = () => {
  if (courses.value.length > 0) {
    // 这里需要获取table实例来实现全选，暂时通过手动设置
    selectedCourses.value = [...courses.value]
  }
}

/**
 * 清空选择
 */
const handleClearSelection = () => {
  selectedCourses.value = []
}

/**
 * 批量发布课程
 */
const batchPublish = async () => {
  if (selectedCourses.value.length === 0) return
  
  try {
    await ElMessageBox.confirm(
      `确定要批量发布 ${selectedCourses.value.length} 个课程吗？`,
      '批量发布确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning' as const
      }
    )
    
    loading.value = true
    const courseIds = selectedCourses.value.map(course => course.id)
    await courseAPI.batchUpdateCourseStatus(courseIds, 'published')
    
    ElMessage.success(`成功发布 ${selectedCourses.value.length} 个课程`)
    fetchCourses() // 刷新列表
    selectedCourses.value = [] // 清空选择
  } catch (error) {
    if (error !== 'cancel') {
      console.error('批量发布课程失败:', error)
      ElMessage.error('批量发布课程失败')
    }
  } finally {
    loading.value = false
  }
}

/**
 * 批量下架课程
 */
const batchUnpublish = async () => {
  if (selectedCourses.value.length === 0) return
  
  try {
    await ElMessageBox.confirm(
      `确定要批量下架 ${selectedCourses.value.length} 个课程吗？`,
      '批量下架确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning' as const
      }
    )
    
    loading.value = true
    const courseIds = selectedCourses.value.map(course => course.id)
    await courseAPI.batchUpdateCourseStatus(courseIds, 'unpublished')
    
    ElMessage.success(`成功下架 ${selectedCourses.value.length} 个课程`)
    fetchCourses() // 刷新列表
    selectedCourses.value = [] // 清空选择
  } catch (error) {
    if (error !== 'cancel') {
      console.error('批量下架课程失败:', error)
      ElMessage.error('批量下架课程失败')
    }
  } finally {
    loading.value = false
  }
}

/**
 * 批量删除课程
 */
const batchDelete = async () => {
  if (selectedCourses.value.length === 0) return
  
  try {
    await ElMessageBox.confirm(
      `确定要批量删除 ${selectedCourses.value.length} 个课程吗？此操作不可撤销。`,
      '批量删除确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'danger' as const
      }
    )
    
    loading.value = true
    // 由于没有批量删除API，这里使用循环删除
    for (const course of selectedCourses.value) {
      await courseAPI.deleteCourse(course.id)
    }
    
    ElMessage.success(`成功删除 ${selectedCourses.value.length} 个课程`)
    fetchCourses() // 刷新列表
    selectedCourses.value = [] // 清空选择
  } catch (error) {
    if (error !== 'cancel') {
      console.error('批量删除课程失败:', error)
      ElMessage.error('批量删除课程失败')
    }
  } finally {
    loading.value = false
  }
}

// 组件挂载时获取课程数据
onMounted(() => {
  fetchCourses()
})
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
  margin-bottom: 10px;
  flex-wrap: wrap;
  gap: 10px;
}

.batch-actions {
  display: flex;
  align-items: center;
  gap: 20px;
  flex-wrap: wrap;
}

.action-buttons {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.filter-container {
  margin-bottom: 20px;
  padding: 15px;
  background-color: #f5f7fa;
  border-radius: 4px;
}

.filter-form {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 15px;
}

.filter-form .el-form-item {
  margin-bottom: 0;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.table-container {
  margin: 10px 0;
}

.current-price {
  font-weight: bold;
  color: #F56C6C;
  margin-right: 8px;
}

.original-price {
  font-size: 12px;
  color: #909399;
  text-decoration: line-through;
}

.rating-text {
  font-size: 12px;
  color: #606266;
  margin-left: 4px;
}

.no-rating {
  font-size: 12px;
  color: #909399;
}

.el-rate {
  display: inline-block;
  vertical-align: middle;
}

/* 操作按钮样式优化 */
.el-table .el-button--small {
  margin-right: 4px;
  padding: 4px 8px;
  font-size: 12px;
}

/* 最后一个按钮去除右边距 */
.el-table .el-button--small:last-child {
  margin-right: 0;
}
</style>