# 支付服务 API 实现记录

## 创建日期
2023-10-16

## 创建目的
实现支付服务相关的前端API接口，包括支付创建、支付状态查询、退款申请和支付记录查询等功能，为前端页面提供支付相关的数据交互支持。

## 实现的API接口列表
- `createPayment`: 创建支付
- `handlePaymentCallback`: 处理支付回调
- `getPaymentStatus`: 查询支付状态
- `applyRefund`: 申请退款
- `getPaymentMethods`: 获取支付方式列表
- `getPaymentRecords`: 获取支付记录

## 数据类型定义

### PaymentMethod
```typescript
enum PaymentMethod {
  WECHAT = 'wechat',
  ALIPAY = 'alipay',
  CREDIT_CARD = 'credit_card',
  PAYPAL = 'paypal'
}
```

### PaymentStatus
```typescript
enum PaymentStatus {
  PENDING = 'pending',
  PAID = 'paid',
  FAILED = 'failed',
  REFUNDED = 'refunded',
  REFUND_FAILED = 'refund_failed',
  CLOSED = 'closed'
}
```

### PaymentMethodItem
```typescript
interface PaymentMethodItem {
  id: number
  name: string
  code: PaymentMethod
  icon: string
  description: string
  is_active: boolean
  created_at: string
  updated_at: string
}
```

### CreatePaymentParams
```typescript
interface CreatePaymentParams {
  order_id: number
  payment_method: PaymentMethod
  amount: number
  description?: string
}
```

### PaymentResult
```typescript
interface PaymentResult {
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
```

### RefundParams
```typescript
interface RefundParams {
  payment_id: number
  refund_amount: number
  reason: string
}
```

### RefundResult
```typescript
interface RefundResult {
  id: number
  payment_id: number
  refund_no: string
  refund_amount: number
  status: string
  reason: string
  created_at: string
  updated_at: string
}
```

### PaymentRecord
```typescript
interface PaymentRecord {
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
```

## 接口实现说明
所有API接口均使用封装的`request`函数发送HTTP请求，并根据后端API文档定义了相应的请求参数和返回类型。接口遵循RESTful设计风格，使用不同的HTTP方法表示不同的操作类型。

## 使用示例
```typescript
// 创建支付示例
import { paymentAPI, PaymentMethod } from '@/api/payment'

async function createPayment(orderId: number, amount: number) {
  try {
    const response = await paymentAPI.createPayment({
      order_id: orderId,
      payment_method: PaymentMethod.WECHAT,
      amount: amount,
      description: '课程购买'
    })
    console.log('创建支付成功:', response.data)
    return response.data
  } catch (error) {
    console.error('创建支付失败:', error)
    throw error
  }
}
```

## 后续建议
1. 完善支付结果处理逻辑，包括不同支付方式的回调处理
2. 添加支付超时处理机制
3. 实现支付失败重试功能
4. 完善退款状态查询和退款详情获取功能
5. 添加支付安全验证机制
6. 实现支付统计和分析功能
7. 考虑添加多币种支付支持
8. 完善单元测试和集成测试