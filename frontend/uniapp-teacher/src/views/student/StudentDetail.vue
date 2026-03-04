<template>
  <div class="student-detail-container">
    <h1>学生详情</h1>
    
    <!-- 学生基本信息 -->
    <el-card class="student-info-card">
      <template #header>
        <h3>基本信息</h3>
      </template>
      
      <el-row :gutter="20">
        <el-col :span="12">
          <el-descriptions :column="1">
            <el-descriptions-item label="学生ID">{{ student.id }}</el-descriptions-item>
            <el-descriptions-item label="姓名">{{ student.name }}</el-descriptions-item>
            <el-descriptions-item label="邮箱">{{ student.email }}</el-descriptions-item>
            <el-descriptions-item label="电话">{{ student.phone }}</el-descriptions-item>
            <el-descriptions-item label="专业">{{ student.major }}</el-descriptions-item>
            <el-descriptions-item label="年级">{{ student.grade }}</el-descriptions-item>
          </el-descriptions>
        </el-col>
        <el-col :span="12">
            <el-descriptions :column="1">
              <el-descriptions-item label="学习成绩">{{ student.gpa }}</el-descriptions-item>
              <el-descriptions-item label="入学时间">{{ student.enrollDate }}</el-descriptions-item>
              <el-descriptions-item label="最近登录">{{ student.lastLogin }}</el-descriptions-item>
              <el-descriptions-item label="学习时长">{{ student.studyHours }} 小时</el-descriptions-item>
              <el-descriptions-item label="完成课程数">{{ student.completedCourses }} 门</el-descriptions-item>
              <el-descriptions-item label="备注">{{ student.remark || '-' }}</el-descriptions-item>
            </el-descriptions>
          </el-col>
        </el-row>
        
        <el-divider />
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-descriptions :column="1">
              <el-descriptions-item label="学校">{{ student.school || '-' }}</el-descriptions-item>
              <el-descriptions-item label="学习科目">{{ student.learningSubjects ? student.learningSubjects.join('、') : '-' }}</el-descriptions-item>
              <el-descriptions-item label="学习目标">{{ student.learningGoals || '-' }}</el-descriptions-item>
            </el-descriptions>
          </el-col>
          <el-col :span="12">
            <el-descriptions :column="1">
              <el-descriptions-item label="偏好时间">{{ student.preferredSchedule ? student.preferredSchedule.join('、') : '-' }}</el-descriptions-item>
              <el-descriptions-item label="地点">{{ student.location || '-' }}</el-descriptions-item>
              <el-descriptions-item label="家长联系">{{ student.parentContact || '-' }}</el-descriptions-item>
            </el-descriptions>
          </el-col>
      </el-row>
    </el-card>
    
    <!-- 学习情况 -->
    <el-card class="study-info-card">
      <template #header>
        <h3>学习情况</h3>
      </template>
      <div class="courses-list">
        <div v-for="course in courses" :key="course.id" class="course-card">
          <div class="course-card-header">
            <div class="course-name">{{ course.name }}</div>
            <el-tag :type="course.status === 'completed' ? 'success' : 'info'" class="course-status">
              {{ course.status }}
            </el-tag>
          </div>
          <div class="course-info">
            <div class="info-item">
              <span class="info-label">报名日期：</span>
              <span class="info-value">{{ course.enrollDate }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">学习进度：</span>
              <div class="progress-container">
                <el-progress :percentage="course.progress" :format="() => `${course.progress}%`" />
              </div>
            </div>
            <div class="info-item">
              <span class="info-label">成绩：</span>
              <span class="info-value">{{ course.score }}</span>
            </div>
            <div class="course-actions">
              <router-link :to="`/teacher/courses/${course.id}`" class="view-button">
                <el-button type="primary" size="small">查看课程</el-button>
              </router-link>
            </div>
          </div>
        </div>
        
        <!-- 空状态 -->
        <el-empty v-if="courses.length === 0" description="暂无课程" />
      </div>
    </el-card>
    
    <!-- 任务列表 -->
    <el-card class="task-info-card">
      <template #header>
        <h3>任务列表</h3>
      </template>
      <div class="tasks-list">
        <div v-for="task in tasks" :key="task.id" class="task-card">
          <div class="task-card-header">
            <div class="task-title">{{ task.title }}</div>
            <el-tag :type="getTaskStatusType(task.status)" class="task-status">
              {{ task.status }}
            </el-tag>
          </div>
          <div class="task-info">
            <div class="info-item">
              <span class="info-label">创建日期：</span>
              <span class="info-value">{{ task.createdAt }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">任务类型：</span>
              <span class="info-value">{{ task.taskType }}</span>
            </div>
            <div class="task-actions">
              <router-link :to="`/teacher/tasks/${task.id}`" class="view-button">
                <el-button type="primary" size="small">查看任务</el-button>
              </router-link>
            </div>
          </div>
        </div>
        
        <!-- 空状态 -->
        <el-empty v-if="tasks.length === 0" description="暂无任务" />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { userAPI } from '../../api/user'
import request from '../../utils/request'

const route = useRoute()

// 学生数据
const student = reactive({
  id: route.params.id as string,
  name: '',
  email: '',
  phone: '',
  major: '',
  grade: '',
  gpa: '',
  enrollDate: '',
  lastLogin: '',
  studyHours: 0,
  completedCourses: 0,
  remark: '',
  school: '',
  learningSubjects: [] as string[],
  learningGoals: '',
  preferredSchedule: [] as string[],
  location: '',
  parentContact: ''
})

// 课程数据
const courses = reactive<any[]>([])

// 订单数据
const orders = reactive<any[]>([])

// 任务数据
const tasks = reactive<any[]>([])

// 加载状态
const loading = reactive({
  student: false,
  courses: false,
  orders: false,
  tasks: false
})

// 获取订单状态对应的标签类型
const getOrderStatusType = (status: string) => {
  switch (status) {
    case 'pending': return 'info'
    case 'completed': return 'success'
    case 'cancelled': return 'danger'
    default: return 'info'
  }
}

// 获取任务状态对应的标签类型
const getTaskStatusType = (status: string) => {
  switch (status) {
    case 'pending': return 'info'
    case 'confirmed': return 'success'
    case 'cancelled': return 'danger'
    default: return 'info'
  }
}

// 加载学生详情
const loadStudentDetail = async () => {
  const studentId = route.params.id as string
  if (!studentId) return
  
  loading.student = true
  try {
    const response = await userAPI.getStudentDetail(studentId)
    const data = response
    
    // 更新学生数据
    student.id = data.id
    student.name = data.real_name || data.name || '学生'
    student.email = data.email || ''
    student.phone = data.phone || ''
    student.major = data.major || ''
    student.grade = data.grade || ''
    student.gpa = data.gpa || ''
    student.enrollDate = data.enroll_date || ''
    student.lastLogin = data.last_login || ''
    student.studyHours = data.study_hours || 0
    student.completedCourses = data.completed_courses || 0
    student.remark = data.remark || ''
    student.school = data.school || ''
    student.learningSubjects = data.learning_subjects || []
    student.learningGoals = data.learning_goals || ''
    student.preferredSchedule = data.preferred_schedule || []
    student.location = data.location || ''
    student.parentContact = data.parent_contact || ''
  } catch (error: any) {
    ElMessage.error(error.message || '获取学生详情失败')
    console.error('获取学生详情失败:', error)
  } finally {
    loading.student = false
  }
}

// 加载学生课程
const loadStudentCourses = async () => {
  const studentId = route.params.id as string
  if (!studentId) return
  
  loading.courses = true
  try {
    // 获取当前用户信息（老师ID）
    const userResponse = await userAPI.getCurrentUser()
    const userData = userResponse.data || userResponse
    const teacherId = userData.id
    
    if (!teacherId) {
      throw new Error('获取老师ID失败')
    }
    
    // 调用新的API接口
    const response = await request.get(`/api/v1/courses/teachers/${teacherId}/students/${studentId}/courses`)
    const data = response.data || response
    
    // 清空现有数据
    courses.length = 0
    
    // 添加新数据
    if (data.list && Array.isArray(data.list)) {
      data.list.forEach((course: any) => {
        courses.push({
          id: course.id,
          name: course.course?.title || '未知课程',
          enrollDate: course.enrolled_at,
          progress: course.progress || 0,
          score: 0, // API中没有score字段
          status: course.status
        })
      })
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取学生课程失败')
    console.error('获取学生课程失败:', error)
  } finally {
    loading.courses = false
  }
}

// 加载学生订单
const loadStudentOrders = async () => {
  const studentId = route.params.id as string
  if (!studentId) return
  
  loading.orders = true
  try {
    // 模拟数据，实际项目中应该调用正确的 API
    const data = [
      {
        id: 1,
        title: '数学家教课程',
        order_date: '2026-03-01',
        complete_date: '2026-03-05',
        amount: 500,
        status: 'completed'
      },
      {
        id: 2,
        title: '英语家教课程',
        order_date: '2026-03-08',
        complete_date: '',
        amount: 600,
        status: 'pending'
      }
    ]
    
    // 清空现有数据
    orders.length = 0
    
    // 添加新数据
    if (Array.isArray(data)) {
      data.forEach((order: any) => {
        orders.push({
          id: order.id,
          title: order.title,
          orderDate: order.order_date,
          completeDate: order.complete_date,
          amount: order.amount || 0,
          status: order.status
        })
      })
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取学生订单失败')
    console.error('获取学生订单失败:', error)
  } finally {
    loading.orders = false
  }
}

// 加载学生任务
const loadStudentTasks = async () => {
  const studentId = route.params.id as string
  if (!studentId) return
  
  loading.tasks = true
  try {
    // 获取当前用户信息（老师ID）
    const userResponse = await userAPI.getCurrentUser()
    const userData = userResponse.data || userResponse
    const teacherId = userData.id
    
    if (!teacherId) {
      throw new Error('获取老师ID失败')
    }
    
    // 调用新的API接口
    const response = await request.get(`/api/v1/tasks/teachers/${teacherId}/students/${studentId}`)
    const data = response.data || response
    
    // 清空现有数据
    tasks.length = 0
    
    // 添加新数据
    if (data.list && Array.isArray(data.list)) {
      data.list.forEach((task: any) => {
        tasks.push({
          id: task.id,
          title: task.task?.title || '未知任务',
          taskType: task.task?.task_type || '未知类型',
          status: task.status,
          createdAt: task.created_at
        })
      })
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取学生任务失败')
    console.error('获取学生任务失败:', error)
  } finally {
    loading.tasks = false
  }
}

// 组件挂载时加载数据
onMounted(async () => {
  await loadStudentDetail()
  await loadStudentCourses()
  await loadStudentOrders()
  await loadStudentTasks()
})
</script>

<style scoped>
.student-detail-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.student-detail-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.student-info-card,
.study-info-card,
.order-info-card,
.task-info-card {
  margin-bottom: 30px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.student-info-card h3,
.study-info-card h3,
.order-info-card h3,
.task-info-card h3 {
  margin: 0;
  color: #303133;
}

/* 课程卡片样式 */
.courses-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
}

.course-card {
  background-color: #f9f9f9;
  border-radius: 8px;
  padding: 20px;
  transition: all 0.3s ease;
  border: 1px solid #ebeef5;
}

.course-card:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  transform: translateY(-2px);
}

.course-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #ebeef5;
}

.course-name {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.course-status {
  font-size: 12px;
}

.course-info {
  margin-bottom: 10px;
}

/* 订单卡片样式 */
.orders-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
}

.order-card {
  background-color: #f9f9f9;
  border-radius: 8px;
  padding: 20px;
  transition: all 0.3s ease;
  border: 1px solid #ebeef5;
}

.order-card:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  transform: translateY(-2px);
}

.order-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #ebeef5;
}

.order-title {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
  flex: 1;
  margin-right: 10px;
}

.order-status {
  font-size: 12px;
}

.order-info {
  margin-bottom: 10px;
}

/* 任务卡片样式 */
.tasks-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
}

