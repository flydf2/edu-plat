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
  email: string
  password: string
  phone?: string
  role?: 'student' | 'teacher' | 'admin'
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

// 验证验证码结果接口
export interface VerifyCaptchaResult {
  valid: boolean
}

export const authApi = {
  // 登录
  login: (params: LoginParams): Promise<LoginResponse> => {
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
  
  // 刷新 token
  refreshToken: (refreshToken: string): Promise<LoginResponse> => {
    return request.post<LoginResponse>('/api/v1/auth/refresh', { refresh_token: refreshToken })
  },
  
  // 验证令牌
  validateToken: () => {
    return request.get('/api/v1/auth/validate')
  },
  
  // 获取验证码
  getCaptcha: (): Promise<CaptchaResult> => {
    return request.get<CaptchaResult>('/api/v1/auth/captcha')
  },
  
  // 验证验证码
  verifyCaptcha: (data: { captcha_id: string, captcha_code: string }): Promise<VerifyCaptchaResult> => {
    return request.post<VerifyCaptchaResult>('/api/v1/auth/verify-captcha', data)
  }
}