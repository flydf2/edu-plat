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
import { ElMessage } from 'element-plus'
import { userAPI } from '@/api/user'
import { courseAPI } from '@/api/course'
import { enrollmentAPI } from '@/api/enrollment'
import type { StudentInfo } from '@/api/user'
import type { Course } from '@/api/course'
import type { StudentCourseInfo } from '@/api/enrollment'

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
const fetchStudents = async () => {
  loading.value = true
  try {
    // 获取教师信息
    const userInfoResponse = await userAPI.getUserProfile()
    const teacherId = userInfoResponse.data.id

    // 获取教师的学生报名信息
    const enrollmentsResponse = await enrollmentAPI.getTeacherStudentEnrollments(teacherId, {
      page: pagination.currentPage,
      page_size: pagination.pageSize
    })

    // 处理学生报名数据
    const studentsWithCourses = []
    for (const enrollment of enrollmentsResponse.data.list) {
      // 获取学生信息
      const studentInfoResponse = await userAPI.getUserInfo(enrollment.student_id)
      const studentInfo = studentInfoResponse.data

      studentsWithCourses.push({
        id: studentInfo.id,
        name: studentInfo.real_name || studentInfo.username,
        avatar: studentInfo.avatar_url || 'https://picsum.photos/40/40',
        email: studentInfo.email || '',
        phone: studentInfo.phone || '',
        courseName: enrollment.course_name,
        enrollDate: enrollment.enroll_date.split('T')[0],
        progress: enrollment.progress
      })
    }

    studentsData.value = studentsWithCourses
    pagination.total = enrollmentsResponse.data.total
  } catch (error) {
    ElMessage.error('获取学生数据失败')
    console.error('获取学生数据失败:', error)
  } finally {
    loading.value = false
  }
}

// 获取教师的课程列表 (不再使用，但保留函数定义以避免错误)
const fetchTeacherCourses = async () => {
  try {
    const userInfoResponse = await userAPI.getUserProfile()
    const teacherId = userInfoResponse.data.id
    const coursesResponse = await courseAPI.getCourseList({
      teacher_id: teacherId,
      page: 1,
      page_size: 100
    })
    return coursesResponse.data.list
  } catch (error) {
    ElMessage.error('获取课程列表失败')
    console.error('获取课程列表失败:', error)
    return []
  }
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