import request from '@/utils/request'

// 任务类型枚举 - 与task-service DTO保持一致
export enum TaskType {
  TUTORING_REQUEST = 'tutoring_request',
  TEACHING_OFFER = 'teaching_offer'
}

// 任务状态枚举
export enum TaskStatus {
  ACTIVE = 'active',
  PAUSED = 'paused',
  COMPLETED = 'completed',
  CANCELLED = 'cancelled'
}

// 价格单位枚举
export enum PriceUnit {
  PER_HOUR = 'per_hour',
  PER_SESSION = 'per_session',
  TOTAL = 'total'
}

// 申请状态枚举
export enum ApplicationStatus {
  PENDING = 'pending',
  ACCEPTED = 'accepted',
  REJECTED = 'rejected',
  CANCELLED = 'cancelled'
}

// 地理位置接口 - 与task-service DTO保持一致
export interface LocationDTO {
  address: string
  latitude: number
  longitude: number
  radius?: number
}

// 时间安排接口
export interface ScheduleDTO {
  start_date: string
  end_date: string
  duration: number
  frequency: 'weekly' | 'daily' | 'monthly' | 'once'
  preferred_times: string[]
}

// 价格接口
export interface PriceDTO {
  amount: number
  unit: PriceUnit
}

// 用户响应接口
export interface UserResponse {
  id: number
  username: string
  email: string
  phone: string
  avatar: string
  role: string
}

// 任务响应接口 - 与task-service TaskResponse保持一致
export interface TaskResponse {
  id: number
  user_id: number
  task_type: TaskType
  title: string
  description: string
  subject: string
  grade: string
  location: LocationDTO
  schedule: ScheduleDTO
  price: PriceDTO
  student_count: number
  requirements: string
  status: TaskStatus
  applications_count: number
  created_at: string
  updated_at: string
  user?: UserResponse
}

// 任务列表响应接口
export interface TaskListResponse {
  list: TaskResponse[]
  total: number
  page: number
  pageSize: number
}

// 创建任务请求接口 - 与task-service CreateTaskRequest保持一致
export interface CreateTaskRequest {
  task_type: TaskType
  title: string
  description: string
  subject: string
  grade: string
  location: LocationDTO
  schedule: ScheduleDTO
  price: PriceDTO
  student_count: number
  requirements?: string
}

// 更新任务请求接口 - 与task-service UpdateTaskRequest保持一致
export interface UpdateTaskRequest {
  title?: string
  description?: string
  subject?: string
  grade?: string
  location?: LocationDTO
  schedule?: ScheduleDTO
  price?: PriceDTO
  student_count?: number
  requirements?: string
}

// 更新任务状态请求接口
export interface UpdateTaskStatusRequest {
  status: TaskStatus
  reason?: string
}

// 任务查询参数接口
export interface TaskQueryParams {
  page?: number
  pageSize?: number
  task_type?: TaskType
  subject?: string
  grade?: string
  price_min?: number
  price_max?: number
  lat?: number
  lng?: number
  radius?: number
  status?: TaskStatus
  keyword?: string
  sort_by?: 'created_at' | 'price' | 'distance'
  sort_order?: 'asc' | 'desc'
}

// 申请相关接口
export interface CreateApplicationRequest {
  task_id: number
  message: string
  price_offer?: number
}

export interface ApplicationResponse {
  id: number
  task_id: number
  applicant_id: number
  applicant_type: string
  message: string
  price_offer?: number
  status: ApplicationStatus
  contact_count: number
  created_at: string
  updated_at: string
  task?: TaskResponse
  applicant?: UserResponse
}

export interface ApplicationListResponse {
  list: ApplicationResponse[]
  total: number
  page: number
  pageSize: number
}

export interface ApplicationQueryParams {
  page?: number
  pageSize?: number
  status?: ApplicationStatus
  task_type?: TaskType
}

// 任务统计接口
export interface TaskStatsResponse {
  total_tasks: number
  active_tasks: number
  completed_tasks: number
  applications_received: number
  success_rate: number
}

// 批量任务操作请求接口
export interface BatchTaskActionRequest {
  task_ids: number[]
  action: 'pause' | 'resume' | 'cancel'
  reason?: string
}

// 处理申请请求接口
export interface HandleApplicationRequest {
  action: 'accept' | 'reject'
  message?: string
}

// 联系申请人请求接口
export interface ContactApplicationRequest {
  message: string
}

