import request from '@/utils/request'
import type { AxiosResponse } from 'axios'

// 课程相关的API接口

// 课程基础接口定义
interface CourseBase {
  id?: number
  name: string
  institutionId: number
  description: string
  coverImage: string
  images: string[]
  price: number
  originalPrice?: number
  subject: string
  type: string
  duration: number
  lessonHours: number
  difficulty: string
  teachingMethod: string
  location?: string
  startDate: string | Date
  endDate?: string | Date
  schedule: string
  studentCount?: number
  maxStudents: number
  teacherIds?: number[]
  tags: string[]
  rating?: number
  reviewCount?: number
  isHot?: boolean
  isRecommended?: boolean
  status: string
  syllabus: string
  materials?: string[]
  refundPolicy?: string
  discountRules?: string
  sortWeight?: number
}

// 完整的课程接口定义
export interface Course extends CourseBase {
  createTime?: string
  updateTime?: string
  institutionName?: string
  totalHours?: number
}

// 课程查询参数接口
export interface CourseQueryParams {
  pageNum?: number
  pageSize?: number
  name?: string
  institutionId?: number
  type?: string
  status?: string
  subject?: string
  minPrice?: number
  maxPrice?: number
  startDate?: string
  endDate?: string
  sortBy?: string
  sortOrder?: 'asc' | 'desc'
}

