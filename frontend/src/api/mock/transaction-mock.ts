// 导入所需类型和枚举
import { TransactionStatus, PaymentStatus } from '../transaction'
import type { Transaction } from '../transaction'
import { Role } from '../transaction'
import { CheckinStatus } from '../transaction'
import { TaskType } from '../task'
import { TaskStatus } from '../task'
import { PriceUnit } from '../task'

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
      unit: PriceUnit.PER_HOUR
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

// 更新模拟用户数据
mockUsers.push(
  { id: 3, username: 'student_li', nickname: '李同学', avatar_url: 'https://via.placeholder.com/100x100?text=Student', role: 'student' },
  { id: 4, username: 'student_zhang', nickname: '张同学', avatar_url: 'https://via.placeholder.com/100x100?text=Student', role: 'student' },
  { id: 5, username: 'student_chen', nickname: '陈同学', avatar_url: 'https://via.placeholder.com/100x100?text=Student', role: 'student' }
)

// 更新模拟任务数据
mockTasks.push(
  {
    id: 2,
    user_id: 3,
    task_type: 'tutoring_request' as TaskType,
    title: '英语口语练习',
    description: '提高日常英语会话能力',
    subject: '英语',
    grade: '成人',
    location: {
      address: '北京市朝阳区三里屯',
      latitude: 39.9320,
      longitude: 116.4568
    },
    schedule: {
      start_date: '2024-02-05',
      end_date: '2024-02-25',
      duration: 1,
      frequency: '每周2次',
      preferred_times: ['周末下午']
    },
    price: {
      amount: 150,
      unit: PriceUnit.PER_HOUR
    },
    student_count: 1,
    requirements: '有英语教学经验',
    status: 'active' as TaskStatus,
    applications_count: 3,
    created_at: '2024-02-01T09:00:00Z',
    updated_at: '2024-02-01T09:00:00Z',
    user: mockUsers[2]
  },
  {
    id: 3,
    user_id: 4,
    task_type: 'course_offering' as TaskType,
    title: '编程入门课程',
    description: '学习Python基础编程',
    subject: '编程',
    grade: '初中',
    location: {
      address: '北京市海淀区五道口',
      latitude: 39.9969,
      longitude: 116.3592
    },
    schedule: {
      start_date: '2024-01-20',
      end_date: '2024-02-05',
      duration: 2,
      frequency: '每周1次',
      preferred_times: ['周末上午']
    },
    price: {
      amount: 1200,
      unit: PriceUnit.TOTAL
    },
    student_count: 5,
    requirements: '零基础即可',
    status: 'active' as TaskStatus,
    applications_count: 8,
    created_at: '2024-01-15T09:00:00Z',
    updated_at: '2024-01-15T09:00:00Z',
    user: mockUsers[3]
  },
  {
    id: 4,
    user_id: 5,
    task_type: 'tutoring_request' as TaskType,
    title: '物理力学辅导',
    description: '高中物理力学部分专项训练',
    subject: '物理',
    grade: '高二',
    location: {
      address: '北京市西城区',
      latitude: 39.9146,
      longitude: 116.3731
    },
    schedule: {
      start_date: '2024-01-10',
      end_date: '2024-01-20',
      duration: 1.5,
      frequency: '每周3次',
      preferred_times: ['平日晚间']
    },
    price: {
      amount: 160,
      unit: PriceUnit.PER_HOUR
    },
    student_count: 1,
    requirements: '有物理教学经验',
    status: 'active' as TaskStatus,
    applications_count: 4,
    created_at: '2024-01-05T08:30:00Z',
    updated_at: '2024-01-05T08:30:00Z',
    user: mockUsers[4]
  },
  {
    id: 5,
    user_id: 2,
    task_type: 'course_offering' as TaskType,
    title: '化学实验指导',
    description: '高中化学实验操作技巧',
    subject: '化学',
    grade: '高三',
    location: {
      address: '北京市丰台区',
      latitude: 39.8636,
      longitude: 116.3522
    },
    schedule: {
      start_date: '2024-01-25',
      end_date: '2024-02-05',
      duration: 3,
      frequency: '每周1次',
      preferred_times: ['周末全天']
    },
    price: {
      amount: 600,
      unit: PriceUnit.TOTAL
    },
    student_count: 3,
    requirements: '有化学实验教学经验',
    status: 'active' as TaskStatus,
    applications_count: 2,
    created_at: '2024-01-20T09:00:00Z',
    updated_at: '2024-01-20T09:00:00Z',
    user: mockUsers[1]
  }
)

