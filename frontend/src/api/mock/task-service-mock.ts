// 定义所需的枚举类型
export enum TaskType {
  TUTORING_REQUEST = 'TUTORING_REQUEST',
  TEACHING_OFFER = 'TEACHING_OFFER'
}

export enum TaskStatus {
  ACTIVE = 'ACTIVE',
  PAUSED = 'PAUSED',
  CANCELLED = 'CANCELLED',
  COMPLETED = 'COMPLETED'
}

export enum ApplicationStatus {
  PENDING = 'PENDING',
  ACCEPTED = 'ACCEPTED',
  REJECTED = 'REJECTED',
  CANCELLED = 'CANCELLED'
}

export enum InterviewStatus {
  PENDING = 'PENDING',
  SCHEDULED = 'SCHEDULED',
  COMPLETED = 'COMPLETED',
  CANCELLED = 'CANCELLED'
}

export enum InterviewType {
  ONLINE = 'ONLINE',
  OFFLINE = 'OFFLINE'
}

export enum PriceUnit {
  PER_HOUR = 'per_hour',
  PER_SESSION = 'per_session',
  TOTAL = 'total'
}

export enum LocationType {
  ONLINE = 'ONLINE',
  OFFLINE = 'OFFLINE'
}

export enum TransactionType {
  TUTORING = 'TUTORING',
  COURSE = 'COURSE'
}

export enum TransactionStatus {
  CONFIRMED = 'CONFIRMED',
  COMPLETED = 'COMPLETED',
  CANCELLED = 'CANCELLED',
  PENDING = 'PENDING'
}

export enum PaymentMethod {
  WECHAT = 'WECHAT',
  ALIPAY = 'ALIPAY',
  BANK_TRANSFER = 'BANK_TRANSFER'
}

// 定义所需的接口
export interface TaskResponse {
  id: number;
  user_id: number;
  task_type: TaskType | string;
  title: string;
  description: string;
  subject: string;
  grade: string;
  location: {
    address: string;
    latitude: number;
    longitude: number;
    radius?: number;
  };
  schedule: {
    start_date: string;
    end_date: string;
    duration: number;
    frequency: string;
    preferred_times: string[];
  };
  price: {
    amount: number;
    unit: PriceUnit | string;
  };
  student_count: number;
  requirements: string;
  status: TaskStatus | string;
  applications_count: number;
  created_at: string;
  updated_at: string;
  user: {
    id: number;
    username: string;
    email: string;
    phone: string;
    avatar: string;
    role: string;
  };
}

export interface TaskListResponse {
  list: TaskResponse[];
  total: number;
  page: number;
  pageSize: number;
}

export interface CreateTaskRequest {
  task_type: TaskType;
  title: string;
  description: string;
  subject: string;
  grade: string;
  location: {
    address: string;
    latitude: number;
    longitude: number;
    radius?: number;
  };
  schedule: {
    start_date: string;
    end_date: string;
    duration: number;
    frequency: string;
    preferred_times: string[];
  };
  price: {
    amount: number;
    unit: PriceUnit;
  };
  student_count: number;
  requirements: string;
}

export interface UpdateTaskRequest {
  title?: string;
  description?: string;
  subject?: string;
  grade?: string;
  location?: {
    address: string;
    latitude: number;
    longitude: number;
    radius?: number;
  };
  schedule?: {
    start_date: string;
    end_date: string;
    duration: number;
    frequency: string;
    preferred_times: string[];
  };
  price?: {
    amount: number;
    unit: PriceUnit;
  };
  student_count?: number;
  requirements?: string;
}

export interface TaskQueryParams {
  page?: number;
  pageSize?: number;
  status?: TaskStatus;
  task_type?: TaskType;
  subject?: string;
  grade?: string;
  location?: string;
  price_min?: number;
  price_max?: number;
  keyword?: string;
  sort_by?: string;
  sort_order?: 'asc' | 'desc';
}

export interface TaskStatsResponse {
  total_tasks: number;
  active_tasks: number;
  completed_tasks: number;
  applications_received: number;
  interviews_scheduled: number;
  transactions_created: number;
  success_rate: number;
}

export interface ApplicationResponse {
  id: number;
  task_id: number;
  applicant_id: number;
  applicant_type: string;
  message: string;
  price_offer?: number;
  status: ApplicationStatus | string;
  contact_count: number;
  created_at: string;
  updated_at: string;
  task: TaskResponse;
  applicant: {
    id: number;
    username: string;
    email: string;
    phone: string;
    avatar: string;
    role: string;
  };
}

