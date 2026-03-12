import request from '../utils/request'

// 点赞请求参数接口
export interface LikeRequest {
  target_id: number
  target_type: string
}

// 点赞响应接口
export interface LikeResponse {
  code: number
  message: string
  data: {
    success: boolean
  }
}

// 检查点赞状态响应接口
export interface CheckLikeResponse {
  code: number
  message: string
  data: {
    is_liked: boolean
  }
}

// 获取点赞数量响应接口
export interface LikeCountResponse {
  code: number
  message: string
  data: {
    count: number
  }
}

export const likeApi = {
  // 点赞
  like: (data: LikeRequest) => {
    return request.post<LikeResponse>('/api/v1/likes', data)
  },
  
  // 取消点赞
  unlike: (targetId: number, targetType: string) => {
    return request.delete<LikeResponse>('/api/v1/likes', {
      data: {
        target_id: targetId,
        target_type: targetType
      }
    })
  },
  
  // 检查点赞状态
  checkLike: (targetId: number, targetType: string) => {
    return request.get<CheckLikeResponse>('/api/v1/likes/check', {
      params: {
        target_id: targetId,
        target_type: targetType
      }
    })
  }
}