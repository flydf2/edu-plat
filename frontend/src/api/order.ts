import axios from 'axios'
import { ElMessage } from 'element-plus'
import { getToken } from '@/utils/auth'

// 创建订单服务专用axios实例
const orderRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_ORDER_API as string,
  timeout: 8000 // 8秒超时
})

// 请求拦截器
orderRequest.interceptors.request.use(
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
orderRequest.interceptors.response.use(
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

// 订单状态枚举
export enum OrderStatus {
  PENDING = 'pending',
  PAID = 'paid',
  UNPAID = 'unpaid',
  CANCELLED = 'cancelled',
  CONFIRMED = 'confirmed',
  COMPLETED = 'completed',
  REFUNDED = 'refunded',
  REFUND_FAILED = 'refund_failed'
}

// 订单项目接口
export interface OrderItem {
  id: number
  order_id: number
  course_id: number
  course_title: string
  course_cover: string
  price: number
  quantity: number
  created_at: string
  updated_at: string
}

// 订单信息接口
export interface Order {
  id: number
  order_no: string
  user_id: number
  total_amount: number
  status: OrderStatus
  payment_method: string
  transaction_id: string
  created_at: string
  updated_at: string
  items: OrderItem[]
}

// 创建订单参数接口
export interface CreateOrderParams {
  course_id: number
  price: number
  quantity: number
  course_name: string
  teacher_name: string
  payment_method: string
  teacher_id: number
}

// 退款申请参数接口
export interface ApplyRefundParams {
  order_id: number
  refund_amount: number
  reason: string
}

// 课时记录接口
export interface LessonRecord {
  id: number
  order_id: number
  lesson_id: number
  lesson_title: string
  start_time: string
  end_time: string
  status: string
  created_at: string
  updated_at: string
}

// 创建课时记录参数接口
export interface CreateLessonRecordParams {
  order_id: number
  lesson_id: number
  start_time: string
  end_time: string
}

// 更新课时状态参数接口
export interface UpdateLessonStatusParams {
  order_id: number
  lesson_id: number
  status: string
}

export const orderAPI = {
  // 创建订单
  createOrder: (data: CreateOrderParams) => {
    return orderRequest<Order>({
      url: '/api/v1/orders',
      method: 'post',
      data
    })
  },

  // 获取订单列表
  getOrderList: (params: { page: number, pageSize: number, status?: OrderStatus }) => {
    return orderRequest<{ list: Order[], total: number }>({
      url: '/api/v1/orders',
      method: 'get',
      params
    })
  },

  // 获取订单详情
  getOrderDetail: (id: number) => {
    return orderRequest<Order>({
      url: `/api/v1/orders/${id}`,
      method: 'get'
    })
  },

  // 取消订单
  cancelOrder: (id: number) => {
    return orderRequest({
      url: `/api/v1/orders/${id}/cancel`,
      method: 'put'
    })
  },

  // 确认订单
  confirmOrder: (id: number) => {
    return orderRequest<Order>({
      url: `/api/v1/orders/${id}/confirm`,
      method: 'put'
    })
  },

  // 完成订单
  completeOrder: (id: number) => {
    return orderRequest<Order>({
      url: `/api/v1/orders/${id}/complete`,
      method: 'put'
    })
  },

  // 申请退款
  applyRefund: (data: ApplyRefundParams) => {
    return orderRequest({
      url: `/api/v1/orders/${data.order_id}/refund`,
      method: 'post',
      data
    })
  },

  // 获取退款列表
  getRefundList: (params: { page: number, pageSize: number }) => {
    return orderRequest<{ list: any[], total: number }>({
      url: '/api/v1/orders/refunds',
      method: 'get',
      params
    })
  },

  // 处理退款
  handleRefund: (id: number, data: { status: string, reason?: string }) => {
    return orderRequest({
      url: `/api/v1/orders/refunds/${id}`,
      method: 'put',
      data
    })
  },

  // 获取课时记录
  getLessonRecords: (orderId: number) => {
    return orderRequest<LessonRecord[]>({
      url: `/api/v1/orders/${orderId}/lessons`,
      method: 'get'
    })
  },

  // 创建课时记录
  createLessonRecord: (data: CreateLessonRecordParams) => {
    return orderRequest<LessonRecord>({
      url: `/api/v1/orders/${data.order_id}/lessons`,
      method: 'post',
      data
    })
  },

  // 更新课时状态
  updateLessonStatus: (data: UpdateLessonStatusParams) => {
    return orderRequest(
      {
        url: `/api/v1/orders/${data.order_id}/lessons/${data.lesson_id}`,
        method: 'put',
        data: {
          status: data.status
        }
      }
    )
  }
}