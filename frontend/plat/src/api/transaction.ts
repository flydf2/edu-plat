import request from '@/utils/request'
import type { Task } from './task'
import type { UserInfo } from './task'

// 交易状态枚举
export enum TransactionStatus {
  CONFIRMED = 'confirmed',
  INTERVIEW_PENDING = 'interview_pending',
  INTERVIEW_COMPLETED = 'interview_completed',
  IN_PROGRESS = 'in_progress',
  COMPLETED = 'completed',
  CANCELLED = 'cancelled'
}

// 支付状态枚举
export enum PaymentStatus {
  PENDING = 'pending',
  PAID = 'paid',
  REFUNDED = 'refunded'
}

// 签到状态枚举
export enum CheckinStatus {
  SUCCESS = 'success',
  FAILED = 'failed'
}

// 角色枚举
export enum Role {
  TEACHER = 'teacher',
  STUDENT = 'student'
}

// 时间段枚举
export enum Period {
  WEEK = 'week',
  MONTH = 'month',
  YEAR = 'year'
}

// 交易位置接口
export interface TransactionLocation {
  address: string
  latitude: number
  longitude: number
}

// 交易日程接口
export interface TransactionSchedule {
  start_time: string
  end_time: string
  location: TransactionLocation
}

// 交易价格接口
export interface TransactionPrice {
  amount: number
  payment_status: PaymentStatus
}

// 签到记录接口
export interface CheckinRecord {
  id: number
  transaction_id: number
  user_id: number
  user_type: Role
  checkin_time: string
  location: { latitude: number, longitude: number }
  status: CheckinStatus
}

// 交易接口
export interface Transaction {
  id: number
  task_id: number
  teacher_id: number
  student_id: number
  status: TransactionStatus
  interview_required: boolean
  interview_id?: number
  schedule: TransactionSchedule
  price: TransactionPrice
  verification_code?: string
  checkin_records: CheckinRecord[]
  created_at: string
  updated_at: string
  task: Task
  teacher: UserInfo
  student: UserInfo
  // 为了组件中能直接使用这些字段
  task_title?: string
  student_name?: string
  total_amount?: number
  paid_amount?: number
  start_date?: string
  end_date?: string
}

// 创建交易参数接口
export interface CreateTransactionParams {
  task_id: number
  partner_id: number
  interview_required: boolean
  interview_id?: number
  schedule: TransactionSchedule
}

// 更新交易状态参数接口
export interface UpdateTransactionStatusParams {
  status: TransactionStatus
  note?: string
}

// 签到参数接口
export interface CheckinParams {
  location: { latitude: number, longitude: number }
  note?: string
}

// 验证完成参数接口
export interface VerifyCompletionParams {
  verification_code: string
}

// 取消交易参数接口
export interface CancelTransactionParams {
  reason: string
  cancellation_fee?: number
}

// 提交评价参数接口
export interface SubmitReviewParams {
  rating: number
  comment: string
  anonymous: boolean
}

// 交易统计接口
export interface TransactionStats {
  total_transactions: number
  completed_transactions: number
  cancelled_transactions: number
  total_income: number
  success_rate: number
  average_rating: number
}

// 教师资格检查结果接口
export interface TeacherEligibilityResult {
  can_publish: boolean
  can_accept: boolean
  pending_transactions: number
  reasons: string[]
}

// 收入记录接口
export interface EarningRecord {
  id: number
  transaction_id: number
  amount: number
  status: string
  created_at: string
  completed_at?: string
  course_title: string
  student_name: string
}

// 提现申请参数接口
export interface WithdrawalParams {
  amount: number
  bank_account: string
}

// 交易历史记录接口
export interface TransactionHistory {
  id: number
  transaction_id: number
  status: TransactionStatus
  changed_by: number
  changed_by_name: string
  created_at: string
  note?: string
}

export const transactionAPI = {
  // 获取教师交易列表
  getTeacherTransactions: (params: {
    page: number
    pageSize: number
    keyword?: string
    status?: string
    startDate?: string
    endDate?: string
    sort?: string
    order?: string
  }) => {
    return request<{ list: Transaction[], total: number }>({
      url: '/api/v1/transactions/teacher',
      method: 'get',
      params
    })
  },
  // 创建交易
  createTransaction: (data: CreateTransactionParams) => {
    return request<Transaction>({
      url: '/api/v1/transactions',
      method: 'post',
      data
    })
  },

  // 获取我的交易列表
  getMyTransactions: (params: {
    page: number
    pageSize: number
    status?: TransactionStatus
    role?: Role
  }) => {
    return request<{ list: Transaction[], total: number }>({
      url: '/api/v1/transactions/my',
      method: 'get',
      params
    })
  },

  // 获取交易详情
  getTransactionDetail: (id: number) => {
    return request<Transaction>({
      url: `/api/v1/transactions/${id}`,
      method: 'get'
    })
  },

  // 更新交易状态
  updateTransactionStatus: (id: number, data: UpdateTransactionStatusParams) => {
    return request({
      url: `/api/v1/transactions/${id}/status`,
      method: 'put',
      data
    })
  },

  // 签到
  checkin: (id: number, data: CheckinParams) => {
    return request({
      url: `/api/v1/transactions/${id}/checkin`,
      method: 'post',
      data
    })
  },

  // 生成验证码
  generateVerificationCode: (id: number) => {
    return request<{ verification_code: string, expires_at: string }>({
      url: `/api/v1/transactions/${id}/verification-code`,
      method: 'post'
    })
  },

  // 验证课程完成
  verifyCompletion: (id: number, data: VerifyCompletionParams) => {
    return request({
      url: `/api/v1/transactions/${id}/verify-completion`,
      method: 'post',
      data
    })
  },

  // 取消交易
  cancelTransaction: (id: number, data: CancelTransactionParams) => {
    return request({
      url: `/api/v1/transactions/${id}/cancel`,
      method: 'post',
      data
    })
  },

  // 获取签到记录
  getCheckinRecords: (transactionId: number) => {
    return request<{ list: CheckinRecord[], total: number }>({
      url: `/api/v1/transactions/${transactionId}/checkins`,
      method: 'get'
    })
  },

  // 提交评价
  submitReview: (id: number, data: SubmitReviewParams) => {
    return request({
      url: `/api/v1/transactions/${id}/review`,
      method: 'post',
      data
    })
  },

  // 获取交易统计
  getTransactionStats: (params: {
    role?: Role
    period?: Period
  }) => {
    return request<TransactionStats>({
      url: '/api/v1/transactions/stats',
      method: 'get',
      params
    })
  },

  // 检查教师发布资格
  checkTeacherEligibility: () => {
    return request<TeacherEligibilityResult>({
      url: '/api/v1/transactions/teacher-eligibility',
      method: 'get'
    })
  },

  // 获取收入记录
  getEarnings: (params: {
    page: number
    pageSize: number
    start_date?: string
    end_date?: string
  }) => {
    return request<{ list: EarningRecord[], total: number }>({
      url: '/api/v1/transactions/earnings',
      method: 'get',
      params
    })
  },

  // 申请提现
  applyWithdrawal: (data: WithdrawalParams) => {
    return request({
      url: '/api/v1/transactions/withdrawal',
      method: 'post',
      data
    })
  },

  // 获取交易历史记录
  getTransactionHistory: (transactionId: number) => {
    return request<{ list: TransactionHistory[], total: number }>({
      url: `/api/v1/transactions/${transactionId}/history`,
      method: 'get'
    })
  }
}