// 课程统计数据接口
export interface CourseStatistics {
  total: number
  published: number
  draft: number
  closed: number
  hot: number
  recommended?: number
  comingSoon?: number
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

// 获取课程列表
export const getCourses = async (params?: CourseQueryParams): Promise<ApiResponse<PageResponse<Course>>> => {
  try {
    const response = await request.get<ApiResponse<PageResponse<Course>>>('/api/courses', {
      params
    })
    return response.data
  } catch (error) {
    console.error('获取课程列表失败:', error)
    // 返回模拟数据
    return generateMockCourseList(params)
  }
}

// 获取课程详情
export const getCourseById = async (courseId: number): Promise<ApiResponse<Course>> => {
  try {
    const response = await request.get<ApiResponse<Course>>(`/api/courses/${courseId}`)
    return response.data
  } catch (error) {
    console.error('获取课程详情失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: 'success',
      data: generateMockCourse(courseId)
    }
  }
}

// 创建课程
export const createCourse = async (course: CourseBase): Promise<ApiResponse<Course>> => {
  try {
    const response = await request.post<ApiResponse<Course>>('/api/courses', course)
    return response.data
  } catch (error) {
    console.error('创建课程失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '创建课程成功',
      data: {
        ...course,
        id: Date.now(),
        createTime: new Date().toISOString(),
        updateTime: new Date().toISOString(),
        rating: 0,
        reviewCount: 0,
        studentCount: 0,
        totalHours: course.duration * course.lessonHours
      } as Course
    }
  }
}

// 更新课程
export const updateCourse = async (course: CourseBase): Promise<ApiResponse<Course>> => {
  try {
    if (!course.id) {
      throw new Error('课程ID不能为空')
    }
    const response = await request.put<ApiResponse<Course>>(`/api/courses/${course.id}`, course)
    return response.data
  } catch (error) {
    console.error('更新课程失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '更新课程成功',
      data: {
        ...course,
        updateTime: new Date().toISOString(),
        totalHours: course.duration * course.lessonHours
      } as Course
    }
  }
}

// 删除课程
export const deleteCourse = async (courseId: number): Promise<ApiResponse<boolean>> => {
  try {
    const response = await request.delete<ApiResponse<boolean>>(`/api/courses/${courseId}`)
    return response.data
  } catch (error) {
    console.error('删除课程失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '删除课程成功',
      data: true
    }
  }
}

// 批量删除课程
export const batchDeleteCourses = async (courseIds: number[]): Promise<ApiResponse<boolean>> => {
  try {
    const response = await request.delete<ApiResponse<boolean>>('/api/courses/batch', {
      data: {
        ids: courseIds
      }
    })
    return response.data
  } catch (error) {
    console.error('批量删除课程失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '批量删除课程成功',
      data: true
    }
  }
}

// 更新课程状态
export const updateCourseStatus = async (courseIds: number[], status: string): Promise<ApiResponse<boolean>> => {
  try {
    const response = await request.put<ApiResponse<boolean>>('/api/courses/status', {
      ids: courseIds,
      status
    })
    return response.data
  } catch (error) {
    console.error('更新课程状态失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '更新课程状态成功',
      data: true
    }
  }
}

// 更新课程排序权重
export const updateCourseSortWeight = async (courseId: number, sortWeight: number): Promise<ApiResponse<boolean>> => {
  try {
    const response = await request.put<ApiResponse<boolean>>(`/api/courses/${courseId}/sort-weight`, {
      sortWeight
    })
    return response.data
  } catch (error) {
    console.error('更新课程排序权重失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '更新课程排序权重成功',
      data: true
    }
  }
}

// 获取课程统计数据
export const getCourseStatistics = async (): Promise<ApiResponse<CourseStatistics>> => {
  try {
    const response = await request.get<ApiResponse<CourseStatistics>>('/api/courses/statistics')
    return response.data
  } catch (error) {
    console.error('获取课程统计数据失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: 'success',
      data: {
        total: 100,
        published: 65,
        draft: 20,
        closed: 15,
        hot: 12,
        recommended: 8,
        comingSoon: 10
      }
    }
  }
}

// 生成热门课程列表
export const getHotCourses = async (count: number = 10): Promise<ApiResponse<Course[]>> => {
  try {
    const response = await request.get<ApiResponse<Course[]>>('/api/courses/hot', {
      params: {
        count
      }
    })
    return response.data
  } catch (error) {
    console.error('获取热门课程失败:', error)
    // 返回模拟数据
    const mockCourses = []
    for (let i = 1; i <= count; i++) {
      mockCourses.push(generateMockCourse(i, true))
    }
    return {
      success: true,
      code: 200,
      message: 'success',
      data: mockCourses
    }
  }
}

// 生成推荐课程列表
export const getRecommendedCourses = async (count: number = 10): Promise<ApiResponse<Course[]>> => {
  try {
    const response = await request.get<ApiResponse<Course[]>>('/api/courses/recommended', {
      params: {
        count
      }
    })
    return response.data
  } catch (error) {
    console.error('获取推荐课程失败:', error)
    // 返回模拟数据
    const mockCourses = []
    for (let i = 1; i <= count; i++) {
      mockCourses.push(generateMockCourse(i + 100, false, true))
    }
    return {
      success: true,
      code: 200,
      message: 'success',
      data: mockCourses
    }
  }
}

// 获取附近的课程
export const getNearbyCourses = async (latitude: number, longitude: number, radius: number = 5000): Promise<ApiResponse<Course[]>> => {
  try {
    const response = await request.get<ApiResponse<Course[]>>('/api/courses/nearby', {
      params: {
        latitude,
        longitude,
        radius
      }
    })
    return response.data
  } catch (error) {
    console.error('获取附近课程失败:', error)
    // 返回模拟数据
    const mockCourses = []
    for (let i = 1; i <= 6; i++) {
      const course = generateMockCourse(i + 200)
      course.distance = Math.floor(Math.random() * radius)
      mockCourses.push(course)
    }
    // 按距离排序
    mockCourses.sort((a, b) => (a.distance || 0) - (b.distance || 0))
    return {
      success: true,
      code: 200,
      message: 'success',
      data: mockCourses
    }
  }
}

// 生成模拟课程数据
function generateMockCourse(id: number, isHot: boolean = false, isRecommended: boolean = false): Course {
  const subjects = ['语文', '数学', '英语', '物理', '化学', '生物', '历史', '地理', '编程', '美术', '音乐']
  const types = ['hobby', 'education', 'skill', 'language', 'certification', 'youth']
  const statuses = ['published', 'draft', 'closed', 'coming_soon']
  
  const subject = subjects[Math.floor(Math.random() * subjects.length)]
  const type = types[Math.floor(Math.random() * types.length)]
  const status = statuses[Math.floor(Math.random() * statuses.length)]
  
  return {
    id,
    name: `${subject}${getTypeLabel(type)}${id}`,
    institutionId: Math.floor(Math.random() * 5) + 1,
    institutionName: ['优学教育', '博学教育', '新东方', '学而思', '作业帮'][Math.floor(Math.random() * 5)],
    description: '这是一门优质的课程，适合有兴趣的学员报名学习。通过系统化的教学，帮助学员掌握相关知识和技能，提高学习能力和竞争力。',
    coverImage: `https://picsum.photos/seed/course${id}/1200/675`,
    images: [
      `https://picsum.photos/seed/course${id}-1/800/600`,
      `https://picsum.photos/seed/course${id}-2/800/600`,
      `https://picsum.photos/seed/course${id}-3/800/600`
    ],
    price: Math.floor(Math.random() * 5000) + 500,
    originalPrice: Math.floor((Math.random() * 5000 + 500) * 1.2),
    subject,
    type,
    duration: Math.floor(Math.random() * 50) + 10,
    lessonHours: 1.5,
    totalHours: (Math.floor(Math.random() * 50) + 10) * 1.5,
    difficulty: ['beginner', 'intermediate', 'advanced'][Math.floor(Math.random() * 3)],
    teachingMethod: ['offline', 'online', 'hybrid'][Math.floor(Math.random() * 3)],
    location: '北京市海淀区中关村大街1号',
    startDate: new Date(Date.now() + Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
    endDate: new Date(Date.now() + Math.random() * 30 * 24 * 60 * 60 * 1000 + 60 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
    schedule: '每周六、周日 9:00-11:30',
    studentCount: Math.floor(Math.random() * 30),
    maxStudents: 30,
    teacherIds: [Math.floor(Math.random() * 10) + 1],
    tags: ['优质课程', subject, getTypeLabel(type)],
    rating: Math.floor(Math.random() * 20) / 10 + 3.5,
    reviewCount: Math.floor(Math.random() * 100) + 10,
    isHot: isHot || Math.random() > 0.8,
    isRecommended: isRecommended || Math.random() > 0.8,
    status,
    syllabus: '课程大纲内容：\n1. 课程简介与学习目标\n2. 基础知识讲解\n3. 实践技能训练\n4. 案例分析\n5. 综合应用\n6. 总结与评估',
    materials: ['免费试听', '学习资料', '考试测评'],
    refundPolicy: '开课后7天内可申请退款，扣除已上课时费用。',
    discountRules: '三人及以上团购可享受9折优惠。',
    sortWeight: Math.floor(Math.random() * 100),
    createTime: new Date(Date.now() - Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString(),
    updateTime: new Date(Date.now() - Math.random() * 7 * 24 * 60 * 60 * 1000).toISOString()
  }
}

// 生成模拟课程列表数据
function generateMockCourseList(params?: CourseQueryParams): ApiResponse<PageResponse<Course>> {
  const pageNum = params?.pageNum || 1
  const pageSize = params?.pageSize || 10
  const total = 100
  
  const courses: Course[] = []
  for (let i = 1; i <= pageSize; i++) {
    const id = (pageNum - 1) * pageSize + i
    courses.push(generateMockCourse(id))
  }
  
  // 应用简单的筛选逻辑
  let filteredCourses = [...courses]
  
  if (params?.name) {
    const keyword = params.name.toLowerCase()
    filteredCourses = filteredCourses.filter(course => 
      course.name.toLowerCase().includes(keyword) ||
      course.description.toLowerCase().includes(keyword)
    )
  }
  
  if (params?.institutionId) {
    filteredCourses = filteredCourses.filter(course => 
      course.institutionId === params.institutionId
    )
  }
  
  if (params?.type) {
    filteredCourses = filteredCourses.filter(course => 
      course.type === params.type
    )
  }
  
  if (params?.status) {
    filteredCourses = filteredCourses.filter(course => 
      course.status === params.status
    )
  }
  
  if (params?.subject) {
    filteredCourses = filteredCourses.filter(course => 
      course.subject === params.subject
    )
  }
  
  if (params?.minPrice !== undefined) {
    filteredCourses = filteredCourses.filter(course => 
      course.price >= params.minPrice!
    )
  }
  
  if (params?.maxPrice !== undefined) {
    filteredCourses = filteredCourses.filter(course => 
      course.price <= params.maxPrice!
    )
  }
  
  // 简单排序
  if (params?.sortBy) {
    const sortBy = params.sortBy
    const sortOrder = params.sortOrder || 'asc'
    
    filteredCourses.sort((a, b) => {
      let compareResult = 0
      
      if (sortBy === 'price') {
        compareResult = (a.price || 0) - (b.price || 0)
      } else if (sortBy === 'rating') {
        compareResult = (a.rating || 0) - (b.rating || 0)
      } else if (sortBy === 'studentCount') {
        compareResult = (a.studentCount || 0) - (b.studentCount || 0)
      } else if (sortBy === 'duration') {
        compareResult = (a.duration || 0) - (b.duration || 0)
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
      list: filteredCourses,
      total,
      pageNum,
      pageSize,
      pages: Math.ceil(total / pageSize)
    }
  }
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