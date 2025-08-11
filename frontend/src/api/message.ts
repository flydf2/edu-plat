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
          // 可以在这里添加跳转登录页的逻辑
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

// 消息接口定义
export interface Message {
  id: number
  type: 'system' | 'course' | 'order' | 'warning' | 'info'
  title: string
  content: string
  fullContent: string
  isRead: boolean
  createdAt: string
  actionUrl?: string
  actionText?: string
}

// 获取消息列表参数
export interface GetMessageListParams {
  page: number
  page_size: number
  type?: 'system' | 'course' | 'order' | 'warning' | 'info'
  is_read?: boolean
}

export const messageAPI = {
  // 获取消息列表
  getMessageList: (params: GetMessageListParams) => {
    return messageRequest<{
      list: Message[],
      total: number,
      page: number,
      size: number
    }>({
      url: '/api/v1/messages',
      method: 'get',
      params
    })
  },

  // 标记消息为已读
  markAsRead: (messageId: number) => {
    return messageRequest<null>({
      url: `/api/v1/messages/${messageId}/read`,
      method: 'put'
    })
  },

  // 标记全部消息为已读
  markAllAsRead: (type?: string) => {
    return messageRequest<null>({
      url: '/api/v1/messages/read-all',
      method: 'put',
      params: { type }
    })
  },

  // 删除消息
  deleteMessage: (messageId: number) => {
    return messageRequest<null>({
      url: `/api/v1/messages/${messageId}`,
      method: 'delete'
    })
  },

  // 批量删除消息
  batchDeleteMessages: (messageIds: number[]) => {
    return messageRequest<null>({
      url: '/api/v1/messages/batch-delete',
      method: 'delete',
      data: { message_ids: messageIds }
    })
  }
}