.task-card {
  background-color: #f9f9f9;
  border-radius: 8px;
  padding: 20px;
  transition: all 0.3s ease;
  border: 1px solid #ebeef5;
}

.task-card:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  transform: translateY(-2px);
}

.task-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #ebeef5;
}

.task-title {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
  flex: 1;
  margin-right: 10px;
}

.task-status {
  font-size: 12px;
}

.task-info {
  margin-bottom: 10px;
}

.course-actions,
.task-actions {
  margin-top: 15px;
  padding-top: 10px;
  border-top: 1px solid #f0f0f0;
  display: flex;
  justify-content: flex-end;
}

.view-button {
  text-decoration: none;
}

/* 通用样式 */
.info-item {
  margin-bottom: 10px;
}

.info-label {
  font-size: 14px;
  color: #606266;
  margin-right: 10px;
}

.info-value {
  font-size: 14px;
  color: #303133;
}

.progress-container {
  margin-top: 5px;
}

/* 响应式设计 */
@media screen and (max-width: 768px) {
  .courses-list,
  .orders-list,
  .tasks-list {
    grid-template-columns: 1fr;
  }
  
  .course-card,
  .order-card,
  .task-card {
    padding: 15px;
  }
  
  .course-card-header,
  .order-card-header,
  .task-card-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .course-name,
  .order-title,
  .task-title {
    font-size: 14px;
  }
  
  .info-item {
    margin-bottom: 8px;
  }
  
  .info-label {
    font-size: 12px;
  }
  
  .info-value {
    font-size: 12px;
  }
}
</style>