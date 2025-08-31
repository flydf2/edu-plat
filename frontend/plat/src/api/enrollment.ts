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
  id: number
  user_id: number
  course_id: number
  course_name: string
  enroll_date: string
  progress: number
  course?: {
    id: number
    title: string
    description: string
    cover: string
    price: number
    teacher_id: number
    teacher_name: string
  }
  expires_at: string
}

export const enrollmentAPI = {
  // 检查课程报名状态
  checkEnrollment: (courseId: number) => {
    return enrollmentRequest<{
      enrolled: boolean
    }>({
      url: `/api/v1/courses/${courseId}/check-enrollment`,
      method: 'get'
    });
  },
  // 取消报名
  unEnrollCourse: (courseId: number) => {
    return enrollmentRequest<null>({
      url: `/api/v1/courses/${courseId}/unenroll`,
      method: 'delete'
    });
  },

  // 报名课程
  enrollCourse: (courseId: number, orderId: number) => {
    return enrollmentRequest<null>({
      url: `/api/v1/courses/${courseId}/enroll`,
      method: 'post',
      data:{
        order_id: orderId
      }
    });
  },

  updateEnrollmentStatus: (enrollmentId: number, data: { status: string }) => {
    return enrollmentRequest<Enrollment>({
      url: `/api/v1/courses/enrollments/${enrollmentId}/status`,
      method: 'put',
      data
    })
  },
  // 使用enrollmentAPI获取已报名课程，并添加分页参数
  fetchUserEnrollments :(params: { page: number, pageSize: number }) =>{
    return enrollmentRequest<{
      list: Enrollment[],
      total: number
    }>({
      url: `/api/v1/courses/user/enrollments`,
      method: 'get',
      params
    })
  },
  // 获取学生的课程报名信息
  getStudentEnrollments: (studentId: number) => {
    return enrollmentRequest<{
      list: Enrollment[],
      total: number
    }>({
      url: `/api/v1/courses/students/${studentId}`,
      method: 'get'
    })
  },

  // 获取教师的学生报名信息
  getTeacherStudentEnrollments: (teacherId: number, params: { page: number, pageSize: number }) => {
    return enrollmentRequest<{
      list: StudentCourseInfo[],
      total: number
    }>({
      url: `/api/v1/courses/teachers/${teacherId}/students`,
      method: 'get',
      params
    })
  },

  // 更新学生课程进度
  updateProgress: (courseId: number, data: { 
    progress: number, 
    current_lesson_id?: number,
    last_study_time?: string 
  }) => {
    return enrollmentRequest<Enrollment>({
      url: `/api/v1/courses/${courseId}/progress`,
      method: 'put',
      data
    })
  },

  // 获取课程学习进度详情
  getLearningProgress: (courseId: number) => {
    return enrollmentRequest<{
      course_id: number,
      progress: number,
      current_lesson_id: number,
      completed_lessons: number[],
      last_study_time: string,
      total_study_time: number
    }>({
      url: `/api/v1/courses/${courseId}/learning-progress`,
      method: 'get'
    })
  },

  // 标记课程完成
  markLessonCompleted: (courseId: number, lessonId: number) => {
    return enrollmentRequest({
      url: `/api/v1/courses/${courseId}/lessons/${lessonId}/complete`,
      method: 'post'
    })
  },

  // 获取课程章节和课时信息
  getCourseChapters: (courseId: number) => {
    return enrollmentRequest<{
      chapters: Array<{
        id: number,
        title: string,
        order: number,
        lessons: Array<{
          id: number,
          title: string,
          type: 'video' | 'document' | 'quiz',
          duration: number,
          video_url?: string,
          content?: string,
          questions?: Array<{
            question: string,
            options: string[],
            correct: number
          }>,
          completed: boolean,
          order: number
        }>
      }>
    }>({
      url: `/api/v1/courses/${courseId}/chapters`,
      method: 'get'
    })
  },

  // 保存学习笔记
  saveLearningNotes: (courseId: number, lessonId: number, notes: string) => {
    return enrollmentRequest({
      url: `/api/v1/courses/${courseId}/lessons/${lessonId}/notes`,
      method: 'post',
      data: { notes }
    })
  },

  // 获取学习笔记
  getLearningNotes: (courseId: number, lessonId: number) => {
    return enrollmentRequest<{ notes: string }>({
      url: `/api/v1/courses/${courseId}/lessons/${lessonId}/notes`,
      method: 'get'
    })
  },

  // 提交测验答案
  submitQuizAnswers: (courseId: number, lessonId: number, answers: number[]) => {
    return enrollmentRequest<{
      score: number,
      correct_count: number,
      total_count: number,
      passed: boolean
    }>({
      url: `/api/v1/courses/${courseId}/lessons/${lessonId}/quiz`,
      method: 'post',
      data: { answers }
    })
  },

  // 记录学习时长
  recordStudyTime: (courseId: number, lessonId: number, duration: number) => {
    return enrollmentRequest({
      url: `/api/v1/courses/${courseId}/lessons/${lessonId}/study-time`,
      method: 'post',
      data: { duration }
    })
  }
}