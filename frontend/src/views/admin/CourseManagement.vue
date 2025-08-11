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
            @clear="handleSearch"
            @change="handleSearch"
          />
        </div>
      </template>

      <el-table :data="courses" style="width: 100%">
        <el-table-column prop="title" label="课程名称" width="200" />
        <el-table-column prop="teacher_name" label="教师" width="120" />
        <el-table-column prop="price" label="价格" width="100">
          <template #default="scope">¥{{ scope.row.price }}</template>
        </el-table-column>
        <el-table-column prop="student_count" label="学生数" width="100" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.status === 'published' ? 'success' : 'warning'">
              {{ scope.row.status === 'published' ? '已发布' : '草稿' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="150" />
        <el-table-column label="操作">
          <template #default="scope">
            <el-button size="small" @click="viewCourse(scope.row)">查看</el-button>
            <el-button size="small" type="warning" @click="editCourse(scope.row)">编辑</el-button>
            <el-button size="small" type="danger" @click="deleteCourse(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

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
import { ref, onMounted } from 'vue'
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
// 课程列表数据
const courses = ref<Course[]>([])
// 教师信息映射
const teacherMap = ref<Record<number, TeacherInfo>>({})
// 分页数据
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
// 路由
const router = useRouter()

// 获取教师信息
const getTeacherInfo = async (teacherId: number) => {
  if (!teacherMap.value[teacherId]) {
    try {
      const response = await userAPI.getTeacherInfo(teacherId)
      teacherMap.value[teacherId] = response.data
    } catch (error) {
      console.error(`获取教师${teacherId}信息失败`, error)
      teacherMap.value[teacherId] = { id: teacherId, real_name: '未知教师' } as TeacherInfo
    }
  }
  return teacherMap.value[teacherId]
}

// 获取课程列表
const fetchCourses = async () => {
  try {
    const params: SearchCourseParams = {
      keyword: searchKeyword.value,
      page: currentPage.value,
      page_size: pageSize.value
    }

    const response = await courseAPI.getCourseList(params)
    const courseList = response.data.list

    // 获取每个课程的教师信息
    for (const course of courseList) {
      const teacher = await getTeacherInfo(course.teacher_id)
      course.teacher_name = teacher.real_name || '未知教师'
    }

    courses.value = courseList
    total.value = response.data.total
  } catch (error) {
    ElMessage.error('获取课程列表失败')
    console.error('Failed to fetch courses:', error)
  }
}

// 搜索课程
const handleSearch = () => {
  currentPage.value = 1
  fetchCourses()
}

// 分页大小变化
const handleSizeChange = (size: number) => {
  pageSize.value = size
  fetchCourses()
}

// 当前页码变化
const handleCurrentChange = (current: number) => {
  currentPage.value = current
  fetchCourses()
}

// 查看课程
const viewCourse = (course: Course) => {
  router.push({ name: 'AdminCourseDetail', params: { id: course.id } })
}

// 编辑课程
const editCourse = (course: Course) => {
  router.push({ name: 'AdminCourseEdit', params: { id: course.id } })
}

// 删除课程
const deleteCourse = (course: Course) => {
  ElMessageBox.confirm(
    `确定要删除课程《${course.title}》吗？`,
    '删除确认',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }
  )
  .then(async () => {
    try {
      await courseAPI.deleteCourse(course.id)
      ElMessage.success('课程删除成功')
      fetchCourses()
    } catch (error) {
      ElMessage.error('课程删除失败')
      console.error('Failed to delete course:', error)
    }
  })
  .catch(() => {
    // 取消删除
  })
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
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>