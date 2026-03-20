import request from '@/utils/request'
import { TaskStatus } from './task'

// 地理位置接口
export interface Location {
  address: string
  latitude: number
  longitude: number
  radius?: number
  location_type?: string
}

// 任务日程接口
export interface Schedule {
  start_date: string
  end_date: string
  duration: number
  frequency: string
  preferred_times: string[]
}

// 价格接口
export interface Price {
  amount: number
  unit: string
}

// 任务接口
export interface Task {
  id: number
  user_id: number
  task_type: string
  teach_type: string
  course_type: string
  title: string
  description: string
  subject: string
  grade: string
  level: string
  objectives: string
  teaching_methods: string
  commitments: string
  location: Location
  schedule: Schedule
  price: Price
  student_count: number
  requirements: string
  status: TaskStatus
  applications_count: number
  created_at: string
  updated_at: string
  user: any
}

// 任务列表响应接口
export interface TaskListResponse {
  list: Task[]
  total: number
  page: number
  size: number
}

// 任务统计接口
export interface AdminTaskStats {
  total_tasks: number
  active_tasks: number
  paused_tasks: number
  completed_tasks: number
  cancelled_tasks: number
}

// 任务管理 API
export const taskAdminAPI = {
  // 获取所有任务（分页）
  getTasks: (params: {
    page: number
    pageSize: number
    status?: string
    keyword?: string
    subject?: string
  }) => {
    return request<{
      code: number
      message: string
      data: TaskListResponse
    }>({
      url: '/api/v1/tasks/admin',
      method: 'get',
      params
    })
  },

  // 获取任务详情
  getTaskDetail: (id: number) => {
    return request<{
      code: number
      message: string
      data: Task
    }>({
      url: `/api/v1/tasks/admin/${id}`,
      method: 'get'
    })
  },

  // 更新任务状态
  updateTaskStatus: (id: number, data: {
    status: TaskStatus
  }) => {
    return request<{
      code: number
      message: string
      data: Task
    }>({
      url: `/api/v1/tasks/admin/${id}/status`,
      method: 'post',
      data
    })
  },

  // 删除任务
  deleteTask: (id: number) => {
    return request<{
      code: number
      message: string
      data: null
    }>({
      url: `/api/v1/tasks/admin/${id}`,
      method: 'delete'
    })
  },

  // 获取任务统计
  getTaskStats: () => {
    return request<{
      code: number
      message: string
      data: AdminTaskStats
    }>({
      url: '/api/v1/tasks/admin/stats',
      method: 'get'
    })
  }
}
