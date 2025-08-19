/**
 * 通知类型枚举
 */
export enum NoticeType {
  SYSTEM = 'system',
  ACTIVITY = 'activity',
  MESSAGE = 'message',
  REMINDER = 'reminder',
  WARNING = 'warning',
  OTHER = 'other',
  COMMENT = 'comment',
  LIKE = 'like',
  COLLECT = 'collect',
  FOLLOW = 'follow',
  BLOCK = 'block',
  COMMENT_REPLY = 'comment_reply',
  LIKE_REPLY = 'like_reply',
  COURSE = 'course',
  COMMENT_LIKE = 'comment_like',
}

/**
 * 通知对象接口
 */
export interface Notice {
  id: number;
  user_id: number;
  title: string;
  content: string;
  type: NoticeType;
  related_id: string;
  is_read: boolean;
  created_at: string;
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