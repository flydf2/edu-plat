import request from '@/utils/request'
import type { 
  ApiResponse, 
  PageResponse, 
  Institution, 
  InstitutionQueryParams, 
  InstitutionStatistics 
} from '@/types/api'

// 机构相关的API接口

// 机构基础接口定义 - 根据API文档更新
interface InstitutionBase {
  id?: number
  name: string
  shortName?: string
  type: string
  level: string
  phone: string
  email: string
  website?: string
  establishmentYear?: number
  scale: string
  status: string
  province: string
  city: string
  district: string
  street: string
  address: string
  longitude?: number
  latitude?: number
  description: string
  advantages?: string
  recruitmentScope?: string
  businessLicense: string
  legalPerson: string
  contactPersonPhone: string
  businessHours?: string
  coverImage: string
  logo?: string
  isHot?: boolean
  isRecommended?: boolean
  rating?: number
  sortWeight?: number
}

// 获取机构列表
export const getInstitutions = async (params?: InstitutionQueryParams): Promise<ApiResponse<PageResponse<Institution>>> => {
  const response = await request.get<ApiResponse<PageResponse<Institution>>>('/institutions', {
    params
  })
  return response.data
}

// 获取机构详情
export const getInstitutionById = async (institutionId: number): Promise<ApiResponse<Institution>> => {
  const response = await request.get<ApiResponse<Institution>>(`/institutions/${institutionId}`)
  return response.data
}

// 创建机构
export const createInstitution = async (institution: InstitutionBase): Promise<ApiResponse<Institution>> => {
  const response = await request.post<ApiResponse<Institution>>('/institutions', institution)
  return response.data
}

// 更新机构
export const updateInstitution = async (institution: InstitutionBase): Promise<ApiResponse<Institution>> => {
  if (!institution.id) {
    throw new Error('机构ID不能为空')
  }
  const response = await request.put<ApiResponse<Institution>>(`/institutions/${institution.id}`, institution)
  return response.data
}

// 删除机构
export const deleteInstitution = async (institutionId: number): Promise<ApiResponse<boolean>> => {
  const response = await request.delete<ApiResponse<boolean>>(`/institutions/${institutionId}`)
  return response.data
}

// 批量删除机构
export const batchDeleteInstitutions = async (institutionIds: number[]): Promise<ApiResponse<boolean>> => {
  const response = await request.delete<ApiResponse<boolean>>('/institutions/batch', {
    data: {
      ids: institutionIds
    }
  })
  return response.data
}

// 更新机构状态
export const updateInstitutionStatus = async (institutionIds: number[], status: string): Promise<ApiResponse<boolean>> => {
  const response = await request.put<ApiResponse<boolean>>('/institutions/status', {
    ids: institutionIds,
    status
  })
  return response.data
}

// 更新机构排序权重
export const updateInstitutionSortWeight = async (institutionId: number, sortWeight: number): Promise<ApiResponse<boolean>> => {
  const response = await request.put<ApiResponse<boolean>>(`/institutions/${institutionId}/sort-weight`, {
    sortWeight
  })
  return response.data
}

// 获取机构统计数据
export const getInstitutionStatistics = async (): Promise<ApiResponse<InstitutionStatistics>> => {
  const response = await request.get<ApiResponse<InstitutionStatistics>>('/institutions/statistics')
  return response.data
}

// 获取热门机构
export const getHotInstitutions = async (limit?: number): Promise<ApiResponse<Institution[]>> => {
  const response = await request.get<ApiResponse<Institution[]>>('/institutions/hot', {
    params: { limit }
  })
  return response.data
}

// 获取推荐机构
export const getRecommendedInstitutions = async (limit?: number): Promise<ApiResponse<Institution[]>> => {
  const response = await request.get<ApiResponse<Institution[]>>('/institutions/recommended', {
    params: { limit }
  })
  return response.data
}

// 获取附近的机构 - 暂时保留模拟数据，等待后端实现
export const getNearbyInstitutions = async (latitude: number, longitude: number, radius: number = 5000): Promise<ApiResponse<Institution[]>> => {
  try {
    const response = await request.get<ApiResponse<Institution[]>>('/institutions/nearby', {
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
    const { generateMockNearbyInstitutions } = await import('./mock')
    const mockInstitutions = generateMockNearbyInstitutions()
    // 为每个机构添加距离信息
    mockInstitutions.forEach(institution => {
      institution.distance = Math.floor(Math.random() * radius)
    })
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





