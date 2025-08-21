import request from '@/utils/request'
import type { Task, TaskType, TaskStatus } from './task'
import type { Application, ApplicationStatus } from './application'

// 工作流程状态枚举
export enum WorkflowStatus {
  BROWSE = 'browse',           // 浏览任务
  APPLY = 'apply',             // 申请任务
  WAITING = 'waiting',         // 等待回复
  CONFIRM = 'confirm',         // 确认合作
  WORKING = 'working',         // 开始工作
  COMPLETED = 'completed'      // 完成任务
}

// 任务筛选参数接口
export interface TaskFilterParams {
  keyword?: string
  task_type?: TaskType
  subject?: string
  grade?: string
  price_min?: number
  price_max?: number
  location?: string
  sort_by?: 'created_at_desc' | 'price_asc' | 'price_desc' | 'applications_desc'
  page: number
  pageSize: number
}

// 任务推荐参数接口
export interface TaskRecommendationParams {
  teacher_id: number
  subject?: string
  grade?: string
  location?: string
  price_range?: {
    min: number
    max: number
  }
}

// 申请表单接口
export interface ApplicationFormData {
  task_id: number
  message: string
  experience: string
  plan: string
  price_offer: string
  contact: string
  attachments?: File[]
}

// 合作确认表单接口
export interface CooperationFormData {
  application_id: number
  start_date: string
  end_date: string
  class_time: string
  frequency: string
  duration: string
  location: string
  final_price: string
  special_requirements: string
  agreement_accepted: boolean
}

// 工作安排接口
export interface WorkSchedule {
  id: number
  task_id: number
  application_id: number
  date: string
  start_time: string
  end_time: string
  duration: number
  status: 'scheduled' | 'in_progress' | 'completed' | 'cancelled'
  notes?: string
}

// 工作统计接口
export interface WorkStats {
  total_tasks: number
  completed_tasks: number
  in_progress_tasks: number
  total_hours: number
  total_earnings: number
  success_rate: number
}

// 收藏任务接口
export interface FavoriteTask {
  id: number
  task_id: number
  user_id: number
  created_at: string
  task: Task
}

export const workflowAPI = {
  // 获取任务统计
  getTaskStats: () => {
    return request<{
      total_tasks: number
      active_tasks: number
      new_tasks_today: number
    }>({
      url: '/api/v1/workflow/task-stats',
      method: 'get'
    })
  },

  // 获取推荐任务
  getRecommendedTasks: (params: TaskRecommendationParams) => {
    return request<{ list: Task[], total: number }>({
      url: '/api/v1/workflow/recommended-tasks',
      method: 'get',
      params
    })
  },

  // 筛选任务
  filterTasks: (params: TaskFilterParams) => {
    return request<{ list: Task[], total: number }>({
      url: '/api/v1/workflow/filter-tasks',
      method: 'get',
      params
    })
  },

  // 获取收藏任务
  getFavoriteTasks: (params: { page: number, pageSize: number }) => {
    return request<{ list: FavoriteTask[], total: number }>({
      url: '/api/v1/workflow/favorite-tasks',
      method: 'get',
      params
    })
  },

  // 添加收藏任务
  addFavoriteTask: (taskId: number) => {
    return request<FavoriteTask>({
      url: '/api/v1/workflow/favorite-tasks',
      method: 'post',
      data: { task_id: taskId }
    })
  },

  // 移除收藏任务
  removeFavoriteTask: (taskId: number) => {
    return request({
      url: `/api/v1/workflow/favorite-tasks/${taskId}`,
      method: 'delete'
    })
  },

  // 提交申请
  submitApplication: (data: ApplicationFormData) => {
    const formData = new FormData()
    formData.append('task_id', data.task_id.toString())
    formData.append('message', data.message)
    formData.append('experience', data.experience)
    formData.append('plan', data.plan)
    formData.append('price_offer', data.price_offer)
    formData.append('contact', data.contact)
    
    if (data.attachments) {
      data.attachments.forEach((file, index) => {
        formData.append(`attachments[${index}]`, file)
      })
    }

    return request<Application>({
      url: '/api/v1/workflow/applications',
      method: 'post',
      data: formData,
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    })
  },

  // 获取申请状态
  getApplicationStatus: (applicationId: number) => {
    return request<{
      status: ApplicationStatus
      timeline: Array<{
        step: string
        status: 'completed' | 'current' | 'pending'
        timestamp: string
        description: string
      }>
    }>({
      url: `/api/v1/workflow/applications/${applicationId}/status`,
      method: 'get'
    })
  },

  // 获取我的申请列表
  getMyApplications: (params: { page: number, pageSize: number, status?: ApplicationStatus }) => {
    return request<{ list: Application[], total: number }>({
      url: '/api/v1/workflow/my-applications',
      method: 'get',
      params
    })
  },

  // 取消申请
  cancelApplication: (applicationId: number, reason: string) => {
    return request({
      url: `/api/v1/workflow/applications/${applicationId}/cancel`,
      method: 'post',
      data: { reason }
    })
  },

  // 确认合作
  confirmCooperation: (data: CooperationFormData) => {
    return request<{
      cooperation_id: number
      status: 'confirmed'
      next_steps: string[]
    }>({
      url: '/api/v1/workflow/confirm-cooperation',
      method: 'post',
      data
    })
  },

  // 获取工作安排
  getWorkSchedule: (params: { 
    start_date: string, 
    end_date: string,
    status?: string 
  }) => {
    return request<{ list: WorkSchedule[], total: number }>({
      url: '/api/v1/workflow/work-schedule',
      method: 'get',
      params
    })
  },

  // 获取今日任务
  getTodayTasks: () => {
    const today = new Date().toISOString().split('T')[0]
    return request<{ list: WorkSchedule[], total: number }>({
      url: '/api/v1/workflow/today-tasks',
      method: 'get',
      params: { date: today }
    })
  },

  // 更新任务状态
  updateTaskStatus: (scheduleId: number, status: string, notes?: string) => {
    return request<WorkSchedule>({
      url: `/api/v1/workflow/work-schedule/${scheduleId}/status`,
      method: 'put',
      data: { status, notes }
    })
  },

  // 获取工作统计
  getWorkStats: (params: { start_date: string, end_date: string }) => {
    return request<WorkStats>({
      url: '/api/v1/workflow/work-stats',
      method: 'get',
      params
    })
  },

  // 分享任务
  shareTask: (taskId: number, platform: 'wechat' | 'qq' | 'weibo') => {
    return request<{ share_url: string, qr_code?: string }>({
      url: '/api/v1/workflow/share-task',
      method: 'post',
      data: { task_id: taskId, platform }
    })
  },

  // 获取推荐设置
  getRecommendationSettings: () => {
    return request<{
      subjects: string[]
      grades: string[]
      price_range: { min: number, max: number }
      location_preference: string
      availability: string[]
    }>({
      url: '/api/v1/workflow/recommendation-settings',
      method: 'get'
    })
  },

  // 更新推荐设置
  updateRecommendationSettings: (settings: {
    subjects?: string[]
    grades?: string[]
    price_range?: { min: number, max: number }
    location_preference?: string
    availability?: string[]
  }) => {
    return request({
      url: '/api/v1/workflow/recommendation-settings',
      method: 'put',
      data: settings
    })
  }
}
