import request from '@/utils/request'
import type { AxiosResponse } from 'axios'

// 机构相关的API接口

// 机构基础接口定义
interface InstitutionBase {
  id?: number
  name: string
  logo: string
  coverImage: string
  description: string
  detailedDescription: string
  address: string
  latitude?: number
  longitude?: number
  phone: string
  email: string
  website?: string
  type: string
  subjects: string[]
  features: string[]
  businessHours: string
  licenseNumber: string
  establishYear?: number
  teacherCount?: number
  studentCount?: number
  rating?: number
  reviewCount?: number
  isHot?: boolean
  isRecommended?: boolean
  sortWeight?: number
  status: string
}

// 完整的机构接口定义
export interface Institution extends InstitutionBase {
  createTime?: string
  updateTime?: string
  courseCount?: number
  distance?: number // 附近机构功能使用
}

// 机构查询参数接口
export interface InstitutionQueryParams {
  pageNum?: number
  pageSize?: number
  name?: string
  type?: string
  subject?: string
  status?: string
  minRating?: number
  minCourseCount?: number
  maxDistance?: number // 附近查询使用
  latitude?: number // 附近查询使用
  longitude?: number // 附近查询使用
  sortBy?: string
  sortOrder?: 'asc' | 'desc'
}

// 机构统计数据接口
export interface InstitutionStatistics {
  total: number
  active: number
  verified: number
  hot: number
  recommended?: number
  new?: number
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

// 获取机构列表
export const getInstitutions = async (params?: InstitutionQueryParams): Promise<ApiResponse<PageResponse<Institution>>> => {
  try {
    const response = await request.get<ApiResponse<PageResponse<Institution>>>('/api/institutions', {
      params
    })
    return response.data
  } catch (error) {
    console.error('获取机构列表失败:', error)
    // 返回模拟数据
    return generateMockInstitutionList(params)
  }
}

// 获取机构详情
export const getInstitutionById = async (institutionId: number): Promise<ApiResponse<Institution>> => {
  try {
    const response = await request.get<ApiResponse<Institution>>(`/api/institutions/${institutionId}`)
    return response.data
  } catch (error) {
    console.error('获取机构详情失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: 'success',
      data: generateMockInstitution(institutionId)
    }
  }
}

// 创建机构
export const createInstitution = async (institution: InstitutionBase): Promise<ApiResponse<Institution>> => {
  try {
    const response = await request.post<ApiResponse<Institution>>('/api/institutions', institution)
    return response.data
  } catch (error) {
    console.error('创建机构失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '创建机构成功',
      data: {
        ...institution,
        id: Date.now(),
        createTime: new Date().toISOString(),
        updateTime: new Date().toISOString(),
        rating: 0,
        reviewCount: 0,
        courseCount: 0,
        teacherCount: 0,
        studentCount: 0
      } as Institution
    }
  }
}

// 更新机构
export const updateInstitution = async (institution: InstitutionBase): Promise<ApiResponse<Institution>> => {
  try {
    if (!institution.id) {
      throw new Error('机构ID不能为空')
    }
    const response = await request.put<ApiResponse<Institution>>(`/api/institutions/${institution.id}`, institution)
    return response.data
  } catch (error) {
    console.error('更新机构失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '更新机构成功',
      data: {
        ...institution,
        updateTime: new Date().toISOString()
      } as Institution
    }
  }
}

// 删除机构
export const deleteInstitution = async (institutionId: number): Promise<ApiResponse<boolean>> => {
  try {
    const response = await request.delete<ApiResponse<boolean>>(`/api/institutions/${institutionId}`)
    return response.data
  } catch (error) {
    console.error('删除机构失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '删除机构成功',
      data: true
    }
  }
}

// 批量删除机构
export const batchDeleteInstitutions = async (institutionIds: number[]): Promise<ApiResponse<boolean>> => {
  try {
    const response = await request.delete<ApiResponse<boolean>>('/api/institutions/batch', {
      data: {
        ids: institutionIds
      }
    })
    return response.data
  } catch (error) {
    console.error('批量删除机构失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '批量删除机构成功',
      data: true
    }
  }
}

// 更新机构状态
export const updateInstitutionStatus = async (institutionIds: number[], status: string): Promise<ApiResponse<boolean>> => {
  try {
    const response = await request.put<ApiResponse<boolean>>('/api/institutions/status', {
      ids: institutionIds,
      status
    })
    return response.data
  } catch (error) {
    console.error('更新机构状态失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '更新机构状态成功',
      data: true
    }
  }
}

// 更新机构排序权重
export const updateInstitutionSortWeight = async (institutionId: number, sortWeight: number): Promise<ApiResponse<boolean>> => {
  try {
    const response = await request.put<ApiResponse<boolean>>(`/api/institutions/${institutionId}/sort-weight`, {
      sortWeight
    })
    return response.data
  } catch (error) {
    console.error('更新机构排序权重失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: '更新机构排序权重成功',
      data: true
    }
  }
}

// 获取机构统计数据
export const getInstitutionStatistics = async (): Promise<ApiResponse<InstitutionStatistics>> => {
  try {
    const response = await request.get<ApiResponse<InstitutionStatistics>>('/api/institutions/statistics')
    return response.data
  } catch (error) {
    console.error('获取机构统计数据失败:', error)
    // 返回模拟数据
    return {
      success: true,
      code: 200,
      message: 'success',
      data: {
        total: 50,
        active: 45,
        verified: 40,
        hot: 10,
        recommended: 8,
        new: 5
      }
    }
  }
}

// 获取热门机构列表
export const getHotInstitutions = async (count: number = 10): Promise<ApiResponse<Institution[]>> => {
  try {
    const response = await request.get<ApiResponse<Institution[]>>('/api/institutions/hot', {
      params: {
        count
      }
    })
    return response.data
  } catch (error) {
    console.error('获取热门机构失败:', error)
    // 返回模拟数据
    const mockInstitutions = []
    for (let i = 1; i <= count; i++) {
      mockInstitutions.push(generateMockInstitution(i, true))
    }
    return {
      success: true,
      code: 200,
      message: 'success',
      data: mockInstitutions
    }
  }
}

// 获取推荐机构列表
export const getRecommendedInstitutions = async (count: number = 10): Promise<ApiResponse<Institution[]>> => {
  try {
    const response = await request.get<ApiResponse<Institution[]>>('/api/institutions/recommended', {
      params: {
        count
      }
    })
    return response.data
  } catch (error) {
    console.error('获取推荐机构失败:', error)
    // 返回模拟数据
    const mockInstitutions = []
    for (let i = 1; i <= count; i++) {
      mockInstitutions.push(generateMockInstitution(i + 100, false, true))
    }
    return {
      success: true,
      code: 200,
      message: 'success',
      data: mockInstitutions
    }
  }
}

// 获取附近的机构
export const getNearbyInstitutions = async (latitude: number, longitude: number, radius: number = 5000): Promise<ApiResponse<Institution[]>> => {
  try {
    const response = await request.get<ApiResponse<Institution[]>>('/api/institutions/nearby', {
      params: {
        latitude,
        longitude,
        radius
      }
    })
    return response.data
  } catch (error) {
    console.error('获取附近机构失败:', error)
    // 返回模拟数据
    const mockInstitutions = []
    for (let i = 1; i <= 10; i++) {
      const institution = generateMockInstitution(i + 200)
      institution.distance = Math.floor(Math.random() * radius)
      mockInstitutions.push(institution)
    }
    // 按距离排序
    mockInstitutions.sort((a, b) => (a.distance || 0) - (b.distance || 0))
    return {
      success: true,
      code: 200,
      message: 'success',
      data: mockInstitutions
    }
  }
}

// 生成模拟机构数据
function generateMockInstitution(id: number, isHot: boolean = false, isRecommended: boolean = false): Institution {
  const types = ['education', 'training', 'art', 'sports', 'language', 'music', 'dance']
  const subjects = ['语文', '数学', '英语', '物理', '化学', '生物', '历史', '地理', '编程', '美术', '音乐', '舞蹈', '体育']
  const statuses = ['active', 'inactive', 'pending', 'verified']
  
  const type = types[Math.floor(Math.random() * types.length)]
  const status = statuses[Math.floor(Math.random() * statuses.length)]
  
  // 随机选择3-5个学科
  const selectedSubjects: string[] = []
  const subjectsCount = Math.floor(Math.random() * 3) + 3
  while (selectedSubjects.length < subjectsCount) {
    const randomSubject = subjects[Math.floor(Math.random() * subjects.length)]
    if (!selectedSubjects.includes(randomSubject)) {
      selectedSubjects.push(randomSubject)
    }
  }
  
  // 随机选择2-4个特色
  const features = [
    '小班教学', '一对一辅导', '名师授课', '专业设备', '环境优美',
    '交通便利', '性价比高', '课程丰富', '升学率高', '师资力量强',
    '个性化教学', '定制课程', '在线教学', '课后辅导'
  ]
  const selectedFeatures: string[] = []
  const featuresCount = Math.floor(Math.random() * 3) + 2
  while (selectedFeatures.length < featuresCount) {
    const randomFeature = features[Math.floor(Math.random() * features.length)]
    if (!selectedFeatures.includes(randomFeature)) {
      selectedFeatures.push(randomFeature)
    }
  }
  
  return {
    id,
    name: `${getTypeLabel(type)}${id}${getRandomName()}`,
    logo: `https://picsum.photos/seed/logo${id}/200/200`,
    coverImage: `https://picsum.photos/seed/cover${id}/1920/600`,
    description: '这是一家专业的教育培训机构，致力于为学员提供高质量的教育服务，帮助学员实现学业和职业目标。',
    detailedDescription: `欢迎来到${getTypeLabel(type)}${id}${getRandomName()}！我们是一家专注于${selectedSubjects.join('、')}等领域的教育培训机构。成立于${2010 + Math.floor(Math.random() * 14)}年，拥有${Math.floor(Math.random() * 50) + 10}名经验丰富的专业教师，累计培养了超过${Math.floor(Math.random() * 5000) + 1000}名学员。我们提供${selectedFeatures.join('、')}等特色服务，教学环境舒适，设施完善，交通便利。`,
    address: `北京市海淀区中关村大街${Math.floor(Math.random() * 100) + 1}号${Math.floor(Math.random() * 10) + 1}号楼${Math.floor(Math.random() * 100) + 100}室`,
    latitude: 39.9847 + Math.random() * 0.1 - 0.05, // 北京海淀区附近随机坐标
    longitude: 116.3045 + Math.random() * 0.1 - 0.05,
    phone: `13${Math.floor(Math.random() * 100000000).toString().padStart(8, '0')}`,
    email: `contact@edu${id}.com`,
    website: `https://www.edu${id}.com`,
    type,
    subjects: selectedSubjects,
    features: selectedFeatures,
    businessHours: '周一至周五 9:00-21:00，周六至周日 8:30-22:00',
    licenseNumber: `京教${Math.floor(Math.random() * 10000000).toString().padStart(7, '0')}`,
    establishYear: 2010 + Math.floor(Math.random() * 14),
    teacherCount: Math.floor(Math.random() * 50) + 10,
    studentCount: Math.floor(Math.random() * 5000) + 1000,
    rating: Math.floor(Math.random() * 20) / 10 + 3.5, // 3.5-5.5之间的评分
    reviewCount: Math.floor(Math.random() * 500) + 50,
    isHot: isHot || Math.random() > 0.8,
    isRecommended: isRecommended || Math.random() > 0.8,
    sortWeight: Math.floor(Math.random() * 100),
    status,
    courseCount: Math.floor(Math.random() * 50) + 5,
    createTime: new Date(Date.now() - Math.random() * 365 * 24 * 60 * 60 * 1000).toISOString(),
    updateTime: new Date(Date.now() - Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString()
  }
}

// 生成模拟机构列表数据
function generateMockInstitutionList(params?: InstitutionQueryParams): ApiResponse<PageResponse<Institution>> {
  const pageNum = params?.pageNum || 1
  const pageSize = params?.pageSize || 10
  const total = 100
  
  const institutions: Institution[] = []
  for (let i = 1; i <= pageSize; i++) {
    const id = (pageNum - 1) * pageSize + i
    institutions.push(generateMockInstitution(id))
  }
  
  // 应用简单的筛选逻辑
  let filteredInstitutions = [...institutions]
  
  if (params?.name) {
    const keyword = params.name.toLowerCase()
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.name.toLowerCase().includes(keyword) ||
      institution.description.toLowerCase().includes(keyword)
    )
  }
  
  if (params?.type) {
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.type === params.type
    )
  }
  
