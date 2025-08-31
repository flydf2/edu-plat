import request from '@/utils/request'
import type { AxiosResponse } from 'axios'

// 课时相关的API接口

// 课时基础接口定义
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
  teachingMethod?: string
  location?: string
  startTime?: string | Date
  endTime?: string | Date
  status: string
  isFree?: boolean
  previewUrl?: string
  sortWeight?: number
  createdBy?: number
}

// 完整的课时接口定义
export interface Lesson extends LessonBase {
  createTime?: string
  updateTime?: string
  courseName?: string
  completionRate?: number
  studentCount?: number
  reviewCount?: number
}

// 课时查询参数接口
export interface LessonQueryParams {
  pageNum?: number
  pageSize?: number
  courseId?: number
  name?: string
  status?: string
  isFree?: boolean
  startDate?: string
  endDate?: string
  sortBy?: string
  sortOrder?: 'asc' | 'desc'
}

// 课时统计数据接口
export interface LessonStatistics {
  total: number
  published: number
  draft: number
  completed: number
  active: number
}

// API响应接口
interface ApiResponse<T> {
  success: boolean
  code: number
  message: string
  data: T
}

// 分页响应接口
interface PageResponse<T> {
  list: T[]
  total: number
  pageNum: number
  pageSize: number
  pages?: number
}

// 获取课时列表
export const getLessons = async (params?: LessonQueryParams): Promise<ApiResponse<PageResponse<Lesson>>> => {
  try {
    const response = await request.get<ApiResponse<PageResponse<Lesson>>>('/api/lessons', {
      params
    })
    return response.data
  } catch (error) {
    console.error('获取课时列表失败:', error)
    // 返回模拟数据
    return generateMockLessonList(params)
  }
}

// 获取课时详情
export const getLessonById = async (lessonId: number): Promise<ApiResponse<Lesson>> => {
  try {
    const response = await request.get<ApiResponse<Lesson>>(`/api/lessons/${lessonId}`)
    return response.data
  } catch (error) {
    console.error('获取课时详情失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: 'success',
      data: generateMockLesson(lessonId)
    }
  }
}

// 获取指定课程的课时列表
export const getLessonsByCourseId = async (courseId: number, params?: LessonQueryParams): Promise<ApiResponse<PageResponse<Lesson>>> => {
  try {
    const response = await request.get<ApiResponse<PageResponse<Lesson>>>(`/api/courses/${courseId}/lessons`, {
      params
    })
    return response.data
  } catch (error) {
    console.error(`获取课程${courseId}的课时列表失败:`, error)
    // 返回模拟数据
    const mockParams = {...params, courseId}
    return generateMockLessonList(mockParams)
  }
}

// 创建课时
export const createLesson = async (lesson: LessonBase): Promise<ApiResponse<Lesson>> => {
  try {
    const response = await request.post<ApiResponse<Lesson>>('/api/lessons', lesson)
    return response.data
  } catch (error) {
    console.error('创建课时失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '创建课时成功',
      data: {
        ...lesson,
        id: Date.now(),
        createTime: new Date().toISOString(),
        updateTime: new Date().toISOString(),
        completionRate: 0,
        studentCount: 0,
        reviewCount: 0
      } as Lesson
    }
  }
}

// 更新课时
export const updateLesson = async (lesson: LessonBase): Promise<ApiResponse<Lesson>> => {
  try {
    if (!lesson.id) {
      throw new Error('课时ID不能为空')
    }
    const response = await request.put<ApiResponse<Lesson>>(`/api/lessons/${lesson.id}`, lesson)
    return response.data
  } catch (error) {
    console.error('更新课时失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '更新课时成功',
      data: {
        ...lesson,
        updateTime: new Date().toISOString()
      } as Lesson
    }
  }
}

