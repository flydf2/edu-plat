import axios from 'axios'
import { ElMessage } from 'element-plus'
import { getToken } from '@/utils/auth'

// 创建收入服务专用axios实例
const earningsRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_EARNINGS_API || import.meta.env.VITE_APP_ORDER_API as string,
  timeout: 10000 // 10秒超时
})

// 请求拦截器
earningsRequest.interceptors.request.use(
  (config) => {
    // 添加token
    const token = getToken()
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    // 添加时间戳避免缓存
    config.params = { ...config.params, _t: Date.now() }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器
earningsRequest.interceptors.response.use(
  (response) => {
    const res = response.data
    return res
  },
  (error) => {
    // 处理网络错误
    let errorMessage = '请求失败'
    if (error.response) {
      // 服务器返回了错误状态码
      const status = error.response.status
      switch (status) {
        case 401:
          errorMessage = '未授权，请重新登录'
          break
        case 403:
          errorMessage = '权限不足'
          break
        case 404:
          errorMessage = '请求资源不存在'
          break
        case 500:
          errorMessage = '服务器内部错误'
          break
        default:
          errorMessage = `请求失败，状态码: ${status}`
      }
    } else if (error.request) {
      // 请求已发送但未收到响应
      errorMessage = '请求超时'
    } else {
      // 设置请求时发生错误
      errorMessage = `请求错误: ${error.message}`
    }
    ElMessage.error(errorMessage)
    return Promise.reject(error)
  }
)

// 收入状态枚举
export enum EarningsStatus {
  PENDING = 'pending',      // 待结算
  SETTLED = 'settled',      // 已结算
  PROCESSING = 'processing', // 处理中
  FAILED = 'failed'         // 失败
}

// 提现状态枚举
export enum WithdrawalStatus {
  PENDING = 'pending',      // 待处理
  PROCESSING = 'processing', // 处理中
  COMPLETED = 'completed',   // 已完成
  FAILED = 'failed',        // 失败
  CANCELLED = 'cancelled'   // 已取消
}

// 提现方式枚举
export enum WithdrawalMethod {
  BANK = 'bank',           // 银行卡
  ALIPAY = 'alipay',       // 支付宝
  WECHAT = 'wechat'        // 微信
}

// 收入概览接口
export interface EarningsOverview {
  totalEarnings: number        // 总收入
  monthlyEarnings: number      // 本月收入
  soldCourses: number          // 销售课程数
  totalStudents: number        // 学生总数
  availableBalance: number     // 可提现余额
  pendingAmount: number        // 待结算金额
  thisMonthChange: number      // 本月变化率
  lastMonthChange: number      // 上月变化率
}

// 课程收入排行接口
export interface CourseEarnings {
  id: number                   // 课程ID
  title: string                // 课程标题
  cover: string                // 课程封面
  studentCount: number         // 学生数量
  earnings: number             // 收入金额
  trend: number                // 趋势变化率
  completionRate: number       // 完成率
  averageRating: number        // 平均评分
}

// 收入明细接口
export interface EarningsDetail {
  id: number                   // 收入记录ID
  date: string                 // 收入日期
  courseId: number             // 课程ID
  courseTitle: string          // 课程名称
  studentId: number            // 学生ID
  studentName: string          // 学生姓名
  amount: number               // 订单金额
  commission: number           // 平台抽成
  netAmount: number            // 实际收入
  status: EarningsStatus       // 结算状态
  orderNo: string              // 订单号
  settlementDate?: string      // 结算日期
  remark?: string              // 备注
}

// 提现记录接口
export interface WithdrawalRecord {
  id: number                   // 提现记录ID
  date: string                 // 申请时间
  amount: number               // 提现金额
  method: WithdrawalMethod     // 提现方式
  status: WithdrawalStatus     // 提现状态
  remark?: string              // 备注
  accountInfo?: string         // 账户信息
  processedAt?: string         // 处理时间
  failureReason?: string       // 失败原因
}

// 提现申请参数接口
export interface WithdrawalRequest {
  amount: number               // 提现金额
  method: WithdrawalMethod     // 提现方式
  remark?: string              // 备注
  accountInfo?: string         // 账户信息
}

// 收入统计查询参数接口
export interface EarningsQueryParams {
  timeRange?: string           // 时间范围：7days, 30days, 3months, 1year
  startDate?: string           // 开始日期
  endDate?: string             // 结束日期
  courseId?: number            // 课程ID
  status?: EarningsStatus      // 收入状态
  page?: number                // 页码
  pageSize?: number            // 每页大小
}

// 收入明细查询参数接口
export interface EarningsDetailQueryParams {
  startDate?: string           // 开始日期
  endDate?: string             // 结束日期
  status?: EarningsStatus      // 收入状态
  courseId?: number            // 课程ID
  studentId?: number           // 学生ID
  page?: number                // 页码
  pageSize?: number            // 每页大小
  sortBy?: string              // 排序字段
  sortOrder?: 'asc' | 'desc'   // 排序顺序
}

// 收入管理API类
export class EarningsAPI {
  /**
   * 获取收入概览数据
   */
  static async getOverview(): Promise<EarningsOverview> {
    try {
      const response = await earningsRequest.get('/api/v1/courses/earnings/overview')
      return response.data
    } catch (error) {
      console.error('获取收入概览失败:', error)
      throw error
    }
  }

  /**
   * 获取课程收入排行
   */
  static async getCourseRankings(params?: { limit?: number }): Promise<CourseEarnings[]> {
    try {
      const response = await earningsRequest.get('/api/v1/courses/earnings/courses/ranking', { params })
      return response.data
    } catch (error) {
      console.error('获取课程收入排行失败:', error)
      throw error
    }
  }

  /**
   * 获取收入明细列表
   */
  static async getEarningsDetails(params: EarningsDetailQueryParams): Promise<{
    data: EarningsDetail[]
    total: number
    page: number
    pageSize: number
  }> {
    try {
      const response = await earningsRequest.get('/api/v1/courses/earnings/details', { params })
      return response.data
    } catch (error) {
      console.error('获取收入明细失败:', error)
      throw error
    }
  }

  /**
   * 获取收入趋势数据
   */
  static async getEarningsTrend(params: EarningsQueryParams): Promise<{
    dates: string[]
    earnings: number[]
    studentCounts: number[]
  }> {
    try {
      const response = await earningsRequest.get('/api/v1/courses/earnings/trend', { params })
      return response.data
    } catch (error) {
      console.error('获取收入趋势失败:', error)
      throw error
    }
  }

  /**
   * 获取可提现余额
   */
  static async getBalance(): Promise<{
    availableBalance: number
    pendingAmount: number
    totalEarnings: number
  }> {
    try {
      const response = await earningsRequest.get('/api/v1/courses/earnings/balance')
      return response.data
    } catch (error) {
      console.error('获取余额失败:', error)
      throw error
    }
  }

  /**
   * 提交提现申请
   */
  static async submitWithdrawal(data: WithdrawalRequest): Promise<{
    id: number
    status: WithdrawalStatus
    message: string
  }> {
    try {
      const response = await earningsRequest.post('/api/v1/courses/earnings/withdrawal', data)
      return response.data
    } catch (error) {
      console.error('提交提现申请失败:', error)
      throw error
    }
  }

  /**
   * 获取提现记录
   */
  static async getWithdrawalHistory(params?: {
    page?: number
    pageSize?: number
    status?: WithdrawalStatus
    startDate?: string
    endDate?: string
  }): Promise<{
    data: WithdrawalRecord[]
    total: number
    page: number
    pageSize: number
  }> {
    try {
      const response = await earningsRequest.get('/api/v1/courses/earnings/withdrawal-history', { params })
      return response.data
    } catch (error) {
      console.error('获取提现记录失败:', error)
      throw error
    }
  }

  /**
   * 取消提现申请
   */
  static async cancelWithdrawal(withdrawalId: number): Promise<{
    success: boolean
    message: string
  }> {
    try {
      const response = await earningsRequest.post(`/api/v1/courses/earnings/withdrawal/${withdrawalId}/cancel`)
      return response.data
    } catch (error) {
      console.error('取消提现申请失败:', error)
      throw error
    }
  }

  /**
   * 导出收入明细
   */
  static async exportEarnings(params: EarningsDetailQueryParams): Promise<Blob> {
    try {
      const response = await earningsRequest.get('/api/v1/courses/earnings/export', {
        params,
        responseType: 'blob'
      })
      return response.data
    } catch (error) {
      console.error('导出收入明细失败:', error)
      throw error
    }
  }

  /**
   * 获取收入统计报表
   */
  static async getEarningsReport(params: EarningsQueryParams): Promise<{
    summary: {
      totalRevenue: number
      totalOrders: number
      averageOrderValue: number
      conversionRate: number
    }
    trends: {
      daily: Array<{ date: string; revenue: number; orders: number }>
      weekly: Array<{ week: string; revenue: number; orders: number }>
      monthly: Array<{ month: string; revenue: number; orders: number }>
    }
    topCourses: CourseEarnings[]
    topStudents: Array<{
      id: number
      name: string
      totalSpent: number
      courseCount: number
    }>
  }> {
    try {
      const response = await earningsRequest.get('/api/v1/courses/earnings/report', { params })
      return response.data
    } catch (error) {
      console.error('获取收入统计报表失败:', error)
      throw error
    }
  }
}

// 导出默认实例
export default EarningsAPI
