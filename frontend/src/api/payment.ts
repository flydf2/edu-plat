import request from '@/utils/request'

// 支付方式枚举
export enum PaymentMethod {
  WECHAT = 'wechat',
  ALIPAY = 'alipay',
  CREDIT_CARD = 'credit_card',
  PAYPAL = 'paypal'
}

// 支付状态枚举
export enum PaymentStatus {
  PENDING = 'pending',
  PAID = 'paid',
  FAILED = 'failed',
  REFUNDED = 'refunded',
  REFUND_FAILED = 'refund_failed',
  CLOSED = 'closed'
}

// 支付方式接口
export interface PaymentMethodItem {
  id: number
  name: string
  code: PaymentMethod
  icon: string
  description: string
  is_active: boolean
  created_at: string
  updated_at: string
}

// 创建支付参数接口
export interface CreatePaymentParams {
  order_id: number
  payment_method: PaymentMethod
  amount: number
  description?: string
}

// 支付结果接口
export interface PaymentResult {
  id: number
  order_id: number
  transaction_id: string
  payment_method: PaymentMethod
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
  payment_method: PaymentMethod
  amount: number
  status: PaymentStatus
  created_at: string
  updated_at: string
}

export const paymentAPI = {
  // 创建支付
  createPayment: (data: CreatePaymentParams) => {
    return request<{ data: PaymentResult }>({
      url: '/api/v1/payments/create',
      method: 'post',
      data
    })
  },

  // 支付回调处理
  handlePaymentCallback: (data: any) => {
    return request({
      url: '/api/v1/payments/callback',
      method: 'post',
      data
    })
  },

  // 查询支付状态
  getPaymentStatus: (id: number) => {
    return request<{ data: PaymentStatus }>({
      url: `/api/v1/payments/${id}/status`,
      method: 'get'
    })
  },

  // 申请退款
  applyRefund: (data: RefundParams) => {
    return request<{ data: RefundResult }>({
      url: `/api/v1/payments/${data.payment_id}/refund`,
      method: 'post',
      data: {
        refund_amount: data.refund_amount,
        reason: data.reason
      }
    })
  },

  // 获取支付方式列表
  getPaymentMethods: () => {
    return request<{ data: PaymentMethodItem[] }>({
      url: '/api/v1/payments/methods',
      method: 'get'
    })
  },

  // 获取支付记录
  getPaymentRecords: (params: { page: number, page_size: number, status?: PaymentStatus }) => {
    return request<{ data: { list: PaymentRecord[], total: number } }>({
      url: '/api/v1/payments/records',
      method: 'get',
      params
    })
  }
}