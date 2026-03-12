import request from '../utils/request'

// 任务状态常量
export const TaskStatus = {
  ACTIVE: 'active',
  PAUSED: 'paused',
  COMPLETED: 'completed',
  CANCELLED: 'cancelled'
} as const;

export type TaskStatus = typeof TaskStatus[keyof typeof TaskStatus];

// 任务类型常量
export const TaskType = {
  TUTORING_REQUEST: 'tutoring_request',
  TEACHING_OFFER: 'teaching_offer'
} as const;

export type TaskType = typeof TaskType[keyof typeof TaskType];

// 授课类型常量
export const TeachType = {
  ONE_ON_ONE: 'one_on_one',
  SMALL_GROUP: 'small_group',
  LARGE_LECTURE: 'large_lecture'
} as const;

export type TeachType = typeof TeachType[keyof typeof TeachType];

// 课程类型常量
export const CourseType = {
  SUBJECT_COACHING: 'subject_coaching',
  EXAM_PREPARATION: 'exam_preparation',
  INTEREST_DEVELOPMENT: 'interest_development',
  LANGUAGE_LEARNING: 'language_learning',
  SKILL_TRAINING: 'skill_training',
  OTHER: 'other'
} as const;

export type CourseType = typeof CourseType[keyof typeof CourseType];

// 价格单位常量
export const PriceUnit = {
  PER_HOUR: 'per_hour',
  PER_SESSION: 'per_session',
  TOTAL: 'total'
} as const;

export type PriceUnit = typeof PriceUnit[keyof typeof PriceUnit];

// 申请状态常量
export const ApplicationStatus = {
  PENDING: 'pending',
  ACCEPTED: 'accepted',
  REJECTED: 'rejected',
  CANCELLED: 'cancelled'
} as const;

export type ApplicationStatus = typeof ApplicationStatus[keyof typeof ApplicationStatus];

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
  total_hours?: number  // 添加总课时字段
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

// 申请接口
export interface Application {
  id: number
  task_id: number
  applicant_id: number
  applicant_type: string
  message: string
  price_offer: number
  status: ApplicationStatus
  contact_count: number
  created_at: string
  updated_at: string
  task: {
    id: number
    title: string
  }
  applicant: {
    id: number
    username: string
    avatar: string
  }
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
  payment_methods: string[]
  student_count: number
  requirements: string
  status: TaskStatus
  applications_count: number
  created_at: string
  updated_at: string
  user: UserInfo
  materials?: string[]  // 添加教学材料字段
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

export const taskApi = {
  // 获取任务列表
  getTaskList: (params: {
    page: number
    pageSize: number
    task_type?: TaskType
    subject?: string
    grade?: string
    price_min?: number
    price_max?: number
    location?: string
    status?: TaskStatus
    user_id?: number
  }) => {
    return request.get<{ list: Task[]; total: number }>('/api/v1/tasks', { params })
  },
  
  // 获取任务详情
  getTaskDetail: (id: number) => {
    return request.get<Task>(`/api/v1/tasks/${id}`)
  },
  
  // 获取我发布的任务
  getMyTasks: (params: {
    page: number
    pageSize: number
    status?: TaskStatus
  }) => {
    return request.get<{ list: Task[]; total: number }>('/api/v1/tasks/my', { params })
  },
  
  // 搜索任务
  searchTasks: (params: {
    keyword: string
    task_type?: TaskType
    location?: string
  }) => {
    return request.get<{ list: Task[]; total: number }>('/api/v1/tasks/search', { params })
  },
  
  // 获取推荐任务
  getRecommendedTasks: () => {
    return request.get<{ list: Task[]; total: number }>('/api/v1/tasks/recommend')
  },
  
  // 获取热门任务
  getPopularTasks: () => {
    return request.get<{ list: Task[]; total: number }>('/api/v1/tasks/popular')
  },
  
  // 获取任务统计
  getTaskStats: () => {
    return request.get<any>('/api/v1/tasks/stats')
  },
  
  // 申请任务
  applyTask: (taskId: number, data: {
    task_id: number
    message: string
    price_offer: number
  }) => {
    return request.post<Application>(`/api/v1/tasks/${taskId}/applications`, data)
  },
  
  // 获取任务的申请列表
  getTaskApplications: (taskId: number, params: {
    page: number
    pageSize: number
    status?: ApplicationStatus
  }) => {
    return request.get<{ list: Application[]; total: number }>(`/api/v1/tasks/${taskId}/applications`, { params })
  },
  
  // 获取家教申请列表
  getMyApplications: (params: {
    page: number
    pageSize: number
    status?: ApplicationStatus
  }) => {
    return request.get<{ list: Application[]; total: number }>('/api/v1/applications/my', { params })
  },
  
  // 获取申请详情
  getApplicationDetail: (id: number) => {
    return request.get<Application>(`/api/v1/applications/${id}`)
  },
  
  // 取消申请
  cancelApplication: (id: number) => {
    return request.post<Application>(`/api/v1/applications/${id}/cancel`)
  }
}
