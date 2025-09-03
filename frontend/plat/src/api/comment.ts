import request from '@/utils/request'

// 定义评论类型
export interface Comment {
  id: number
  object_type?: string        // 新增：对象类型
  object_id?: number          // 新增：对象ID
  course_id: number
  user_id: number
  parent_id: number
  depth?: number              // 新增：评论深度
  content: string
  rating: number
  created_at: string
  updated_at: string
  deleted_at?: string
  user_name?: string
  user_avatar?: string
  replies?: Comment[]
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
    rating?: number
    stat?: {
      id: number
      object_type?: string    // 新增：对象类型
      object_id?: number      // 新增：对象ID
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

// 新增：通用对象评论查询参数
export interface UniversalCommentQuery extends CommentQuery {
  object_type: string
  object_id: number
}

// 新增：通用对象评论创建请求
export interface CreateUniversalCommentRequest {
  object_type: string
  object_id: number
  course_id?: number          // 可选，向后兼容
  parent_id?: number          // 可选，父评论ID
  content: string
  rating: number
}

// 向后兼容：课程评论创建请求
export interface CreateCommentRequest {
  course_id: number
  content: string
  rating: number
}

export interface CreateReplyRequest {
  course_id: number
  parent_id: number
  content: string
}

export interface CreateCommentResponse {
  code: number
  message: string
  data: Comment
}

// 新增：通用对象评分统计响应
export interface UniversalRatingResponse {
  code: number
  message: string
  data: {
    id: number
    object_type: string
    object_id: number
    course_id?: number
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

// 评论API
export const commentAPI = {
  // 原有API（向后兼容）
  
  // 获取课程评论
  getCourseComments: (courseId: number, query: CommentQuery): Promise<CommentResponse> => {
    return request.get(`/api/v1/comments/course/${courseId}`, {
      params: query
    })
  },

  // 获取带回复的课程评论
  getCourseCommentsWithReplies: (courseId: number, query: CommentQuery): Promise<CommentResponse> => {
    return request.get(`/api/v1/comments/course-with-replies/${courseId}`, {
      params: query
    })
  },

  // 创建评论（向后兼容）
  createComment: (data: CreateCommentRequest): Promise<CreateCommentResponse> => {
    return request.post('/api/v1/comments', data)
  },

  // 创建回复
  createReply: (data: CreateReplyRequest): Promise<CreateCommentResponse> => {
    return request.post('/api/v1/comments/replies', data)
  },

  // 获取用户评论
  getUserComments: (query: CommentQuery): Promise<CommentResponse> => {
    return request.get('/api/v1/comments/user', {
      params: query
    })
  },

  // 获取单个评论详情
  getCommentById: (id: number): Promise<{
    code: number
    message: string
    data: Comment
  }> => {
    return request.get(`/api/v1/comments/${id}`)
  },

  // 获取评论的回复列表
  getCommentReplies: (id: number, query: CommentQuery): Promise<CommentResponse> => {
    return request.get(`/api/v1/comments/${id}/replies`, {
      params: query
    })
  },

  // 更新评论
  updateComment: (id: number, data: { content: string; rating?: number }): Promise<CommentResponse> => {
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

  // 获取课程评分统计（向后兼容）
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
  },

  // 新增：通用对象评论API

  // 创建通用对象评论
  createUniversalComment: (data: CreateUniversalCommentRequest): Promise<CreateCommentResponse> => {
    return request.post('/api/v1/comments', data)
  },

  // 获取通用对象评论列表
  getUniversalComments: (query: UniversalCommentQuery): Promise<CommentResponse> => {
    return request.get('/api/v1/comments/object', {
      params: query
    })
  },

  // 获取通用对象评论列表（带一级回复）
  getUniversalCommentsWithReplies: (query: UniversalCommentQuery): Promise<CommentResponse> => {
    return request.get('/api/v1/comments/object-with-replies', {
      params: query
    })
  },

  // 获取通用对象评论列表（带所有层级回复）
  getUniversalCommentsWithAllReplies: (query: UniversalCommentQuery): Promise<CommentResponse> => {
    return request.get('/api/v1/comments/object-with-all-replies', {
      params: query
    })
  },

  // 获取通用对象评分统计
  getUniversalRating: (objectType: string, objectId: number): Promise<UniversalRatingResponse> => {
    return request.get('/api/v1/comments/object-rating', {
      params: {
        object_type: objectType,
        object_id: objectId
      }
    })
  },

  // 便捷方法：根据对象类型获取评论

  // 获取新闻评论
  getNewsComments: (newsId: number, query: CommentQuery): Promise<CommentResponse> => {
    return commentAPI.getUniversalComments({
      ...query,
      object_type: 'news',
      object_id: newsId
    })
  },

  // 获取文章评论
  getArticleComments: (articleId: number, query: CommentQuery): Promise<CommentResponse> => {
    return commentAPI.getUniversalComments({
      ...query,
      object_type: 'article',
      object_id: articleId
    })
  },

  // 获取产品评论
  getProductComments: (productId: number, query: CommentQuery): Promise<CommentResponse> => {
    return commentAPI.getUniversalComments({
      ...query,
      object_type: 'product',
      object_id: productId
    })
  },

  // 创建新闻评论
  createNewsComment: (newsId: number, data: { content: string; rating: number }): Promise<CreateCommentResponse> => {
    return commentAPI.createUniversalComment({
      object_type: 'news',
      object_id: newsId,
      content: data.content,
      rating: data.rating
    })
  },

  // 创建文章评论
  createArticleComment: (articleId: number, data: { content: string; rating: number }): Promise<CreateCommentResponse> => {
    return commentAPI.createUniversalComment({
      object_type: 'article',
      object_id: articleId,
      content: data.content,
      rating: data.rating
    })
  },

  // 创建产品评论
  createProductComment: (productId: number, data: { content: string; rating: number }): Promise<CreateCommentResponse> => {
    return commentAPI.createUniversalComment({
      object_type: 'product',
      object_id: productId,
      content: data.content,
      rating: data.rating
    })
  },

  // 教师评论相关API

  // 获取教师评论列表
  getTeacherComments: (teacherId: number, query: CommentQuery): Promise<CommentResponse> => {
    return commentAPI.getUniversalComments({
      ...query,
      object_type: 'teacher',
      object_id: teacherId
    })
  },

  // 获取教师评论列表（带回复）
  getTeacherCommentsWithReplies: (teacherId: number, query: CommentQuery): Promise<CommentResponse> => {
    return commentAPI.getUniversalCommentsWithReplies({
      ...query,
      object_type: 'teacher',
      object_id: teacherId
    })
  },

  // 获取教师评论列表（带所有层级回复）
  getTeacherCommentsWithAllReplies: (teacherId: number, query: CommentQuery): Promise<CommentResponse> => {
    return commentAPI.getUniversalCommentsWithAllReplies({
      ...query,
      object_type: 'teacher',
      object_id: teacherId
    })
  },

  // 创建教师评论
  createTeacherComment: (teacherId: number, data: { content: string; rating: number }): Promise<CreateCommentResponse> => {
    return commentAPI.createUniversalComment({
      object_type: 'teacher',
      object_id: teacherId,
      content: data.content,
      rating: data.rating
    })
  },

  // 获取教师评分统计
  getTeacherRating: (teacherId: number): Promise<UniversalRatingResponse> => {
    return commentAPI.getUniversalRating('teacher', teacherId)
  }
}