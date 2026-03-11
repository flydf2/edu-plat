import request from '../utils/request'

// 订单状态枚举
export const OrderStatus = {
  PENDING: 'pending',
  PAID: 'paid',
  UNPAID: 'unpaid',
  CANCELLED: 'cancelled',
  CONFIRMED: 'confirmed',
  COMPLETED: 'completed',
  REFUNDED: 'refunded',
  REFUND_FAILED: 'refund_failed'
} as const

export type OrderStatus = typeof OrderStatus[keyof typeof OrderStatus]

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

export const orderApi = {
  // 创建订单
  createOrder: (data: CreateOrderParams) => {
    return request.post<Order>('/api/v1/orders', data)
  },

  // 获取订单列表
  getOrders: (params?: { page?: number; limit?: number; status?: OrderStatus }) => {
    return request.get<{ list: Order[], total: number }>('/api/v1/orders', { params })
  },

  // 获取订单详情
  getOrderDetail: (id: string) => {
    return request.get<Order>(`/api/v1/orders/${id}`)
  },

  // 取消订单
  cancelOrder: (id: string) => {
    return request.put(`/api/v1/orders/${id}/cancel`)
  },

  // 确认订单
  confirmOrder: (id: string) => {
    return request.put<Order>(`/api/v1/orders/${id}/confirm`)
  },

  // 完成订单
  completeOrder: (id: string) => {
    return request.put<Order>(`/api/v1/orders/${id}/complete`)
  },

  // 申请退款
  applyRefund: (data: ApplyRefundParams) => {
    return request.post(`/api/v1/orders/${data.order_id}/refund`, data)
  },

  // 获取退款列表
  getRefundList: (params?: { page?: number; limit?: number }) => {
    return request.get<{ list: any[], total: number }>('/api/v1/orders/refunds', { params })
  },

  // 处理退款
  handleRefund: (id: string, data: { status: string, reason?: string }) => {
    return request.put(`/api/v1/orders/refunds/${id}`, data)
  },

  // 获取课时记录
  getLessonRecords: (orderId: string) => {
    return request.get<LessonRecord[]>(`/api/v1/orders/${orderId}/lessons`)
  },

  // 创建课时记录
  createLessonRecord: (data: CreateLessonRecordParams) => {
    return request.post<LessonRecord>(`/api/v1/orders/${data.order_id}/lessons`, data)
  },

  // 更新课时状态
  updateLessonStatus: (data: UpdateLessonStatusParams) => {
    return request.put(`/api/v1/orders/${data.order_id}/lessons/${data.lesson_id}`, {
      status: data.status
    })
  }
}
