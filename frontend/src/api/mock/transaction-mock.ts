import type { Transaction, TransactionStatus, PaymentStatus, Role } from '@/api/transaction'
import type { TaskType, TaskStatus } from '@/api/task'

// 延迟函数
const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

// 模拟用户数据
const mockUsers = [
  {
    id: 1,
    username: 'teacher_wang',
    nickname: '王老师',
    avatar_url: 'https://via.placeholder.com/100x100?text=Teacher',
    role: 'teacher'
  },
  {
    id: 2,
    username: 'student_zhao',
    nickname: '赵同学',
    avatar_url: 'https://via.placeholder.com/100x100?text=Student',
    role: 'student'
  }
]

// 模拟任务数据
const mockTasks = [
  {
    id: 1,
    user_id: 2,
    task_type: 'tutoring_request' as TaskType,
    title: '高中数学辅导',
    description: '需要高中数学辅导，重点复习函数和几何',
    subject: '数学',
    grade: '高三',
    location: {
      address: '北京市海淀区中关村',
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
    status: 'active' as TaskStatus,
    applications_count: 5,
    created_at: '2024-01-10T08:00:00Z',
    updated_at: '2024-01-10T08:00:00Z',
    user: mockUsers[1]
  }
]

// 模拟签到记录数据
const mockCheckinRecords = [
  {
    id: 1,
    transaction_id: 101,
    user_id: 1,
    user_type: 'teacher' as Role,
    checkin_time: '2024-01-20T09:00:00Z',
    location: { latitude: 39.9042, longitude: 116.4074 },
    status: 'success' as const
  },
  {
    id: 2,
    transaction_id: 101,
    user_id: 2,
    user_type: 'student' as Role,
    checkin_time: '2024-01-20T09:05:00Z',
    location: { latitude: 39.9042, longitude: 116.4074 },
    status: 'success' as const
  }
]

// 模拟交易数据
const mockTransactions: Transaction[] = [
  {
    id: 101,
    task_id: 1,
    teacher_id: 1,
    student_id: 2,
    status: 'confirmed' as TransactionStatus,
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
      payment_status: 'paid' as PaymentStatus
    },
    verification_code: 'ABC123',
    checkin_records: mockCheckinRecords,
    created_at: '2024-01-15T08:00:00Z',
    updated_at: '2024-01-15T08:00:00Z',
    task: mockTasks[0],
    teacher: mockUsers[0],
    student: mockUsers[1]
  },
  {
    id: 102,
    task_id: 1,
    teacher_id: 1,
    student_id: 2,
    status: 'completed' as TransactionStatus,
    interview_required: false,
    schedule: {
      start_time: '2024-01-18T14:00:00Z',
      end_time: '2024-01-18T16:00:00Z',
      location: {
        address: '北京市朝阳区',
        latitude: 39.9269,
        longitude: 116.4551
      }
    },
    price: {
      amount: 300,
      payment_status: 'paid' as PaymentStatus
    },
    verification_code: 'DEF456',
    checkin_records: [],
    created_at: '2024-01-10T10:00:00Z',
    updated_at: '2024-01-18T16:30:00Z',
    task: mockTasks[0],
    teacher: mockUsers[0],
    student: mockUsers[1]
  }
]