export interface ApplicationListResponse {
  list: ApplicationResponse[];
  total: number;
  page: number;
  pageSize: number;
}

export interface ApplicationQueryParams {
  page?: number;
  pageSize?: number;
  status?: ApplicationStatus;
}

// 模拟任务数据
const mockTasks: TaskResponse[] = [
  {
    id: 1,
    user_id: 101,
    task_type: 'TUTORING_REQUEST' as const,
    title: '初中数学家教',
    description: '需要一位有经验的老师辅导初中数学，每周两次课，重点讲解几何和代数',
    subject: '数学',
    grade: '初中',
    location: {
      address: '上海市浦东新区张江高科技园区',
      latitude: 31.2304,
      longitude: 121.4737,
      radius: 5000
    },
    schedule: {
      start_date: '2024-01-15',
      end_date: '2024-06-15',
      duration: 120,
      frequency: 'weekly',
      preferred_times: ['周一 19:00-21:00', '周四 19:00-21:00']
    },
    price: {
      amount: 200,
      unit: 'per_hour' as const
    },
    student_count: 1,
    requirements: '有3年以上初中数学教学经验，熟悉沪教版教材',
    status: 'ACTIVE' as const,
    applications_count: 5,
    created_at: '2024-01-10T10:00:00Z',
    updated_at: '2024-01-10T10:00:00Z',
    user: {
      id: 101,
      username: 'parent_zhang',
      email: 'parent@example.com',
      phone: '13800138001',
      avatar: 'https://example.com/avatars/parent.jpg',
      role: 'parent'
    }
  },
  {
    id: 2,
    user_id: 102,
    task_type: 'TEACHING_OFFER' as const,
    title: '高中物理精品小班课',
    description: '提供高中物理小班教学，每班3-5人，重点突破力学和电磁学难点',
    subject: '物理',
    grade: '高中',
    location: {
      address: '北京市海淀区中关村',
      latitude: 39.9042,
      longitude: 116.4074,
      radius: 3000
    },
    schedule: {
      start_date: '2024-01-20',
      end_date: '2024-07-20',
      duration: 180,
      frequency: 'weekly',
      preferred_times: ['周六 09:00-12:00', '周日 14:00-17:00']
    },
    price: {
      amount: 150,
      unit: 'per_session' as const
    },
    student_count: 4,
    requirements: '适合物理基础薄弱的高一高二学生，提供配套教材和习题',
    status: 'ACTIVE' as const,
    applications_count: 8,
    created_at: '2024-01-09T15:30:00Z',
    updated_at: '2024-01-09T15:30:00Z',
    user: {
      id: 102,
      username: 'teacher_wang',
      email: 'teacher@example.com',
      phone: '13900139002',
      avatar: 'https://example.com/avatars/teacher.jpg',
      role: 'teacher'
    }
  },
  {
    id: 3,
    user_id: 103,
    task_type: 'TUTORING_REQUEST' as const,
    title: '小学英语一对一辅导',
    description: '为小学三年级学生寻找英语一对一辅导，培养英语学习兴趣',
    subject: '英语',
    grade: '小学三年级',
    location: {
      address: '广州市天河区珠江新城',
      latitude: 23.1291,
      longitude: 113.2644,
      radius: 2000
    },
    schedule: {
      start_date: '2024-01-25',
      end_date: '2024-04-25',
      duration: 60,
      frequency: 'weekly',
      preferred_times: ['周三 16:00-17:00', '周六 10:00-11:00']
    },
    price: {
      amount: 180,
      unit: 'per_hour' as const
    },
    student_count: 1,
    requirements: '有少儿英语教学经验，性格活泼开朗，善于与孩子沟通',
    status: 'PAUSED' as const,
    applications_count: 3,
    created_at: '2024-01-08T20:00:00Z',
    updated_at: '2024-01-08T20:00:00Z',
    user: {
      id: 103,
      username: 'parent_li',
      email: 'li@example.com',
      phone: '13700137003',
      avatar: 'https://example.com/avatars/li.jpg',
      role: 'parent'
    }
  }
]

