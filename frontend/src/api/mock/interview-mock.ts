// 延迟函数
const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

import type { Interview, CreateInterviewParams, UpdateInterviewScheduleParams, CompleteInterviewParams, CancelInterviewParams } from '@/api/interview'
import { InterviewStatus } from '@/api/interview'
import type { UserInfo } from '@/api/task'

// 模拟用户数据
const mockUsers: UserInfo[] = [
  {
    id: 1,
    username: 'teacher001',
    nickname: '张老师',
    avatar_url: 'https://via.placeholder.com/40x40/4CAF50/FFFFFF?text=张',
    role: 'teacher'
  },
  {
    id: 2,
    username: 'student001',
    nickname: '李同学',
    avatar_url: 'https://via.placeholder.com/40x40/2196F3/FFFFFF?text=李',
    role: 'student'
  }
]

// 模拟面试数据
const mockInterviews: Interview[] = [
  {
    id: 1,
    transaction_id: 101,
    interviewer_id: 1,
    interviewee_id: 2,
    meeting_info: {
      meeting_id: 'meeting_001',
      meeting_url: 'https://zoom.us/j/123456789',
      meeting_password: '123456',
      platform: 'zoom' as any
    },
    scheduled_time: '2024-01-15T14:00:00Z',
    duration: 60,
    status: InterviewStatus.SCHEDULED,
    result: 'pending' as any,
    notes: '第一次面试，了解学生基础情况',
    created_at: '2024-01-10T00:00:00Z',
    updated_at: '2024-01-10T00:00:00Z',
    interviewer: mockUsers[0],
    interviewee: mockUsers[1],
    transaction: {
      id: 101,
      student_id: 2,
      teacher_id: 1,
      task_id: 1,
      amount: 200,
      status: 'pending',
      payment_method: 'online',
      created_at: '2024-01-01T00:00:00Z',
      updated_at: '2024-01-01T00:00:00Z'
    } as any
  }
]

// 模拟面试API
export const interviewAPIMock = {
  // 创建面试
  createInterview: async (params: CreateInterviewParams): Promise<Interview> => {
    await delay(500)
    const newInterview: Interview = {
      id: mockInterviews.length + 1,
      transaction_id: params.transaction_id,
      interviewer_id: 1, // 默认面试官
      interviewee_id: 2, // 默认面试者
      meeting_info: {
        meeting_id: `meeting_${Date.now()}`,
        meeting_url: `https://zoom.us/j/${100000000 + mockInterviews.length}`,
        meeting_password: Math.random().toString(36).substring(2, 8),
        platform: params.platform
      },
      scheduled_time: params.scheduled_time,
      duration: params.duration,
      status: InterviewStatus.SCHEDULED,
      result: 'pending' as any,
      notes: params.notes || '',
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      interviewer: mockUsers[0],
      interviewee: mockUsers[1],
      transaction: {
        id: params.transaction_id,
        student_id: 2,
        teacher_id: 1,
        task_id: 1,
        amount: 200,
        status: 'pending',
        payment_method: 'online',
        created_at: '2024-01-01T00:00:00Z',
        updated_at: '2024-01-01T00:00:00Z'
      } as any
    }
    mockInterviews.push(newInterview)
    return newInterview
  },

  // 获取我的面试列表
  getMyInterviews: async (_params: { page: number; pageSize: number; role?: string; status?: string; task_id?: number }) => {
    await delay(600)
    const start = (_params.page - 1) * _params.pageSize
    const end = start + _params.pageSize
    const filtered = mockInterviews.filter(interview => {
      let match = true
      if (_params.role) {
        // 在实际场景中可能需要根据角色筛选，但在这里我们简化处理
        match = match
      }
      if (_params.status) {
        match = match && interview.status === _params.status
      }
      if (_params.task_id) {
        // 在实际场景中可能需要关联任务和面试，但在这里我们简化处理
        match = match
      }
      return match
    })
    return {
      list: filtered.slice(start, end),
      total: filtered.length
    }
  },

  // 获取面试详情
  getInterviewDetail: async (id: number): Promise<Interview> => {
    await delay(400)
    const interview = mockInterviews.find(i => i.id === id)
    if (!interview) {
      throw new Error('面试不存在')
    }
    return interview
  },

  // 更新面试
  updateInterview: async (id: number, params: UpdateInterviewScheduleParams): Promise<Interview> => {
    await delay(500)
    const index = mockInterviews.findIndex(i => i.id === id)
    if (index === -1) {
      throw new Error('面试不存在')
    }
    // eslint-disable-next-line @typescript-eslint/no-unused-vars
    const updated = { ...mockInterviews[index], ...params, updated_at: new Date().toISOString() }
    mockInterviews[index] = updated
    return updated
  },

  // 取消面试
  cancelInterview: async (id: number, _params: CancelInterviewParams): Promise<void> => {
    await delay(400)
    const index = mockInterviews.findIndex(i => i.id === id)
    if (index === -1) {
      throw new Error('面试不存在')
    }
    mockInterviews[index].status = InterviewStatus.CANCELLED
    mockInterviews[index].updated_at = new Date().toISOString()
  },

  // 完成面试
  completeInterview: async (id: number, params: CompleteInterviewParams): Promise<void> => {
    await delay(500)
    const index = mockInterviews.findIndex(i => i.id === id)
    if (index === -1) {
      throw new Error('面试不存在')
    }
    mockInterviews[index].status = InterviewStatus.COMPLETED
    mockInterviews[index].result = params.result
    if (params.notes) {
      mockInterviews[index].notes = params.notes
    }
    mockInterviews[index].updated_at = new Date().toISOString()
  },

  // 获取面试相关的交易
  getInterviewTransactions: async (interviewId: number) => {
    await delay(300)
    const interview = mockInterviews.find(i => i.id === interviewId)
    if (!interview) {
      return []
    }
    return [interview.transaction]
  },

  // 获取面试统计
  getInterviewStats: async (_params: { timeRange?: string; role?: string }) => {
    await delay(400)
    return {
      total: mockInterviews.length,
      scheduled: mockInterviews.filter(i => i.status === InterviewStatus.SCHEDULED).length,
      completed: mockInterviews.filter(i => i.status === InterviewStatus.COMPLETED).length,
      cancelled: mockInterviews.filter(i => i.status === InterviewStatus.CANCELLED).length
    }
  }
}