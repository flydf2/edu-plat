import axios from 'axios'
import { ElMessage } from 'element-plus'
import { getToken } from '@/utils/auth'

// 创建消息服务专用axios实例
const messageRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_MESSAGE_API as string,
  timeout: 8000 // 8秒超时
})

// 请求拦截器
messageRequest.interceptors.request.use(
  (config) => {
    // 添加token
    const token = getToken()
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    // 添加时间戳避免缓存
    config.params = { ...config.params, _t: Date.now() }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器
messageRequest.interceptors.response.use(
  (response) => {
    const res = response.data
    return res
  },
  (error) => {
    // 处理网络错误
    let errorMessage = '请求失败'
    if (error.response) {
      // 服务器返回了错误状态码
      const status = error.response.status
      switch (status) {
        case 401:
          errorMessage = '未授权，请重新登录'
          break
        case 403:
          errorMessage = '权限不足'
          break
        case 404:
          errorMessage = '请求资源不存在'
          break
        case 500:
          errorMessage = '服务器内部错误'
          break
        default:
          errorMessage = `请求失败，状态码: ${status}`
      }
    } else if (error.request) {
      // 请求已发送但未收到响应
      errorMessage = '请求超时'
    } else {
      // 设置请求时发生错误
      errorMessage = `请求错误: ${error.message}`
    }
    ElMessage.error(errorMessage)
    return Promise.reject(error)
  }
)

// 消息类型枚举
export const MessageType = {
  TEXT: 'text',
  IMAGE: 'image',
  FILE: 'file',
  SYSTEM: 'system'
} as const

export type MessageTypeValue = typeof MessageType[keyof typeof MessageType]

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

export const messageAPI = {
  // 获取消息列表（系统通知）
  getMessageList: (params: GetMessageListParams) => {
    return messageRequest<{ list: Message[]; total: number }>({
      url: '/api/v1/messages',
      method: 'get',
      params
    })
  },
  
  // 获取消息详情
  getMessageDetail: (id: number) => {
    return messageRequest<Message>({
      url: `/api/v1/messages/${id}`,
      method: 'get'
    })
  },
  
  // 标记消息为已读
  markAsRead: (id: number) => {
    return messageRequest<{ message: string }>({
      url: `/api/v1/messages/${id}/read`,
      method: 'post'
    })
  },
  
  // 标记所有消息为已读
  markAllAsRead: () => {
    return messageRequest<{ message: string }>({
      url: '/api/v1/messages/read-all',
      method: 'post'
    })
  },
  
  // 删除消息
  deleteMessage: (id: number) => {
    return messageRequest<{ message: string }>({
      url: `/api/v1/messages/${id}`,
      method: 'delete'
    })
  },
  
  // 批量删除消息
  batchDeleteMessages: (messageIds: number[]) => {
    return messageRequest<{ message: string }>({
      url: '/api/v1/messages/batch-delete',
      method: 'delete',
      data: { message_ids: messageIds }
    })
  },
  
  // 获取总未读消息数量
  getTotalUnreadCount: () => {
    return messageRequest<{ total_unread_count: number }>({
      url: '/api/v1/stats/unread/total',
      method: 'get'
    })
  }
}