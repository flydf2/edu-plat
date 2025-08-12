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
            <el-select
              v-model="selectedCourseId"
              placeholder="选择课程"
              class="course-select"
              @change="filterByCourse"
            >
              <el-option label="全部课程" :value="undefined" />
              <el-option
                v-for="course in courses"
                :key="course.id"
                :label="course.title"
                :value="course.id"
              />
            </el-select>
            <el-button type="primary" @click="searchStudents">搜索</el-button>
            <el-button @click="resetSearch">重置</el-button>
            <el-button type="success" @click="exportStudents">导出数据</el-button>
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
                  :src="scope.row.avatar"
                  alt="学生头像"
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
            <el-table-column label="操作" width="180" fixed="right">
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
                    @click="sendMessage(scope.row.id, scope.row.name)"
                  >
                    发送消息
                  </el-button>
                </div>
              </template>
            </el-table-column>
          </el-table>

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
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElLoading } from 'element-plus'
import { userAPI } from '@/api/user'
import { courseAPI } from '@/api/course'
import { enrollmentAPI } from '@/api/enrollment'
import { messageAPI } from '@/api/message'
import type { StudentInfo } from '@/api/user'
import type { Course } from '@/api/course'
import type { StudentCourseInfo, Enrollment } from '@/api/enrollment'

declare interface Student {
  id: number
  name: string
  avatar: string
  email: string
  phone: string
  courseName: string
  enrollDate: string
  progress: number
  courseId: number
}

declare interface Pagination {
  currentPage: number
  pageSize: number
  total: number
}

declare interface SearchParams {
  query?: string
  courseId?: number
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
const searchParams = reactive<SearchParams>({})
const courses = ref<Course[]>([])
const selectedCourseId = ref<number | undefined>(undefined)

// 获取教师的课程列表
const fetchTeacherCourses = async () => {
  try {
    const userInfoResponse = await userAPI.getUserProfile()
    const teacherId = userInfoResponse.data.id
    const coursesResponse = await courseAPI.getCourseList({
      teacher_id: teacherId,
      page: 1,
      pageSize: 100
    })
    courses.value = coursesResponse.data.list
    return coursesResponse.data.list
  } catch (error) {
    ElMessage.error('获取课程列表失败')
    console.error('获取课程列表失败:', error)
    return []
  }
}

// 获取学生数据
const fetchStudents = async () => {
  loading.value = true
  try {
    // 获取教师信息
    const userInfoResponse = await userAPI.getUserProfile()
    const teacherId = userInfoResponse.data.id

    // 构建请求参数
    const params = {
      page: pagination.currentPage,
      pageSize: pagination.pageSize,
      query: searchParams.query
    }

    // 获取教师的学生报名信息
    const enrollmentsResponse = await enrollmentAPI.getTeacherStudentEnrollments(teacherId, params)

    // 提取所有学生ID
    const studentIds = enrollmentsResponse.data.list.map(enrollment => enrollment.student_id)

    // 批量获取学生信息
    let studentInfos: Record<number, StudentInfo> = {}
    if (studentIds.length > 0) {
      const studentInfoResponse = await userAPI.getUserList({ids:studentIds,page:1,pageSize:100})
      studentInfos = studentInfoResponse.data.list.reduce((acc: Record<number, StudentInfo>, student: StudentInfo) => {
        acc[student.id] = student
        return acc
      }, {})
    }
console.info(studentInfos)
    // 处理学生报名数据
    const studentsWithCourses = enrollmentsResponse.data.list.map(enrollment => {
      const studentInfo = studentInfos[enrollment.student_id] || {}
      return {
        id: studentInfo.id || enrollment?.student_id,
        name: studentInfo.real_name?? (studentInfo.nickname ?? studentInfo.username ?? '未知'),
        avatar: studentInfo.avatar_url || 'https://picsum.photos/40/40',
        email: studentInfo.email??'未知',
        phone: studentInfo.phone??'未知',
        courseName: enrollment.course?.title??'未知',
        courseId: enrollment.course?.id??'未知',
        enrollDate: enrollment.expires_at	??'未知'.split('T')[0],
        progress: enrollment.progress??0
      }
    })

    studentsData.value = studentsWithCourses
    pagination.total = enrollmentsResponse.data.total
  } catch (error) {
    ElMessage.error('获取学生数据失败')
    console.error('获取学生数据失败:', error)
  } finally {
    loading.value = false
  }
}

// 搜索学生
const searchStudents = () => {
  searchParams.query = searchQuery.value
  pagination.currentPage = 1
  fetchStudents()
}

// 按课程筛选
const filterByCourse = (courseId?: number) => {
  selectedCourseId.value = courseId
  searchParams.courseId = courseId
  pagination.currentPage = 1
  fetchStudents()
}

// 重置搜索
const resetSearch = () => {
  searchQuery.value = ''
  selectedCourseId.value = undefined
  searchParams.query = undefined
  searchParams.courseId = undefined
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
const sendMessage = async (studentId: number, studentName: string) => {
  try {
    // 这里可以打开消息发送对话框
    ElMessage.info(`打开发送消息对话框给: ${studentName}`)
    // 实际实现中，可以使用ElDialog组件
    // 并调用messageAPI.sendMessage发送消息
  } catch (error) {
    ElMessage.error('打开消息发送对话框失败')
    console.error('打开消息发送对话框失败:', error)
  }
}

// 导出学生数据
const exportStudents = async () => {
  const loadingInstance = ElLoading.service({
    lock: true,
    text: '正在导出数据...',
    background: 'rgba(0, 0, 0, 0.7)'
  })
  try {
    // 实现导出功能
    await new Promise(resolve => setTimeout(resolve, 1500)) // 模拟API请求
    ElMessage.success('学生数据导出成功')
  } catch (error) {
    ElMessage.error('学生数据导出失败')
    console.error('学生数据导出失败:', error)
  } finally {
    loadingInstance.close()
  }
}

// 初始加载数据
onMounted(async () => {
  await fetchTeacherCourses()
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
  align-items: center;
}

.search-input {
  flex: 1;
  min-width: 200px;
}

.course-select {
  min-width: 180px;
  margin-right: 10px;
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
    align-items: stretch;
  }

  .search-input,
  .course-select {
    width: 100%;
    margin-right: 0;
    margin-bottom: 10px;
  }

  .pagination-container {
    justify-content: center;
  }
}
</style>