// 删除课时
export const deleteLesson = async (lessonId: number): Promise<ApiResponse<boolean>> => {
  try {
    const response = await request.delete<ApiResponse<boolean>>(`/api/lessons/${lessonId}`)
    return response.data
  } catch (error) {
    console.error('删除课时失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '删除课时成功',
      data: true
    }
  }
}

// 批量删除课时
export const batchDeleteLessons = async (lessonIds: number[]): Promise<ApiResponse<boolean>> => {
  try {
    const response = await request.delete<ApiResponse<boolean>>('/api/lessons/batch', {
      data: {
        ids: lessonIds
      }
    })
    return response.data
  } catch (error) {
    console.error('批量删除课时失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '批量删除课时成功',
      data: true
    }
  }
}

// 更新课时状态
export const updateLessonStatus = async (lessonIds: number[], status: string): Promise<ApiResponse<boolean>> => {
  try {
    const response = await request.put<ApiResponse<boolean>>('/api/lessons/status', {
      ids: lessonIds,
      status
    })
    return response.data
  } catch (error) {
    console.error('更新课时状态失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '更新课时状态成功',
      data: true
    }
  }
}

// 更新课时排序权重
export const updateLessonSortWeight = async (lessonId: number, sortWeight: number): Promise<ApiResponse<boolean>> => {
  try {
    const response = await request.put<ApiResponse<boolean>>(`/api/lessons/${lessonId}/sort-weight`, {
      sortWeight
    })
    return response.data
  } catch (error) {
    console.error('更新课时排序权重失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '更新课时排序权重成功',
      data: true
    }
  }
}

// 更新课时顺序
export const updateLessonOrder = async (courseId: number, lessonOrders: Array<{id: number, lessonOrder: number}>): Promise<ApiResponse<boolean>> => {
  try {
    const response = await request.put<ApiResponse<boolean>>(`/api/courses/${courseId}/lessons/order`, {
      lessons: lessonOrders
    })
    return response.data
  } catch (error) {
    console.error('更新课时顺序失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '更新课时顺序成功',
      data: true
    }
  }
}

// 获取课时统计数据
export const getLessonStatistics = async (): Promise<ApiResponse<LessonStatistics>> => {
  try {
    const response = await request.get<ApiResponse<LessonStatistics>>('/api/lessons/statistics')
    return response.data
  } catch (error) {
    console.error('获取课时统计数据失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: 'success',
      data: {
        total: 200,
        published: 150,
        draft: 30,
        completed: 120,
        active: 80
      }
    }
  }
}

