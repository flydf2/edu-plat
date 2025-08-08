import request from '@/utils/request'

// 订单状态枚举
export enum OrderStatus {
  PENDING = 'pending',
  PAID = 'paid',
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
  payment_method: string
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
    return request<{ data: Order }>({
      url: '/api/v1/orders',
      method: 'post',
      data
    })
  },

  // 获取订单列表
  getOrderList: (params: { page: number, page_size: number, status?: OrderStatus }) => {
    return request<{ data: { list: Order[], total: number } }>({
      url: '/api/v1/orders',
      method: 'get',
      params
    })
  },

  // 获取订单详情
  getOrderDetail: (id: number) => {
    return request<{ data: Order }>({
      url: `/api/v1/orders/${id}`,
      method: 'get'
    })
  },

  // 取消订单
  cancelOrder: (id: number) => {
    return request({
      url: `/api/v1/orders/${id}/cancel`,
      method: 'put'
    })
  },

  // 确认订单
  confirmOrder: (id: number) => {
    return request({
      url: `/api/v1/orders/${id}/confirm`,
      method: 'put'
    })
  },

  // 完成订单
  completeOrder: (id: number) => {
    return request({
      url: `/api/v1/orders/${id}/complete`,
      method: 'put'
    })
  },

  // 申请退款
  applyRefund: (data: ApplyRefundParams) => {
    return request({
      url: `/api/v1/orders/${data.order_id}/refund`,
      method: 'post',
      data
    })
  },

  // 获取退款列表
  getRefundList: (params: { page: number, page_size: number }) => {
    return request<{ data: { list: any[], total: number } }>({
      url: '/api/v1/orders/refunds',
      method: 'get',
      params
    })
  },

  // 处理退款
  handleRefund: (id: number, data: { status: string, reason?: string }) => {
    return request({
      url: `/api/v1/orders/refunds/${id}`,
      method: 'put',
      data
    })
  },

  // 获取课时记录
  getLessonRecords: (orderId: number) => {
    return request<{ data: LessonRecord[] }>({
      url: `/api/v1/orders/${orderId}/lessons`,
      method: 'get'
    })
  },

  // 创建课时记录
  createLessonRecord: (data: CreateLessonRecordParams) => {
    return request<{ data: LessonRecord }>({
      url: `/api/v1/orders/${data.order_id}/lessons`,
      method: 'post',
      data
    })
  },

  // 更新课时状态
  updateLessonStatus: (data: UpdateLessonStatusParams) => {
    return request(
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