import axios from 'axios'
import { ElMessage } from 'element-plus'
import { getToken } from '@/utils/auth'

// 创建需求服务专用axios实例
const requirementRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_ORDER_API as string,
  timeout: 8000 // 8秒超时
})

// 请求拦截器
requirementRequest.interceptors.request.use(
  (config) => {
    // 添加token
    const token = getToken()
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    // 添加时间戳避免缓存
    config.params = { ...config.params, _t: Date.now() }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器
requirementRequest.interceptors.response.use(
  (response) => {
    const res = response.data
    return res
  },
  (error) => {
    // 处理网络错误
    let errorMessage = '请求失败'
    if (error.response) {
      // 服务器返回了错误状态码
      const status = error.response.status
      switch (status) {
        case 401:
          errorMessage = '未授权，请重新登录'
          // 可以在这里添加跳转登录页的逻辑
          break
        case 403:
          errorMessage = '权限不足'
          break
        case 404:
          errorMessage = '请求资源不存在'
          break
        case 500:
          errorMessage = '服务器内部错误'
          break
        default:
          errorMessage = `请求失败，状态码: ${status}`
      }
    } else if (error.request) {
      // 请求已发送但未收到响应
      errorMessage = '请求超时'
    } else {
      // 设置请求时发生错误
      errorMessage = `请求错误: ${error.message}`
    }
    ElMessage.error(errorMessage)
    return Promise.reject(error)
  }
)

// 需求状态枚举
export enum RequirementStatus {
  DRAFT = 'draft',
  ACTIVE = 'active',
  MATCHED = 'matched',
  COMPLETED = 'completed',
  CANCELLED = 'cancelled'
}

// 位置信息接口
export interface LocationInfo {
  id?: number
  address: string
  latitude?: number
  longitude?: number
  distance?: number
}

// 需求接口
export interface Requirement {
  id?: number
  user_id: number
  title: string
  subject: string
  difficulty: string
  grade: string
  totalHours: number
  lessonDuration: number
  startDate: string
  location: string
  locationInfo?: LocationInfo
  budgetRange: string
  teacherGender: string
  teacherExperience: string
  learningGoals: string
  difficulties: string
  additionalRequirements: string
  contactName: string
  contactPhone: string
  status: RequirementStatus
  created_at?: string
  updated_at?: string
}

// 创建需求参数接口
export interface CreateRequirementParams extends Requirement {
  // 扩展字段（如果有）
}

// 保存草稿参数接口
export interface SaveDraftParams extends Requirement {
  // 扩展字段（如果有）
}

export const requirementAPI = {
  // 创建需求
  createRequirement: (data: CreateRequirementParams) => {
    return requirementRequest<Requirement>({
      url: '/api/v1/requirements',
      method: 'post',
      data
    })
  },

  // 保存草稿
  saveDraft: (data: SaveDraftParams) => {
    return requirementRequest<Requirement>({
      url: '/api/v1/requirements/draft',
      method: 'post',
      data
    })
  },

  // 获取需求列表
  getRequirements: (params: { page: number, pageSize: number, status?: RequirementStatus }) => {
    return requirementRequest<{ list: Requirement[], total: number }>({
      url: '/api/v1/requirements',
      method: 'get',
      params
    })
  },

  // 获取需求详情
  getRequirementDetail: (id: number) => {
    return requirementRequest<Requirement>({
      url: `/api/v1/requirements/${id}`,
      method: 'get'
    })
  },

  // 更新需求
  updateRequirement: (id: number, data: Partial<Requirement>) => {
    return requirementRequest<Requirement>({
      url: `/api/v1/requirements/${id}`,
      method: 'put',
      data
    })
  },

  // 取消需求
  cancelRequirement: (id: number) => {
    return requirementRequest({
      url: `/api/v1/requirements/${id}/cancel`,
      method: 'put'
    })
  }
}