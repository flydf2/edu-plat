# 订单服务 API 前端实现文档

## 实现概述
本文档记录了订单服务API的前端实现细节，包括基础URL配置、专用axios实例创建、拦截器配置以及各API接口的实现方法。

## 基础URL配置
订单服务API的基础URL通过环境变量配置，在`.env.development`文件中添加了以下配置：
```
VITE_APP_ORDER_API=http://localhost:8083
```

## 专用axios实例创建
创建了专用的axios实例`orderRequest`，用于调用订单服务API：
```typescript
import axios from 'axios'
import { ElMessage } from 'element-plus'
import { getToken } from '@/utils/auth'

// 创建订单服务专用axios实例
const orderRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_ORDER_API as string,
  timeout: 8000 // 8秒超时
})
```

## 请求拦截器配置
请求拦截器用于添加认证token和时间戳：
```typescript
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
```

## 响应拦截器配置
响应拦截器用于统一处理响应和错误：
```typescript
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
```

## API接口实现
以下是订单服务API接口的实现：

### 1. 创建订单
```typescript
createOrder: (data: CreateOrderParams) => {
  return orderRequest<{ data: Order }>({
    url: '/api/v1/orders',
    method: 'post',
    data
  })
}
```

### 2. 获取订单列表
```typescript
getOrderList: (params: { page: number, page_size: number, status?: OrderStatus }) => {
  return orderRequest<{ data: { list: Order[], total: number } }>({
    url: '/api/v1/orders',
    method: 'get',
    params
  })
}
```

### 3. 获取订单详情
```typescript
getOrderDetail: (id: number) => {
  return orderRequest<{ data: Order }>({
    url: `/api/v1/orders/${id}`,
    method: 'get'
  })
}
```

### 4. 取消订单
```typescript
cancelOrder: (id: number) => {
  return orderRequest({
    url: `/api/v1/orders/${id}/cancel`,
    method: 'put'
  })
}
```

### 5. 确认订单
```typescript
confirmOrder: (id: number) => {
  return orderRequest({
    url: `/api/v1/orders/${id}/confirm`,
    method: 'put'
  })
}
```

### 6. 完成订单
```typescript
completeOrder: (id: number) => {
  return orderRequest({
    url: `/api/v1/orders/${id}/complete`,
    method: 'put'
  })
}
```

### 7. 申请退款
```typescript
applyRefund: (data: ApplyRefundParams) => {
  return orderRequest({
    url: `/api/v1/orders/${data.order_id}/refund`,
    method: 'post',
    data
  })
}
```

### 8. 获取退款列表
```typescript
getRefundList: (params: { page: number, page_size: number }) => {
  return orderRequest<{ data: { list: any[], total: number } }>({
    url: '/api/v1/orders/refunds',
    method: 'get',
    params
  })
}
```

### 9. 处理退款
```typescript
handleRefund: (id: number, data: { status: string, reason?: string }) => {
  return orderRequest({
    url: `/api/v1/orders/refunds/${id}`,
    method: 'put',
    data
  })
}
```

### 10. 获取课时记录
```typescript
getLessonRecords: (orderId: number) => {
  return orderRequest<{ data: LessonRecord[] }>({
    url: `/api/v1/orders/${orderId}/lessons`,
    method: 'get'
  })
}
```

### 11. 创建课时记录
```typescript
createLessonRecord: (data: CreateLessonRecordParams) => {
  return orderRequest<{ data: LessonRecord }>({
    url: `/api/v1/orders/${data.order_id}/lessons`,
    method: 'post',
    data
  })
}
```

### 12. 更新课时状态
```typescript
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
```

## 修改记录
- 创建时间：2023-11-10
- 修改内容：
  1. 新增环境变量`VITE_APP_ORDER_API`配置订单服务基础URL
  2. 创建专用axios实例`orderRequest`
  3. 添加请求和响应拦截器
  4. 将所有订单相关API调用从`request`替换为`orderRequest`
  5. 创建本实现文档