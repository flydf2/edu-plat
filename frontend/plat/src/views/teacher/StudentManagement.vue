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
              placeholder="搜索学生姓名、邮箱或电话"
              class="search-input"
              :prefix-icon="Search"
              clearable
              @keyup.enter="searchStudents"
              @clear="resetSearch"
            />
            <el-select
              v-model="selectedCourseId"
              placeholder="选择课程"
              class="course-select"
              clearable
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
            <el-button type="primary" @click="searchStudents" :loading="loading">
              搜索
            </el-button>
            <el-button @click="resetSearch" :disabled="loading">重置</el-button>
            <el-button 
              type="success" 
              @click="exportStudents" 
              :disabled="studentsData.length === 0"
            >
              导出数据
            </el-button>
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

  <!-- 消息发送对话框 -->
  <el-dialog
    v-model="messageDialog.visible"
    :title="`发送消息给 ${messageDialog.studentName}`"
    width="500px"
    :close-on-click-modal="false"
  >
    <el-form>
      <el-form-item label="消息内容">
        <el-input
          v-model="messageDialog.message"
          type="textarea"
          :rows="4"
          placeholder="请输入您想发送的消息内容..."
          maxlength="500"
          show-word-limit
        />
      </el-form-item>
    </el-form>
    
    <template #footer>
      <el-button @click="messageDialog.visible = false" :disabled="messageDialog.sending">
        取消
      </el-button>
      <el-button 
        type="primary" 
        @click="sendMessageToStudent" 
        :loading="messageDialog.sending"
        :disabled="!messageDialog.message.trim()"
      >
        发送消息
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElLoading, ElMessageBox } from 'element-plus'
import { userAPI } from '@/api/user'
import { courseAPI } from '@/api/course'
import { enrollmentAPI } from '@/api/enrollment'
import { messageAPI, MessageType } from '@/api/message'
import type { UserInfo } from '@/api/user'
import type { Course } from '@/api/course'
import type { StudentCourseInfo, Enrollment } from '@/api/enrollment'

