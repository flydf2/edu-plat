import request from '../utils/request'

interface Message {
  id: number
  type: string
  title: string
  content: string
  read: boolean
  createdAt: string
  relatedId?: number
}

export const messageApi = {
  // 获取消息列表（系统通知）
  getMessageList: (params: { page: number; pageSize: number; type?: string; read?: boolean }) => {
    const { read, ...restParams } = params
    const apiParams = {
      ...restParams,
      is_read: read
    }
    return request.get<{ list: Message[]; total: number }>('/api/v1/notifications', { params: apiParams })
  },
  
  // 获取消息详情
  getMessageDetail: (id: number) => {
    return request.get<Message>(`/api/v1/notifications/${id}`)
  },
  
  // 标记消息为已读
  markAsRead: (id: number) => {
    return request.put(`/api/v1/notifications/${id}/read`)
  },
  
  // 标记所有消息为已读
  markAllAsRead: () => {
    return request.put('/api/v1/notifications/read-all')
  },
  
  // 删除消息
  deleteMessage: (id: number) => {
    return request.delete(`/api/v1/notifications/${id}`)
  },
  
  // 获取总未读消息数量
  getTotalUnreadCount: () => {
    return request.get<{ list: Message[]; total: number }>('/api/v1/notifications', { params: { page: 1, pageSize: 1, is_read: false } })
  }
}
