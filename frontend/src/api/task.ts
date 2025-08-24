import request from '@/utils/request'

// 任务状态枚举
export enum TaskStatus {
  ACTIVE = 'active',
  PAUSED = 'paused',
  COMPLETED = 'completed',
  CANCELLED = 'cancelled'
}

// 任务类型枚举
export enum TaskType {
  TUTORING_REQUEST = 'tutoring_request',
  TEACHING_OFFER = 'teaching_offer'
}

// 授课类型枚举
export enum TeachType {
  ONE_ON_ONE = 'one_on_one',
  SMALL_GROUP = 'small_group',
  LARGE_LECTURE = 'large_lecture'
}

// 课程类型枚举
export enum CourseType {
  SUBJECT_COACHING = 'subject_coaching',
  EXAM_PREPARATION = 'exam_preparation',
  INTEREST_DEVELOPMENT = 'interest_development',
  LANGUAGE_LEARNING = 'language_learning',
  SKILL_TRAINING = 'skill_training',
  OTHER = 'other'
}

// 价格单位枚举
export enum PriceUnit {
  PER_HOUR = 'per_hour',
  PER_SESSION = 'per_session',
  TOTAL = 'total'
}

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

// 批量操作任务参数接口
export interface BatchTaskParams {
  task_ids: number[]
  action: 'pause' | 'activate' | 'delete'
  reason?: string
}

// 任务统计接口
export interface TaskStats {
  total_tasks: number
  active_tasks: number
  completed_tasks: number
  applications_received: number
  success_rate: number
}

// 教师接单统计接口
export interface TeacherTaskStats {
  availableTasks: number
  appliedTasks: number
  inProgressTasks: number
  completedTasks: number
}

export const taskAPI = {
  // 创建任务
  createTask: (data: CreateTaskParams) => {
    return request<Task>({
      url: '/api/v1/tasks',
      method: 'post',
      data
    })
  },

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
    return request<{ list: Task[], total: number }>({
      url: '/api/v1/tasks',
      method: 'get',
      params
    })
  },

  // 获取任务详情
  getTaskDetail: (id: number) => {
    return request<Task>({
      url: `/api/v1/tasks/${id}`,
      method: 'get'
    })
  },

  // 更新任务
  updateTask: (id: number, data: UpdateTaskParams) => {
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

    return request<Task>({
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

  // 切换任务状态
  changeTaskStatus: (id: number, data: ChangeTaskStatusParams) => {
    return request({
      url: `/api/v1/tasks/${id}/status`,
      method: 'post',
      data
    })
  },

  // 获取我发布的任务
  getMyTasks: (params: {
    page: number
    pageSize: number
    status?: TaskStatus
  }) => {
    return request<{ list: Task[], total: number }>({
      url: '/api/v1/tasks/my',
      method: 'get',
      params
    })
  },

  // 获取任务统计
  getTaskStats: () => {
    return request<TaskStats>({
      url: '/api/v1/tasks/stats',
      method: 'get'
    })
  },
  
  // 获取教师接单统计数据
  getTeacherTaskStats: (params: {
    task_type?: TaskType
    subject?: string
    grade?: string
    price_min?: number
    price_max?: number
    location?: string
    status?: TaskStatus
  }) => {
    return request<TeacherTaskStats>({
      url: '/api/v1/tasks/teacher/stats',
      method: 'get',
      params
    })
  },

  // 搜索任务
  searchTasks: (params: {
    keyword: string
    task_type?: TaskType
    location?: string
  }) => {
    return request<{ list: Task[], total: number }>({
      url: '/api/v1/tasks/search',
      method: 'get',
      params
    })
  },

  // 获取推荐任务
  getRecommendedTasks: () => {
    return request<{ list: Task[], total: number }>({
      url: '/api/v1/tasks/recommend',
      method: 'get'
    })
  },

  // 获取热门任务
  getPopularTasks: () => {
    return request<{ list: Task[], total: number }>({
      url: '/api/v1/tasks/popular',
      method: 'get'
    })
  },

  // 批量操作任务
  batchTaskOperation: (data: BatchTaskParams) => {
    return request({
      url: '/api/v1/tasks/batch',
      method: 'post',
      data
    })
  }
}