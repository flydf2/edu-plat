import request from '@/utils/request'

// 定义评论类型
export interface Comment {
  id: number
  course_id: number
  user_id: number
  content: string
  rating: number
  created_at: string
  updated_at: string
  deleted_at?: string
  user_name?: string
  user_avatar?: string
}

export interface CommentQuery {
  page: number
  pageSize: number
  rating?: number
}

export interface CommentResponse {
  code: number
  message: string
  data: {
    list: Comment[]
    total: number
    rating: number
    stat :{
      id: number
      course_id: number
      average: number
      count: number
      five_star: number
      four_star: number
      three_star: number
      two_star: number
      one_star: number
      updated_at: string
    }
  }
}

export interface CreateCommentRequest {
  course_id: number
  content: string
  rating: number
}

export interface CreateCommentResponse {
  code: number
  message: string
  data: Comment
}

// 评论API
export const commentAPI = {
  // 获取课程评论
  getCourseComments: (courseId: number, query: CommentQuery): Promise<CommentResponse> => {
    return request.get(`/api/v1/comments/course/${courseId}`, {
      params: query
    })
  },

  // 创建评论
  createComment: (data: CreateCommentRequest): Promise<CreateCommentResponse> => {
    return request.post('/api/v1/comments', data)
  },

  // 获取用户评论
  getUserComments: (query: CommentQuery): Promise<CommentResponse> => {
    return request.get('/api/v1/comments/user', {
      params: query
    })
  },

  // 更新评论
  updateComment: (id: number, data: { content: string; rating: number }): Promise<CommentResponse> => {
    return request.put(`/api/v1/comments/${id}`, data)
  },

  // 删除评论
  deleteComment: (id: number): Promise<{
    code: number
    message: string
    data: { message: string }
  }> => {
    return request.delete(`/api/v1/comments/${id}`)
  },

  // 获取课程评分
  getCourseRating: (courseId: number): Promise<{
    code: number
    message: string
    data: {
      id: number
      course_id: number
      average: number
      count: number
      five_star: number
      four_star: number
      three_star: number
      two_star: number
      one_star: number
      updated_at: string
    }
  }> => {
    return request.get(`/api/v1/comments/rating/${courseId}`)
  }
}