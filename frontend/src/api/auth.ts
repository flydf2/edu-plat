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
  captcha: string
  captchaToken: string
}

export interface LoginResult {
  access_token: string
  refresh_token: string
  expires_in: number
}

export interface CaptchaResult {
  token: string
  image: string
}

export const authAPI = {
  // 用户注册
  register: (data: RegisterParams) => {
    return request<RegisterResult>({
      url: '/users/register',
      method: 'post',
      data
    })
  },

  // 获取验证码
  getCaptcha: () => {
    return request<{ data: CaptchaResult }>({
      url: '/auth/captcha',
      method: 'get'
    })
  },
  
  // 验证验证码
  verifyCaptcha: (data: { captcha_id: string, captcha_code: string }) => {
    return request({
      url: '/api/v1/auth/verify-captcha',
      method: 'post',
      data
    })
  },
  
  // 用户登录
  login: (data: LoginParams) => {
    return request<LoginResult>({
      url: '/auth/login',
      method: 'post',
      data
    })
  },
  
  // 用户登出
  logout: () => {
    return request({
      url: '/api/v1/auth/logout',
      method: 'post'
    })
  },
  
  // 刷新令牌
  refreshToken: (refreshToken: string) => {
    return request<LoginResult>({
      url: '/api/v1/auth/refresh',
      method: 'post',
      data: { refresh_token: refreshToken }
    })
  },
  
  // 验证令牌
  validateToken: () => {
    return request({
      url: '/api/v1/auth/validate',
      method: 'get'
    })
  }
}