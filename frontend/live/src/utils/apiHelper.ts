/**
 * API响应数据统一处理工具类
 * 根据API数据结构处理规范，统一处理API响应数据
 */

// 标准API响应格式接口
export interface StandardApiResponse<T = any> {
  code: number
  message: string
  data: T
  timestamp?: string
}

// 分页响应格式接口
export interface PaginationApiResponse<T = any> {
  code: number
  message: string
  data: {
    list?: T[]
    rooms?: T[]
    viewers?: T[]
    chats?: T[]
    pagination: {
      page: number
      page_size: number
      total: number
    }
  }
  timestamp?: string
}

/**
 * 提取API响应中的实际数据
 * 根据API数据结构处理规范，访问路径应为response.data.data
 * @param response API响应对象
 * @returns 实际数据
 */
export function extractApiData<T>(response: StandardApiResponse<T>): T {
  // 如果response已经是被axios拦截器处理过的数据，直接返回data字段
  if (response && typeof response === 'object' && 'data' in response) {
    return response.data as T
  }
  
  // 兼容处理：如果response本身就是数据
  return response as T
}

/**
 * 提取分页API响应中的列表数据
 * @param response 分页API响应对象
 * @param listKey 列表数据的键名（如'rooms', 'viewers', 'chats'等）
 * @returns 列表数据和分页信息
 */
export function extractPaginationData<T>(
  response: PaginationApiResponse<T>,
  listKey: 'rooms' | 'viewers' | 'chats' | 'list' = 'list'
): {
  list: T[]
  pagination: {
    page: number
    page_size: number
    total: number
  }
} {
  const data = extractApiData(response)
  
  return {
    list: (data as any)?.[listKey] || [],
    pagination: (data as any)?.pagination || { page: 1, page_size: 20, total: 0 }
  }
}

/**
 * 检查API响应是否成功
 * @param response API响应对象
 * @returns 是否成功
 */
export function isApiSuccess(response: StandardApiResponse): boolean {
  return response.code === 200 || response.code === 204
}

/**
 * 获取API错误信息
 * @param response API响应对象
 * @returns 错误信息
 */
export function getApiErrorMessage(response: StandardApiResponse): string {
  return response.message || '请求失败'
}

/**
 * 创建标准API错误
 * @param message 错误信息
 * @param code 错误码
 * @returns 标准错误对象
 */
export function createApiError(message: string, code: number = 500): Error {
  const error = new Error(message) as any
  error.code = code
  return error
}

/**
 * 统一处理API响应
 * 这个函数应该在axios响应拦截器中使用
 * @param response axios响应对象
 * @returns 处理后的响应数据
 */
export function handleApiResponse(response: any): any {
  const res = response.data
  
  // 检查HTTP状态码和业务状态码
  if (response.status >= 400 || (res.code && res.code !== 200 && res.code !== 204)) {
    throw createApiError(res.message || '请求失败', res.code || response.status)
  }
  
  return res
}

/**
 * 日志记录工具
 * 用于调试API调用
 */
export const ApiLogger = {
  logRequest: (url: string, params?: any) => {
    console.log(`[API请求] ${url}`, params)
  },
  
  logResponse: (url: string, response: any) => {
    console.log(`[API响应] ${url}`, response)
  },
  
  logError: (url: string, error: any) => {
    console.error(`[API错误] ${url}`, error)
  }
}