// 模拟交易API
export const transactionAPIMock = {
  // 创建交易
  createTransaction: async (data: any) => {
    await delay(800)
    const newTransaction: Transaction = {
      id: mockTransactions.length + 101,
      task_id: data.task_id,
      teacher_id: data.teacher_id || 1,
      student_id: data.student_id || 2,
      status: 'confirmed' as TransactionStatus,
      interview_required: data.interview_required || false,
      schedule: data.schedule,
      price: {
        amount: data.price?.amount || 200,
        payment_status: 'pending' as PaymentStatus
      },
      checkin_records: [],
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      verification_code: `CODE${mockTransactions.length + 1}`,
      task: mockTasks[0],
      teacher: mockUsers[0],
      student: mockUsers[1]
    }
    mockTransactions.unshift(newTransaction)
    return newTransaction
  },

  // 获取我的交易列表
  getMyTransactions: async (params: {
    page: number
    pageSize: number
    status?: TransactionStatus
    role?: Role
  }) => {
    await delay(600)
    let filtered = [...mockTransactions]
    
    if (params.status) {
      filtered = filtered.filter(t => t.status === params.status)
    }
    
    if (params.role) {
      filtered = filtered.filter(t => 
        params.role === 'teacher' ? t.teacher_id === 1 : t.student_id === 2
      )
    }

    const start = (params.page - 1) * params.pageSize
    const end = start + params.pageSize
    
    return {
      list: filtered.slice(start, end),
      total: filtered.length
    }
  },

  // 获取交易详情
  getTransactionDetail: async (id: number): Promise<Transaction> => {
    await delay(400)
    const transaction = mockTransactions.find(t => t.id === id)
    if (!transaction) {
      throw new Error('交易不存在')
    }
    return transaction
  },

  // 更新交易状态
  updateTransactionStatus: async (id: number, data: { status: TransactionStatus; note?: string }) => {
    await delay(500)
    const index = mockTransactions.findIndex(t => t.id === id)
    if (index === -1) {
      throw new Error('交易不存在')
    }
    
    mockTransactions[index].status = data.status
    mockTransactions[index].updated_at = new Date().toISOString()
    
    return mockTransactions[index]
  },

  // 签到
  checkin: async (id: number, data: { location: { latitude: number; longitude: number }; note?: string }) => {
    await delay(400)
    const transaction = mockTransactions.find(t => t.id === id)
    if (!transaction) {
      throw new Error('交易不存在')
    }
    
    const newCheckin = {
      id: Date.now(),
      transaction_id: id,
      user_id: 1,
      user_type: 'teacher' as Role,
      checkin_time: new Date().toISOString(),
      location: data.location,
      status: 'success' as const
    }
    
    transaction.checkin_records.push(newCheckin)
    transaction.updated_at = new Date().toISOString()
    
    return newCheckin
  },

  // 验证完成
  verifyCompletion: async (id: number, data: { verification_code: string }) => {
    await delay(600)
    const transaction = mockTransactions.find(t => t.id === id)
    if (!transaction) {
      throw new Error('交易不存在')
    }
    
    if (transaction.verification_code !== data.verification_code) {
      throw new Error('验证码错误')
    }
    
    transaction.status = 'completed' as TransactionStatus
    transaction.updated_at = new Date().toISOString()
    
    return transaction
  },

  // 取消交易
  cancelTransaction: async (id: number, data: { reason: string; cancellation_fee?: number }) => {
    await delay(700)
    const index = mockTransactions.findIndex(t => t.id === id)
    if (index === -1) {
      throw new Error('交易不存在')
    }
    
    mockTransactions[index].status = 'cancelled' as TransactionStatus
    mockTransactions[index].updated_at = new Date().toISOString()
    
    return mockTransactions[index]
  },

  // 提交评价
  submitReview: async (id: number, data: { rating: number; comment: string; anonymous: boolean }) => {
    await delay(500)
    return {
      success: true,
      message: '评价提交成功'
    }
  },

  // 获取交易统计
  getTransactionStats: async (params: { period?: string }) => {
    await delay(400)
    return {
      total_transactions: 25,
      completed_transactions: 20,
      cancelled_transactions: 3,
      total_income: 5000,
      success_rate: 0.8,
      average_rating: 4.7
    }
  },

  // 获取教师资格检查
  checkTeacherEligibility: async (teacherId: number) => {
    await delay(300)
    return {
      can_publish: true,
      can_accept: true,
      pending_transactions: 2,
      reasons: []
    }
  },

  // 获取收入记录
  getEarningRecords: async (params: { page: number; pageSize: number }) => {
    await delay(500)
    const earnings = [
      {
        id: 1,
        transaction_id: 102,
        amount: 200,
        status: 'completed',
        created_at: '2024-01-15T10:00:00Z',
        completed_at: '2024-01-18T16:30:00Z',
        course_title: '高中数学辅导',
        student_name: '赵同学'
      }
    ]
    
    return {
      list: earnings,
      total: earnings.length
    }
  },

  // 申请提现
  requestWithdrawal: async (data: { amount: number; bank_account: string }) => {
    await delay(800)
    return {
      id: Date.now(),
      amount: data.amount,
      status: 'pending',
      created_at: new Date().toISOString()
    }
  },

  // 获取交易历史
  getTransactionHistory: async (id: number) => {
    await delay(300)
    return [
      {
        id: 1,
        transaction_id: id,
        status: 'confirmed' as TransactionStatus,
        changed_by: 1,
        changed_by_name: '王老师',
        created_at: new Date().toISOString(),
        note: '交易已确认'
      }
    ]
  }
}