import request from '../utils/request'

// 课程信息接口
export interface Course {
  CreatedAt: string
  DeletedAt: string
  ID: number
  UpdatedAt: string
  deleted_at: string
  duration: number
  end_date: string
  level: string
  start_date: string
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

export const courseApi = {
  // 获取课程列表
  getCourseList: async (params: SearchCourseParams) => {
    try {
      return await request.get<{ list: Course[]; total: number }>('/api/v1/courses', { params })
    } catch (error) {
      console.error('获取课程列表失败:', error)
      // 返回默认数据结构，确保页面不会崩溃
      return {
        list: [],
        total: 0
      }
    }
  },
  
  // 获取课程详情
  getCourseDetail: async (id: number) => {
    try {
      return await request.get<Course>(`/api/v1/courses/${id}`)
    } catch (error) {
      console.error(`获取课程详情失败 (ID: ${id}):`, error)
      // 返回默认数据结构，确保页面不会崩溃
      return {
        id: id,
        title: '未知课程',
        description: '',
        price: 0,
        original_price: 0,
        teacher_id: 0,
        cover_image: '',
        status: 'published',
        category_id: 0,
        tags: [],
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        student_count: 0,
        rating: 0,
        duration: 0,
        level: '初级',
        start_date: new Date().toISOString(),
        end_date: new Date().toISOString(),
        CreatedAt: new Date().toISOString(),
        DeletedAt: '',
        ID: id,
        UpdatedAt: new Date().toISOString(),
        deleted_at: ''
      }
    }
  },
  
  // 获取推荐课程
  getRecommendedCourses: async (params: { page: number; pageSize: number }) => {
    try {
      return await request.get<{ list: Course[]; total: number }>('/api/v1/courses/recommend', { params })
    } catch (error) {
      console.error('获取推荐课程失败:', error)
      // 返回默认数据结构，确保页面不会崩溃
      return {
        list: [],
        total: 0
      }
    }
  },
  
  // 获取课程分类
  getCourseCategories: async () => {
    try {
      return await request.get<{ list: { id: number; name: string }[]; total: number }>('/api/v1/courses/categories', {
        params: {
          page: 1,
          pageSize: 1000
        }
      })
    } catch (error) {
      console.error('获取课程分类失败:', error)
      // 返回默认数据结构，确保页面不会崩溃
      return {
        list: [],
        total: 0
      }
    }
  },
  
  // 获取热门课程
  getHotCourses: (params: { limit: number }) => {
    return request.get<Course[]>('/api/v1/courses/hot', { params })
  },
  
  // 获取课程章节
  getCourseChapters: (courseId: number) => {
    return request.get<Chapter[]>(`/api/v1/courses/${courseId}/chapters`)
  },
  
  // 获取课程学生列表
  getCourseStudents: (courseId: number) => {
    return request.get<{ list: any[] }>(`/api/v1/courses/${courseId}/students`)
  },
  
  // 获取课程评价
  getCourseReviews: (courseId: number) => {
    return request.get<any[]>(`/api/v1/courses/${courseId}/reviews`)
  }
}
