/**
 * 系统设置API
 * 文档地址: /System/Volumes/Data/webcode/service-edt-plat/frontend/docs/api/system_api.md
 */
import type {
  GetSystemSettingsResponse,
  SaveSiteSettingsRequest,
  SaveSecuritySettingsRequest,
  SaveEmailSettingsRequest,
  SaveSettingsResponse,
  TestEmailConnectionRequest,
  TestEmailConnectionResponse,
  UploadLogoResponse
} from '@/types/system';
import request from '@/utils/request';

/**
 * 获取系统设置
 * @returns 系统设置信息
 */
export const getSystemSettings = async () => {
  return request.get<GetSystemSettingsResponse>('/api/v1/system/settings');
};

/**
 * 保存站点设置
 * @param data 站点设置数据
 * @returns 保存结果
 */
export const saveSiteSettings = async (data: SaveSiteSettingsRequest) => {
  return request.post<SaveSettingsResponse>('/api/v1/system/settings/site', data);
};

/**
 * 保存安全设置
 * @param data 安全设置数据
 * @returns 保存结果
 */
export const saveSecuritySettings = async (data: SaveSecuritySettingsRequest) => {
  return request.post<SaveSettingsResponse>('/api/v1/system/settings/security', data);
};

/**
 * 保存邮件设置
 * @param data 邮件设置数据
 * @returns 保存结果
 */
export const saveEmailSettings = async (data: SaveEmailSettingsRequest) => {
  return request.post<SaveSettingsResponse>('/api/v1/system/settings/email', data);
};

/**
 * 测试邮件连接
 * @param data 邮件设置数据
 * @returns 测试结果
 */
export const testEmailConnection = async (data: TestEmailConnectionRequest) => {
  return request.post<TestEmailConnectionResponse>('/api/v1/system/settings/email/test', data);
};

/**
 * 上传站点Logo
 * @param file Logo文件
 * @returns 上传结果
 */
export const uploadLogo = async (file: File) => {
  const formData = new FormData();
  formData.append('file', file);
  
  return request.post<UploadLogoResponse>('/api/v1/system/settings/logo', formData, {
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  });
};

// 导出API对象
const systemAPI = {
  getSystemSettings,
  saveSiteSettings,
  saveSecuritySettings,
  saveEmailSettings,
  testEmailConnection,
  uploadLogo
};

export default systemAPI;