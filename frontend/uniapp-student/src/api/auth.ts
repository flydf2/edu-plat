import request from '../utils/request'

// 登录参数接口
export interface LoginParams {
  username: string
  password: string
  captcha_id: string
  captcha_code: string
}

// 注册参数接口
export interface RegisterParams {
  username: string
  password: string
  email: string
  name: string
  studentId: string
  phone: string
}

// 登录结果接口
export interface LoginResponse {
  access_token: string
  refresh_token: string
}

// 验证码结果接口
export interface CaptchaResult {
  captcha_id: string
  image_base64: string
}

export const authApi = {
  // 登录
  login: (params: LoginParams) => {
    return request.post<LoginResponse>('/api/v1/auth/login', params)
  },
  
  // 注册
  register: (params: RegisterParams) => {
    return request.post('/api/v1/users/register', params)
  },
  
  // 登出
  logout: () => {
    return request.post('/api/v1/auth/logout')
  },
  
  // 获取当前用户信息
  getCurrentUser: () => {
    return request.get('/api/v1/users/me')
  },
  
  // 刷新 token
  refreshToken: (refreshToken: string) => {
    return request.post('/api/v1/auth/refresh', { refresh_token: refreshToken })
  },
  
  // 获取验证码
  getCaptcha: () => {
    return request.get<CaptchaResult>('/api/v1/auth/captcha')
  },
  
  // 验证验证码
  verifyCaptcha: (data: { captcha_id: string, captcha_code: string }) => {
    return request.post('/api/v1/auth/verify-captcha', data)
  }
}
