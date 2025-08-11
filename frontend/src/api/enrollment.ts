import axios from 'axios'
import { ElMessage } from 'element-plus'
import { getToken } from '@/utils/auth'

// 创建报名服务专用axios实例
const enrollmentRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_ENROLLMENT_API as string,
  timeout: 8000 // 8秒超时
})

// 请求拦截器
enrollmentRequest.interceptors.request.use(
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
enrollmentRequest.interceptors.response.use(
  (response) => {
    const res = response.data
    return res
  },
  (error) => {
    // 处理网络错误
    let errorMessage = '报名请求失败'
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
      // 请求已发送但未收到响应
      errorMessage = '请求超时'
    } else {
      // 设置请求时发生错误
      errorMessage = `请求错误: ${error.message}`
    }
    ElMessage.error(errorMessage)
    return Promise.reject(error)
  }
)

// 学生课程报名信息接口
export interface Enrollment {
  id: number
  student_id: number
  course_id: number
  enroll_date: string
  progress: number
  status: string
}

// 获取学生的课程报名信息
export interface StudentCourseInfo {
  student_id: number
  course_id: number
  course_name: string
  enroll_date: string
  progress: number
}

export const enrollmentAPI = {
  // 获取学生的课程报名信息
  getStudentEnrollments: (studentId: number) => {
    return enrollmentRequest<{
      list: Enrollment[],
      total: number
    }>({
      url: `/api/v1/enrollments/students/${studentId}`,
      method: 'get'
    })
  },

  // 获取教师的学生报名信息
  getTeacherStudentEnrollments: (teacherId: number, params: { page: number, page_size: number }) => {
    return enrollmentRequest<{
      list: StudentCourseInfo[],
      total: number
    }>({
      url: `/api/v1/enrollments/teachers/${teacherId}/students`,
      method: 'get',
      params
    })
  },

  // 更新学生课程进度
  updateProgress: (enrollmentId: number, data: { progress: number }) => {
    return enrollmentRequest<Enrollment>({
      url: `/api/v1/enrollments/${enrollmentId}/progress`,
      method: 'put',
      data
    })
  }
}