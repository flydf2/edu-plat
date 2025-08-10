# 支付服务API前端实现文档

## 实现概述
本文档记录了支付服务API的前端实现细节，包括基础URL配置、专用axios实例创建、请求/响应拦截器配置以及各API接口的具体实现方法。

## 基础URL配置
支付服务API的基础URL通过环境变量`VITE_APP_ORDER_API`进行配置，当前开发环境下的值为：
```
VITE_APP_ORDER_API=http://localhost:8083
```

## 专用axios实例创建
为支付服务创建了专用的axios实例`paymentRequest`，配置如下：
```typescript
import axios from 'axios'
import { ElMessage } from 'element-plus'
import { getToken } from '@/utils/auth'

// 创建支付服务专用axios实例
const paymentRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_ORDER_API as string,
  timeout: 8000 // 8秒超时
})
```

## 请求拦截器
请求拦截器用于添加认证token和时间戳（避免缓存）：
```typescript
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
```

## 响应拦截器
响应拦截器用于统一处理响应和错误：
```typescript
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
```

## API接口实现
支付服务API接口通过`paymentAPI`对象实现，包含以下方法：

### 1. 创建支付
```typescript
// 创建支付
createPayment: (data: CreatePaymentParams) => {
  return paymentRequest<{ data: PaymentResult }>({
    url: '/api/v1/payments',
    method: 'post',
    data
  })
}
```

### 2. 支付回调处理
```typescript
// 支付回调处理
handlePaymentCallback: (data: any) => {
  return paymentRequest({
    url: '/api/v1/payments/callback',
    method: 'post',
    data
  })
}
```

### 3. 获取支付详情
```typescript
// 获取支付详情
getPaymentDetail: (id: number) => {
  return paymentRequest<{ data: any }>({
    url: `/api/v1/payments/${id}`,
    method: 'get'
  })
}
```

### 4. 申请退款
```typescript
// 申请退款
applyRefund: (data: RefundParams) => {
  return paymentRequest<{ data: RefundResult }>({
    url: `/api/v1/payments/${data.payment_id}/refund`,
    method: 'post',
    data: {
      refund_amount: data.refund_amount,
      reason: data.reason
    }
  })
}
```

### 5. 获取支付方式列表
```typescript
// 获取支付方式列表
getPaymentMethods: () => {
  return paymentRequest<{ data: PaymentMethodItem[] }>({
    url: '/api/v1/payments/methods',
    method: 'get'
  })
}
```

### 6. 获取用户的支付记录
```typescript
// 获取用户的支付记录
getUserPaymentRecords: (params: { page: number, page_size: number, status?: PaymentStatus }) => {
  return paymentRequest<{ data: any[] }>({
    url: '/api/v1/payments/user',
    method: 'get',
    params
  })
}
```

### 7. 获取订单的支付记录
```typescript
// 获取订单的支付记录
getOrderPaymentRecords: (orderId: number) => {
  return paymentRequest<{ data: any[] }>({
    url: `/api/v1/payments/order/${orderId}`,
    method: 'get'
  })
}
```

## 修改记录
- **创建时间**：2023-11-24
- **修改内容**：
  1. 创建专用axios实例`paymentRequest`，配置基础URL为`VITE_APP_ORDER_API`
  2. 添加请求/响应拦截器
  3. 将所有支付相关API接口的`request`调用替换为`paymentRequest`调用
  4. 调整部分接口路径以符合后端API规范
  5. 添加了新的API接口：获取订单的支付记录
  6. 更新了部分接口的名称以更准确地反映其功能