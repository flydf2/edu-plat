import request from '../utils/request'

// 支付方式枚举
export const PaymentChannel = {
  WECHAT: 'wechat',
  ALIPAY: 'alipay',
  CREDIT_CARD: 'credit_card',
  PAYPAL: 'paypal',
  OFFLINE: 'offline' // 添加线下支付方式
} as const

export type PaymentChannel = typeof PaymentChannel[keyof typeof PaymentChannel]

// 支付状态枚举
export const PaymentStatus = {
  PENDING: 'pending',
  PAID: 'paid',
  FAILED: 'failed',
  REFUNDED: 'refunded',
  REFUND_FAILED: 'refund_failed',
  CLOSED: 'closed'
} as const

export type PaymentStatus = typeof PaymentStatus[keyof typeof PaymentStatus]

// 支付方式接口
export interface PaymentChannelItem {
  id: number
  name: string
  code: PaymentChannel
  icon: string
  description: string
  is_active: boolean
  created_at: string
  updated_at: string
}

// 创建支付参数接口
export interface CreatePaymentParams {
  order_id: number
  channel: PaymentChannel
  amount: number
  description?: string
}

// 支付结果接口
export interface PaymentResult {
  id: number
  order_id: number
  transaction_id: string
  payment_method: PaymentChannel
  amount: number
  status: PaymentStatus
  created_at: string
  updated_at: string
  pay_url?: string
  qr_code?: string
}

// 退款申请参数接口
export interface RefundParams {
  payment_id: number
  refund_amount: number
  reason: string
}

// 退款结果接口
export interface RefundResult {
  id: number
  payment_id: number
  refund_no: string
  refund_amount: number
  status: string
  reason: string
  created_at: string
  updated_at: string
}

// 支付记录接口
export interface PaymentRecord {
  id: number
  order_id: number
  order_no: string
  transaction_id: string
  payment_method: PaymentChannel
  amount: number
  status: PaymentStatus
  created_at: string
  updated_at: string
}

export const paymentApi = {
  // 创建支付
  createPayment: (data: CreatePaymentParams) => {
    return request.post<PaymentResult>('/api/v1/payments', data)
  },

  // 支付回调处理
  handlePaymentCallback: (data: any) => {
    return request.post('/api/v1/payments/callback', data)
  },

  // 获取支付详情
  getPaymentDetail: (id: string) => {
    return request.get<any>(`/api/v1/payments/${id}`)
  },

  // 申请退款
  applyRefund: (data: RefundParams) => {
    return request.post<RefundResult>(`/api/v1/payments/${data.payment_id}/refund`, {
      refund_amount: data.refund_amount,
      reason: data.reason
    })
  },

  // 获取支付方式列表
  getPaymentChannels: () => {
    return request.get<{list: PaymentChannelItem[]}>('/api/v1/payments/methods')
  },

  // 获取用户的支付记录
  getUserPaymentRecords: (params?: {
    page?: number
    limit?: number
    status?: PaymentStatus
  }) => {
    return request.get<any[]>('/api/v1/payments/user', { params })
  },

  // 获取订单的支付记录
  getOrderPaymentRecords: (orderId: string) => {
    return request.get<any[]>(`/api/v1/payments/order/${orderId}`)
  },

  // 确认线下支付
  confirmOfflinePayment: (orderId: string, paymentId: string) => {
    return request.post(`/api/v1/payments/${orderId}/confirm-offline`, {
      order_id: orderId,
      payment_id: paymentId
    })
  }
}
