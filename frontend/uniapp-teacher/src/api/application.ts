import request from '../utils/request'

// 申请状态枚举
export const ApplicationStatus = {
  PENDING: 'pending',
  ACCEPTED: 'accepted',
  REJECTED: 'rejected',
  CANCELLED: 'cancelled'
} as const

export type ApplicationStatus = typeof ApplicationStatus[keyof typeof ApplicationStatus]

// 申请人类型枚举
export const ApplicantType = {
  TEACHER: 'teacher',
  STUDENT: 'student'
} as const

export type ApplicantType = typeof ApplicantType[keyof typeof ApplicantType]

// 联系方式类型枚举
export const ContactType = {
  MESSAGE: 'message',
  PHONE: 'phone',
  EMAIL: 'email'
} as const

export type ContactType = typeof ContactType[keyof typeof ContactType]

// 申请接口
export interface Application {
  id: number
  task_id: number
  applicant_id: number
  applicant_type: ApplicantType
  message: string
  price_offer?: number
  status: ApplicationStatus
  contact_count: number
  max_contact_count: number
  created_at: string
  updated_at: string
  task: any
  applicant: any
}

// 联系记录接口
export interface ContactRecord {
  id: number
  application_id: number
  sender_id: number
  receiver_id: number
  message: string
  contact_type: ContactType
  created_at: string
}

// 申请接单参数接口
export interface CreateApplicationParams {
  task_id: number
  message: string
  price_offer?: number
}

// 处理申请参数接口
export interface HandleApplicationParams {
  action: 'accept' | 'reject'
  message?: string
}

// 取消申请参数接口
export interface CancelApplicationParams {
  reason: string
}

// 联系申请人参数接口
export interface ContactApplicantParams {
  message: string
  contact_type: ContactType
}

// 批量处理申请参数接口
export interface BatchHandleApplicationsParams {
  application_ids: number[]
  action: 'accept' | 'reject'
  reason?: string
}

export const applicationApi = {
  // 申请接单
  createApplication: (data: CreateApplicationParams) => {
    return request.post<Application>('/api/v1/applications', data)
  },

  // 获取我的申请列表
  getMyApplications: (params?: {
    page?: number
    limit?: number
    status?: ApplicationStatus
    task_type?: string
    task_id?: number
  }) => {
    return request.get<{ list: Application[], total: number }>('/api/v1/applications/my', { params })
  },

  // 获取收到的申请列表
  getReceivedApplications: (params?: {
    page?: number
    limit?: number
    status?: ApplicationStatus
    task_type?: string
  }) => {
    return request.get<{ list: Application[], total: number }>('/api/v1/applications/received', { params })
  },

  // 获取任务的申请列表
  getTaskApplications: (taskId: string, params?: {
    page?: number
    limit?: number
    status?: ApplicationStatus
  }) => {
    return request.get<{ list: Application[], total: number }>(`/api/v1/tasks/${taskId}/applications`, { params })
  },

  // 处理申请
  handleApplication: (id: string, data: HandleApplicationParams) => {
    return request.post(`/api/v1/applications/${id}/handle`, data)
  },

  // 取消申请
  cancelApplication: (id: string, data: CancelApplicationParams) => {
    return request.post(`/api/v1/applications/${id}/cancel`, data)
  },

  // 联系申请人
  contactApplicant: (id: string, data: ContactApplicantParams) => {
    return request.post(`/api/v1/applications/${id}/contact`, data)
  },

  // 获取申请详情
  getApplicationDetail: (id: string) => {
    return request.get<Application>(`/api/v1/applications/${id}`)
  },

  // 获取联系记录
  getContactRecords: (applicationId: string) => {
    return request.get<{ list: ContactRecord[], total: number }>(`/api/v1/applications/${applicationId}/contacts`)
  },

  // 批量处理申请
  batchHandleApplications: (data: BatchHandleApplicationsParams) => {
    return request.post('/api/v1/applications/batch', data)
  }
}