  if (params?.subject) {
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.subjects.includes(params.subject!)
    )
  }
  
  if (params?.status) {
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.status === params.status
    )
  }
  
  if (params?.minRating !== undefined) {
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.rating && institution.rating >= params.minRating!
    )
  }
  
  if (params?.minCourseCount !== undefined) {
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.courseCount && institution.courseCount >= params.minCourseCount!
    )
  }
  
  if (params?.maxDistance !== undefined && params.latitude !== undefined && params.longitude !== undefined) {
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.distance !== undefined && institution.distance <= params.maxDistance!
    )
  }
  
  // 简单排序
  if (params?.sortBy) {
    const sortBy = params.sortBy
    const sortOrder = params.sortOrder || 'asc'
    
    filteredInstitutions.sort((a, b) => {
      let compareResult = 0
      
      if (sortBy === 'rating') {
        compareResult = (a.rating || 0) - (b.rating || 0)
      } else if (sortBy === 'courseCount') {
        compareResult = (a.courseCount || 0) - (b.courseCount || 0)
      } else if (sortBy === 'teacherCount') {
        compareResult = (a.teacherCount || 0) - (b.teacherCount || 0)
      } else if (sortBy === 'studentCount') {
        compareResult = (a.studentCount || 0) - (b.studentCount || 0)
      } else if (sortBy === 'sortWeight') {
        compareResult = (a.sortWeight || 0) - (b.sortWeight || 0)
      } else if (sortBy === 'distance' && a.distance !== undefined && b.distance !== undefined) {
        compareResult = a.distance - b.distance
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
      list: filteredInstitutions,
      total,
      pageNum,
      pageSize,
      pages: Math.ceil(total / pageSize)
    }
  }
}

// 获取机构类型标签
function getTypeLabel(type: string): string {
  const typeMap: Record<string, string> = {
    education: '教育',
    training: '培训',
    art: '艺术',
    sports: '体育',
    language: '语言',
    music: '音乐',
    dance: '舞蹈'
  }
  return typeMap[type] || type
}

// 获取随机机构名称后缀
function getRandomName(): string {
  const names = ['教育', '培训中心', '学习中心', '书院', '学院', '培训班', '学堂', '研修院']
  return names[Math.floor(Math.random() * names.length)]
}