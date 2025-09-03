import axios from 'axios'
import { ElMessage } from 'element-plus'

// 创建日志服务专用axios实例
const logRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_API_BASE_URL,
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  }
})

// 请求拦截器
logRequest.interceptors.request.use(
  (config) => {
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
    console.error('Log request error:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器
logRequest.interceptors.response.use(
  (response) => {
    const res = response.data
    if (res.code !== 200 && res.code !== 204) {
      ElMessage.error(res.message || '日志请求失败')
      return Promise.reject(new Error(res.message || '日志请求失败'))
    }
    return res
  },
  (error) => {
    console.error('Log response error:', error)
    let errorMessage = '日志网络错误'
    if (error.response) {
      const status = error.response.status
      if (status === 401) {
        errorMessage = '认证失败，请重新登录'
      } else if (status === 403) {
        errorMessage = '权限不足'
      } else if (status === 404) {
        errorMessage = '请求资源不存在'
      } else {
        errorMessage = error.response.data?.message || '服务器错误'
      }
    }
    ElMessage.error(errorMessage)
    return Promise.reject(error)
  }
)

// 日志数据接口
export interface LogItem {
  id: number
  timestamp: string
  level: string
  service: string
  message: string
  file: string
  line: number
  details: Record<string, any>
}

// 日志列表响应接口
export interface LogListResponse {
  code: number
  message: string
  items: LogItem[]
  total: number
}

// 日志详情响应接口
export interface LogDetailResponse {
  code: number
  message: string
  data: LogItem
}

// 日志查询参数接口
export interface LogQueryParams {
  page?: number
  pageSize?: number
  level?: string
  service?: string
  startDate?: string
  endDate?: string
}

export const logAPI = {
  // 获取日志列表
  getAdminLogs: (params: LogQueryParams) => {
    return logRequest<LogListResponse>({
      url: '/api/v1/admin/logs',
      method: 'get',
      params
    })
  },
  
  // 获取日志详情
  getLogDetail: (logId: number) => {
    return logRequest<LogDetailResponse>({
      url: `/api/v1/admin/logs/${logId}`,
      method: 'get'
    })
  }
}

export default logAPI