// 模拟交易数据
export const mockTransactions: Transaction[] = [
  {
    id: 101,
    task_id: 1,
    teacher_id: 1,
    student_id: 2,
    status: 'confirmed' as TransactionStatus,
    interview_required: true,
    interview_id: 1,
    schedule: {
      start_time: '2024-02-15T09:00:00Z',
      end_time: '2024-02-15T11:00:00Z',
      location: {
        address: '北京市海淀区中关村',
        latitude: 39.9042,
        longitude: 116.4074
      }
    },
    price: {
      amount: 400,
      payment_status: 'paid' as PaymentStatus
    },
    verification_code: 'ABC123',
    checkin_records: [],
    created_at: '2024-02-01T08:00:00Z',
    updated_at: '2024-02-01T08:00:00Z',
    task: mockTasks[0],
    teacher: mockUsers[0],
    student: mockUsers[1]
  },
  {
    id: 102,
    task_id: 2,
    teacher_id: 1,
    student_id: 3,
    status: 'in_progress' as TransactionStatus,
    interview_required: false,
    schedule: {
      start_time: '2024-02-05T14:00:00Z',
      end_time: '2024-02-25T16:00:00Z',
      location: {
        address: '北京市朝阳区',
        latitude: 39.9269,
        longitude: 116.4551
      }
    },
    price: {
      amount: 1500,
      payment_status: 'paid' as PaymentStatus
    },
    verification_code: 'DEF456',
    checkin_records: [],
    created_at: '2024-02-01T10:00:00Z',
    updated_at: '2024-02-05T14:30:00Z',
    task: mockTasks[1],
    teacher: mockUsers[0],
    student: mockUsers[2]
  },
  {
    id: 103,
    task_id: 3,
    teacher_id: 1,
    student_id: 4,
    status: 'interview_completed' as TransactionStatus,
    interview_required: false,
    schedule: {
      start_time: '2024-01-20T10:00:00Z',
      end_time: '2024-02-05T12:00:00Z',
      location: {
        address: '北京市海淀区五道口',
        latitude: 39.9969,
        longitude: 116.3592
      }
    },
    price: {
      amount: 1200,
      payment_status: 'paid' as PaymentStatus
    },
    verification_code: 'GHI789',
    checkin_records: [],
    created_at: '2024-01-15T09:00:00Z',
    updated_at: '2024-02-05T12:30:00Z',
    task: mockTasks[2],
    teacher: mockUsers[0],
    student: mockUsers[3]
  },
  {
    id: 104,
    task_id: 4,
    teacher_id: 1,
    student_id: 5,
    status: 'completed' as TransactionStatus,
    interview_required: true,
    schedule: {
      start_time: '2024-01-10T16:00:00Z',
      end_time: '2024-01-20T18:00:00Z',
      location: {
        address: '北京市西城区',
        latitude: 39.9146,
        longitude: 116.3731
      }
    },
    price: {
      amount: 800,
      payment_status: 'paid' as PaymentStatus
    },
    verification_code: 'JKL012',
    checkin_records: [],
    created_at: '2024-01-05T08:30:00Z',
    updated_at: '2024-01-20T18:30:00Z',
    task: mockTasks[3],
    teacher: mockUsers[0],
    student: mockUsers[4]
  },
  {
    id: 105,
    task_id: 5,
    teacher_id: 1,
    student_id: 2,
    status: 'cancelled' as TransactionStatus,
    interview_required: false,
    schedule: {
      start_time: '2024-01-25T09:00:00Z',
      end_time: '2024-02-05T11:00:00Z',
      location: {
        address: '北京市丰台区',
        latitude: 39.8636,
        longitude: 116.3522
      }
    },
    price: {
      amount: 600,
      payment_status: 'pending' as PaymentStatus
    },
    verification_code: 'MNO345',
    checkin_records: [],
    created_at: '2024-01-20T09:00:00Z',
    updated_at: '2024-01-24T10:30:00Z',
    task: mockTasks[4],
    teacher: mockUsers[0],
    student: mockUsers[1]
  }
]

