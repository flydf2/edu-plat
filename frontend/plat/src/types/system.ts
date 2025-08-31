/**
 * 系统设置相关类型定义
 */

/**
 * 站点设置接口
 */
export interface SiteSettings {
  siteName: string;
  siteDescription: string;
  siteLogo: string;
  allowRegistration: boolean;
}

/**
 * 安全设置接口
 */
export interface SecuritySettings {
  sessionTimeout: number;
  passwordPolicy: 'low' | 'medium' | 'high';
  loginAttempts: number;
}

/**
 * 邮件通知设置接口
 */
export interface EmailSettings {
  smtpServer: string;
  smtpPort: number;
  senderEmail: string;
  smtpUsername: string;
  smtpPassword: string;
  useTLS: boolean;
}

/**
 * 获取系统设置响应接口
 */
export interface GetSystemSettingsResponse {
  success: boolean;
  data: {
    siteSettings: SiteSettings;
    securitySettings: SecuritySettings;
    emailSettings: EmailSettings;
  };
}

/**
 * 保存站点设置请求接口
 */
export interface SaveSiteSettingsRequest {
  siteName: string;
  siteDescription: string;
  siteLogo: string;
  allowRegistration: boolean;
}

/**
 * 保存安全设置请求接口
 */
export interface SaveSecuritySettingsRequest {
  sessionTimeout: number;
  passwordPolicy: 'low' | 'medium' | 'high';
  loginAttempts: number;
}

/**
 * 保存邮件设置请求接口
 */
export interface SaveEmailSettingsRequest {
  smtpServer: string;
  smtpPort: number;
  senderEmail: string;
  smtpUsername: string;
  smtpPassword: string;
  useTLS: boolean;
}

/**
 * 保存设置响应接口
 */
export interface SaveSettingsResponse {
  success: boolean;
  message: string;
}

/**
 * 测试邮件连接请求接口
 */
export interface TestEmailConnectionRequest {
  smtpServer: string;
  smtpPort: number;
  senderEmail: string;
  smtpUsername: string;
  smtpPassword: string;
  useTLS: boolean;
}

/**
 * 测试邮件连接响应接口
 */
export interface TestEmailConnectionResponse {
  success: boolean;
  message: string;
}

/**
 * 上传Logo响应接口
 */
export interface UploadLogoResponse {
  success: boolean;
  data: {
    url: string;
  };
  message: string;
}