// 模拟申请数据
const mockApplications: ApplicationResponse[] = [
  {
    id: 1,
    task_id: 1,
    applicant_id: 201,
    applicant_type: 'teacher',
    message: '我有5年初中数学教学经验，毕业于华东师范大学数学系，熟悉沪教版教材，能够帮助学生建立良好的数学思维。',
    price_offer: 180,
    status: 'PENDING' as const,
    contact_count: 0,
    created_at: '2024-01-10T14:30:00Z',
    updated_at: '2024-01-10T14:30:00Z',
    task: mockTasks[0],
    applicant: {
      id: 201,
      username: 'math_teacher_chen',
      email: 'chen@example.com',
      phone: '13600136001',
      avatar: 'https://example.com/avatars/chen.jpg',
      role: 'teacher'
    }
  },
  {
    id: 2,
    task_id: 1,
    applicant_id: 202,
    applicant_type: 'teacher',
    message: '我是重点中学数学教师，有10年教学经验，擅长因材施教，曾帮助多名学生提高数学成绩。',
    price_offer: 200,
    status: ApplicationStatus.PENDING,
    contact_count: 1,
    created_at: '2024-01-10T16:45:00Z',
    updated_at: '2024-01-10T16:45:00Z',
    task: mockTasks[0],
    applicant: {
      id: 202,
      username: 'senior_teacher_liu',
      email: 'liu@example.com',
      phone: '13500135002',
      avatar: 'https://example.com/avatars/liu.jpg',
      role: 'teacher'
    }
  }
]

// 任务统计模拟数据
const mockTaskStats: TaskStatsResponse = {
  total_tasks: 25,
  active_tasks: 15,
  completed_tasks: 8,
  applications_received: 42,
  interviews_scheduled: 12,
  transactions_created: 8,
  success_rate: 0.85
}

// 模拟延迟函数
const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

