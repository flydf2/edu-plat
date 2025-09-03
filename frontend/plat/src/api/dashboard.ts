import axios from 'axios'
import { ElMessage } from 'element-plus'
import { getToken } from '@/utils/auth'

// 创建仪表板服务专用axios实例
const dashboardRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_DASHBOARD_API || 'http://localhost:8084/api/v1',
  timeout: 8000,
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  }
})

// 请求拦截器
dashboardRequest.interceptors.request.use(
  (config) => {
    // 添加token
    const token = getToken()
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    // 添加时间戳避免缓存
    config.params = { ...config.params, _t: Date.now() }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器
dashboardRequest.interceptors.response.use(
  (response) => {
    // 保持原有的响应格式，不直接返回response.data
    return response
  },
  (error) => {
    // 处理网络错误
    let errorMessage = '仪表板请求失败'
    if (error.response) {
      // 服务器返回了错误状态码
      const status = error.response.status
      switch (status) {
        case 401:
          errorMessage = '未授权，请重新登录'
          break
        case 403:
          errorMessage = '权限不足'
          break
        case 404:
          errorMessage = '请求资源不存在'
          break
        case 500:
          errorMessage = '服务器内部错误'
          break
        default:
          errorMessage = `请求失败，状态码: ${status}`
      }
    } else if (error.request) {
      // 请求已发送但未收到响应 - 返回mock数据
      console.log('API服务不可用，使用mock数据')
      errorMessage = 'API服务暂不可用，显示示例数据'
      ElMessage.warning(errorMessage)
      
      // 检查请求URL，返回对应mock数据
      const requestUrl = error.config.url
      if (requestUrl?.includes('/student/dashboard')) {
        // 学生仪表板mock数据 - 封装在data属性中，与正常响应格式保持一致
        return {
          data: {
            username: '张三',
            stats: {
              enrolledCourses: 3,
              learningHours: 12,
              completedLessons: 8,
              averageScore: 85,
              upcomingClassesCount: 2,
              progressRate: 65
            },
            upcoming_classes: [
              {
                id: 1,
                courseName: '高等数学基础',
                teacherName: '李教授',
                date: '2023-11-15',
                time: '19:00-21:00'
              },
              {
                id: 2,
                courseName: '英语口语进阶',
                teacherName: '王老师',
                date: '2023-11-16',
                time: '15:00-17:00'
              }
            ],
            course_progress: [
              {
                id: 1,
                name: '高等数学基础',
                teacher: '李教授',
                progress: 75
              },
              {
                id: 2,
                name: '英语口语进阶',
                teacher: '王老师',
                progress: 45
              },
              {
                id: 3,
                name: '数据结构与算法',
                teacher: '张老师',
                progress: 20
              }
            ]
          }
        }
      }
    } else {
      // 设置请求时发生错误
      errorMessage = `请求错误: ${error.message}`
    }
    ElMessage.error(errorMessage)
    return Promise.reject(error)
  }
)

// 仪表板统计数据接口
export interface DashboardStats {
  enrolledCourses: number
  learningHours: number
  completedLessons: number
  averageScore: number
  upcomingClassesCount: number
  progressRate: number
}

// 即将到来的课程接口
export interface UpcomingClass {
  id: number
  courseName: string
  teacherName: string
  date: string
  time: string
}

// 课程进度接口
export interface CourseProgress {
  id: number
  name: string
  teacher: string
  progress: number
}

export const dashboardAPI = {
  // 获取学生仪表板数据
  getStudentDashboardData: () => {
    return dashboardRequest<{
      username: string
      stats: DashboardStats
      upcoming_classes: UpcomingClass[]
      course_progress: CourseProgress[]
    }>({
      url: '/api/v1/student/dashboard',
      method: 'get'
    })
  },

  // 获取教师仪表板数据
  getTeacherDashboardData: () => {
    return dashboardRequest<{
      stats: {
        total_students: number
        total_courses: number
        total_lessons: number
        total_revenue: number
        average_rating: number
      }
      recent_students: Array<{
        id: number
        name: string
        avatar?: string
        enrolled_date: string
        progress: number
      }>
      upcoming_classes: Array<{
        id: number
        course_id: number
        course_title: string
        student_id: number
        student_name: string
        start_time: string
        status: string
      }>
    }>({
      url: '/api/v1/teacher/dashboard',
      method: 'get'
    })
  }
}

export default dashboardAPI