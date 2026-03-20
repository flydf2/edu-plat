import axios from 'axios'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/store/modules/auth'

// 导入教师相关类型定义
import type { TeacherInfo, TeacherStats } from './user'

// 创建课程服务专用axios实例
const courseRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_COURSE_API || 'http://localhost:8082/api/v1',
  timeout: 8000,
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  }
})

// 请求拦截器
courseRequest.interceptors.request.use(
  (config) => {
    const authStore = useAuthStore()
    if (authStore.token) {
      config.headers = config.headers || {}
      config.headers['Authorization'] = `Bearer ${authStore.token}`
    }
    // 添加时间戳避免缓存
    if (config.method === 'get') {
      config.params = {
        ...config.params,
        _t: Date.now()
      }
    }
    return config
  },
  (error) => {
    console.error('Course request error:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器
courseRequest.interceptors.response.use(
  (response) => {
    const res = response.data
    if (res.code !== 200 && res.code !== 204) {
      ElMessage.error(res.message || '课程请求失败')
      return Promise.reject(new Error(res.message || '课程请求失败'))
    }
    return res
  },
  (error) => {
    console.error('Course response error:', error)
    let errorMessage = '课程网络错误'
    if (error.response) {
      errorMessage = error.response.data?.message || `课程请求失败 (${error.response.status})`
    } else if (error.code === 'ECONNABORTED') {
      errorMessage = '课程请求超时，请检查网络连接'
    } else if (error.message.includes('Network Error')) {
      errorMessage = '课程网络连接失败，请检查网络设置'
    }
    ElMessage.error(errorMessage)
    return Promise.reject(error)
  }
)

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

export interface Student {
  id: number
  name: string
  email: string
  enrolledAt: string
  progress: number
  lastActive: string
}

export interface Review {
  id: number
  student: {
    name: string
    avatar: string
  }
  rating: number
  content: string
  createdAt: string
}
// 创建课程参数接口
export interface CreateCourseParams {
  id?: number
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
  type: 'video' | 'document' | 'quiz'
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

// 更新章节参数接口
export interface UpdateChapterParams extends Partial<CreateChapterParams> {
  id: number
  course_id: number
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
  type: 'video' | 'document' | 'quiz'
  is_free: boolean
  sort_order: number
}

export interface CreateCourseParamsExt {
  chapter_id: number
  title: string
  description?: string
  duration: number
  video_url?: string
  sort_order: number

  detail: string
  price: number
  cover_image: string
  category_id: number
  status: string
  outline: {
      title: string
      sort_order: number
      lessons: {
        title: string
        sort_order: number
        duration: number
      }[]
    }
}


// 更新课时参数接口
export interface UpdateLessonParams extends Partial<CreateLessonParams> {
  id: number
}

// 教师收入接口
interface TeacherRevenue {
  total_revenue: number
  monthly_revenue: { [key: string]: number }
}

// 教师任务接口
interface TeacherTask {
  id: number
  title: string
  description: string
  type: 'assignment' | 'exam' | 'meeting' | 'other'
  due_date: string
  status: 'pending' | 'completed'
}

// 学生近期课程接口
interface UpcomingClass {
  id: number
  course_id: number
  course_name: string
  teacher_name: string
  start_time: string
  end_time: string
  date: string
}

// 学生课程进度接口
interface CourseProgress {
  course_id: number
  course_name: string
  teacher_name: string
  progress: number
}

// 课程搜索参数接口
export interface SearchCourseParams {
  keyword?: string
  category_id?: number
  teacher_id?: number
  min_price?: number
  max_price?: number
  status?: string
  level?: string
  page: number
  pageSize: number
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

export const courseAPI = {
  createCourseExt: (data: any) => {
    return courseRequest<Course>({
      url: '/api/v1/courses/ext',
      method: 'post',
      data
    })
  },
  // 创建课程
  createCourse: (data: CreateCourseParams) => {
    delete data.id
    return courseRequest<Course>({
      url: '/api/v1/courses',
      method: 'post',
      data
    })
  },

  // 获取课程列表
  getCourseList: (params: SearchCourseParams) => {
    return courseRequest<{ list: Course[], total: number }>({
      url: '/api/v1/courses',
      method: 'get',
      params
    })
  },

  // 获取课程详情
  getCourseDetail: (id: number) => {
    return courseRequest<Course>({
      url: `/api/v1/courses/${id}`,
      method: 'get'
    })
  },

  // 更新课程
  updateCourse: (data: UpdateCourseParams) => {
    return courseRequest<Course>({
      url: `/api/v1/courses/${data.id}`,
      method: 'put',
      data
    })
  },

  // 删除课程
  deleteCourse: (id: number) => {
    return courseRequest({
      url: `/api/v1/courses/${id}`,
      method: 'delete'
    })
  },

  // 发布课程
  publishCourse: (id: number) => {
    return courseRequest({
      url: `/api/v1/courses/${id}/status`,
      method: 'post',
      data: {
        status: 'published'
      }
    })
  },

  // 下架课程
  unpublishCourse: (id: number) => {
    return courseRequest({
      url: `/api/v1/courses/${id}/status`,
      method: 'post',
      data: {
        status: 'unpublished'
      }
    })
  },

  // 批量更新课程状态
  batchUpdateCourseStatus: (courseIds: number[], status: string) => {
    return courseRequest({
      url: '/api/v1/courses/status/batch',
      method: 'post',
      data: {
        course_ids: courseIds,
        status
      }
    })
  },


  // 获取推荐课程
  getRecommendedCourses: (params: { page: number, pageSize: number }) => {
    return courseRequest<{ list: Course[], total: number }>({
      url: '/api/v1/courses/recommend',
      method: 'get',
      params
    })
  },

  // 获取课程分类
  getCourseCategories: () => {
    return courseRequest<{ list: { id: number, name: string }[], total: number }>({
      url: '/api/v1/courses/categories',
      method: 'get',
      params: {
        page: 1,
        pageSize: 1000
      }
    })
  },

  // 获取热门课程
  getHotCourses: (params: { limit: number }) => {
    return courseRequest<Course[]>({
      url: '/api/v1/courses/hot',
      method: 'get',
      params
    })
  },

  // 获取课程章节
  getCourseChapters: (courseId: number) => {
    return courseRequest<Chapter[]>({
      url: `/api/v1/courses/${courseId}/chapters`,
      method: 'get'
    })
  },

  // 创建课程章节
  createChapter: (data: CreateChapterParams) => {
    return courseRequest<Chapter>({
      url: `/api/v1/courses/${data.course_id}/chapter`,
      method: 'post',
      data
    })
  },

  // 更新课程章节
  updateChapter: (data: UpdateChapterParams) => {
    const courseId = data.course_id
    return courseRequest<Chapter>({
      url: `/api/v1/courses/${courseId}/chapter/${data.id}`,
      method: 'put',
      data
    })
  },

  // 删除课程章节
  deleteChapter: (courseId: number, chapterId: number) => {
    return courseRequest(
      {
        url: `/api/v1/courses/${courseId}/chapter/${chapterId}`,
        method: 'delete'
      }
    )
  },

  // 创建课时
  createLesson: (data: CreateLessonParams) => {
    return courseRequest<Lesson>({
      url: `/api/v1/courses/chapter/${data.chapter_id}/lessons`,
      method: 'post',
      data
    })
  },

  // 更新课时
  updateLesson: (data: UpdateLessonParams) => {
    const chapterId = data.chapter_id
    return courseRequest<Lesson>({
      url: `/api/v1/courses/chapter/${chapterId}/lessons/${data.id}`,
      method: 'put',
      data
    })
  },

  // 获取教师收入
  getTeacherRevenue: (teacherId: number) => {
    return courseRequest<TeacherRevenue>({
      url: `/api/v1/courses/teachers/${teacherId}/revenue`,
      method: 'get'
    })
  },

  // 获取学生近期课程
  getUpcomingClasses: (studentId: number) => {
    return courseRequest<UpcomingClass[]>({
      url: `/api/v1/courses/students/${studentId}/upcoming-classes`,
      method: 'get'
    })
  },

  // 获取学生课程进度
  getCourseProgress: (studentId: number) => {
    return courseRequest<CourseProgress[]>({
      url: `/api/v1/courses/students/${studentId}/course-progress`,
      method: 'get'
    })
  },

  // 删除课时
  deleteLesson: (chapterId: number, lessonId: number) => {
    return courseRequest(
      {
        url: `/api/v1/courses/chapter/${chapterId}/lessons/${lessonId}`,
        method: 'delete'
      }
    )
  },

  // getCourseStudents  
  getCourseStudents: (courseId: number) => {
    return courseRequest<{list: Student[]}>({
      url: `/api/v1/courses/${courseId}/students`,
      method: 'get'
    })
  },
  // getCourseStudents  
  getCourseReviews: (courseId: number) => {
    return courseRequest<Review[]>({
      url: `/api/v1/courses/${courseId}/reviews`,
      method: 'get'
    })
  },


  // 获取教师统计信息
  getTeacherStats: (filters?: {
    subjects?: string[]
    grades?: string[]
    price_min?: number
    price_max?: number
    rating_min?: number
    experience_min?: number
  }) => {
    return courseRequest<TeacherStats>({
      url: '/api/v1/courses/teachers/stats',
      method: 'get',
      params: filters
    });
  },

  // 获取教师详细统计
  getTeacherDetailStats: (teacherId: number) => {
    return courseRequest<{
      total_courses: number
      total_students: number
      total_hours: number
      total_revenue: number
      completion_rate: number
      average_rating: number
      rating_count: number
      response_time: number
      recent_courses: Array<{
        id: number
        title: string
        status: string
        student_count: number
        created_at: string
      }>
      recent_reviews: Array<{
        id: number
        reviewer_name: string
        rating: number
        comment: string
        created_at: string
      }>
    }>({
      url: `/api/v1/courses/teachers/${teacherId}/stats`,
      method: 'get'
    });
  },

  // 获取相似教师推荐
  getSimilarTeachers: (teacherId: number, limit?: number) => {
    return courseRequest<TeacherInfo[]>({
      url: `/api/v1/courses/teachers/${teacherId}/similar`,
      method: 'get',
      params: { limit: limit || 3 }
    });
  },

  // 获取课程学习进度分析数据
  getCourseProgressAnalytics: (courseId: number) => {
    return courseRequest<{
      total_students: number
      completed_students: number
      in_progress_students: number
      not_started_students: number
      average_progress: number
      progress_distribution: Array<{
        range: string
        count: number
        percentage: number
      }>
    }>({
      url: `/api/v1/courses/${courseId}/analytics/progress`,
      method: 'get'
    });
  },

  // 获取课程收入分析数据
  getCourseEarningsAnalytics: (courseId: number, period: 'monthly' | 'weekly' | 'daily' = 'monthly') => {
    return courseRequest<{
      total_earnings: number
      total_orders: number
      average_order_value: number
      earnings_trend: Array<{
        period: string
        earnings: number
        orders: number
        date: string
      }>
    }>({
      url: `/api/v1/courses/${courseId}/analytics/earnings`,
      method: 'get',
      params: { period }
    });
  },

  // 获取课程学习行为分析数据
  getCourseBehaviorAnalytics: (courseId: number) => {
    return courseRequest<{
      total_views: number
      unique_visitors: number
      average_session_duration: number
      completion_rate: number
      popular_chapters: Array<{
        chapter_id: number
        title: string
        view_count: number
        completion_rate: number
      }>
      learning_patterns: Array<{
        time_slot: string
        active_students: number
        average_progress: number
      }>
    }>({
      url: `/api/v1/courses/${courseId}/analytics/behavior`,
      method: 'get'
    });
  },

  // 获取教师课程分析数据
  getAnalyticsData: (params: { timeRange?: string }) => {
    return courseRequest<{
      stats: {
        totalStudents: number
        studentChange: number
        averageCompletionRate: number
        completionChange: number
        averageRating: number
        ratingChange: number
        activityRate: number
        activityChange: number
      }
      progressData: Array<{
        date: string
        completion: number
      }>
      ratingData: Array<{
        name: string
        value: number
      }>
      studentActivity: Array<{
        rank: number
        name: string
        id: string
        progress: number
        activity: number
        lastActive: string
      }>
    }>({
      url: '/api/v1/courses/teacher/analytics',
      method: 'get',
      params
    });
  }
  
}