import request from '@/utils/request';
import type { Reminder, ReminderQuery } from '@/types/reminder';

/**
 * 创建日程
 * @param data 日程数据
 * @returns 创建结果
 */
export const createReminder = async (data: Partial<Reminder>) => {
  return request.post<{
    code: number;
    message: string;
    data: Reminder;
  }>('/api/v1/reminders', data);
};

/**
 * 获取日程列表
 * @param query 查询参数
 * @returns 日程列表
 */
export const getReminders = async (query: ReminderQuery) => {
  return request.get<{
    code: number;
    message: string;
    data: {
      total: number;
      list: Reminder[];
    };
  }>('/api/v1/reminders', {
    params: query
  });
};

/**
 * 获取日程详情
 * @param id 日程ID
 * @returns 日程详情
 */
export const getReminderDetail = async (id: number) => {
  return request.get<{
    code: number;
    message: string;
    data: Reminder;
  }>(`/api/v1/reminders/${id}`);
};

/**
 * 更新日程
 * @param id 日程ID
 * @param data 更新数据
 * @returns 更新结果
 */
export const updateReminder = async (id: number, data: Partial<Reminder>) => {
  return request.put<{
    code: number;
    message: string;
    data: Reminder;
  }>(`/api/v1/reminders/${id}`, data);
};

/**
 * 删除日程
 * @param id 日程ID
 * @returns 删除结果
 */
export const deleteReminder = async (id: number) => {
  return request.delete<{
    code: number;
    message: string;
  }>(`/api/v1/reminders/${id}`);
};

/**
 * 获取日期范围内的日程
 * @param start_time 开始时间
 * @param end_time 结束时间
 * @returns 日程列表
 */
export const getRemindersInRange = async (start_time: string, end_time: string) => {
  return request.get<{
    code: number;
    message: string;
    data: Reminder[];
  }>('/api/v1/reminders/range', {
    params: {
      start_time,
      end_time
    }
  });
};

/**
 * 添加参与者
 * @param reminderId 日程ID
 * @param userId 用户ID
 * @param role 角色
 * @returns 添加结果
 */
export const addParticipant = async (reminderId: number, userId: number, role: string) => {
  return request.post<{
    code: number;
    message: string;
  }>(`/api/v1/reminders/${reminderId}/participants`, {
    user_id: userId,
    role
  });
};

/**
 * 更新参与者状态
 * @param reminderId 日程ID
 * @param userId 用户ID
 * @param status 状态
 * @param response_note 回应备注
 * @returns 更新结果
 */
export const updateParticipantStatus = async (
  reminderId: number,
  userId: number,
  status: string,
  response_note?: string
) => {
  return request.put<{
    code: number;
    message: string;
  }>(`/api/v1/reminders/${reminderId}/participants/${userId}`, {
    status,
    response_note
  });
};

/**
 * 移除参与者
 * @param reminderId 日程ID
 * @param userId 用户ID
 * @returns 移除结果
 */
export const removeParticipant = async (reminderId: number, userId: number) => {
  return request.delete<{
    code: number;
    message: string;
  }>(`/api/v1/reminders/${reminderId}/participants/${userId}`);
};

/**
 * 添加附件
 * @param reminderId 日程ID
 * @param fileData 文件数据
 * @returns 添加结果
 */
export const addAttachment = async (reminderId: number, fileData: {
  file_name: string;
  file_url: string;
  file_size: number;
  file_type: string;
}) => {
  return request.post<{
    code: number;
    message: string;
  }>(`/api/v1/reminders/${reminderId}/attachments`, fileData);
};

/**
 * 移除附件
 * @param reminderId 日程ID
 * @param attachmentId 附件ID
 * @returns 移除结果
 */
export const removeAttachment = async (reminderId: number, attachmentId: number) => {
  return request.delete<{
    code: number;
    message: string;
  }>(`/api/v1/reminders/${reminderId}/attachments/${attachmentId}`);
};