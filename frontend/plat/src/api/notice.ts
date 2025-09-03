/**
 * 通知API
 * 文档地址: /System/Volumes/Data/webcode/service-edt-plat/frontend/docs/api/notice_api.md
 */
import type {
  GetNoticesParams,
  GetNoticesResponse,
  GetNoticeDetailResponse,
  MarkNoticeAsReadResponse,
  MarkAllNoticesAsReadResponse,
  DeleteNoticeResponse,
  HealthCheckResponse,
  SendNoticeParams,
  SendNoticeResponse
} from '@/types/notice';
import request from '@/utils/request';

/**
 * 健康检查
 * @returns 健康检查结果
 */
export const healthCheck = async () => {
  return request.get<HealthCheckResponse>('/api/v1/health');
};

/**
 * 获取用户通知列表
 * @param params 查询参数
 * @returns 通知列表
 */
export const getNotices = async (params?: GetNoticesParams) => {
  return request.get<GetNoticesResponse>('/api/v1/notifications/with-read-status', {
    params: {
      page: params?.page || 1,
      pageSize: params?.pageSize || 10,
      type: params?.type,
      read: params?.read
    }
  });
};

/**
 * 获取通知详情
 * @param id 通知ID
 * @returns 通知详情
 */
export const getNoticeDetail = async (id: number) => {
  return request.get<GetNoticeDetailResponse>(`/api/v1/notifications/${id}`);
};

/**
 * 标记通知为已读
 * @param id 通知ID
 * @returns 标记结果
 */
export const markNoticeAsRead = async (id: number) => {
  return request.put<MarkNoticeAsReadResponse>(`/api/v1/notifications/${id}/read`);
};

/**
 * 标记所有通知为已读
 * @returns 标记结果
 */
export const markAllNoticesAsRead = async () => {
  return request.put<MarkAllNoticesAsReadResponse>('/api/v1/notifications/read-all');
};

/**
 * 删除通知
 * @param id 通知ID
 * @returns 删除结果
 */
export const deleteNotice = async (id: number) => {
  return request.delete<DeleteNoticeResponse>(`/api/v1/notifications/${id}`);
};

/**
 * 发送通知
 * @param params 发送通知参数
 * @returns 发送结果
 */
export const sendNotice = async (params: SendNoticeParams) => {
  return request.post<SendNoticeResponse>('/api/v1/notifications', params);
};