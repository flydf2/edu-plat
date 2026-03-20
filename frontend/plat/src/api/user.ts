import axios from 'axios'
import { ElMessage } from 'element-plus'
import { getToken } from '@/utils/auth'

// 创建用户服务专用axios实例
const userRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_USER_API as string,
  timeout: 8000 // 8秒超时
})

// 请求拦截器
userRequest.interceptors.request.use(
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
userRequest.interceptors.response.use(
  (response) => {
    const res = response.data
    return res
  },
  (error) => {
    // 处理网络错误
    let errorMessage = '请求失败'
    if (error.response) {
      // 服务器返回了错误状态码
      const status = error.response.status
      switch (status) {
        case 401:
          errorMessage = '未授权，请重新登录'
          // 可以在这里添加跳转登录页的逻辑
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

// 用户信息接口
export interface UserInfo {
  id: number
  username: string
  email: string
  phone?: string
  nickname?: string
  title?: string
  role: string
  real_name?: string
  avatar_url?: string
  gender?: number
  birth_date?: string
  status: string
  certification_status?: string
  created_at: string
  updated_at?: string
  last_login?: string
}

// 更新用户信息参数接口
export interface UpdateUserInfoParams {
  real_name?: string
  avatar_url?: string
  gender?: number
  birth_date?: string
}

// 教师信息接口
export interface TeacherInfo {
  id: number
  user_id: number
  real_name: string
  avatar_url?: string
  education: string
  major: string
  university: string
  experience_years: number
  subjects: string[]
  certificate_urls: string[]
  introduction: string
  hourly_rate: number
  location: string
  verification_status: string
  rating: number
  total_students: number
  total_hours: number
  created_at: string
  updated_at: string
  // 新增统计字段
  total_courses?: number
  total_revenue?: number
  completion_rate?: number
  response_time?: number
  grades?: string[]
  teaching_style?: string
  skills?: string[]
  languages?: string[]
  research_interests?: string[]
  publications?: string[]
  linkedin?: string
  website?: string
  wechat?: string
}

// 教师认证参数接口
export interface TeacherCertificationParams {
  real_name: string
  education: string
  teaching_experience: string
  specialty: string
  introduction: string
  id_card_front: string
  id_card_back: string
  qualification_certificate: string
}

// 学生信息接口
export interface StudentInfo {
  id: number
  user_id: number
  real_name: string
  avatar_url?: string
  grade: string
  subjects: string[]
  learning_goals: string
  created_at: string
  updated_at: string
  email?: string
  phone?: string
  name?: string
  nickname?: string
  username?: string
}

// 更新学生信息参数接口
export interface UpdateStudentInfoParams {
  real_name?: string
  avatar_url?: string
  grade?: string
  subjects?: string[]
  learning_goals?: string
}

// 教师统计信息接口
export interface TeacherStats {
  total_teachers: number
  average_rating: number
  average_price: number
  average_experience: number
  total_courses: number
  total_students: number
  total_hours: number
  subject_distribution: Array<{
    subject: string
    count: number
    percentage: number
  }>
  experience_distribution: Array<{
    range: string
    count: number
    percentage: number
  }>
  rating_distribution: Array<{
    range: string
    count: number
    percentage: number
  }>
}

// 教师列表查询参数接口
export interface TeacherListParams {
  page: number
  pageSize: number
  certification_status?: string
  // 新增筛选参数
  keyword?: string
  subjects?: string
  grades?: string
  price_min?: number
  price_max?: number
  rating_min?: number
  experience_min?: number
  student_count_min?: number
  sort_by?: 'rating' | 'price' | 'experience' | 'students' | 'hours'
  sort_order?: 'asc' | 'desc'
}

export const userAPI = {
  // 用户注册
  register: (data: { username: string, email: string, password: string, phone: string, role: string }) => {
    return userRequest<UserInfo>({
      url: '/api/v1/users/register',
      method: 'post',
      data
    });
  },

  // 用户登录
  login: (data: { username: string, password: string }) => {
    return userRequest<{ user: UserInfo, token: string }>({
      url: '/api/v1/users/login',
      method: 'post',
      data
    });
  },

  // 获取用户信息
  getUserInfo: (id: number) => {
    return userRequest<UserInfo>({
      url: `/api/v1/users/${id}`,
      method: 'get'
    });
  },

  // 用户列表
  getUserList: (params: { 
    page: number,
    pageSize: number,
    role?: string,
    status?: string,
    ids?: number[],
    keyword?: string,
    username?: string,
    email?: string,
    phone?: string,
    start_date?: string,
    end_date?: string,
    certification_status?: string
  }) => {
    // 过滤掉undefined的ids
    if (params.ids) {
      params.ids = params.ids.filter(id => id !== undefined);
      // 如果ids数组为空，则删除该参数
      if (params.ids.length === 0) {
        delete params.ids;
      }
    }
    
    return userRequest<{ list: UserInfo[], total: number, page: number, size: number }>({
      url: '/api/v1/users',
      method: 'get',
      params
    });
  },

  // 删除用户
  deleteUser: (id: number) => {
    return userRequest<null>({
      url: `/api/v1/users/${id}`,
      method: 'delete'
    });
  },

  // 更新教师认证状态
  updateTeacherVerificationStatus: (userId: number, data: { status: 'pending' | 'approved' | 'rejected', reject_reason?: string }) => {
    return userRequest<null>({
      url: `/api/v1/teachers/${userId}/verification`,
      method: 'put',
      params: {
        id: userId
      },
      data
    });
  },

  // 获取用户个人资料
  getUserProfile: () => {
    return userRequest<UserInfo>({
      url: '/api/v1/users/profile',
      method: 'get'
    });
  },

  // 更新用户信息
  updateUserInfo: (data: UpdateUserInfoParams) => {
    return userRequest<UserInfo>({
      url: '/api/v1/users/profile',
      method: 'put',
      data
    });
  },

  // 上传用户头像
  uploadAvatar: (file: FormData) => {
    return userRequest<{ avatar_url: string }>({
      url: '/api/v1/users/avatar',
      method: 'post',
      data: file,
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    });
  },

  // 教师认证
  teacherCertification: (data: TeacherCertificationParams) => {
    return userRequest<TeacherInfo>({
      url: '/api/v1/teachers/certification',
      method: 'post',
      data
    });
  },

  // 获取教师信息
  getTeacherInfo: (userId: number) => {
    return userRequest<TeacherInfo>({
      url: `/api/v1/teachers/${userId}/profile`,
      method: 'get'
    });
  },

  // 获取教师列表 - 扩展参数
  getTeacherList: (params: TeacherListParams) => {
    return userRequest<{ list: TeacherInfo[], total: number, page: number, size: number }>({
      url: '/api/v1/teachers',
      method: 'get',
      params
    });
  },



  // 更新教师信息
  updateTeacherInfo: (userId: number, data: Partial<TeacherInfo>) => {
    return userRequest<TeacherInfo>({
      url: `/api/v1/teachers/${userId}/profile`,
      method: 'put',
      data
    });
  },

  // 获取学生信息
  getStudentInfo: (userId: number) => {
    return userRequest<StudentInfo>({
      url: `/api/v1/students/${userId}/profile`,
      method: 'get'
    });
  },

  // 获取学生列表
  getStudentList: (params: { page: number, pageSize: number, grade?: string }) => {
    return userRequest<{ list: StudentInfo[], total: number, page: number, size: number }>({
      url: '/api/v1/students',
      method: 'get',
      params
    });
  },

  // 更新学生信息
  updateStudentInfo: (userId: number, data: UpdateStudentInfoParams) => {
    return userRequest<StudentInfo>({
      url: `/api/v1/students/${userId}`,
      method: 'put',
      data
    });
  },

  // 获取学生学习统计
  getLearningStats: (studentId: number) => {
    return userRequest<{
      enrolled_courses: number,
      learning_hours: number,
      completed_courses: number,
      pending_assignments: number
    }>({
      url: `/api/v1/courses/students/${studentId}/learning-stats`,
      method: 'get'
    })
  },

  // 获取学生平均成绩
  getStudentAverageScore: (studentId: number) => {
    return userRequest<{
      average_score: number
    }>({
      url: `/api/v1/courses/students/${studentId}/average-score`,
      method: 'get'
    })
  },

  


  // 获取待审核教师认证申请列表
  getPendingTeacherCertifications: (params: {
    page: number,
    pageSize: number,
    query?: string
  }) => {
    return userRequest<{
      items: Array<{
        id: number,
        name: string,
        email: string,
        phone: string,
        subjects: string[],
        applyTime: string,
        status: string
      }>,
      total: number
    }>({
      url: '/api/v1/teachers/certifications/pending',
      method: 'get',
      params
    });
  },

  // 获取教师认证详情
  getTeacherCertificationDetails: (teacherId: number) => {
    return userRequest<{
      id: number,
      name: string,
      email: string,
      phone: string,
      idCard: string,
      education: string,
      school: string,
      major: string,
      graduationDate: string,
      subjects: string[],
      teachingExperience: string,
      personalStatement: string,
      certificates: Array<{name: string; url: string}>,
      applyTime: string,
      status: string
    }>({
      url: `/api/v1/teachers/${teacherId}/certification`,
      method: 'get'
    });
  },

  // 批准教师认证
  approveTeacherCertification: (teacherId: number) => {
    return userRequest<null>({
      url: `/api/v1/teachers/${teacherId}/certification/approve`,
      method: 'put'
    });
  },

  // 拒绝教师认证
  rejectTeacherCertification: (teacherId: number, data: { reason: string }) => {
    return userRequest<null>({
      url: `/api/v1/teachers/${teacherId}/certification/reject`,
      method: 'put',
      data
    });
  },

  // 更新用户状态
  updateUserStatus: (userId: number, data: { status: string }) => {
    return userRequest<null>({
      url: `/api/v1/users/${userId}/status`,
      method: 'put',
      data
    });
  },

  // 批量更新用户状态
  batchUpdateUserStatus: (data: { user_ids: number[], status: string }) => {
    return userRequest<null>({
      url: '/api/v1/users/batch/status',
      method: 'put',
      data
    });
  },

  // 批量删除用户
  batchDeleteUsers: (data: { user_ids: number[] }) => {
    return userRequest<null>({
      url: '/api/v1/users/batch',
      method: 'delete',
      data
    });
  }
}