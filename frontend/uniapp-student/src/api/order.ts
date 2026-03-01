import request from '../utils/request'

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
  courseId?: number
  courseTitle?: string
  taskId?: number
  taskTitle?: string
  createdAt: string
  paidAt?: string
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
  type?: string
  task_id?: number
}

export const orderApi = {
  // 获取订单列表
  getOrderList: (params: { page: number; pageSize: number; status?: OrderStatus; type?: string }) => {
    return request.get<{ list: Order[]; total: number }>('/api/v1/orders', { params })
  },
  
  // 获取订单详情
  getOrderDetail: (id: number) => {
    return request.get<Order>(`/api/v1/orders/${id}`)
  },
  
  // 创建订单
  createOrder: (data: CreateOrderParams) => {
    return request.post<Order>('/api/v1/orders', data)
  },
  
  // 取消订单
  cancelOrder: (id: number) => {
    return request.put(`/api/v1/orders/${id}/cancel`)
  },
  
  // 确认订单
  confirmOrder: (id: number) => {
    return request.put<Order>(`/api/v1/orders/${id}/confirm`)
  },
  
  // 完成订单
  completeOrder: (id: number) => {
    return request.put<Order>(`/api/v1/orders/${id}/complete`)
  },
  
  // 支付订单
  payOrder: (id: number, data: { payment_method: string }) => {
    return request.post(`/api/v1/orders/${id}/pay`, data)
  }
}
