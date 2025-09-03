/**
 * 用户服务API接口模块 (user.ts)
 * 
 * 文件来源: /frontend-live/src/api/user.ts
 * 保存日期: 2025-08-26
 * 
 * 说明: 本文件包含了用户服务相关的API接口定义
 * 包括用户个人信息管理、密码修改、头像上传等功能
 */

import axios, { type AxiosResponse } from 'axios'
import type { UserInfo } from '@/store/modules/auth'
import { useAuthStore } from '@/store/modules/auth'
import { ElMessage } from 'element-plus'
import { handleApiResponse, ApiLogger, type StandardApiResponse } from '@/utils/apiHelper'

// 创建用户服务专用的axios实例
const userRequest = axios.create({
  baseURL: import.meta.env.DEV ? 'http://localhost:7080/api/v1' : '/api/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  }
})

// 请求拦截器 - 添加认证token
userRequest.interceptors.request.use(
  (config) => {
    const authStore = useAuthStore()
    if (authStore.token) {
      config.headers = config.headers || {}
      config.headers['Authorization'] = `Bearer ${authStore.token}`
    }
    return config
  },
  (error) => {
    console.error('User request error:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器 - 统一错误处理
userRequest.interceptors.response.use(
  (response: AxiosResponse) => {
    try {
      // 使用统一的API响应处理工具
      const result = handleApiResponse(response)
      return result
    } catch (error: any) {
      if (error.code === 401) {
        ElMessage.error('登录已过期，请重新登录')
        const authStore = useAuthStore()
        authStore.logout()
      }
      return Promise.reject(error)
    }
  },
  (error) => {
    console.error('User response error:', error)
    
    if (error.response && error.response.status === 401) {
      ElMessage.error('登录已过期，请重新登录')
      const authStore = useAuthStore()
      authStore.logout()
      return Promise.reject(new Error('登录已过期'))
    }
    
    const errorMessage = error.message || '网络错误'
    ElMessage.error(errorMessage)
    return Promise.reject(error)
  }
)

// 用户API
export const userAPI = {
  // 获取用户个人信息
  getUserProfile: () => {
    return userRequest.get<StandardApiResponse<UserInfo>>('/users/profile')
  },

  // 更新用户个人信息
  updateUserProfile: (data: Partial<UserInfo>) => {
    return userRequest.put<StandardApiResponse<UserInfo>>('/users/profile', data)
  },

  // 修改密码
  changePassword: (data: { old_password: string, new_password: string }) => {
    return userRequest.put<StandardApiResponse<any>>('/users/password', data)
  },

  // 上传头像
  uploadAvatar: (file: File) => {
    const formData = new FormData()
    formData.append('avatar', file)
    return userRequest.post<StandardApiResponse<{ url: string }>>('/users/avatar', formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    })
  }
}