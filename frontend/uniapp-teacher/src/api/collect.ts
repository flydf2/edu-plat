import request from '../utils/request'

// 收藏项接口
export interface CollectItem {
  id: number
  user_id: number
  content_type: 'course' | 'article' | 'video'
  content_id: number
  created_at: string
  updated_at: string
  // 关联的目标信息
  target?: {
    id: number
    title?: string
    name?: string
    description?: string
    price?: number
    cover_image?: string
    avatar?: string
    [key: string]: any
  }
}

// 收藏列表响应
export interface CollectListResponse {
  list: CollectItem[]
  total: number
  page: number
  limit: number
}

// 收藏相关 API
export const collectAPI = {
  // 获取收藏列表
  getCollectList: (params?: {
    page?: number
    limit?: number
    content_type?: 'course' | 'article' | 'video'
  }) => {
    return request.get<CollectListResponse>('/api/v1/collects', { params })
  },

  // 添加收藏
  addCollect: (data: {
    content_type: 'course' | 'article' | 'video'
    content_id: number
  }) => {
    return request.post<CollectItem>('/api/v1/collects', data)
  },

  // 取消收藏
  deleteCollect: (contentId: number, contentType: string) => {
    return request.delete(`/api/v1/collects/${contentType}/${contentId}`)
  },

  // 检查是否已收藏
  checkCollect: (targetType: string, targetId: number) => {
    return request.get<{ is_collected: boolean }>(`/api/v1/collects/check/${targetType}/${targetId}`)
  }
}

export default collectAPI