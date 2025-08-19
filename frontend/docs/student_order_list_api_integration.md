# 学生订单列表页面 API 集成开发文档

## 开发概述

本文档记录了对 `/System/Volumes/Data/webcode/service-edt-plat/frontend/src/views/student/OrderList.vue` 文件的修改，将原有的模拟数据替换为真实 API 数据，并实现了相关功能。

## 主要修改内容

### 1. 导入 API 和类型定义

添加了对 `orderAPI` 和 `OrderStatus` 枚举的导入，以便使用订单相关的 API 接口和状态定义。

```typescript
import { orderAPI, OrderStatus } from '@/api/order'
```

### 2. 替换模拟数据加载函数

重写了 `loadOrders` 函数，移除了模拟数据，使用真实 API 调用获取订单数据。

主要变化：
- 准备请求参数，包括分页信息、状态筛选、日期范围和订单号搜索
- 调用 `orderAPI.getOrderList` 获取订单数据
- 转换 API 返回的数据结构以匹配 `Order` 接口
- 处理成功和失败的响应

### 3. 简化搜索订单函数

更新了 `searchOrders` 函数，移除了调试信息，直接调用 `loadOrders` 函数处理搜索逻辑。

### 4. 实现取消订单功能

更新了 `cancelOrder` 函数，调用 `orderAPI.cancelOrder` 接口取消订单，并在成功后重新加载数据。

### 5. 实现申请退款功能

更新了 `applyRefund` 函数，添加了退款原因输入框，调用 `orderAPI.applyRefund` 接口提交退款申请。

### 6. 改进支付订单功能

更新了 `payOrder` 函数，先获取订单详情，然后模拟跳转到支付页面。

## 技术实现细节

### 数据获取与处理

```typescript
// 加载订单数据
const loadOrders = () => {
  loading.value = true
  // 准备请求参数
  const params = {
    page: pagination.currentPage,
    pageSize: pagination.pageSize
  }

  // 添加筛选条件
  if (searchForm.status) params.status = searchForm.status as OrderStatus
  if (searchForm.dateRange && searchForm.dateRange[0] && searchForm.dateRange[1]) {
    params.start_date = searchForm.dateRange[0].toISOString()
    params.end_date = searchForm.dateRange[1].toISOString()
  }
  if (searchForm.orderNo) params.order_no = searchForm.orderNo

  // 调用API
  orderAPI.getOrderList(params)
    .then(response => {
      // 转换数据结构
      orders.value = response.list.map((item: any) => ({
        id: item.id,
        orderNo: item.order_no,
        courseId: item.items?.[0]?.course_id || 0,
        courseTitle: item.items?.[0]?.course_title || '未知课程',
        courseImage: item.items?.[0]?.course_cover || '',
        teacherName: item.teacher_name || '未知教师',
        price: item.total_amount,
        status: item.status,
        createdAt: item.created_at,
        isRefunded: item.status === OrderStatus.REFUNDED
      }))
      pagination.total = response.total
      loading.value = false
    })
    .catch(error => {
      console.error('获取订单数据失败:', error)
      loading.value = false
      ElMessage.error('获取订单数据失败')
    })
}
```

### 订单状态处理

使用 `OrderStatus` 枚举来统一管理订单状态，并在数据转换时使用。

```typescript
isRefunded: item.status === OrderStatus.REFUNDED
```

### API 错误处理

对每个 API 调用都添加了错误处理，确保用户能够得到适当的反馈。

```typescript
.catch(error => {
  console.error('取消订单失败:', error)
  ElMessage.error('取消订单失败')
})
```

## 使用的 API 接口

1. `orderAPI.getOrderList` - 获取订单列表
2. `orderAPI.cancelOrder` - 取消订单
3. `orderAPI.applyRefund` - 申请退款
4. `orderAPI.getOrderDetail` - 获取订单详情

## 待实现功能

1. 支付流程的完整实现
2. 订单导出功能
3. 订单详情页面的开发
4. 退款状态跟踪
5. 订单筛选条件的进一步优化

## 开发总结

本次开发将学生订单列表页面从使用模拟数据迁移到了使用真实 API 数据，实现了订单的查看、搜索、取消和退款申请功能。代码结构更加清晰，错误处理更加完善，用户体验也得到了提升。