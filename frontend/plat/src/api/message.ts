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
  chat_id: number
  sender_id: number
  content: string
  type: MessageTypeValue
  created_at: string
  is_read: boolean
}

// 聊天室接口定义
export interface Chat {
  id: number
  name: string
  type: 'private' | 'group'
  description: string
  created_by: number
  created_at: string
  members?: ChatMember[]
  last_message?: string
  last_message_time?: string
  unread_count?: number
}

// 聊天室成员接口定义
export interface ChatMember {
  id: number
  username: string
  nickname: string
  role: 'admin' | 'member'
}

// 获取消息列表参数
export interface GetMessageListParams {
  page?: number
  pageSize?: number
  before?: string // ISO 8601格式
  limit?: number // 每页消息数量，默认20，最大100
}

// 创建私聊请求参数
export interface CreatePrivateChatParams {
  user_id: number
}

// 创建群聊请求参数
export interface CreateGroupChatParams {
  name: string
  description?: string
  member_ids: number[]
}

// 添加聊天成员请求参数
export interface AddChatMemberParams {
  user_id: number
}

export const messageAPI = {
  // ===== 消息相关接口 =====
  
  // 发送消息
  sendMessage: (params: { chat_id: number; content: string; type: MessageTypeValue }) => {
    return messageRequest<{
      id: number
      chat_id: number
      sender_id: number
      content: string
      type: MessageTypeValue
      created_at: string
    }>({
      url: '/api/v1/messages',
      method: 'post',
      data: params
    })
  },

  // 获取聊天消息
  getChatMessages: (chatId: number, params?: GetMessageListParams) => {
    return messageRequest<Message[]>({
      url: `/api/v1/messages/chat/${chatId}`,
      method: 'get',
      params
    })
  },

  // 删除消息
  deleteMessage: (messageId: number) => {
    return messageRequest<{
      message: string
    }>({
      url: `/api/v1/messages/${messageId}`,
      method: 'delete'
    })
  },

  // 标记消息已读
  markMessageAsRead: (messageId: number) => {
    return messageRequest<{
      message: string
    }>({
      url: `/api/v1/messages/${messageId}/read`,
      method: 'post'
    })
  },

  // ===== 聊天室相关接口 =====

  // 创建私聊
  createPrivateChat: (params: CreatePrivateChatParams) => {
    return messageRequest<Chat>({
      url: '/api/v1/chats/private',
      method: 'post',
      data: params
    })
  },

  // 创建群聊
  createGroupChat: (params: CreateGroupChatParams) => {
    return messageRequest<Chat>({
      url: '/api/v1/chats/group',
      method: 'post',
      data: params
    })
  },

  // 获取聊天室详情
  getChatDetail: (chatId: number) => {
    return messageRequest<Chat>({
      url: `/api/v1/chats/${chatId}`,
      method: 'get'
    })
  },

  // 获取用户聊天列表
  getUserChats: (params?: { page?: number; pageSize?: number }) => {
    return messageRequest<{
      chats: Chat[]
      total: number
      page: number
      pageSize: number
    }>({
      url: '/api/v1/chats',
      method: 'get',
      params
    })
  },

  // 添加聊天成员（群聊）
  addChatMember: (chatId: number, params: AddChatMemberParams) => {
    return messageRequest<{
      message: string
    }>({
      url: `/api/v1/chats/${chatId}/members`,
      method: 'post',
      data: params
    })
  },

  // 移除聊天成员（群聊）
  removeChatMember: (chatId: number, userId: number) => {
    return messageRequest<{
      message: string
    }>({
      url: `/api/v1/chats/${chatId}/members/${userId}`,
      method: 'delete'
    })
  },

  // 离开聊天室
  leaveChat: (chatId: number) => {
    return messageRequest<{
      message: string
    }>({
      url: `/api/v1/chats/${chatId}/leave`,
      method: 'post'
    })
  },

  // 删除聊天会话
  deleteChatSession: (chatId: number) => {
    return messageRequest<{
      message: string
    }>({
      url: `/api/v1/chats/${chatId}/session`,
      method: 'delete'
    })
  },

  // ===== 统计相关接口 =====

  // 获取未读消息数量
  getUnreadCount: (chatId: number) => {
    return messageRequest<{
      unread_count: number
    }>({
      url: `/api/v1/stats/unread/${chatId}`,
      method: 'get'
    })
  },

  // 获取总未读消息数量
  getTotalUnreadCount: () => {
    return messageRequest<{
      total_unread_count: number
    }>({
      url: '/api/v1/stats/unread/total',
      method: 'get'
    })
  },

  // ===== 兼容旧接口 =====

  // 获取消息列表（系统通知）
  getSystemMessages: (params: { page: number; pageSize: number; type?: string; is_read?: boolean }) => {
    return messageRequest<{
      list: any[]
      total: number
      page: number
      size: number
    }>({
      url: '/api/v1/messages',
      method: 'get',
      params
    })
  },

  // 标记系统消息为已读
  markSystemMessageAsRead: (messageId: number) => {
    return messageRequest<null>({
      url: `/api/v1/messages/${messageId}/read`,
      method: 'put'
    })
  },

  // 删除系统消息
  deleteSystemMessage: (messageId: number) => {
    return messageRequest<null>({
      url: `/api/v1/messages/${messageId}`,
      method: 'delete'
    })
  },

  // 批量删除系统消息
  batchDeleteSystemMessages: (messageIds: number[]) => {
    return messageRequest<null>({
      url: '/api/v1/messages/batch-delete',
      method: 'delete',
      data: { message_ids: messageIds }
    })
  }
}