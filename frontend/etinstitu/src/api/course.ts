import request from '@/utils/request'
import type { 
  ApiResponse, 
  PageResponse, 
  Course, 
  CourseQueryParams, 
  CourseStatistics 
} from '@/types/api'

// 课程相关的API接口

// 课程基础接口定义 - 根据API文档更新
interface CourseBase {
  id?: number
  name: string
  institutionId: number
  description: string
  coverImage: string
  images?: string[]
  price: number
  originalPrice?: number
  subject: string
  type: string
  duration: number
  lessonHours: number
  difficulty: string
  teachingMethod: string
  location?: string
  startDate?: string
  endDate?: string
  schedule?: string
  maxStudents: number
  syllabus?: string
  materials?: string[]
  refundPolicy?: string
  discountRules?: string
  tags?: string[]
  status?: string
  sortWeight?: number
}

// 获取课程列表
export const getCourses = async (params?: CourseQueryParams): Promise<ApiResponse<PageResponse<Course>>> => {
  const response = await request.get<ApiResponse<PageResponse<Course>>>('/courses', {
    params
  })
  return response
}

// 获取课程详情
export const getCourseById = async (courseId: number): Promise<ApiResponse<Course>> => {
  const response = await request.get<ApiResponse<Course>>(`/courses/${courseId}`)
  return response
}

// 创建课程
export const createCourse = async (course: CourseBase): Promise<ApiResponse<Course>> => {
  const response = await request.post<ApiResponse<Course>>('/courses', course)
  return response
}

// 更新课程
export const updateCourse = async (course: CourseBase): Promise<ApiResponse<Course>> => {
  if (!course.id) {
    throw new Error('课程ID不能为空')
  }
  const response = await request.put<ApiResponse<Course>>(`/courses/${course.id}`, course)
  return response
}

// 删除课程
export const deleteCourse = async (courseId: number): Promise<ApiResponse<boolean>> => {
  const response = await request.delete<ApiResponse<boolean>>(`/courses/${courseId}`)
  return response
}

// 批量删除课程
export const batchDeleteCourses = async (courseIds: number[]): Promise<ApiResponse<boolean>> => {
  const response = await request.delete<ApiResponse<boolean>>('/courses/batch', {
    data: {
      ids: courseIds
    }
  })
  return response
}

// 更新课程状态
export const updateCourseStatus = async (courseIds: number[], status: string): Promise<ApiResponse<boolean>> => {
  const response = await request.put<ApiResponse<boolean>>('/courses/status', {
    ids: courseIds,
    status
  })
  return response
}

// 更新课程排序权重
export const updateCourseSortWeight = async (courseId: number, sortWeight: number): Promise<ApiResponse<boolean>> => {
  const response = await request.put<ApiResponse<boolean>>(`/courses/${courseId}/sort`, {
    sortWeight
  })
  return response
}

// 获取课程统计数据
export const getCourseStatistics = async (): Promise<ApiResponse<CourseStatistics>> => {
  const response = await request.get<ApiResponse<CourseStatistics>>('/courses/statistics')
  return response
}

// 获取热门课程
export const getHotCourses = async (limit?: number): Promise<ApiResponse<Course[]>> => {
  const response = await request.get<ApiResponse<Course[]>>('/courses/hot', {
    params: { limit }
  })
  return response
}

// 获取推荐课程
export const getRecommendedCourses = async (limit?: number): Promise<ApiResponse<Course[]>> => {
  const response = await request.get<ApiResponse<Course[]>>('/courses/recommended', {
    params: { limit }
  })
  return response
}

// 获取课程类型标签
function getTypeLabel(type: string): string {
  const typeMap: Record<string, string> = {
    hobby: '兴趣特长',
    education: '学历提升',
    skill: '职业技能',
    language: '语言培训',
    certification: '考试认证',
    youth: '青少年教育'
  }
  return typeMap[type] || type
}