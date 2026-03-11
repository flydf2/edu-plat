import request from '../utils/request'

// 系统设置接口
export interface SystemSettings {
  site: {
    name: string
    logo: string
    favicon: string
    description: string
    keywords: string
    copyright: string
  }
  security: {
    captcha_enabled: boolean
    rate_limit_enabled: boolean
    max_login_attempts: number
  }
  email: {
    smtp_host: string
    smtp_port: number
    smtp_username: string
    smtp_password: string
    smtp_encryption: string
    from_email: string
    from_name: string
  }
}

// 保存站点设置参数接口
export interface SaveSiteSettingsRequest {
  name: string
  logo: string
  favicon: string
  description: string
  keywords: string
  copyright: string
}

// 保存安全设置参数接口
export interface SaveSecuritySettingsRequest {
  captcha_enabled: boolean
  rate_limit_enabled: boolean
  max_login_attempts: number
}

// 保存邮件设置参数接口
export interface SaveEmailSettingsRequest {
  smtp_host: string
  smtp_port: number
  smtp_username: string
  smtp_password: string
  smtp_encryption: string
  from_email: string
  from_name: string
}

// 保存设置响应接口
export interface SaveSettingsResponse {
  success: boolean
  message: string
}

// 测试邮件连接参数接口
export interface TestEmailConnectionRequest {
  smtp_host: string
  smtp_port: number
  smtp_username: string
  smtp_password: string
  smtp_encryption: string
  from_email: string
  to_email: string
}

// 测试邮件连接响应接口
export interface TestEmailConnectionResponse {
  success: boolean
  message: string
}

// 上传Logo响应接口
export interface UploadLogoResponse {
  success: boolean
  url: string
  message: string
}

export const systemApi = {
  // 获取系统设置
  getSystemSettings: () => {
    return request.get<SystemSettings>('/api/v1/system/settings')
  },

  // 保存站点设置
  saveSiteSettings: (data: SaveSiteSettingsRequest) => {
    return request.post<SaveSettingsResponse>('/api/v1/system/settings/site', data)
  },

  // 保存安全设置
  saveSecuritySettings: (data: SaveSecuritySettingsRequest) => {
    return request.post<SaveSettingsResponse>('/api/v1/system/settings/security', data)
  },

  // 保存邮件设置
  saveEmailSettings: (data: SaveEmailSettingsRequest) => {
    return request.post<SaveSettingsResponse>('/api/v1/system/settings/email', data)
  },

  // 测试邮件连接
  testEmailConnection: (data: TestEmailConnectionRequest) => {
    return request.post<TestEmailConnectionResponse>('/api/v1/system/settings/email/test', data)
  },

  // 上传站点Logo
  uploadLogo: (file: File) => {
    const formData = new FormData()
    formData.append('file', file)
    
    return request.post<UploadLogoResponse>('/api/v1/system/settings/logo', formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    })
  }
}
