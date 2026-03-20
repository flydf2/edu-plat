import request from '@/utils/request'

// 支付状态枚举
export enum PaymentStatus {
  PENDING = 'PENDING',
  PAID = 'paid',
  COMPLETED = 'COMPLETED',
  FAILED = 'FAILED',
  REFUNDED = 'REFUNDED'
}

// 支付渠道枚举
export enum PaymentChannel {
  WECHAT = 'wechat',
  ALIPAY = 'alipay',
  CARD = 'card',
  OFFLINE = 'offline'
}

// 时间段枚举
export enum Period {
  WEEK = 'week',
  MONTH = 'month',
  YEAR = 'year'
}

// 支付对象接口
export interface Payment {
  id: number
  order_id: number
  user_id: number
  amount: number
  status: PaymentStatus
  channel: PaymentChannel
  transaction_id: string
  channel_trade_no: string
  payment_time?: string
  refund_amount: number
  created_at: string
  updated_at: string
}

// 支付列表响应接口
export interface PaymentListResponse {
  list: Payment[]
  total: number
  page: number
  size: number
}

// 支付服务 API
export const paymentAdminAPI = {
  // 获取所有支付记录（分页）
  getPayments: (params: {
    page: number
    page_size: number
  }) => {
    return request<{
      code: number
      message: string
      data: PaymentListResponse
    }>({
      url: '/api/v1/payments/admin',
      method: 'get',
      params
    })
  },

  // 获取支付详情
  getPaymentDetail: (id: number) => {
    return request<{
      code: number
      message: string
      data: Payment
    }>({
      url: `/api/v1/payments/admin/${id}`,
      method: 'get'
    })
  }
}
