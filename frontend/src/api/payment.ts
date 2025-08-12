import axios from 'axios'
import { ElMessage } from 'element-plus'
import { getToken } from '@/utils/auth'

// 创建支付服务专用axios实例
const paymentRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_ORDER_API as string,
  timeout: 8000 // 8秒超时
})

// 请求拦截器
paymentRequest.interceptors.request.use(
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
paymentRequest.interceptors.response.use(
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
          // 可以在这里添加跳转登录页的逻辑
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

// 支付方式枚举
export enum PaymentMethod {
  WECHAT = 'wechat',
  ALIPAY = 'alipay',
  CREDIT_CARD = 'credit_card',
  PAYPAL = 'paypal',
  OFFLINE = 'offline' // 添加线下支付方式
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
    return paymentRequest<PaymentResult>({
      url: '/api/v1/payments',
      method: 'post',
      data
    })
  },

  // 支付回调处理
  handlePaymentCallback: (data: any) => {
    return paymentRequest({
      url: '/api/v1/payments/callback',
      method: 'post',
      data
    })
  },

  // 获取支付详情
  getPaymentDetail: (id: number) => {
    return paymentRequest<any>({
      url: `/api/v1/payments/${id}`,
      method: 'get'
    })
  },

  // 申请退款
  applyRefund: (data: RefundParams) => {
    return paymentRequest<RefundResult>({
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
    return paymentRequest<PaymentMethodItem[]>({
      url: '/api/v1/payments/methods',
      method: 'get'
    })
  },

  // 获取用户的支付记录
  getUserPaymentRecords: (params: { page: number, pageSize: number, status?: PaymentStatus }) => {
    return paymentRequest<any[]>({
      url: '/api/v1/payments/user',
      method: 'get',
      params
    })
  },

  // 获取订单的支付记录
  getOrderPaymentRecords: (orderId: number) => {
    return paymentRequest<any[]>({
      url: `/api/v1/payments/order/${orderId}`,
      method: 'get'
    })
  },

  // 添加获取支付渠道凭证接口
  // 获取支付渠道凭证
  getPaymentCredentials: (orderId: number, paymentMethod: PaymentMethod) => {
    return paymentRequest<{
      credentials: string,
      qr_code?: string,
      expires_at: string
    }>({
      url: `/api/v1/payments/${orderId}/credentials`,
      method: 'get',
      params: {
        payment_method: paymentMethod
      }
    })
  },

  // 添加线下支付确认接口
  // 确认线下支付
  confirmOfflinePayment: (orderId: number) => {
    return paymentRequest({
      url: `/api/v1/payments/${orderId}/confirm-offline`,
      method: 'post'
    })
  }
}
