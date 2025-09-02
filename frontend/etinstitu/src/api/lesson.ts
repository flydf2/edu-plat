import request from '@/utils/request'
import type { 
  ApiResponse, 
  PageResponse, 
  Lesson, 
  LessonQueryParams, 
  LessonStatistics 
} from '@/types/api'

// 课时相关的API接口

// 课时基础接口定义 - 根据API文档更新
interface LessonBase {
  id?: number
  courseId: number
  name: string
  description: string
  content?: string
  duration: number // 分钟
  lessonOrder: number
  videoUrl?: string
  materials?: string[]
  teachingMethod: string
  location?: string
  startTime?: string
  endTime?: string
  status: string
  isFree?: boolean
  previewUrl?: string
  sortWeight?: number
}

// 获取课时列表
export const getLessons = async (params?: LessonQueryParams): Promise<ApiResponse<PageResponse<Lesson>>> => {
  const response = await request.get<ApiResponse<PageResponse<Lesson>>>('/lessons', {
    params
  })
  return response
}

// 获取课时详情
export const getLessonById = async (lessonId: number): Promise<ApiResponse<Lesson>> => {
  const response = await request.get<ApiResponse<Lesson>>(`/lessons/${lessonId}`)
  return response
}

// 获取指定课程的课时列表
export const getLessonsByCourseId = async (courseId: number, params?: LessonQueryParams): Promise<ApiResponse<PageResponse<Lesson>>> => {
  const response = await request.get<ApiResponse<PageResponse<Lesson>>>(`/lessons/course/${courseId}`, {
    params
  })
  return response
}

// 创建课时
export const createLesson = async (lesson: LessonBase): Promise<ApiResponse<Lesson>> => {
  const response = await request.post<ApiResponse<Lesson>>('/lessons', lesson)
  return response
}

// 更新课时
export const updateLesson = async (lesson: LessonBase): Promise<ApiResponse<Lesson>> => {
  if (!lesson.id) {
    throw new Error('课时ID不能为空')
  }
  const response = await request.put<ApiResponse<Lesson>>(`/lessons/${lesson.id}`, lesson)
  return response
}

// 删除课时
export const deleteLesson = async (lessonId: number): Promise<ApiResponse<boolean>> => {
  const response = await request.delete<ApiResponse<boolean>>(`/lessons/${lessonId}`)
  return response
}

// 批量删除课时
export const batchDeleteLessons = async (lessonIds: number[]): Promise<ApiResponse<boolean>> => {
  const response = await request.delete<ApiResponse<boolean>>('/lessons/batch', {
    data: {
      ids: lessonIds
    }
  })
  return response
}

// 更新课时状态
export const updateLessonStatus = async (lessonIds: number[], status: string): Promise<ApiResponse<boolean>> => {
  const response = await request.put<ApiResponse<boolean>>('/lessons/status', {
    ids: lessonIds,
    status
  })
  return response
}

// 更新课时排序权重
export const updateLessonSortWeight = async (lessonId: number, sortWeight: number): Promise<ApiResponse<boolean>> => {
  const response = await request.put<ApiResponse<boolean>>(`/lessons/${lessonId}/sort`, {
    sortWeight
  })
  return response
}

// 更新课时顺序
export const updateLessonOrders = async (courseId: number, lessons: Array<{id: number, lessonOrder: number}>): Promise<ApiResponse<boolean>> => {
  const response = await request.put<ApiResponse<boolean>>('/lessons/orders', {
    courseId,
    lessons
  })
  return response
}

// 获取课时统计数据
export const getLessonStatistics = async (): Promise<ApiResponse<LessonStatistics>> => {
  const response = await request.get<ApiResponse<LessonStatistics>>('/lessons/statistics')
  return response
}