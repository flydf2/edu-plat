/**
 * 通知类型枚举
 */
export enum NoticeType {
  SYSTEM = 1,
  ACTIVITY = 2,
  MESSAGE = 3,
  REMINDER = 4,
  WARNING = 5,
  OTHER = 6
}

/**
 * 通知对象接口
 */
export interface Notice {
  id: number;
  userId: number;
  title: string;
  content: string;
  type: NoticeType;
  relatedId: string;
  isRead: boolean;
  createdAt: string;
}

/**
 * 获取通知列表请求参数
 */
export interface GetNoticesParams {
  page?: number;
  pageSize?: number;
  type?: NoticeType;
  read?: boolean;
}

/**
 * 获取通知列表响应数据
 */
export interface GetNoticesResponse {
  total: number;
  page: number;
  pageSize: number;
  list: Notice[];
}

/**
 * 获取通知详情响应数据
 */
export interface GetNoticeDetailResponse extends Notice {
}

/**
 * 标记通知为已读响应数据
 */
export interface MarkNoticeAsReadResponse {
  success: boolean;
  message: string;
}

/**
 * 标记所有通知为已读响应数据
 */
export interface MarkAllNoticesAsReadResponse {
  success: boolean;
  count: number;
  message: string;
}

/**
 * 删除通知响应数据
 */
export interface DeleteNoticeResponse {
  success: boolean;
  message: string;
}

/**
 * 健康检查响应数据
 */
export interface HealthCheckResponse {
  status: string;
  message: string;
}