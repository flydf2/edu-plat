# 订单服务 API 实现记录

## 创建日期
2023-10-16

## 创建目的
实现订单服务相关的前端API接口，包括订单管理、退款管理和课时记录管理等功能，为前端页面提供数据交互支持。

## 实现的API接口列表

### 1. 订单管理
- `createOrder`: 创建订单
- `getOrderList`: 获取订单列表
- `getOrderDetail`: 获取订单详情
- `cancelOrder`: 取消订单
- `confirmOrder`: 确认订单
- `completeOrder`: 完成订单

### 2. 退款管理
- `applyRefund`: 申请退款
- `getRefundList`: 获取退款列表
- `handleRefund`: 处理退款

### 3. 课时记录管理
- `getLessonRecords`: 获取课时记录
- `createLessonRecord`: 创建课时记录
- `updateLessonStatus`: 更新课时状态

## 数据类型定义

### OrderStatus
```typescript
enum OrderStatus {
  PENDING = 'pending',
  PAID = 'paid',
  CANCELLED = 'cancelled',
  CONFIRMED = 'confirmed',
  COMPLETED = 'completed',
  REFUNDED = 'refunded',
  REFUND_FAILED = 'refund_failed'
}
```

### OrderItem
```typescript
interface OrderItem {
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
```

### Order
```typescript
interface Order {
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
```

### CreateOrderParams
```typescript
interface CreateOrderParams {
  course_id: number
  payment_method: string
}
```

### ApplyRefundParams
```typescript
interface ApplyRefundParams {
  order_id: number
  refund_amount: number
  reason: string
}
```

### LessonRecord
```typescript
interface LessonRecord {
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
```

### CreateLessonRecordParams
```typescript
interface CreateLessonRecordParams {
  order_id: number
  lesson_id: number
  start_time: string
  end_time: string
}
```

### UpdateLessonStatusParams
```typescript
interface UpdateLessonStatusParams {
  order_id: number
  lesson_id: number
  status: string
}
```

## 接口实现说明
所有API接口均使用封装的`request`函数发送HTTP请求，并根据后端API文档定义了相应的请求参数和返回类型。接口遵循RESTful设计风格，使用不同的HTTP方法表示不同的操作类型。

## 使用示例
```typescript
// 创建订单示例
import { orderAPI } from '@/api/order'

async function createNewOrder(courseId: number) {
  try {
    const response = await orderAPI.createOrder({
      course_id: courseId,
      payment_method: 'wechat'
    })
    console.log('创建订单成功:', response.data)
    return response.data
  } catch (error) {
    console.error('创建订单失败:', error)
    throw error
  }
}
```

## 后续建议
1. 完善退款相关的功能，包括退款状态查询和退款详情获取
2. 添加订单支付相关的API接口
3. 实现订单状态变更的通知机制
4. 完善权限控制，确保不同角色只能操作相应的订单
5. 添加订单搜索和筛选功能
6. 实现订单导出功能，方便统计和财务对账
7. 考虑添加批量操作功能，提高管理效率
8. 完善单元测试和集成测试