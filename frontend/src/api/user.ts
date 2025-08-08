import request from '@/utils/request'

// 用户信息接口
export interface UserInfo {
  id: number
  username: string
  email: string
  phone?: string
  role: string
  real_name?: string
  avatar_url?: string
  gender?: number
  birth_date?: string
  status: string
  created_at: string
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
  teaching_experience: string
  specialty: string
  introduction: string
  certification_status: string
  created_at: string
  updated_at: string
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
}

// 更新学生信息参数接口
export interface UpdateStudentInfoParams {
  real_name?: string
  avatar_url?: string
  grade?: string
  subjects?: string[]
  learning_goals?: string
}

export const userAPI = {
  // 获取用户信息
  getUserProfile: () => {
    return request<{ data: UserInfo }>({
      url: '/api/v1/users/profile',
      method: 'get'
    })
  },

  // 更新用户信息
  updateUserProfile: (data: UpdateUserInfoParams) => {
    return request<{ data: UserInfo }>({
      url: '/api/v1/users/profile',
      method: 'put',
      data
    })
  },

  // 上传头像
  uploadAvatar: (formData: FormData) => {
    return request<{ data: { avatar_url: string } }>({
      url: '/api/v1/users/upload-avatar',
      method: 'post',
      data: formData,
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    })
  },

  // 教师认证申请
  applyTeacherCertification: (data: TeacherCertificationParams) => {
    return request<{ data: TeacherInfo }>({
      url: '/api/v1/users/teachers/certification',
      method: 'post',
      data
    })
  },

  // 获取教师详情
  getTeacherProfile: () => {
    return request<{ data: TeacherInfo }>({
      url: '/api/v1/users/teachers/profile',
      method: 'get'
    })
  },

  // 更新教师信息
  updateTeacherProfile: (data: Partial<TeacherInfo>) => {
    return request<{ data: TeacherInfo }>({
      url: '/api/v1/users/teachers/profile',
      method: 'put',
      data
    })
  },

  // 获取教师列表
  getTeacherList: (params: { page: number, page_size: number, keyword?: string }) => {
    return request<{ data: { list: TeacherInfo[], total: number } }>({
      url: '/api/v1/users/teachers/list',
      method: 'get',
      params
    })
  },

  // 获取指定教师信息
  getTeacherById: (id: number) => {
    return request<{ data: TeacherInfo }>({
      url: `/api/v1/users/teachers/${id}`,
      method: 'get'
    })
  },

  // 获取学生详情
  getStudentProfile: () => {
    return request<{ data: StudentInfo }>({
      url: '/api/v1/users/students/profile',
      method: 'get'
    })
  },

  // 更新学生信息
  updateStudentProfile: (data: UpdateStudentInfoParams) => {
    return request<{ data: StudentInfo }>({
      url: '/api/v1/users/students/profile',
      method: 'put',
      data
    })
  },

  // 获取学生列表
  getStudentList: (params: { page: number, page_size: number, keyword?: string }) => {
    return request<{ data: { list: StudentInfo[], total: number } }>({
      url: '/api/v1/users/students/list',
      method: 'get',
      params
    })
  }
}