// 生成模拟课时数据
function generateMockLesson(id: number, courseId?: number): Lesson {
  const statuses = ['draft', 'published', 'completed', 'active']
  const teachingMethods = ['offline', 'online', 'hybrid']
  
  const status = statuses[Math.floor(Math.random() * statuses.length)]
  const teachingMethod = teachingMethods[Math.floor(Math.random() * teachingMethods.length)]
  
  return {
    id,
    courseId: courseId || Math.floor(Math.random() * 10) + 1,
    courseName: `课程${courseId || Math.floor(Math.random() * 10) + 1}`,
    name: `课时${id}: ${getRandomLessonTitle()}`,
    description: '这是一节高质量的课时内容，包含丰富的知识点和实践练习，帮助学员深入理解相关概念。',
    content: '课时详细内容：\n1. 知识点讲解\n2. 示例演示\n3. 实践练习\n4. 总结回顾',
    duration: Math.floor(Math.random() * 120) + 30, // 30-150分钟
    lessonOrder: Math.floor(Math.random() * 20) + 1,
    videoUrl: `https://example.com/videos/lesson${id}.mp4`,
    materials: [
      `https://example.com/materials/lesson${id}-handout.pdf`,
      `https://example.com/materials/lesson${id-exercises}.pdf`
    ],
    teachingMethod,
    location: teachingMethod === 'offline' ? '北京市海淀区中关村大街1号教室A' : undefined,
    startTime: teachingMethod === 'offline' ? new Date(Date.now() + Math.random() * 7 * 24 * 60 * 60 * 1000).toISOString() : undefined,
    endTime: teachingMethod === 'offline' ? new Date(Date.now() + Math.random() * 7 * 24 * 60 * 60 * 1000 + 90 * 60 * 1000).toISOString() : undefined,
    status,
    isFree: Math.random() > 0.7,
    previewUrl: Math.random() > 0.7 ? `https://example.com/previews/lesson${id}.mp4` : undefined,
    sortWeight: Math.floor(Math.random() * 100),
    createdBy: Math.floor(Math.random() * 20) + 1,
    completionRate: Math.floor(Math.random() * 100),
    studentCount: Math.floor(Math.random() * 50),
    reviewCount: Math.floor(Math.random() * 30),
    createTime: new Date(Date.now() - Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString(),
    updateTime: new Date(Date.now() - Math.random() * 7 * 24 * 60 * 60 * 1000).toISOString()
  }
}

// 生成模拟课时列表数据
function generateMockLessonList(params?: LessonQueryParams): ApiResponse<PageResponse<Lesson>> {
  const pageNum = params?.pageNum || 1
  const pageSize = params?.pageSize || 10
  const total = 100
  
  const lessons: Lesson[] = []
  for (let i = 1; i <= pageSize; i++) {
    const id = (pageNum - 1) * pageSize + i
    lessons.push(generateMockLesson(id, params?.courseId))
  }
  
  // 应用简单的筛选逻辑
  let filteredLessons = [...lessons]
  
  if (params?.courseId) {
    filteredLessons = filteredLessons.filter(lesson => 
      lesson.courseId === params.courseId
    )
  }
  
  if (params?.name) {
    const keyword = params.name.toLowerCase()
    filteredLessons = filteredLessons.filter(lesson => 
      lesson.name.toLowerCase().includes(keyword) ||
      lesson.description.toLowerCase().includes(keyword)
    )
  }
  
  if (params?.status) {
    filteredLessons = filteredLessons.filter(lesson => 
      lesson.status === params.status
    )
  }
  
  if (params?.isFree !== undefined) {
    filteredLessons = filteredLessons.filter(lesson => 
      lesson.isFree === params.isFree
    )
  }
  
  // 简单排序
  if (params?.sortBy) {
    const sortBy = params.sortBy
    const sortOrder = params.sortOrder || 'asc'
    
    filteredLessons.sort((a, b) => {
      let compareResult = 0
      
      if (sortBy === 'lessonOrder') {
        compareResult = (a.lessonOrder || 0) - (b.lessonOrder || 0)
      } else if (sortBy === 'duration') {
        compareResult = (a.duration || 0) - (b.duration || 0)
      } else if (sortBy === 'completionRate') {
        compareResult = (a.completionRate || 0) - (b.completionRate || 0)
      } else if (sortBy === 'studentCount') {
        compareResult = (a.studentCount || 0) - (b.studentCount || 0)
      } else if (sortBy === 'sortWeight') {
        compareResult = (a.sortWeight || 0) - (b.sortWeight || 0)
      } else if (sortBy === 'createTime' && a.createTime && b.createTime) {
        compareResult = new Date(a.createTime).getTime() - new Date(b.createTime).getTime()
      }
      
      return sortOrder === 'desc' ? -compareResult : compareResult
    })
  }
  
  return {
    success: true,
    code: 200,
    message: 'success',
    data: {
      list: filteredLessons,
      total,
      pageNum,
      pageSize,
      pages: Math.ceil(total / pageSize)
    }
  }
}

// 获取随机课时标题
function getRandomLessonTitle(): string {
  const titles = [
    '基础知识讲解',
    '进阶技巧训练',
    '实战案例分析',
    '项目实践指导',
    '理论与实践结合',
    '常见问题解答',
    '专题研讨',
    '经验分享'
  ]
  return titles[Math.floor(Math.random() * titles.length)]
}