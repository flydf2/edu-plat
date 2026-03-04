import request from '../utils/request'

// 消息接口定义
export interface Message {
  id: number
  type: string
  title: string
  content: string
  is_read: boolean
  created_at: string
  related_id?: number
}

// 获取消息列表参数
export interface GetMessageListParams {
  page?: number
  pageSize?: number
  type?: string
  is_read?: boolean
}

// 响应接口
interface ApiResponse<T> {
  code: number
  message?: string
  data: T
}

interface ListResponse<T> {
  list: T[]
  total: number
  page: number
  page_size: number
}

export const messageApi = {
  // 获取消息列表（系统通知）
  getMessageList: (params: GetMessageListParams) => {
    return request.get<ApiResponse<ListResponse<Message>>>('/api/v1/notifications', { params })
  },
  
  // 获取消息详情
  getMessageDetail: (id: number) => {
    return request.get<ApiResponse<Message>>(`/api/v1/notifications/${id}`)
  },
  
  // 标记消息为已读
  markAsRead: (id: number) => {
    return request.post<ApiResponse<any>>(`/api/v1/notifications/${id}/read`)
  },
  
  // 标记所有消息为已读
  markAllAsRead: () => {
    return request.post<ApiResponse<any>>('/api/v1/notifications/read-all')
  },
  
  // 删除消息
  deleteMessage: (id: number) => {
    return request.delete<ApiResponse<any>>(`/api/v1/notifications/${id}`)
  },
  
  // 批量删除消息
  batchDeleteMessages: (messageIds: number[]) => {
    return request.post<ApiResponse<any>>('/api/v1/notifications/batch-delete', { ids: messageIds })
  },
  
  // 获取总未读消息数量
  getTotalUnreadCount: () => {
    return request.get<ApiResponse<{ total_unread_count: number }>>('/api/v1/notifications/unread-count')
  }
}
