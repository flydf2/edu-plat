import request from '../utils/request'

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
  created_at: string
  updated_at?: string
}

// 更新用户信息参数接口
export interface UpdateUserInfoParams {
  real_name?: string
  avatar_url?: string
  gender?: number
  birth_date?: string
  bio?: string
  education?: string
  experience?: string
  specialties?: string[]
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

// 关注用户接口
export interface FollowUser {
  id: number
  user_id: number
  name: string
  avatar: string
  follow_id: number
  created_at: string
}

// 黑名单用户接口
export interface BlockUser {
  id: number
  user_id: number
  name: string
  avatar: string
  blocked_id: number
  created_at: string
}

export const userAPI = {
  // 更新用户个人资料
  updateProfile: (data: UpdateUserInfoParams) => {
    return request.put('/api/v1/users/profile', data)
  },
  
  // 获取当前用户信息
  getCurrentUser: () => {
    return request.get<UserInfo>('/api/v1/users/profile')
  },
  
  // 获取用户资料（兼容 plat 项目）
  getUserProfile: () => {
    return request.get<UserInfo>('/api/v1/users/profile')
  },
  
  // 获取学生列表
  getStudents: (params?: { page?: number; limit?: number; search?: string; grade?: string }) => {
    return request.get<{ list: StudentInfo[], total: number }>('/api/v1/students', { params })
  },
  
  // 获取学生列表（兼容 plat 项目）
  getStudentList: (params?: { page?: number; pageSize?: number; search?: string; grade?: string }) => {
    return request.get<{ list: StudentInfo[], total: number }>('/api/v1/students', { 
      params: {
        page: params?.page,
        limit: params?.pageSize,
        search: params?.search,
        grade: params?.grade
      }
    })
  },
  
  // 根据老师ID获取学生列表
  getStudentsByTeacherId: (teacherId: number, params?: { page?: number; pageSize?: number }) => {
    return request.get<{ list: StudentInfo[], total: number }>(`/api/v1/teachers/${teacherId}/students`, { 
      params: {
        page: params?.page,
        pageSize: params?.pageSize
      }
    })
  },
  
  // 获取学生详情
  getStudentDetail: (id: string) => {
    return request.get<StudentInfo>(`/api/v1/students/${id}/profile`)
  },
  
  // 上传用户头像
  uploadAvatar: (file: FormData) => {
    return request.post<{ avatar_url: string }>('/api/v1/users/avatar', file, {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    })
  },
  
  // 获取我的关注列表
  getMyFollows: (params: { page: number; pageSize: number }) => {
    return request.get<{ list: FollowUser[], total: number }>('/api/v1/follows/my', { 
      params: {
        page: params.page,
        page_size: params.pageSize
      }
    })
  },
  
  // 取消关注
  unfollowUser: (followId: number) => {
    return request.delete(`/api/v1/follows/${followId}`)
  },
  
  // 获取我的黑名单列表
  getMyBlocks: (params: { page: number; pageSize: number }) => {
    return request.get<{ list: BlockUser[], total: number }>('/api/v1/blacklists/my', { 
      params: {
        page: params.page,
        page_size: params.pageSize
      }
    })
  },
  
  // 取消拉黑
  unblockUser: (blockId: number) => {
    return request.delete(`/api/v1/blacklists/${blockId}`)
  },
  
  // 添加学生到老师
  addStudentToTeacher: (teacherId: number, studentUserId: number) => {
    return request.post(`/api/v1/teachers/${teacherId}/students`, {
      student_user_id: studentUserId
    })
  }
}