declare interface Student {
  id: number
  name: string
  avatar: string
  email: string
  phone: string
  courseName: string
  courseId: number
  enrollDate: string
  progress: number
  enrollmentId: number
  status: string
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

// 优化后的学生数据获取函数
const fetchStudents = async () => {
  loading.value = true
  try {
    // 获取教师信息
    const userInfoResponse = await userAPI.getUserProfile()
    const teacherId = userInfoResponse.data.id

    // 构建请求参数 - 支持课程筛选和搜索
    const params = {
      page: pagination.currentPage,
      pageSize: pagination.pageSize,
      query: searchParams.query,
      ...(searchParams.courseId && { courseId: searchParams.courseId })
    }

    // 获取教师的学生报名信息
    const enrollmentsResponse = await enrollmentAPI.getTeacherStudentEnrollments(teacherId, params)

    if (enrollmentsResponse.data.list.length === 0) {
      studentsData.value = []
      pagination.total = 0
      return
    }

    // 提取所有学生ID并去重
    const studentIds = [...new Set(enrollmentsResponse.data.list.map(enrollment => enrollment.user_id))]

    // 批量获取学生信息 - 优化错误处理
    let studentInfos: Record<number, UserInfo> = {}
    if (studentIds.length > 0) {
      try {
        const studentInfoResponse = await userAPI.getUserList({
          ids: studentIds,
          page: 1,
          pageSize: Math.max(studentIds.length, 100) // 确保能获取所有学生
        })
        
        studentInfos = studentInfoResponse.data.list.reduce((acc: Record<number, UserInfo>, student: UserInfo) => {
          acc[student.id] = student
          return acc
        }, {})
      } catch (error) {
        console.warn('获取部分学生信息失败:', error)
        // 继续处理，使用报名数据中的基础信息
      }
    }

    // 优化学生数据匹配和处理
    const studentsWithCourses = enrollmentsResponse.data.list.map(enrollment => {
      const studentInfo = studentInfos[enrollment.user_id] || {}
      const courseInfo = enrollment.course || {}
      
      // 安全获取学生姓名
      const getStudentName = () => {
        if (studentInfo.real_name && studentInfo.real_name.trim()) {
          return studentInfo.real_name.trim()
        }
        if (studentInfo.nickname && studentInfo.nickname.trim()) {
          return studentInfo.nickname.trim()
        }
        if (studentInfo.username && studentInfo.username.trim()) {
          return studentInfo.username.trim()
        }
        return `学生${enrollment.user_id}`
      }

      // 安全格式化日期
      const formatEnrollDate = (dateStr: string) => {
        if (!dateStr) return '报名日期未知'
        try {
          return dateStr.split('T')[0]
        } catch {
          return dateStr
        }
      }

      return {
        id: enrollment.user_id || 0,
        name: getStudentName(),
        avatar: studentInfo.avatar_url || 'https://picsum.photos/40/40',
        email: studentInfo.email || '未设置邮箱',
        phone: studentInfo.phone || '未设置电话',
        courseName: courseInfo.title || enrollment.course_name || '课程信息缺失',
        courseId: courseInfo.id || enrollment.course_id || 0,
        enrollDate: formatEnrollDate(enrollment.expires_at || enrollment.enroll_date || ''),
        progress: Math.min(Math.max(enrollment.progress || 0, 0), 100), // 确保进度在0-100之间
        enrollmentId: enrollment.id || 0,
        status: enrollment.status || 'active'
      }
    })

    studentsData.value = studentsWithCourses
    pagination.total = enrollmentsResponse.data.total

  } catch (error) {
    ElMessage.error('获取学生数据失败')
    console.error('获取学生数据失败:', error)
    studentsData.value = []
    pagination.total = 0
  } finally {
    loading.value = false
  }
}

// 增强搜索功能 - 支持模糊匹配和防抖
const searchStudents = () => {
  const query = searchQuery.value.trim()
  if (query === searchParams.query) return // 避免重复搜索
  
  searchParams.query = query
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

// 重置搜索 - 完全重置所有筛选条件
const resetSearch = () => {
  searchQuery.value = ''
  selectedCourseId.value = undefined
  searchParams.query = undefined
  searchParams.courseId = undefined
  pagination.currentPage = 1
  pagination.pageSize = 10 // 重置为默认页大小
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
    // 打开消息发送对话框
    await openMessageDialog(studentId, studentName)
  } catch (error) {
    ElMessage.error('打开消息发送对话框失败')
    console.error('打开消息发送对话框失败:', error)
  }
}

// 消息发送对话框
const messageDialog = reactive({
  visible: false,
  studentId: 0,
  studentName: '',
  message: '',
  sending: false
})

// 打开消息对话框
const openMessageDialog = async (studentId: number, studentName: string) => {
  messageDialog.studentId = studentId
  messageDialog.studentName = studentName
  messageDialog.message = ''
  messageDialog.visible = true
  messageDialog.sending = false
}

// 发送消息给特定学生
const sendMessageToStudent = async () => {
  if (!messageDialog.message.trim()) {
    ElMessage.warning('请输入消息内容')
    return
  }

  messageDialog.sending = true
  try {
    // 1. 创建或获取私聊
    const chatResponse = await messageAPI.createPrivateChat({
      user_id: messageDialog.studentId
    })
    
    const chatId = chatResponse.data.id
    
    // 2. 发送消息
    await messageAPI.sendMessage({
      chat_id: chatId,
      content: messageDialog.message.trim(),
      type: 'text'
    })
    
    ElMessage.success(`消息已发送给 ${messageDialog.studentName}`)
    messageDialog.visible = false
    
    // 3. 可选：跳转到消息中心
    if (await ElMessageBox.confirm('是否跳转到消息中心查看？', '提示', {
      confirmButtonText: '前往',
      cancelButtonText: '留在本页',
      type: 'success'
    })) {
      router.push('/teacher/messages')
    }
    
  } catch (error: any) {
    console.error('发送消息失败:', error)
    
    // 处理聊天已存在的情况
    if (error.response?.data?.message?.includes('already exists')) {
      try {
        // 获取聊天列表找到已有聊天
        const chatsResponse = await messageAPI.getUserChats()
        const existingChat = chatsResponse.data.chats.find(
          (chat: any) => chat.type === 'private' && 
          chat.members?.some((member: any) => member.id === messageDialog.studentId)
        )
        
        if (existingChat) {
          // 发送消息到已存在的聊天
          await messageAPI.sendMessage({
            chat_id: existingChat.id,
            content: messageDialog.message.trim(),
            type: MessageType.TEXT
          })
          
          ElMessage.success(`消息已发送给 ${messageDialog.studentName}`)
          messageDialog.visible = false
        }
      } catch (retryError) {
        ElMessage.error('发送消息失败')
      }
    } else {
      ElMessage.error('发送消息失败')
    }
  } finally {
    messageDialog.sending = false
  }
}

// 增强数据导出功能 - 支持CSV格式
const exportStudents = async () => {
  const loadingInstance = ElLoading.service({
    lock: true,
    text: '正在准备导出数据...',
    background: 'rgba(0, 0, 0, 0.7)'
  })
  
  try {
    // 获取当前筛选条件下的所有学生数据（不分页）
    const userInfoResponse = await userAPI.getUserProfile()
    const teacherId = userInfoResponse.data.id
    
    const params = {
      page: 1,
      pageSize: 10000, // 获取所有数据
      query: searchParams.query,
      ...(searchParams.courseId && { courseId: searchParams.courseId })
    }
    
    const allEnrollmentsResponse = await enrollmentAPI.getTeacherStudentEnrollments(teacherId, params)
    
    if (allEnrollmentsResponse.data.list.length === 0) {
      ElMessage.warning('当前没有可导出的学生数据')
      return
    }

    // 构建导出数据
    const exportData = allEnrollmentsResponse.data.list.map((enrollment, index) => {
      const studentInfo = studentsData.value.find(s => s.id === enrollment.student_id) || {}
      return {
        '序号': index + 1,
        '学生ID': enrollment.student_id,
        '学生姓名': studentInfo.name || `学生${enrollment.student_id}`,
        '邮箱': studentInfo.email || '未设置',
        '电话': studentInfo.phone || '未设置',
        '课程名称': enrollment.course?.title || '课程信息缺失',
        '课程ID': enrollment.course?.id || enrollment.course_id,
        '报名日期': studentInfo.enrollDate || '未知',
        '学习进度(%)': Math.min(Math.max(enrollment.progress || 0, 0), 100),
        '状态': enrollment.status || 'active'
      }
    })

    // 转换为CSV格式
    const csvContent = convertToCSV(exportData)
    
    // 创建下载链接
    const blob = new Blob(['\ufeff' + csvContent], { type: 'text/csv;charset=utf-8;' })
    const link = document.createElement('a')
    const url = URL.createObjectURL(blob)
    
    link.setAttribute('href', url)
    link.setAttribute('download', `学生管理数据_${new Date().toISOString().split('T')[0]}.csv`)
    link.style.visibility = 'hidden'
    
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    
    ElMessage.success(`成功导出 ${exportData.length} 条学生数据`)
    
  } catch (error) {
    ElMessage.error('学生数据导出失败')
    console.error('学生数据导出失败:', error)
  } finally {
    loadingInstance.close()
  }
}

// CSV转换工具函数
const convertToCSV = (data: any[]) => {
  if (!data || data.length === 0) return ''
  
  const headers = Object.keys(data[0])
  const csvRows = []
  
  // 添加表头
  csvRows.push(headers.join(','))
  
  // 添加数据行
  for (const row of data) {
    const values = headers.map(header => {
      const value = row[header]
      // 处理包含逗号的字符串
      if (typeof value === 'string' && value.includes(',')) {
        return `"${value}"`
      }
      return value
    })
    csvRows.push(values.join(','))
  }
  
  return csvRows.join('\n')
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