// Task Service API - 完整的任务服务接口
export const taskServiceAPI = {
  // ===== 任务管理相关接口 =====

  // 创建任务
  createTask: (data: CreateTaskRequest) => {
    return request<TaskResponse>({
      url: '/api/v1/tasks',
      method: 'post',
      data
    })
  },

  // 获取任务列表
  getTaskList: (params: TaskQueryParams) => {
    return request<TaskListResponse>({
      url: '/api/v1/tasks',
      method: 'get',
      params
    })
  },

  // 获取任务详情
  getTaskDetail: (id: number) => {
    return request<TaskResponse>({
      url: `/api/v1/tasks/${id}`,
      method: 'get'
    })
  },

  // 更新任务
  updateTask: (id: number, data: UpdateTaskRequest) => {
    // 添加默认值处理
    const processedData = {
      ...data,
      location: data.location ? {
        address: data.location.address || '',
        latitude: data.location.latitude || 39.9042, // 默认北京坐标
        longitude: data.location.longitude || 116.4074, // 默认北京坐标
        radius: data.location.radius || 5 // 默认5公里服务半径
      } : undefined,
      schedule: data.schedule ? {
        start_date: data.schedule.start_date || new Date().toISOString().split('T')[0],
        end_date: data.schedule.end_date || new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
        duration: data.schedule.duration || 30, // 默认30分钟，满足后端最小值验证
        frequency: data.schedule.frequency || 'weekly', // 默认每周
        preferred_times: data.schedule.preferred_times || ['周六下午']
      } : undefined,
      price: data.price ? {
        amount: data.price.amount || 0,
        unit: data.price.unit || 'per_hour' // 默认按小时计费
      } : undefined
    };

    return request<TaskResponse>({
      url: `/api/v1/tasks/${id}`,
      method: 'put',
      data: processedData
    })
  },

  // 删除任务
  deleteTask: (id: number) => {
    return request({
      url: `/api/v1/tasks/${id}`,
      method: 'delete'
    })
  },

  // 更新任务状态
  updateTaskStatus: (id: number, data: UpdateTaskStatusRequest) => {
    return request({
      url: `/api/v1/tasks/${id}/status`,
      method: 'post',
      data
    })
  },

  // 获取我发布的任务
  getMyTasks: (params: TaskQueryParams) => {
    return request<TaskListResponse>({
      url: '/api/v1/tasks/my',
      method: 'get',
      params
    })
  },

  // 获取任务统计
  getTaskListtats: () => {
    return request<TaskStatsResponse>({
      url: '/api/v1/tasks/stats',
      method: 'get'
    })
  },

  // 搜索任务
  searchTasks: (params: TaskQueryParams & { keyword: string }) => {
    return request<TaskListResponse>({
      url: '/api/v1/tasks/search',
      method: 'get',
      params
    })
  },

  // 获取推荐任务
  getRecommendedTasks: (params?: { limit?: number }) => {
    return request<TaskListResponse>({
      url: '/api/v1/tasks/recommend',
      method: 'get',
      params
    })
  },

  // 获取热门任务
  getPopularTasks: (params?: { limit?: number }) => {
    return request<TaskListResponse>({
      url: '/api/v1/tasks/popular',
      method: 'get',
      params
    })
  },

  // 批量更新任务状态
  batchUpdateTaskStatus: (data: BatchTaskActionRequest) => {
    return request({
      url: '/api/v1/tasks/batch',
      method: 'post',
      data
    })
  },

  // ===== 申请管理相关接口 =====

  // 创建申请
  createApplication: (data: CreateApplicationRequest) => {
    return request<ApplicationResponse>({
      url: `/api/v1/tasks/${data.task_id}/applications`,
      method: 'post',
      data: {
        message: data.message,
        price_offer: data.price_offer
      }
    })
  },

  // 获取任务的申请列表
  getTaskApplications: (taskId: number, params: ApplicationQueryParams) => {
    return request<ApplicationListResponse>({
      url: `/api/v1/tasks/${taskId}/applications`,
      method: 'get',
      params
    })
  },

  // 获取我的申请列表
  getMyApplications: (params: ApplicationQueryParams) => {
    return request<ApplicationListResponse>({
      url: '/api/v1/applications/my',
      method: 'get',
      params
    })
  },

  // 获取申请详情
  getApplicationDetail: (id: number) => {
    return request<ApplicationResponse>({
      url: `/api/v1/applications/${id}`,
      method: 'get'
    })
  },

  // 处理申请（接受/拒绝）
  handleApplication: (id: number, data: HandleApplicationRequest) => {
    return request({
      url: `/api/v1/applications/${id}/handle`,
      method: 'post',
      data
    })
  },

  // 取消申请
  cancelApplication: (id: number) => {
    return request({
      url: `/api/v1/applications/${id}/cancel`,
      method: 'post'
    })
  },

  // 联系申请人
  contactApplicant: (id: number, data: ContactApplicationRequest) => {
    return request({
      url: `/api/v1/applications/${id}/contact`,
      method: 'post',
      data
    })
  }
}

// 兼容旧版本的导出
export default taskServiceAPI