import request from '../utils/request'

// 点赞目标类型枚举
export const LikeTargetType = {
  COURSE: 'course',
  TEACHER: 'teacher',
  TASK: 'task'
} as const

export type LikeTargetType = typeof LikeTargetType[keyof typeof LikeTargetType]

// 用户点赞项接口
export interface UserLikeItem {
  id: number
  user_id: number
  target_id: number
  target_type: LikeTargetType
  created_at: string
  target_info?: {
    title: string
    description?: string
    image_url?: string
  }
}

// 获取用户点赞列表
export const getUserLikes = async (page: number, pageSize: number, targetType?: LikeTargetType) => {
  return request.get('/user/likes', {
    params: {
      page,
      pageSize,
      targetType
    }
  })
}

// 点赞
export const like = async (targetId: number, targetType: LikeTargetType) => {
  return request.post('/likes', {
    target_id: targetId,
    target_type: targetType
  })
}

// 取消点赞
export const unlike = async (targetId: number, targetType: LikeTargetType) => {
  return request.delete('/likes', {
    params: {
      target_id: targetId,
      target_type: targetType
    }
  })
}

// 导出API对象
export const likeAPI = {
  getUserLikes,
  like,
  unlike
}