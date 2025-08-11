import axios from 'axios'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/store/modules/auth'
import type { UserInfo } from '@/api/user'
import { userAPI } from './user'

// 创建认证服务专用axios实例
const authRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_AUTH_API,
  timeout: 8000,
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  }
})

// 请求拦截器
authRequest.interceptors.request.use(
  (config) => {
    const authStore = useAuthStore()
    if (authStore.token) {
      config.headers = config.headers || {}
      config.headers['Authorization'] = `Bearer ${authStore.token}`
    }
    // 添加时间戳避免缓存
    if (config.method === 'get') {
      config.params = {
        ...config.params,
        _t: Date.now()
      }
    }
    return config
  },
  (error) => {
    console.error('Auth request error:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器
authRequest.interceptors.response.use(
  (response) => {
    const res = response.data
    if (res.code !== 200 && res.code !== 204) {
      ElMessage.error(res.message || '认证请求失败')
      return Promise.reject(new Error(res.message || '认证请求失败'))
    }
    return res
  },
  (error) => {
    console.error('Auth response error:', error)
    let errorMessage = '认证网络错误'
    if (error.response) {
      errorMessage = error.response.data?.message || `认证请求失败 (${error.response.status})`
    } else if (error.code === 'ECONNABORTED') {
      errorMessage = '认证请求超时，请检查网络连接'
    } else if (error.message.includes('Network Error')) {
      errorMessage = '认证网络连接失败，请检查网络设置'
    }
    ElMessage.error(errorMessage)
    return Promise.reject(error)
  }
)

import request from '@/utils/request'

// 注册参数接口
export interface RegisterParams {
  username: string
  email: string
  password: string
  phone?: string
  role?: 'student' | 'teacher' | 'admin'
}

// 注册结果接口
interface RegisterResult {
  id: number
  username: string
  email: string
  phone?: string
  role: string
  status: string
  created_at: string
}

export interface LoginParams {
  username: string
  password: string
  captcha_id: string
  captcha_code: string
}

export interface LoginResult {
  access_token: string
  refresh_token: string
}

export interface CaptchaResult {
  captcha_id: string
  image_base64: string
}

export interface VerifyCaptchaResult {
  valid: boolean
}

export const authAPI = {
  // 用户注册
  register: (data: RegisterParams) => {
    return request<RegisterResult>({
      url: '/api/v1/users/register',
      method: 'post',
      data
    })
  },

  // 获取验证码
  getCaptcha: () => {
    return authRequest<CaptchaResult>({
      url: '/api/v1/auth/captcha',
      method: 'get'
    })
  },
  
  // 验证验证码
  verifyCaptcha: (data: { captcha_id: string, captcha_code: string }) => {
    return authRequest<VerifyCaptchaResult>({
      url: '/api/v1/auth/verify-captcha',
      method: 'post',
      data
    })
  },
  
  // 用户登录
  login: (data: LoginParams) => {
    return authRequest<LoginResult>({
      url: '/api/v1/auth/login',
      method: 'post',
      data
    })
  },
  
  // 用户登出
  logout: () => {
    return authRequest({
      url: '/api/v1/auth/logout',
      method: 'post'
    })
  },
  
  // 刷新令牌
  refreshToken: (refreshToken: string) => {
    return authRequest<LoginResult>({
      url: '/api/v1/auth/refresh',
      method: 'post',
      data: { refresh_token: refreshToken }
    })
  },
  
  // 验证令牌
  validateToken: () => {
    return authRequest({
      url: '/api/v1/auth/validate',
      method: 'get'
    })
  },


}