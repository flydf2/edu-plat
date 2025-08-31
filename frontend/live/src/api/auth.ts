import axios, { type AxiosResponse } from 'axios'
import { ElMessage } from 'element-plus'
import { handleApiResponse, ApiLogger, type StandardApiResponse } from '@/utils/apiHelper'

// 创建认证服务专用的axios实例
const authRequest = axios.create({
  baseURL: import.meta.env.DEV ? import.meta.env.VITE_AUTH_SERVICE_URL : '/api/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  }
})

// 请求拦截器 - 认证服务通常不需要token，但保留兼容性
authRequest.interceptors.request.use(
  (config) => {
    // 认证相关接口通常不需要Authorization header
    // 除了logout、validate等需要验证已登录状态的接口
    const needsAuth = ['/auth/logout', '/auth/validate', '/auth/refresh'].some(
      path => config.url?.includes(path)
    )
    
    const authData = localStorage.getItem('live-auth')
    let isAuthenticated = false
    let userRole = ''

    if (authData) {
      try {
        const parsedAuth = JSON.parse(authData)
        isAuthenticated = parsedAuth?.isAuthenticated || false
        userRole = parsedAuth?.user?.role || ''
       
        const token =  parsedAuth.token
        if (token) {
          config.headers = config.headers || {}
          config.headers['Authorization'] = `Bearer ${token}`
        }
      } catch (error) {
        console.error('解析localStorage中的auth数据失败:', error)
        localStorage.removeItem('live-auth')
      }
    }
    
    return config
  },
  (error) => {
    console.error('Auth request error:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器 - 统一错误处理
authRequest.interceptors.response.use(
  (response: AxiosResponse) => {
    try {
      // 使用统一的API响应处理工具
      const result = handleApiResponse(response)
      return result
    } catch (error: any) {
      // 认证相关错误不自动跳转，由调用方处理
      if (error.code === 401) {
        return Promise.reject(new Error(error.message || '认证失败'))
      }
      return Promise.reject(error)
    }
  },
  (error) => {
    console.error('Auth response error:', error)
    
    if (error.response && error.response.data) {
      const res = error.response.data
      const errorMessage = res.message || '网络错误'
      ElMessage.error(errorMessage)
      return Promise.reject(new Error(errorMessage))
    }
    
    const errorMessage = error.message || '网络错误'
    ElMessage.error(errorMessage)
    return Promise.reject(error)
  }
)

// 认证请求接口类型定义
export interface LoginParams {
  username: string
  password: string
  captcha_code: string
  captcha_id: string
}

export interface RegisterParams {
  username: string
  email: string
  password: string
  confirm_password: string
  phone?: string
  role: string
}

export interface LoginResult {
  access_token: string
  refresh_token: string
  expires_in: number
  token_type: string
}

export interface RegisterResult {
  id: number
  username: string
  email: string
  role: string
  created_at: string
}

export interface CaptchaResult {
  captcha_id: string
  image_base64: string
}

export interface VerifyCaptchaResult {
  valid: boolean
}

// 认证API
export const authAPI = {
  // 获取验证码
  getCaptcha: () => {
    return authRequest.get<StandardApiResponse<CaptchaResult>>('/auth/captcha')
  },
  
  // 验证验证码
  verifyCaptcha: (data: { captcha_id: string, captcha_code: string }) => {
    return authRequest.post<StandardApiResponse<VerifyCaptchaResult>>('/auth/verify-captcha', data)
  },
  
  // 用户登录
  login: (data: LoginParams) => {
    return authRequest.post<StandardApiResponse<LoginResult>>('/auth/login', data)
  },
  
  // 用户注册
  register: (data: RegisterParams) => {
    return authRequest.post<StandardApiResponse<RegisterResult>>('/auth/register', data)
  },
  
  // 用户登出
  logout: () => {
    return authRequest.post<StandardApiResponse<any>>('/auth/logout')
  },
  
  // 刷新令牌
  refreshToken: (refreshToken: string) => {
    return authRequest.post<StandardApiResponse<LoginResult>>('/auth/refresh', { refresh_token: refreshToken })
  },
  
  // 验证令牌
  validateToken: () => {
    return authRequest.get<StandardApiResponse<any>>('/auth/validate')
  }
}