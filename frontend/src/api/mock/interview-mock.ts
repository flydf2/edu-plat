import type { Interview, InterviewCreateParams, InterviewUpdateParams } from '@/api/interview'

// 延迟函数
const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

// 模拟用户数据
const mockUsers = [
  {
    id: 1,
    username: 'teacher_zhang',
    nickname: '张老师',
    avatar_url: 'https://via.placeholder.com/100x100?text=Teacher',
    role: 'teacher'
  },
  {
    id: 2,
    username: 'student_li',
    nickname: '李同学',
    avatar_url: 'https://via.placeholder.com/100x100?text=Student',
    role: 'student'
  }
]

// 模拟面试数据
const mockInterviews = [
  {
    id: 1,
    teacher_id: 1,
    student_id: 2,
    type: 'online',
    scheduled_time: '2024-01-15T14:00:00Z',
    duration: 60,
    status: 'scheduled',
    notes: '数学辅导初步沟通',
    meeting_url: 'https://zoom.us/j/123456789',
    created_at: '2024-01-10T10:00:00Z',
    updated_at: '2024-01-10T10:00:00Z',
    teacher: mockUsers[0],
    student: mockUsers[1]
  }
]

// 模拟交易数据
const mockTransactions: any[] = [
  {
    id: 101,
    task_id: 1,
    teacher_id: 1,
    student_id: 2,
    status: 'confirmed',
    interview_required: true,
    interview_id: 1,
    schedule: {
      start_time: '2024-01-20T09:00:00Z',
      end_time: '2024-01-20T11:00:00Z',
      location: {
        address: '北京市海淀区中关村',
        latitude: 39.9042,
        longitude: 116.4074
      }
    },
    price: {
      amount: 200,
      payment_status: 'paid'
    },
    checkin_records: [],
    created_at: '2024-01-15T08:00:00Z',
    updated_at: '2024-01-15T08:00:00Z',
    task: {
      id: 1,
      user_id: 2,
      task_type: 'tutoring_request',
      title: '高中数学辅导',
      description: '需要高中数学辅导，重点复习函数和几何',
      subject: '数学',
      grade: '高三',
      location: {
        address: '北京市海淀区',
        latitude: 39.9042,
        longitude: 116.4074
      },
      schedule: {
        start_date: '2024-01-20',
        end_date: '2024-02-20',
        duration: 2,
        frequency: '每周2次',
        preferred_times: ['周末上午', '平日晚间']
      },
      price: {
        amount: 200,
        unit: 'per_hour'
      },
      student_count: 1,
      requirements: '有3年以上高中数学教学经验',
      status: 'active',
      applications_count: 5,
      created_at: '2024-01-10T08:00:00Z',
      updated_at: '2024-01-10T08:00:00Z',
      user: mockUsers[1]
    },
    teacher: mockUsers[0],
    student: mockUsers[1]
  }
]

// 模拟面试API
export const interviewAPIMock = {
  // 创建面试
  createInterview: async (params: InterviewCreateParams): Promise<Interview> => {
    await delay(500)
    const newInterview: Interview = {
      id: mockInterviews.length + 1,
      teacher_id: params.teacher_id,
      student_id: params.student_id,
      type: params.type,
      scheduled_time: params.scheduled_time,
      duration: params.duration,
      status: 'scheduled',
      notes: params.notes || '',
      meeting_url: `https://zoom.us/j/${100000000 + mockInterviews.length}`,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      teacher: mockUsers[0],
      student: mockUsers[1]
    }
    mockInterviews.push(newInterview)
    return newInterview
  },

  // 获取我的面试列表
  getMyInterviews: async (params: { page: number; pageSize: number; role?: string; status?: string; task_id?: number }) => {
    await delay(600)
    const start = (params.page - 1) * params.pageSize
    const end = start + params.pageSize
    const filtered = mockInterviews.filter(interview => {
      let match = true
      if (params.role) {
        match = match
      }
      if (params.status) {
        match = match && interview.status === params.status
      }
      if (params.task_id) {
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
  updateInterview: async (id: number, params: InterviewUpdateParams): Promise<Interview> => {
    await delay(500)
    const index = mockInterviews.findIndex(i => i.id === id)
    if (index === -1) {
      throw new Error('面试不存在')
    }
    const updated = { ...mockInterviews[index], ...params, updated_at: new Date().toISOString() }
    mockInterviews[index] = updated
    return updated
  },

  // 取消面试 - 更新参数格式以匹配调用
  cancelInterview: async (id: number, { reason }: { reason: string }): Promise<void> => {
    await delay(400)
    const index = mockInterviews.findIndex(i => i.id === id)
    if (index === -1) {
      throw new Error('面试不存在')
    }
    mockInterviews[index].status = 'cancelled'
    mockInterviews[index].updated_at = new Date().toISOString()
  },

  // 完成面试
  completeInterview: async (id: number, feedback: { rating: number; comment: string }): Promise<void> => {
    await delay(500)
    const index = mockInterviews.findIndex(i => i.id === id)
    if (index === -1) {
      throw new Error('面试不存在')
    }
    mockInterviews[index].status = 'completed'
    mockInterviews[index].updated_at = new Date().toISOString()
  },

  // 获取面试相关的交易
  getInterviewTransactions: async (interviewId: number) => {
    await delay(400)
    return mockTransactions.filter(t => t.interview_id === interviewId)
  },
  
  // 添加缺失的startInterview方法
  startInterview: async (id: number): Promise<void> => {
    await delay(300)
    const index = mockInterviews.findIndex(i => i.id === id)
    if (index === -1) {
      throw new Error('面试不存在')
    }
    mockInterviews[index].status = 'in_progress'
    mockInterviews[index].updated_at = new Date().toISOString()
  }
}