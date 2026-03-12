import request from '../utils/request'

// 课程信息接口
export interface Course {
  // 基础字段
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
  
  // 时间相关
  duration: number
  start_date: string
  end_date: string
  
  // 统计信息
  student_count?: number
  rating?: number
  level: string
  
  // 详细内容
  detail?: string
  target_students?: string
  requirements?: string
  learning_objectives?: string
  certificate?: string
  
  // 课程特色（可能是数组或字符串）
  course_highlights?: string[] | string
  teaching_methods?: string[] | string
  support_services?: string[] | string
  career_prospects?: string[] | string
  
  // Go语言风格字段
  CreatedAt: string
  DeletedAt: string | null
  ID: number
  UpdatedAt: string
  deleted_at: string | null
  
  // 字符串版本字段
  CourseHighlightsStr?: string
  TeachingMethodsStr?: string
  SupportServicesStr?: string
  CareerProspectsStr?: string
}

// 章节信息接口
export interface Chapter {
  // 基础字段
  id: number
  course_id: number
  title: string
  description: string
  sort_order: number
  level?: string
  created_at: string
  updated_at: string
  
  // Go语言风格字段
  ID?: number
  CreatedAt?: string
  UpdatedAt?: string
  DeletedAt?: string | null
  deleted_at?: string | null
  
  // 关联字段
  lessons?: Lesson[]
}

// 课时信息接口
export interface Lesson {
  // 基础字段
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
  
  // Go语言风格字段
  ID?: number
  CreatedAt?: string
  UpdatedAt?: string
  DeletedAt?: string | null
  deleted_at?: string | null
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
