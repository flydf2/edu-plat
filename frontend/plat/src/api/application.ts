import request from '@/utils/request'
import type { Task } from './task'
import type { UserInfo } from './task'

// 申请状态枚举
export enum ApplicationStatus {
  PENDING = 'pending',
  ACCEPTED = 'accepted',
  REJECTED = 'rejected',
  CANCELLED = 'cancelled'
}

// 申请人类型枚举
export enum ApplicantType {
  TEACHER = 'teacher',
  STUDENT = 'student'
}

// 联系方式类型枚举
export enum ContactType {
  MESSAGE = 'message',
  PHONE = 'phone',
  EMAIL = 'email'
}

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
  task: Task
  applicant: UserInfo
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

// 面试记录接口
export interface InterviewRecord {
  id: number
  application_id: number
  scheduled_at: string
  duration: number
  platform: string
  meeting_info: {
    platform: string
    meeting_url?: string
    meeting_password?: string
  }
  status: string
  notes?: string
  created_at: string
  updated_at: string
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

// 资格检查结果接口
export interface EligibilityResult {
  is_eligible: boolean
  reasons: string[]
  max_contact_count: number
  remaining_contacts: number
}

export const applicationAPI = {
  // 申请接单
  createApplication: (data: CreateApplicationParams) => {
    return request<Application>({
      url: '/api/v1/applications',
      method: 'post',
      data
    })
  },

  // 获取我的申请列表
  getMyApplications: (params: {
    page: number
    pageSize: number
    status?: ApplicationStatus
    task_type?: string
    task_id?: number
  }) => {
    return request<{ list: Application[], total: number }>({
      url: '/api/v1/applications/my',
      method: 'get',
      params
    })
  },

  // 获取收到的申请列表
  getReceivedApplications: (params: {
    page: number
    pageSize: number
    status?: ApplicationStatus
    task_type?: string
  }) => {
    return request<{ list: Application[], total: number }>({
      url: '/api/v1/applications/received',
      method: 'get',
      params
    })
  },

  // 获取任务的申请列表
  getTaskApplications: (taskId: number, params: {
    page: number
    pageSize: number
    status?: ApplicationStatus
  }) => {
    return request<{ list: Application[], total: number }>({
      url: `/api/v1/tasks/${taskId}/applications`,
      method: 'get',
      params,
      
    })
  },

  // 处理申请
  handleApplication: (id: number, data: HandleApplicationParams) => {
    return request({
      url: `/api/v1/applications/${id}/handle`,
      method: 'post',
      data
    })
  },

  // 取消申请
  cancelApplication: (id: number, data: CancelApplicationParams) => {
    return request({
      url: `/api/v1/applications/${id}/cancel`,
      method: 'post',
      data
    })
  },

  // 联系申请人
  contactApplicant: (id: number, data: ContactApplicantParams) => {
    return request({
      url: `/api/v1/applications/${id}/contact`,
      method: 'post',
      data
    })
  },

  // 获取申请详情
  getApplicationDetail: (id: number) => {
    return request<Application>({
      url: `/api/v1/applications/${id}`,
      method: 'get'
    })
  },

  // 获取联系记录
  getContactRecords: (applicationId: number) => {
    return request<{ list: ContactRecord[], total: number }>({
      url: `/api/v1/applications/${applicationId}/contacts`,
      method: 'get'
    })
  },

  // 检查接单资格
  checkEligibility: (taskId: number) => {
    return request<EligibilityResult>({
      url: `/api/v1/tasks/${taskId}/eligibility`,
      method: 'get'
    })
  },

  // 批量处理申请
  batchHandleApplications: (data: BatchHandleApplicationsParams) => {
    return request({
      url: '/api/v1/applications/batch',
      method: 'post',
      data
    })
  },

  // 查询指定任务的我的申请状态
  getMyApplicationsByTaskIds: (params: {
    task_ids: number[]
  }) => {
    return request<Application[]>({
      url: '/api/v1/applications/my/status',
      method: 'get',
      params
    })
  },

  // 获取申请下的面试记录
  getInterviewRecords: (applicationId: number) => {
    return request<{ list: InterviewRecord[], total: number }>({
      url: `/api/v1/applications/${applicationId}/interviews`,
      method: 'get'
    })
  },

  // 开始面试
  startInterview: (interviewId: number) => {
    return request({
      url: `/api/v1/interviews/${interviewId}/start`,
      method: 'post'
    })
  },

  // 加入面试
  joinInterview: (interviewId: number) => {
    return request({
      url: `/api/v1/interviews/${interviewId}/join`,
      method: 'post'
    })
  },

  // 获取面试结果
  getInterviewResult: (interviewId: number) => {
    return request({
      url: `/api/v1/interviews/${interviewId}/result`,
      method: 'get'
    })
  },

  // 重新安排面试
  rescheduleInterview: (interviewId: number) => {
    return request({
      url: `/api/v1/interviews/${interviewId}/reschedule`,
      method: 'post'
    })
  },

  // 提交合作
  submitCooperation: (applicationId: number) => {
    return request({
      url: `/api/v1/applications/${applicationId}/cooperation`,
      method: 'post'
    })
  },

  // 申请面试
  requestInterview: (applicationId: number) => {
    return request({
      url: `/api/v1/applications/${applicationId}/interview-request`,
      method: 'post'
    })
  }
}