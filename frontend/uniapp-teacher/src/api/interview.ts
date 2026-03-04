import request from '../utils/request'

// 面试状态枚举
export const InterviewStatus = {
  PENDING: 'pending',
  SCHEDULED: 'scheduled',
  IN_PROGRESS: 'in_progress',
  COMPLETED: 'completed',
  CANCELLED: 'cancelled',
  CONFIRMED: 'confirmed',
  NO_SHOW: 'no_show'
} as const

export type InterviewStatus = typeof InterviewStatus[keyof typeof InterviewStatus]

// 面试结果枚举
export const InterviewResult = {
  PASSED: 'passed',
  FAILED: 'failed',
  PENDING: 'pending'
} as const

export type InterviewResult = typeof InterviewResult[keyof typeof InterviewResult]

// 会议平台枚举
export const MeetingPlatform = {
  TENCENT_MEETING: 'tencent_meeting',
  ZOOM: 'zoom',
  OTHER: 'other'
} as const

export type MeetingPlatform = typeof MeetingPlatform[keyof typeof MeetingPlatform]

// 面试接口
export interface Interview {
  id: number
  task_id: number
  application_id: number
  interviewer_id: number
  interviewee_id: number
  scheduled_at: string
  duration: number
  type: 'online' | 'offline' | 'phone'
  status: InterviewStatus
  location?: string
  meeting_link?: string
  notes?: string
  rating?: number
  result_notes?: string
  result?: InterviewResult
  completed_at?: string
  created_at: string
  updated_at: string
  task: any
  application: any
}

// 创建面试参数接口
export interface CreateInterviewParams {
  task_id: number
  application_id: number
  scheduled_at: string
  duration: number
  type: 'online' | 'offline' | 'phone'
  location?: string
  meeting_link?: string
  notes?: string
}

// 更新面试时间参数接口
export interface UpdateInterviewScheduleParams {
  scheduled_at: string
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

export const interviewApi = {
  // 创建面试安排
  createInterview: (data: CreateInterviewParams) => {
    return request.post<Interview>('/api/v1/interviews', data)
  },

  // 获取我的面试列表
  getMyInterviews: (params?: {
    page?: number
    limit?: number
    status?: InterviewStatus
    application_id?: number
    task_id?: number
    role?: 'interviewer' | 'interviewee'
  }) => {
    return request.get<{ list: Interview[], total: number }>('/api/v1/interviews/my', { params })
  },

  // 获取面试详情
  getInterviewDetail: (id: string) => {
    return request.get<Interview>(`/api/v1/interviews/${id}`)
  },

  // 更新面试时间
  updateInterviewSchedule: (id: string, data: UpdateInterviewScheduleParams) => {
    return request.put(`/api/v1/interviews/${id}/schedule`, data)
  },

  // 确认面试
  confirmInterview: (id: string) => {
    return request.post(`/api/v1/interviews/${id}/confirm`)
  },

  // 开始面试
  startInterview: (id: string) => {
    return request.post(`/api/v1/interviews/${id}/start`)
  },

  // 加入/继续面试
  continueInterview: (id: string) => {
    return request.post(`/api/v1/interviews/${id}/continue`)
  },

  // 完成面试
  completeInterview: (id: string, data: CompleteInterviewParams) => {
    return request.post(`/api/v1/interviews/${id}/complete`, data)
  },

  // 取消面试
  cancelInterview: (id: string, data: CancelInterviewParams) => {
    return request.post(`/api/v1/interviews/${id}/cancel`, data)
  },

  // 获取腾讯会议Token
  getTencentMeetingToken: () => {
    return request.get<TencentMeetingToken>('/api/v1/interviews/tencent-token')
  },

  // 查看面试结果
  getInterviewResult: (id: string) => {
    return request.get(`/api/v1/interviews/${id}/result`)
  }
}
