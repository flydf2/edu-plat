# 支付按钮和支付状态显示功能更新文档

## 更新日期
2023年10月26日

## 概述
在CourseDetail.vue页面的报名按钮旁边添加了支付按钮，并实现了订单支付状态显示功能。

## 具体变更

### 1. 添加支付状态相关变量
- 添加`paymentStatus`变量，类型为`OrderStatus`，用于跟踪订单支付状态
- 添加`orderId`变量，类型为`number | null`，用于存储当前订单ID

### 2. 实现支付状态获取函数
- 实现`fetchPaymentStatus`函数，使用`orderAPI.getOrderDetail`方法获取订单状态
- 在`checkEnrollmentStatus`函数中调用`fetchPaymentStatus`，确保页面加载时获取最新支付状态

### 3. 添加支付按钮事件处理
- 实现`handlePayment`函数，处理支付按钮点击事件
- 函数逻辑包括：检查订单ID存在性、检查支付状态、发起支付请求、处理支付结果

### 4. 修改报名流程
- 更新`enrollCourse`函数，创建订单后保存订单ID并设置初始支付状态为`pending`
- 调整支付成功后的状态更新逻辑

### 5. 模板修改
- 在报名按钮旁边添加支付按钮
- 根据支付状态动态显示按钮文本（'支付订单'或'已支付'）
- 根据支付状态设置按钮类型（primary或success）和禁用状态
- 使用`pending`状态作为加载状态指示器

### 6. 类型导入
- 导入`OrderStatus`类型，确保类型一致性

## 代码示例

### 支付状态变量定义
```typescript
import type { OrderStatus } from '@/api/order'
// ...
const paymentStatus = ref<OrderStatus>('pending')
const orderId = ref<number | null>(null)
```

### 支付按钮模板
```html
<el-button
  v-if="orderId.value"
  :type="paymentStatus === 'paid' ? 'success' : 'primary'"
  size="large"
  @click="handlePayment"
  :loading="paymentStatus === 'pending'"
  :disabled="paymentStatus === 'paid'"
>
  {{ paymentStatus === 'paid' ? '已支付' : '支付订单' }}
</el-button>
```

### 支付状态获取函数
```typescript
const fetchPaymentStatus = async () => {
  if (!orderId.value) return
  try {
    const response = await orderAPI.getOrderDetail(orderId.value)
    paymentStatus.value = response.data.status
  } catch (error) {
    console.error('获取支付状态失败:', error)
    ElMessage.error('获取支付状态失败')
  }
}
```

## 技术要点
- 使用`ref`和`reactive`管理响应式状态
- 结合Element Plus组件实现动态UI效果
- 遵循异步编程模式处理API调用
- 确保类型一致性，避免类型错误
- 实现错误处理机制，提高系统健壮性

## 注意事项
- 支付流程使用定时器模拟，实际项目中应替换为真实的支付系统回调
- 确保后端API支持订单状态查询功能
- 支付状态应与后端保持同步，避免前端状态不一致
- 建议添加支付超时处理机制
- 实际部署前应进行完整的支付流程测试