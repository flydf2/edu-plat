import request from '../utils/request'

// 收藏请求参数接口
export interface CreateCollectRequest {
  content_id: number
  content_type: string
}

// 收藏响应接口
export interface CreateCollectResponse {
  id: number
  user_id: number
  content_id: number
  content_type: string
  created_at: string
}

// 取消收藏响应接口
export interface DeleteCollectResponse {
  success: boolean
  message: string
}

// 检查收藏状态响应接口
export interface CheckCollectStatusResponse {
  is_collected: boolean
  count: number
}

// 获取收藏列表响应接口
export interface GetCollectsResponse {
  list: {
    id: number
    user_id: number
    content_id: number
    content_type: string
    created_at: string
    content?: any
  }[]
  total: number
}

// 获取收藏数量响应接口
export interface GetCollectCountResponse {
  count: number
}

export const collectApi = {
  // 创建收藏
  createCollect: (data: CreateCollectRequest) => {
    return request.post<CreateCollectResponse>('/api/v1/collects', data)
  },
  
  // 取消收藏
  deleteCollect: (contentId: number, contentType: string) => {
    return request.delete<DeleteCollectResponse>(`/api/v1/collects/${contentType}/${contentId}`)
  },
  
  // 检查收藏状态
  checkCollectStatus: (contentId: number, contentType: string) => {
    return request.get<CheckCollectStatusResponse>(`/api/v1/collects/status/${contentType}/${contentId}`)
  },
  
  // 获取收藏数量
  getCollectCount: (contentId: number, contentType: string) => {
    return request.get<CheckCollectStatusResponse>(`/api/v1/collects/count/${contentType}/${contentId}`)
  },
  
  // 获取收藏列表
  getCollects: async (contentType?: string, page: number = 1, pageSize: number = 20) => {
    try {
      return await request.get<GetCollectsResponse>('/api/v1/collects', {
        params: {
          content_type: contentType,
          page,
          page_size: pageSize
        }
      })
    } catch (error) {
      console.error('获取收藏列表失败:', error)
      // 返回默认数据结构，确保页面不会崩溃
      return {
        list: [],
        total: 0
      }
    }
  }
}
