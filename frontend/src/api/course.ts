import request from '@/utils/request'

// 课程信息接口
export interface Course {
  id: number
  title: string
  description: string
  price: number
  original_price?: number
  teacher_id: number
  cover_image: string
  status: string
  category_id: number
  tags: string[]
  created_at: string
  updated_at: string
  student_count?: number
  rating?: number
}

// 创建课程参数接口
export interface CreateCourseParams {
  title: string
  description: string
  price: number
  original_price?: number
  teacher_id: number
  cover_image: string
  category_id: number
  tags?: string[]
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
  sort_order: number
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
  sort_order: number
  created_at: string
  updated_at: string
}

// 创建章节参数接口
export interface CreateChapterParams {
  course_id: number
  title: string
  sort_order: number
}

// 更新章节参数接口
export interface UpdateChapterParams extends Partial<CreateChapterParams> {
  id: number
}

// 创建课时参数接口
export interface CreateLessonParams {
  chapter_id: number
  title: string
  description?: string
  duration: number
  video_url?: string
  sort_order: number
}

// 更新课时参数接口
export interface UpdateLessonParams extends Partial<CreateLessonParams> {
  id: number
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
  page_size: number
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

export const courseAPI = {
  // 创建课程
  createCourse: (data: CreateCourseParams) => {
    return request<{ data: Course }>({
      url: '/api/v1/courses',
      method: 'post',
      data
    })
  },

  // 获取课程列表
  getCourseList: (params: SearchCourseParams) => {
    return request<{ data: { list: Course[], total: number } }>({
      url: '/api/v1/courses',
      method: 'get',
      params
    })
  },

  // 获取课程详情
  getCourseDetail: (id: number) => {
    return request<{ data: Course }>({
      url: `/api/v1/courses/${id}`,
      method: 'get'
    })
  },

  // 更新课程
  updateCourse: (data: UpdateCourseParams) => {
    return request<{ data: Course }>({
      url: `/api/v1/courses/${data.id}`,
      method: 'put',
      data
    })
  },

  // 删除课程
  deleteCourse: (id: number) => {
    return request({
      url: `/api/v1/courses/${id}`,
      method: 'delete'
    })
  },

  // 发布课程
  publishCourse: (id: number) => {
    return request({
      url: `/api/v1/courses/${id}/publish`,
      method: 'post'
    })
  },

  // 下架课程
  unpublishCourse: (id: number) => {
    return request({
      url: `/api/v1/courses/${id}/unpublish`,
      method: 'post'
    })
  },

  // 搜索课程
  searchCourses: (params: SearchCourseParams) => {
    return request<{ data: { list: Course[], total: number } }>({
      url: '/api/v1/courses/search',
      method: 'get',
      params
    })
  },

  // 获取推荐课程
  getRecommendedCourses: (params: { page: number, page_size: number }) => {
    return request<{ data: { list: Course[], total: number } }>({
      url: '/api/v1/courses/recommend',
      method: 'get',
      params
    })
  },

  // 获取课程分类
  getCourseCategories: () => {
    return request<{ data: { id: number, name: string, parent_id?: number }[] }>({
      url: '/api/v1/courses/categories',
      method: 'get'
    })
  },

  // 获取热门课程
  getHotCourses: (params: { limit: number }) => {
    return request<{ data: Course[] }>({
      url: '/api/v1/courses/hot',
      method: 'get',
      params
    })
  },

  // 获取课程章节
  getCourseChapters: (courseId: number) => {
    return request<{ data: Chapter[] }>({
      url: `/api/v1/courses/${courseId}/schedules`,
      method: 'get'
    })
  },

  // 创建课程章节
  createChapter: (data: CreateChapterParams) => {
    return request<{ data: Chapter }>({
      url: `/api/v1/courses/${data.course_id}/schedules`,
      method: 'post',
      data
    })
  },

  // 更新课程章节
  updateChapter: (data: UpdateChapterParams) => {
    const courseId = data.course_id
    delete data.course_id
    return request<{ data: Chapter }>({
      url: `/api/v1/courses/${courseId}/schedules/${data.id}`,
      method: 'put',
      data
    })
  },

  // 删除课程章节
  deleteChapter: (courseId: number, chapterId: number) => {
    return request(
      {
        url: `/api/v1/courses/${courseId}/schedules/${chapterId}`,
        method: 'delete'
      }
    )
  },

  // 创建课时
  createLesson: (data: CreateLessonParams) => {
    return request<{ data: Lesson }>({
      url: `/api/v1/courses/schedules/${data.chapter_id}/lessons`,
      method: 'post',
      data
    })
  },

  // 更新课时
  updateLesson: (data: UpdateLessonParams) => {
    const chapterId = data.chapter_id
    delete data.chapter_id
    return request<{ data: Lesson }>({
      url: `/api/v1/courses/schedules/${chapterId}/lessons/${data.id}`,
      method: 'put',
      data
    })
  },

  // 删除课时
  deleteLesson: (chapterId: number, lessonId: number) => {
    return request(
      {
        url: `/api/v1/courses/schedules/${chapterId}/lessons/${lessonId}`,
        method: 'delete'
      }
    )
  }
}