import request from '@/utils/request'
import type { Transaction } from './transaction'
import type { UserInfo } from './task'

// 面试状态枚举
export enum InterviewStatus {
  SCHEDULED = 'scheduled',
  IN_PROGRESS = 'in_progress',
  COMPLETED = 'completed',
  CANCELLED = 'cancelled',
  NO_SHOW = 'no_show'
}

// 面试结果枚举
export enum InterviewResult {
  PASSED = 'passed',
  FAILED = 'failed',
  PENDING = 'pending'
}

// 会议平台枚举
export enum MeetingPlatform {
  TENCENT_MEETING = 'tencent_meeting',
  ZOOM = 'zoom',
  OTHER = 'other'
}

// 会议信息接口
export interface MeetingInfo {
  meeting_id: string
  meeting_url: string
  meeting_password?: string
  platform: MeetingPlatform
}

// 面试接口
export interface Interview {
  id: number
  transaction_id: number
  interviewer_id: number
  interviewee_id: number
  meeting_info: MeetingInfo
  scheduled_time: string
  duration: number
  status: InterviewStatus
  result: InterviewResult
  notes: string
  created_at: string
  updated_at: string
  interviewer: UserInfo
  interviewee: UserInfo
  transaction: Transaction
}

// 创建面试参数接口
export interface CreateInterviewParams {
  transaction_id: number
  scheduled_time: string
  duration: number
  platform: MeetingPlatform
  notes?: string
}

// 更新面试时间参数接口
export interface UpdateInterviewScheduleParams {
  scheduled_time: string
  reason?: string
}

// 完成面试参数接口
export interface CompleteInterviewParams {
  result: InterviewResult
  notes?: string
  rating?: number
}

// 取消面试参数接口
export interface CancelInterviewParams {
  reason: string
}

// 腾讯会议Token接口
export interface TencentMeetingToken {
  token: string
  expire_time: number
  user_id: string
}

export const interviewAPI = {
  // 创建面试安排
  createInterview: (data: CreateInterviewParams) => {
    return request<Interview>({
      url: '/api/v1/interviews',
      method: 'post',
      data
    })
  },

  // 获取我的面试列表
  getMyInterviews: (params: {
    page: number
    pageSize: number
    status?: InterviewStatus
    task_id?: number
    role?: 'interviewer' | 'interviewee'
  }) => {
    return request<{ list: Interview[], total: number }>({
      url: '/api/v1/interviews/my',
      method: 'get',
      params
    })
  },

  // 获取面试详情
  getInterviewDetail: (id: number) => {
    return request<Interview>({
      url: `/api/v1/interviews/${id}`,
      method: 'get'
    })
  },

  // 更新面试时间
  updateInterviewSchedule: (id: number, data: UpdateInterviewScheduleParams) => {
    return request({
      url: `/api/v1/interviews/${id}/schedule`,
      method: 'put',
      data
    })
  },

  // 开始面试
  startInterview: (id: number) => {
    return request({
      url: `/api/v1/interviews/${id}/start`,
      method: 'post'
    })
  },

  // 完成面试
  completeInterview: (id: number, data: CompleteInterviewParams) => {
    return request({
      url: `/api/v1/interviews/${id}/complete`,
      method: 'post',
      data
    })
  },

  // 取消面试
  cancelInterview: (id: number, data: CancelInterviewParams) => {
    return request({
      url: `/api/v1/interviews/${id}/cancel`,
      method: 'post',
      data
    })
  },

  // 获取腾讯会议Token
  getTencentMeetingToken: () => {
    return request<TencentMeetingToken>({
      url: '/api/v1/interviews/tencent-token',
      method: 'get'
    })
  }
}