// 模拟交易API
export const transactionAPIMock = {
  // 获取教师交易列表
  getTeacherTransactions: async (params: {
    page: number
    pageSize: number
    keyword?: string
    status?: string
    startDate?: string
    endDate?: string
    sort?: string
    order?: string
  }) => {
    await delay(800)
    let filtered = [...mockTransactions]
    
    // 筛选教师ID为1的交易（当前登录教师）
    filtered = filtered.filter(t => t.teacher_id === 1)
    
    // 关键词搜索
    if (params.keyword) {
      const keyword = params.keyword.toLowerCase()
      filtered = filtered.filter(t => 
        (t.task?.title && t.task.title.toLowerCase().includes(keyword)) || 
        t.id.toString().includes(keyword) ||
        (t.student?.nickname && t.student.nickname.toLowerCase().includes(keyword))
      )
    }
    
    // 状态筛选
    if (params.status) {
      filtered = filtered.filter(t => t.status === params.status)
    }
    
    // 日期范围筛选 - 使用临时变量和类型断言
    const startDateStr = params.startDate as string;
    if (startDateStr && typeof startDateStr === 'string') {
      const startDate = new Date(startDateStr);
      if (!isNaN(startDate.getTime())) {
        filtered = filtered.filter(t => {
          const transactionStartTime = t.schedule?.start_time;
          if (!transactionStartTime) return false;
          
          const transactionDate = new Date(transactionStartTime);
          return !isNaN(transactionDate.getTime()) && transactionDate >= startDate;
        });
      }
    }
    
    const endDateStr = params.endDate as string;
    if (endDateStr && typeof endDateStr === 'string') {
      const endDate = new Date(endDateStr);
      if (!isNaN(endDate.getTime())) {
        filtered = filtered.filter(t => {
          const transactionEndTime = t.schedule?.end_time;
          if (!transactionEndTime) return false;
          
          const transactionDate = new Date(transactionEndTime);
          return !isNaN(transactionDate.getTime()) && transactionDate <= endDate;
        });
      }
    }
    
    // 排序
    if (params.sort) {
      filtered.sort((a, b) => {
        const sortKey = params.sort as keyof typeof a
        const fieldA = a[sortKey]
        const fieldB = b[sortKey]
        
        if (typeof fieldA === 'string' && typeof fieldB === 'string') {
          return params.order === 'desc' 
            ? fieldB.localeCompare(fieldA) 
            : fieldA.localeCompare(fieldB)
        } else if (typeof fieldA === 'number' && typeof fieldB === 'number') {
          return params.order === 'desc' ? fieldB - fieldA : fieldA - fieldB
        }
        
        return 0
      })
    }
    
    // 分页
    const start = (params.page - 1) * params.pageSize
    const end = start + params.pageSize
    
    return {
      list: filtered.slice(start, end),
      total: filtered.length
    }
  },
  
  // 确认交易完成
  confirmCompletion: async (id: number) => {
    await delay(700)
    const index = mockTransactions.findIndex(t => t.id === id)
    if (index === -1) {
      throw new Error('交易不存在')
    }
    
    if (mockTransactions[index].status !== 'interview_completed') {
      throw new Error('只有面试完成状态的交易才能确认完成')
    }
    
    mockTransactions[index].status = 'completed' as TransactionStatus
    mockTransactions[index].updated_at = new Date().toISOString()
    
    return {
      success: true,
      message: '确认完成成功'
    }
  },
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
      status: CheckinStatus.SUCCESS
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
  cancelTransaction: async (id: number, _data: { reason: string; cancellation_fee?: number }) => {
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
  submitReview: async (_id: number, _data: { rating: number; comment: string; anonymous: boolean }) => {
    await delay(500)
    return {
      success: true,
      message: '评价提交成功'
    }
  },

  // 获取交易统计
  getTransactionStats: async (_params: { period?: string }) => {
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
  checkTeacherEligibility: async (_teacherId: number) => {
    await delay(300)
    return {
      can_publish: true,
      can_accept: true,
      pending_transactions: 2,
      reasons: []
    }
  },

  // 获取收入记录
  getEarningRecords: async (_params: { page: number; pageSize: number }) => {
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