import request from '../utils/request'

// 课程信息接口
export interface Course {
  id: number
  title: string
  description: string
  price: number
  original_price: number
  teacher_id: number
  cover_image: string
  status: string
  category_id: number
  tags: string[]
  created_at: string
  updated_at: string
  student_count?: number
  rating?: number
  detail?: string
  level: string
  duration: number
  start_date: string
  end_date: string
}

// 创建课程参数接口
export interface CreateCourseParams {
  title: string
  description: string
  price: number
  level: string
  status: string
  detail?: string
  original_price: number
  cover_image: string
  category_id: number
  tags?: string[]
  duration: number
  start_date: string
  end_date: string
}

// 更新课程参数接口
export interface UpdateCourseParams extends Partial<CreateCourseParams> {
  id: number
}

// 章节信息接口
export interface Chapter {
  id: number
  course_id: number
  title: string
  description: string
  sort_order: number
  level: string
  created_at: string
  updated_at: string
  lessons?: Lesson[]
}

// 课时信息接口
export interface Lesson {
  id: number
  chapter_id: number
  title: string
  description?: string
  duration: number
  video_url?: string
  document_url?: string
  content?: string
  type: 'video' | 'document' | 'quiz' | 'markdown'
  is_free: boolean
  sort_order: number
  created_at: string
  updated_at: string
}

// 创建章节参数接口
export interface CreateChapterParams {
  course_id: number
  title: string
  description: string
  sort_order: number
}

// 创建课时参数接口
export interface CreateLessonParams {
  chapter_id: number
  title: string
  description?: string
  duration: number
  video_url?: string
  document_url?: string
  content?: string
  type: 'video' | 'document' | 'quiz' | 'markdown'
  is_free: boolean
  sort_order: number
}

// 课程搜索参数接口
export interface SearchCourseParams {
  keyword?: string
  category_id?: number
  teacher_id?: number
  min_price?: number
  max_price?: number
  status?: string
  page: number
  pageSize: number
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

export const courseAPI = {
  // 创建课程
  createCourse: (data: CreateCourseParams) => {
    return request.post<Course>('/api/v1/courses', data)
  },

  // 获取课程列表
  getCourses: (params?: SearchCourseParams) => {
    return request.get<{ list: Course[], total: number }>('/api/v1/courses', { params })
  },

  // 获取课程列表（兼容 plat 项目）
  getCourseList: (params?: SearchCourseParams) => {
    return request.get<{ list: Course[], total: number }>('/api/v1/courses', { params })
  },

  // 获取教师收入
  getTeacherRevenue: (teacherId: number) => {
    return request.get<{ total_revenue: number }>(`/api/v1/teacher/${teacherId}/revenue`)
  },

  // 获取课程详情
  getCourseDetail: (id: string) => {
    return request.get<Course>(`/api/v1/courses/${id}`)
  },

  // 更新课程
  updateCourse: (id: string, data: UpdateCourseParams) => {
    return request.put<Course>(`/api/v1/courses/${id}`, data)
  },

  // 删除课程
  deleteCourse: (id: string) => {
    return request.delete(`/api/v1/courses/${id}`)
  },

  // 发布课程
  publishCourse: (id: string) => {
    return request.post(`/api/v1/courses/${id}/status`, {
      status: 'published'
    })
  },

  // 下架课程
  unpublishCourse: (id: string) => {
    return request.post(`/api/v1/courses/${id}/status`, {
      status: 'unpublished'
    })
  },

  // 获取课程分类
  getCourseCategories: () => {
    return request.get<{ list: { id: number, name: string }[], total: number }>('/api/v1/courses/categories', {
      params: {
        page: 1,
        pageSize: 1000
      }
    })
  },

  // 获取课程章节
  getCourseChapters: (courseId: string) => {
    return request.get<Chapter[]>(`/api/v1/courses/${courseId}/chapters`)
  },

  // 创建课程章节
  createChapter: (data: CreateChapterParams) => {
    return request.post<Chapter>(`/api/v1/courses/${data.course_id}/chapter`, data)
  },

  // 创建课时
  createLesson: (data: CreateLessonParams) => {
    return request.post<Lesson>(`/api/v1/courses/chapter/${data.chapter_id}/lessons`, data)
  },

  // 更新章节
  updateChapter: (id: number, data: Partial<CreateChapterParams>) => {
    const courseId = data.course_id
    return request.put<Chapter>(`/api/v1/courses/${courseId}/chapter/${id}`, data)
  },

  // 更新课时
  updateLesson: (id: number, data: Partial<CreateLessonParams>) => {
    const chapterId = data.chapter_id
    return request.put<Lesson>(`/api/v1/courses/chapter/${chapterId}/lessons/${id}`, data)
  },

  // 获取课程学生列表
  getCourseStudents: (courseId: string) => {
    return request.get<{ list: any[] }>(`/api/v1/courses/${courseId}/students`)
  },

  // 获取课程评价
  getCourseReviews: (courseId: string) => {
    return request.get<any[]>(`/api/v1/courses/${courseId}/reviews`)
  },

  // 获取课程学习进度分析数据
  getCourseProgressAnalytics: (courseId: string) => {
    return request.get(`/api/v1/courses/${courseId}/analytics/progress`)
  },

  // 获取课程收入分析数据
  getCourseEarningsAnalytics: (courseId: string, period: 'monthly' | 'weekly' | 'daily' = 'monthly') => {
    return request.get(`/api/v1/courses/${courseId}/analytics/earnings`, {
      params: { period }
    })
  }
}