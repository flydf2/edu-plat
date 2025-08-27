/**
 * 直播服务API接口模块 (live.ts)
 * 
 * 文件来源: /frontend-live/src/api/live.ts
 * 保存日期: 2025-08-26
 * 
 * 说明: 本文件包含了直播服务前端应用的所有API接口定义
 * 包括直播间管理、观众管理、聊天功能等完整功能
 */

import axios, { type AxiosResponse } from 'axios'
import { useAuthStore } from '@/store/modules/auth'
import { ElMessage } from 'element-plus'
import { handleApiResponse, ApiLogger, type StandardApiResponse, type PaginationApiResponse } from '@/utils/apiHelper'

// 创建直播服务专用的axios实例
const liveRequest = axios.create({
  baseURL: import.meta.env.DEV ? 'http://localhost:8098/api/v1' : '/api/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  }
})

// 请求拦截器 - 添加认证token
liveRequest.interceptors.request.use(
  (config) => {
    const authStore = useAuthStore()
    if (authStore.token) {
      config.headers = config.headers || {}
      config.headers['Authorization'] = `Bearer ${authStore.token}`
    }
    return config
  },
  (error) => {
    console.error('Live request error:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器 - 统一错误处理
liveRequest.interceptors.response.use(
  (response: AxiosResponse) => {
    try {
      // 使用统一的API响应处理工具
      return handleApiResponse(response)
    } catch (error: any) {
      if (error.code === 401) {
        ElMessage.error('登录已过期，请重新登录')
        const authStore = useAuthStore()
        authStore.logout()
      }
      return Promise.reject(error)
    }
  },
  (error) => {
    console.error('Live response error:', error)
    
    if (error.response && error.response.status === 401) {
      ElMessage.error('登录已过期，请重新登录')
      const authStore = useAuthStore()
      authStore.logout()
      return Promise.reject(new Error('登录已过期'))
    }
    
    return Promise.reject(error)
  }
)

// 基础响应类型
export interface ApiResponse<T = any> {
  code: number
  message: string
  data: T
}

// 分页响应类型
export interface PaginationResponse<T> {
  code: number
  message: string
  data: {
    rooms?: T[]
    viewers?: T[]
    chats?: T[]
    pagination: {
      page: number
      page_size: number
      total: number
    }
  }
}

// 直播间数据类型 - 匹配后端模型
export interface LiveRoom {
  id: number
  room_id: string
  user_id: number
  title: string
  description: string
  cover_image: string
  category: string
  tags: string
  status: 'created' | 'live' | 'paused' | 'ended'
  stream_key: string
  stream_url: string
  play_url: string
  hls_play_url: string
  record_url: string
  viewer_count: number
  like_count: number
  share_count: number
  duration: number
  max_viewers: number
  is_recording: boolean
  is_public: boolean
  started_at?: string
  ended_at?: string
  created_at: string
  updated_at: string
  user?: {
    id: number
    username: string
    avatar?: string
  }
  // 前端展示用的计算属性
  host_name?: string
  host_avatar?: string
  host_id?: string
}

// 观众数据类型
export interface LiveViewer {
  id: number
  room_id: string
  user_id: number
  username: string
  avatar: string
  platform: string
  user_agent: string
  ip: string
  joined_at: string
  last_active_at: string
}

// 聊天消息类型
export interface LiveChat {
  id: number
  room_id: string
  user_id: number
  username: string
  avatar: string
  message: string
  message_type: 'text' | 'gift' | 'system'
  gift_id?: number
  gift_count?: number
  created_at: string
}

// 请求参数类型
export interface CreateLiveRoomParams {
  title: string
  description?: string
  category: string
  tags?: string
}

export interface UpdateLiveRoomParams {
  title: string
  description?: string
  category: string
  tags?: string
}

export interface JoinRoomParams {
  platform: string
}

export interface SendMessageParams {
  message: string
}

export interface SendGiftParams {
  gift_id: number
  gift_count: number
}

export interface LiveRoomListParams {
  page?: number
  page_size?: number
  category?: string
  status?: string
  keyword?: string
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

// 直播间API
export const liveAPI = {
  // 获取直播间列表
  getLiveRooms: (params: LiveRoomListParams = {}) => {
    return liveRequest.get<PaginationResponse<LiveRoom>>('/live/rooms', { params })
  },

  // 获取直播间详情
  getLiveRoomDetail: (roomId: string) => {
    return liveRequest.get<ApiResponse<LiveRoom>>(`/live/rooms/${roomId}`)
  },

  // 搜索直播间
  searchLiveRooms: (keyword: string, params: Omit<LiveRoomListParams, 'keyword'> = {}) => {
    return liveRequest.get<PaginationResponse<LiveRoom>>('/live/rooms/search', { 
      params: { ...params, keyword }
    })
  },

  // 创建直播间
  createLiveRoom: (data: CreateLiveRoomParams) => {
    return liveRequest.post<ApiResponse<LiveRoom>>('/live/rooms', data)
  },

  // 更新直播间
  updateLiveRoom: (roomId: string, data: UpdateLiveRoomParams) => {
    return liveRequest.put<ApiResponse<LiveRoom>>(`/live/rooms/${roomId}`, data)
  },

  // 删除直播间
  deleteLiveRoom: (roomId: string) => {
    return liveRequest.delete<ApiResponse<any>>(`/live/rooms/${roomId}`)
  },

  // 开始直播
  startLive: (roomId: string) => {
    return liveRequest.post<ApiResponse<LiveRoom>>(`/live/rooms/${roomId}/start`)
  },

  // 结束直播
  stopLive: (roomId: string) => {
    return liveRequest.post<ApiResponse<LiveRoom>>(`/live/rooms/${roomId}/stop`)
  },

  // 暂停直播
  pauseLive: (roomId: string) => {
    return liveRequest.post<ApiResponse<LiveRoom>>(`/live/rooms/${roomId}/pause`)
  },

  // 获取我的直播间
  getMyRooms: (params: { page?: number; page_size?: number } = {}) => {
    return liveRequest.get<PaginationResponse<LiveRoom>>('/live/rooms/my', { params })
  },

  // 点赞直播间
  likeRoom: (roomId: string) => {
    return liveRequest.post<ApiResponse<any>>(`/live/rooms/${roomId}/like`)
  },

  // 分享直播间
  shareRoom: (roomId: string) => {
    return liveRequest.post<ApiResponse<any>>(`/live/rooms/${roomId}/share`)
  },

  // 获取直播间统计
  getRoomStats: (roomId: string) => {
    return liveRequest.get<ApiResponse<any>>(`/live/rooms/${roomId}/stats`)
  },

  // 获取分类列表 (模拟接口，后端暂未实现)
  getCategories: () => {
    return Promise.resolve({
      data: {
        code: 200,
        message: 'success',
        data: [
          { label: '数学', value: '数学', count: 12 },
          { label: '英语', value: '英语', count: 8 },
          { label: '物理', value: '物理', count: 6 },
          { label: '化学', value: '化学', count: 4 },
          { label: '语文', value: '语文', count: 10 },
          { label: '编程', value: '编程', count: 15 },
          { label: '其他', value: '其他', count: 5 }
        ]
      }
    })
  }
}

// 观众API
export const viewerAPI = {
  // 加入直播间
  joinRoom: (roomId: string, data: JoinRoomParams) => {
    return liveRequest.post<ApiResponse<LiveViewer>>(`/live/rooms/${roomId}/viewers/join`, data)
  },

  // 离开直播间
  leaveRoom: (roomId: string) => {
    return liveRequest.post<ApiResponse<any>>(`/live/rooms/${roomId}/viewers/leave`)
  },

  // 心跳保活
  heartbeat: (roomId: string) => {
    return liveRequest.post<ApiResponse<any>>(`/live/rooms/${roomId}/viewers/heartbeat`)
  },

  // 获取观众列表
  getRoomViewers: (roomId: string, params: { page?: number; page_size?: number } = {}) => {
    return liveRequest.get<PaginationResponse<LiveViewer>>(`/live/rooms/${roomId}/viewers`, { params })
  },

  // 获取观看人数
  getViewerCount: (roomId: string) => {
    return liveRequest.get<ApiResponse<{ count: number; room_id: string }>>(`/live/rooms/${roomId}/viewers/count`)
  }
}

// 聊天API
export const chatAPI = {
  // 发送消息
  sendMessage: (roomId: string, data: SendMessageParams) => {
    return liveRequest.post<ApiResponse<LiveChat>>(`/live/rooms/${roomId}/chats/message`, data)
  },

  // 发送礼物
  sendGift: (roomId: string, data: SendGiftParams) => {
    return liveRequest.post<ApiResponse<LiveChat>>(`/live/rooms/${roomId}/chats/gift`, data)
  },

  // 删除消息
  deleteMessage: (roomId: string, messageId: string) => {
    return liveRequest.delete<ApiResponse<any>>(`/live/rooms/${roomId}/chats/${messageId}`)
  },

  // 获取聊天记录
  getRoomChats: (roomId: string, params: { page?: number; page_size?: number } = {}) => {
    return liveRequest.get<PaginationResponse<LiveChat>>(`/live/rooms/${roomId}/chats`, { params })
  },

  // 获取最近消息
  getRecentChats: (roomId: string, limit = 20) => {
    return liveRequest.get<ApiResponse<LiveChat[]>>(`/live/rooms/${roomId}/chats/recent`, {
      params: { limit }
    })
  },

  // 发送系统消息
  sendSystemMessage: (roomId: string, message: string) => {
    return liveRequest.post<ApiResponse<LiveChat>>(`/live/rooms/${roomId}/chats/system/message`, {
      message
    })
  }
}

// 兼容性方法 - 保持向后兼容
export const fetchLiveRoomDetail = liveAPI.getLiveRoomDetail
export const fetchCategories = liveAPI.getCategories
export const joinRoom = viewerAPI.joinRoom
export const leaveRoom = viewerAPI.leaveRoom
export const startLiveStream = liveAPI.startLive
export const pauseLiveStream = liveAPI.pauseLive
export const stopLiveStream = liveAPI.stopLive
export const resumeLiveStream = liveAPI.startLive // 恢复直播使用开始接口

// 导出推流API
export { publishAPI } from './publish'
export type * from './publish'