import request from '../utils/request'
import axios from 'axios'

// 创建 AI 服务的 axios 实例
const aiService = axios.create({
  baseURL: import.meta.env.VITE_AI_API_BASE_URL || 'http://localhost:8099',
  timeout: 600000, // 10分钟
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  }
})

// AI 任务数据接口
export interface AITaskData {
  taskName: string
  taskType: string
  teachingMethod: string
  courseType: string
  subject: string
  grade: string
  difficulty: string
  studentCount: number
  rewardAmount: number
  priceUnit: string
  startDate: string
  endDate: string
  classDuration: number
  classFrequency: string
  classTime: string
  classAddress: string
  taskDescription: string
  taskRequirements: string
  paymentMethod: string
  teachingGoal: string
  teachingApproach: string
  teachingPromise: string
  [key: string]: any
}

// 任务状态枚举
export const TaskStatus = {
  ACTIVE: 'active',
  PAUSED: 'paused',
  COMPLETED: 'completed',
  CANCELLED: 'cancelled'
} as const

export type TaskStatus = typeof TaskStatus[keyof typeof TaskStatus]

// 任务类型枚举
export const TaskType = {
  TUTORING_REQUEST: 'tutoring_request',
  TEACHING_OFFER: 'teaching_offer'
} as const

export type TaskType = typeof TaskType[keyof typeof TaskType]

// 授课类型枚举
export const TeachType = {
  ONE_ON_ONE: 'one_on_one',
  SMALL_GROUP: 'small_group',
  LARGE_LECTURE: 'large_lecture'
} as const

export type TeachType = typeof TeachType[keyof typeof TeachType]

// 课程类型枚举
export const CourseType = {
  SUBJECT_COACHING: 'subject_coaching',
  EXAM_PREPARATION: 'exam_preparation',
  INTEREST_DEVELOPMENT: 'interest_development',
  LANGUAGE_LEARNING: 'language_learning',
  SKILL_TRAINING: 'skill_training',
  OTHER: 'other'
} as const

export type CourseType = typeof CourseType[keyof typeof CourseType]

// 价格单位枚举
export const PriceUnit = {
  PER_HOUR: 'per_hour',
  PER_SESSION: 'per_session',
  TOTAL: 'total'
} as const

export type PriceUnit = typeof PriceUnit[keyof typeof PriceUnit]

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
  unit: PriceUnit
}

// 用户信息接口
export interface UserInfo {
  id: number
  username: string
  nickname?: string
  avatar_url?: string
  role: string
}

// 任务接口
export interface Task {
  id: number
  user_id: number
  task_type: TaskType
  teach_type: TeachType
  course_type: CourseType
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
  user: UserInfo
}

// 创建任务参数接口
export interface CreateTaskParams {
  task_type: TaskType
  teach_type: TeachType
  course_type: CourseType
  title: string
  description: string
  subject: string
  grade: string
  level: string
  location: Location
  schedule: Schedule
  price: Price
  student_count: number
  requirements: string
}

// 更新任务参数接口
export interface UpdateTaskParams {
  task_type?: TaskType
  teach_type?: TeachType
  course_type?: CourseType
  title?: string
  description?: string
  subject?: string
  grade?: string
  location?: Location
  schedule?: Schedule
  price?: Price
  student_count?: number
  requirements?: string
}

// 切换任务状态参数接口
export interface ChangeTaskStatusParams {
  status: TaskStatus
  reason?: string
}

export const taskAPI = {
  // 创建任务
  createTask: (data: CreateTaskParams) => {
    return request.post<Task>('/api/v1/tasks', data)
  },

  // 获取任务列表
  getTasks: (params?: {
    page?: number
    limit?: number
    search?: string
    status?: TaskStatus
    task_type?: TaskType
    subject?: string
    grade?: string
  }) => {
    return request.get<{ list: Task[], total: number }>('/api/v1/tasks', { params })
  },

  // 获取任务详情
  getTaskDetail: (id: string) => {
    return request.get<Task>(`/api/v1/tasks/${id}`)
  },

  // 更新任务
  updateTask: (id: string, data: UpdateTaskParams) => {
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
        duration: data.schedule.duration || 30, // 默认30分钟
        frequency: data.schedule.frequency || 'weekly', // 默认每周
        preferred_times: data.schedule.preferred_times || ['周六下午']
      } : undefined,
      price: data.price ? {
        amount: data.price.amount || 0,
        unit: data.price.unit || PriceUnit.PER_HOUR // 默认按小时计费
      } : undefined
    };

    return request.put<Task>(`/api/v1/tasks/${id}`, processedData)
  },

  // 删除任务
  deleteTask: (id: string) => {
    return request.delete(`/api/v1/tasks/${id}`)
  },

  // 切换任务状态
  changeTaskStatus: (id: string, data: ChangeTaskStatusParams) => {
    return request.post(`/api/v1/tasks/${id}/status`, data)
  },

  // 获取我发布的任务
  getMyTasks: (params?: {
    page?: number
    pageSize?: number
    status?: TaskStatus
  }) => {
    return request.get<{ list: Task[], total: number }>('/api/v1/tasks/my', { params })
  },

  // 获取任务统计
  getTaskStats: () => {
    return request('/api/v1/tasks/stats')
  },

  // 获取任务申请列表
  getTaskApplications: (taskId: string, params?: { page?: number; pageSize?: number }) => {
    return request.get(`/api/v1/tasks/${taskId}/applications`, {
      params: {
        page: params?.page || 1,
        pageSize: params?.pageSize || 10
      }
    })
  },

  // 批准任务申请
  approveApplication: (_taskId: string, applicationId: string) => {
    return request.post(`/api/v1/applications/${applicationId}/handle`, {
      action: 'accept'
    })
  },

  // 拒绝任务申请
  rejectApplication: (_taskId: string, applicationId: string) => {
    return request.post(`/api/v1/applications/${applicationId}/handle`, {
      action: 'reject',
      message: '不符合要求'
    })
  },

  // AI 任务转 JSON
  taskToJson: async (naturalLanguage: string, model?: string) => {
    try {
      const requestData: any = {
        natural_language: naturalLanguage
      }
      if (model) {
        requestData.model = model
      }
      const response = await aiService.post<{ code: number; message: string; data: AITaskData }>('/api/v1/tools/task-to-json', requestData)
      return response.data
    } catch (error: any) {
      console.error('AI 接口调用失败:', error)
      throw new Error(error.response?.data?.message || error.message || 'AI 解析失败，请稍后重试')
    }
  }
}