// Task Service Mock API
export const taskServiceMockAPI = {
  // ===== 任务管理相关接口 =====

  // 创建任务
  createTask: async (data: CreateTaskRequest): Promise<TaskResponse> => {
    await delay(800)
    const newTask: TaskResponse = {
      id: mockTasks.length + 1,
      user_id: 1001,
      task_type: data.task_type,
      title: data.title,
      description: data.description,
      subject: data.subject,
      grade: data.grade,
      location: data.location,
      schedule: data.schedule,
      price: data.price,
      student_count: data.student_count,
      requirements: data.requirements || '',
      status: TaskStatus.ACTIVE,
      applications_count: 0,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      user: {
        id: 1001,
        username: 'current_user',
        email: 'user@example.com',
        phone: '13000000000',
        avatar: 'https://example.com/avatars/current.jpg',
        role: 'parent'
      }
    }
    mockTasks.unshift(newTask)
    return newTask
  },

  // 获取任务列表
  getTaskList: async (params: TaskQueryParams): Promise<TaskListResponse> => {
    await delay(500)
    let filteredTasks = [...mockTasks]

    // 应用筛选条件
    if (params.task_type) {
      filteredTasks = filteredTasks.filter(task => task.task_type === params.task_type)
    }
    if (params.subject) {
      filteredTasks = filteredTasks.filter(task => task.subject.includes(params.subject!))
    }
    if (params.grade) {
      filteredTasks = filteredTasks.filter(task => task.grade.includes(params.grade!))
    }
    if (params.price_min) {
      filteredTasks = filteredTasks.filter(task => task.price.amount >= params.price_min!)
    }
    if (params.price_max) {
      filteredTasks = filteredTasks.filter(task => task.price.amount <= params.price_max!)
    }
    if (params.status) {
      filteredTasks = filteredTasks.filter(task => task.status === params.status)
    }
    if (params.keyword) {
      filteredTasks = filteredTasks.filter(task => 
        task.title.includes(params.keyword!) || 
        task.description.includes(params.keyword!)
      )
    }

    // 排序
    if (params.sort_by === 'price') {
      filteredTasks.sort((a, b) => params.sort_order === 'desc' ? 
        b.price.amount - a.price.amount : a.price.amount - b.price.amount)
    } else {
      filteredTasks.sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
    }

    const page = params.page || 1
    const pageSize = params.pageSize || 10
    const startIndex = (page - 1) * pageSize
    const endIndex = startIndex + pageSize

    return {
      list: filteredTasks.slice(startIndex, endIndex),
      total: filteredTasks.length,
      page,
      pageSize
    }
  },

  // 获取任务详情
  getTaskDetail: async (id: number): Promise<TaskResponse> => {
    await delay(300)
    const task = mockTasks.find(t => t.id === id)
    if (!task) {
      throw new Error('任务不存在')
    }
    return task
  },

  // 更新任务
  updateTask: async (id: number, data: UpdateTaskRequest): Promise<TaskResponse> => {
    await delay(600)
    const index = mockTasks.findIndex(t => t.id === id)
    if (index === -1) {
      throw new Error('任务不存在')
    }
    
    // 添加默认值处理 - 确保location不会是undefined
    const currentLocation = mockTasks[index].location;
    const processedData = {
      ...data,
      location: data.location ? {
        address: data.location.address || '',
        latitude: data.location.latitude || 39.9042, // 默认北京坐标
        longitude: data.location.longitude || 116.4074, // 默认北京坐标
        radius: data.location.radius || 5 // 默认5公里服务半径
      } : currentLocation, // 使用当前任务的location而不是undefined
      schedule: data.schedule ? {
        start_date: data.schedule.start_date || new Date().toISOString().split('T')[0],
        end_date: data.schedule.end_date || new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
        duration: data.schedule.duration || 30, // 默认30分钟，满足后端最小值验证
        frequency: data.schedule.frequency || 'weekly', // 默认每周
        preferred_times: data.schedule.preferred_times || ['周六下午']
      } : mockTasks[index].schedule, // 使用当前任务的schedule而不是undefined
      price: data.price ? {
        amount: data.price.amount || 0,
        unit: data.price.unit || 'per_hour' // 默认按小时计费
      } : mockTasks[index].price // 使用当前任务的price而不是undefined
    };
    
    const updatedTask = {
      ...mockTasks[index],
      ...processedData,
      updated_at: new Date().toISOString()
    }
    mockTasks[index] = updatedTask
    return updatedTask
  },

  // 删除任务
  deleteTask: async (id: number): Promise<void> => {
    await delay(400)
    const index = mockTasks.findIndex(t => t.id === id)
    if (index === -1) {
      throw new Error('任务不存在')
    }
    mockTasks.splice(index, 1)
  },

  // 更新任务状态
  updateTaskStatus: async (id: number, data: { status: TaskStatus; reason?: string }): Promise<void> => {
    await delay(500)
    const task = mockTasks.find(t => t.id === id)
    if (!task) {
      throw new Error('任务不存在')
    }
    task.status = data.status
    task.updated_at = new Date().toISOString()
  },

  // 获取我发布的任务
  getMyTasks: async (params: TaskQueryParams): Promise<TaskListResponse> => {
    await delay(400)
    const myTasks = mockTasks.filter(task => task.user_id === 1001)
    
    const page = params.page || 1
    const pageSize = params.pageSize || 10
    const startIndex = (page - 1) * pageSize
    const endIndex = startIndex + pageSize

    return {
      list: myTasks.slice(startIndex, endIndex),
      total: myTasks.length,
      page,
      pageSize
    }
  },

  // 获取任务统计
  getTaskListtats: async (): Promise<TaskStatsResponse> => {
    await delay(300)
    return mockTaskStats
  },

  // 搜索任务
  searchTasks: async (params: TaskQueryParams & { keyword: string }): Promise<TaskListResponse> => {
    await delay(600)
    return taskServiceMockAPI.getTaskList(params)
  },

  // 获取推荐任务
  getRecommendedTasks: async (params?: { limit?: number }): Promise<TaskListResponse> => {
    await delay(400)
    const limit = params?.limit || 5
    return {
      list: mockTasks.slice(0, limit),
      total: Math.min(limit, mockTasks.length),
      page: 1,
      pageSize: limit
    }
  },

  // 获取热门任务
  getPopularTasks: async (params?: { limit?: number }): Promise<TaskListResponse> => {
    await delay(400)
    const limit = params?.limit || 5
    const popularTasks = [...mockTasks].sort((a, b) => b.applications_count - a.applications_count)
    return {
      list: popularTasks.slice(0, limit),
      total: Math.min(limit, popularTasks.length),
      page: 1,
      pageSize: limit
    }
  },

  // 批量更新任务状态
  batchUpdateTaskStatus: async (data: { task_ids: number[]; action: string; reason?: string }): Promise<void> => {
    await delay(700)
    data.task_ids.forEach(id => {
      const task = mockTasks.find(t => t.id === id)
      if (task) {
        switch (data.action) {
          case 'pause':
            task.status = TaskStatus.PAUSED
            break
          case 'resume':
            task.status = TaskStatus.ACTIVE
            break
          case 'cancel':
            task.status = TaskStatus.CANCELLED
            break
        }
        task.updated_at = new Date().toISOString()
      }
    })
  },

  // ===== 申请管理相关接口 =====

  // 创建申请
  createApplication: async (data: { task_id: number; message: string; price_offer?: number }): Promise<ApplicationResponse> => {
    await delay(600)
    const task = mockTasks.find(t => t.id === data.task_id)
    if (!task) {
      throw new Error('任务不存在')
    }
    
    const newApplication: ApplicationResponse = {
      id: mockApplications.length + 1,
      task_id: data.task_id,
      applicant_id: 1001,
      applicant_type: 'teacher',
      message: data.message,
      price_offer: data.price_offer,
      status: ApplicationStatus.PENDING,
      contact_count: 0,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      task,
      applicant: {
        id: 1001,
        username: 'current_teacher',
        email: 'teacher@example.com',
        phone: '13000000001',
        avatar: 'https://example.com/avatars/teacher.jpg',
        role: 'teacher'
      }
    }
    
    mockApplications.unshift(newApplication)
    task.applications_count += 1
    return newApplication
  },

  // 获取任务的申请列表
  getTaskApplications: async (taskId: number, params: ApplicationQueryParams): Promise<ApplicationListResponse> => {
    await delay(400)
    let filteredApplications = mockApplications.filter(app => app.task_id === taskId)

    if (params.status) {
      filteredApplications = filteredApplications.filter(app => app.status === params.status)
    }

    const page = params.page || 1
    const pageSize = params.pageSize || 10
    const startIndex = (page - 1) * pageSize
    const endIndex = startIndex + pageSize

    return {
      list: filteredApplications.slice(startIndex, endIndex),
      total: filteredApplications.length,
      page,
      pageSize
    }
  },

  // 获取我的申请列表
  getMyApplications: async (params: ApplicationQueryParams): Promise<ApplicationListResponse> => {
    await delay(400)
    let myApplications = mockApplications.filter(app => app.applicant_id === 1001)

    if (params.status) {
      myApplications = myApplications.filter(app => app.status === params.status)
    }

    const page = params.page || 1
    const pageSize = params.pageSize || 10
    const startIndex = (page - 1) * pageSize
    const endIndex = startIndex + pageSize

    return {
      list: myApplications.slice(startIndex, endIndex),
      total: myApplications.length,
      page,
      pageSize
    }
  },

  // 获取收到的申请列表
  getReceivedApplications: async (params: ApplicationQueryParams): Promise<ApplicationListResponse> => {
    await delay(400)
    // 模拟收到的申请：查找申请的任务属于当前用户的申请
    let receivedApplications = mockApplications.filter(app => {
      const task = mockTasks.find(t => t.id === app.task_id)
      return task && task.user_id === 1001 // 假设当前用户ID为1001
    })

    if (params.status) {
      receivedApplications = receivedApplications.filter(app => app.status === params.status)
    }

    const page = params.page || 1
    const pageSize = params.pageSize || 10
    const startIndex = (page - 1) * pageSize
    const endIndex = startIndex + pageSize

    return {
      list: receivedApplications.slice(startIndex, endIndex),
      total: receivedApplications.length,
      page,
      pageSize
    }
  },

  // 获取申请详情
  getApplicationDetail: async (id: number): Promise<ApplicationResponse> => {
    await delay(300)
    const application = mockApplications.find(app => app.id === id)
    if (!application) {
      throw new Error('申请不存在')
    }
    return application
  },

  // 处理申请
  handleApplication: async (id: number, data: { action: string; message?: string }): Promise<void> => {
    await delay(500)
    const application = mockApplications.find(app => app.id === id)
    if (!application) {
      throw new Error('申请不存在')
    }
    
    application.status = data.action === 'accept' ? ApplicationStatus.ACCEPTED : ApplicationStatus.REJECTED
    application.updated_at = new Date().toISOString()
  },

  // 取消申请
  cancelApplication: async (id: number): Promise<void> => {
    await delay(400)
    const application = mockApplications.find(app => app.id === id)
    if (!application) {
      throw new Error('申请不存在')
    }
    
    application.status = ApplicationStatus.CANCELLED
    application.updated_at = new Date().toISOString()
  },

  // 联系申请人
  contactApplicant: async (id: number, _data: { message: string }): Promise<void> => {
    await delay(300)
    const application = mockApplications.find(app => app.id === id)
    if (!application) {
      throw new Error('申请不存在')
    }
    
    application.contact_count += 1
    application.updated_at = new Date().toISOString()
  }
}

// 兼容旧版本的导出
export default taskServiceMockAPI