/**
 * 系统设置模拟API
 * 用于开发环境的模拟数据
 */
import type {
  GetSystemSettingsResponse,
  SaveSettingsResponse,
  TestEmailConnectionResponse,
  UploadLogoResponse
} from '@/types/system';

// 模拟延迟函数
const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms));

// 模拟的系统设置数据
const mockSystemSettings = {
  siteSettings: {
    siteName: 'EDT平台',
    siteDescription: '教育辅导平台系统',
    siteLogo: 'https://picsum.photos/200/200',
    allowRegistration: true
  },
  securitySettings: {
    sessionTimeout: 30,
    passwordPolicy: 'medium' as const,
    loginAttempts: 5
  },
  emailSettings: {
    smtpServer: 'smtp.example.com',
    smtpPort: 587,
    senderEmail: 'noreply@example.com',
    smtpUsername: 'noreply@example.com',
    smtpPassword: 'password',
    useTLS: true
  }
};

// 模拟API实现
const systemAPIMock = {
  /**
   * 获取系统设置
   */
  getSystemSettings: async (): Promise<GetSystemSettingsResponse> => {
    await delay(500);
    return {
      success: true,
      data: {
        ...mockSystemSettings
      }
    };
  },

  /**
   * 保存站点设置
   */
  saveSiteSettings: async (_data: any): Promise<SaveSettingsResponse> => {
    await delay(300);
    mockSystemSettings.siteSettings = {
      ...mockSystemSettings.siteSettings,
      ..._data
    };
    return {
      success: true,
      message: '站点设置保存成功'
    };
  },

  /**
   * 保存安全设置
   */
  saveSecuritySettings: async (_data: any): Promise<SaveSettingsResponse> => {
    await delay(300);
    mockSystemSettings.securitySettings = {
      ...mockSystemSettings.securitySettings,
      ..._data
    };
    return {
      success: true,
      message: '安全设置保存成功'
    };
  },

  /**
   * 保存邮件设置
   */
  saveEmailSettings: async (_data: any): Promise<SaveSettingsResponse> => {
    await delay(300);
    mockSystemSettings.emailSettings = {
      ...mockSystemSettings.emailSettings,
      ..._data
    };
    return {
      success: true,
      message: '邮件设置保存成功'
    };
  },

  /**
   * 测试邮件连接
   */
  testEmailConnection: async (_data: any): Promise<TestEmailConnectionResponse> => {
    await delay(1000);
    // 模拟随机成功/失败，实际项目中可以根据特定条件返回不同结果
    const isSuccess = Math.random() > 0.2;
    return {
      success: isSuccess,
      message: isSuccess ? '邮件连接测试成功' : '邮件连接测试失败，请检查设置'
    };
  },

  /**
   * 上传站点Logo
   */
  uploadLogo: async (_file: File): Promise<UploadLogoResponse> => {
    await delay(800);
    // 模拟上传成功，返回随机图片URL
    return {
      success: true,
      data: {
        url: `https://picsum.photos/200/200?random=${Date.now()}`
      },
      message: 'Logo上传成功'
    };
  }
};

export default systemAPIMock;