<template>
  <div class="order-detail">
    <h1>订单详情</h1>
    <div v-if="loading" class="loading-state">
      <p>加载中...</p>
    </div>
    <div v-else-if="error" class="error-state">
      <p>{{ error }}</p>
      <button class="btn btn-primary" @click="fetchOrderDetail">重新加载</button>
    </div>
    <div v-else-if="order">
      <div class="order-card">
        <div class="order-header">
          <div class="order-info">
            <span class="order-no">订单号：{{ order.orderNo }}</span>
            <span class="order-time">下单时间：{{ order.createdAt }}</span>
          </div>
          <span :class="['order-status', order.status]">{{ getStatusText(order.status) }}</span>
        </div>
        <div class="order-content">
          <div class="section">
            <h3>订单信息</h3>
            <div class="order-item">
              <span class="item-title">订单类型：</span>
              <span class="item-value">{{ order.type === 'course' ? '课程订单' : '任务订单' }}</span>
            </div>
            <div class="order-item">
              <span class="item-title">订单金额：</span>
              <span class="item-value price">¥{{ order.amount }}</span>
            </div>
            <div v-if="order.paidAt" class="order-item">
              <span class="item-title">支付时间：</span>
              <span class="item-value">{{ order.paidAt }}</span>
            </div>
            <div v-if="order.paymentMethod" class="order-item">
              <span class="item-title">支付方式：</span>
              <span class="item-value">{{ order.paymentMethod }}</span>
            </div>
            <div v-if="order.transactionId" class="order-item">
              <span class="item-title">交易ID：</span>
              <span class="item-value">{{ order.transactionId }}</span>
            </div>
          </div>
          <div class="section">
            <h3>商品信息</h3>
            <div class="order-item">
              <span class="item-title">{{ order.type === 'course' ? '课程名称' : '任务名称' }}：</span>
              <span class="item-value">{{ order.courseTitle || order.taskTitle }}</span>
            </div>
            <div v-if="order.courseId" class="order-item">
              <span class="item-title">课程ID：</span>
              <span class="item-value">{{ order.courseId }}</span>
            </div>
            <div v-if="order.courseId" class="order-item">
              <span class="item-title">报名状态：</span>
              <span :class="['item-value', isEnrolled ? 'enrolled' : 'not-enrolled']">
                {{ isEnrolled ? '已报名' : '未报名' }}
              </span>
            </div>
            <div v-if="order.taskId" class="order-item">
              <span class="item-title">任务ID：</span>
              <span class="item-value">{{ order.taskId }}</span>
            </div>
          </div>
        </div>
        <div class="order-actions">
          <button class="btn btn-primary" @click="goBack">返回列表</button>
          <button v-if="order.status === 'pending'" class="btn btn-default" @click="openPaymentDialog" :disabled="payLoading">
            {{ payLoading ? '支付中...' : '立即支付' }}
          </button>
          <button v-if="order.status === 'pending'" class="btn btn-default" @click="cancelOrder" :disabled="cancelLoading">
            {{ cancelLoading ? '取消中...' : '取消订单' }}
          </button>
          <button v-if="order.status === 'paid' && order.type === 'course' && order.courseId && !isEnrolled" class="btn btn-default" @click="manualEnroll" :disabled="enrollLoading">
            {{ enrollLoading ? '报名中...' : '确认报名' }}
          </button>
          <button v-if="order.status === 'paid' && order.type === 'course' && order.courseId && isEnrolled" class="btn btn-default" disabled>
            已报名
          </button>
        </div>
      </div>
    </div>
    
    <!-- 支付弹窗 -->
    <PaymentDialog
      :visible="paymentDialogVisible"
      :order-id="order?.id || 0"
      :amount="order?.amount || 0"
      @close="closePaymentDialog"
      @success="handlePaymentSuccess"
      @error="handlePaymentError"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { orderApi, OrderStatus } from '../../api/order'
import { enrollmentApi } from '../../api/enrollment'
import PaymentDialog from '../../components/PaymentDialog.vue'

// 数据类型定义
interface Order {
  id: number
  order_no: string
  total_amount: number
  status: string
  payment_status: string
  payment_method: string
  transaction_id: string
  created_at: string
  updated_at: string
  course_id?: number
  // 前端使用的字段
  orderNo?: string
  amount?: number
  type?: string
  courseId?: number
  courseTitle?: string
  taskId?: number
  taskTitle?: string
  paymentMethod?: string
  transactionId?: string
  createdAt?: string
  paidAt?: string
}

const route = useRoute()
const router = useRouter()
const loading = ref(false)
const error = ref('')
const payLoading = ref(false)
const cancelLoading = ref(false)
const enrollLoading = ref(false)
const order = ref<Order | null>(null)
const paymentDialogVisible = ref(false)
const isEnrolled = ref(false) // 报名状态
const checkEnrollLoading = ref(false) // 检查报名状态加载中

const getStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    [OrderStatus.PENDING]: '待支付',
    [OrderStatus.PAID]: '已支付',
    [OrderStatus.COMPLETED]: '已完成',
    [OrderStatus.CANCELLED]: '已取消',
    [OrderStatus.CONFIRMED]: '已确认',
    [OrderStatus.REFUNDED]: '已退款',
    [OrderStatus.REFUND_FAILED]: '退款失败'
  }
  return statusMap[status] || status
}

const fetchOrderDetail = async () => {
  loading.value = true
  error.value = ''
  try {
    const orderId = Number(route.params.id)
    if (!orderId) {
      throw new Error('订单ID无效')
    }
    const response = await orderApi.getOrderDetail(orderId)
    if (response && response.data) {
      const orderData = response.data
      // 从order_items中提取课程信息
      const firstItem = orderData.order_items && orderData.order_items.length > 0 ? orderData.order_items[0] : null
      // 处理订单数据，添加前端使用的字段
      order.value = {
        ...orderData,
        // 前端使用的字段
        orderNo: orderData.order_no || `ORDER${orderData.id}`, // 使用order_no或id作为订单号
        amount: orderData.total_amount,
        type: firstItem ? 'course' : 'task', // 根据是否有order_items判断订单类型
        courseId: firstItem ? firstItem.course_id : undefined,
        courseTitle: firstItem ? firstItem.course_name : undefined, // 使用订单项中的课程名称
        taskId: firstItem ? undefined : undefined, // 暂时没有任务订单的ID
        taskTitle: firstItem ? undefined : '任务订单', // 暂时没有任务订单的标题
        paymentMethod: orderData.payment_method || '未支付',
        transactionId: orderData.transaction_id,
        createdAt: orderData.created_at,
        paidAt: orderData.payment_status === 'paid' ? orderData.updated_at : undefined
      }
    }
  } catch (err) {
    console.error('获取订单详情失败:', err)
    error.value = '获取订单详情失败'
    // 使用备用数据
    order.value = {
      id: Number(route.params.id),
      order_no: '202412010001',
      total_amount: 199,
      status: 'paid',
      payment_status: 'paid',
      payment_method: 'alipay',
      transaction_id: '202412010001',
      created_at: '2024-12-01 10:00:00',
      updated_at: '2024-12-01 10:05:00',
      order_items: [
        {
          id: 1,
          course_id: 1,
          course_name: '人工智能基础',
          teacher_id: 1,
          teacher_name: '未知教师',
          price: 199,
          quantity: 1,
          total_price: 199
        }
      ],
      orderNo: '202412010001',
      amount: 199,
      type: 'course',
      courseId: 1,
      courseTitle: '人工智能基础',
      paymentMethod: '支付宝',
      transactionId: '202412010001',
      createdAt: '2024-12-01 10:00:00',
      paidAt: '2024-12-01 10:05:00'
    }
  } finally {
    loading.value = false
  }
}

const goBack = () => {
  router.push('/student/orders')
}

const openPaymentDialog = () => {
  if (!order.value) return
  paymentDialogVisible.value = true
}

const closePaymentDialog = () => {
  paymentDialogVisible.value = false
}

const handlePaymentSuccess = async () => {
  // 支付成功，刷新订单详情
  await fetchOrderDetail()
  
  // 检查是否为课程订单，如果是，则自动报名
  if (order.value && order.value.type === 'course' && order.value.courseId) {
    try {
      // 自动报名课程
      const response = await enrollmentApi.enrollCourse(order.value.courseId, order.value.id)
      
      // 检查报名结果
      if (response && response.data) {
        const enrollData = response.data
        // 处理返回数据结构，可能是直接返回对象或包含在list中
        const actualData = enrollData.enrollment || enrollData
        // 检查返回数据中的 id 和 status
        if (actualData.id > 0 && actualData.status === 'active') {
          alert('支付成功，已自动为您报名课程')
        } else {
          throw new Error('自动报名失败：返回数据不符合预期')
        }
      } else {
        throw new Error('自动报名失败：返回数据为空')
      }
    } catch (error) {
      console.error('自动报名失败:', error)
      // 报名失败不影响支付结果，仍然显示支付成功
      alert('支付成功，请手动报名课程')
    }
  } else {
    alert('支付成功')
  }
}

const handlePaymentError = (errorMessage: string) => {
  alert(`支付失败: ${errorMessage}`)
}

const payOrder = async () => {
  // 保留原方法以兼容旧代码
  openPaymentDialog()
}

const cancelOrder = async () => {
  if (!order.value) return
  cancelLoading.value = true
  try {
    // 调用取消订单接口
    const response = await orderApi.cancelOrder(order.value.id)
    if (response) {
      // 取消成功，刷新订单详情
      fetchOrderDetail()
    }
  } catch (err: any) {
    console.error('取消订单失败:', err)
    // 显示友好的错误信息
    if (err.response && err.response.status === 404) {
      alert('取消订单接口不存在，请联系管理员')
    } else if (err.response && err.response.data) {
      alert(`取消订单失败: ${err.response.data.message || '未知错误'}`)
    } else {
      alert('取消订单失败，请稍后重试')
    }
  } finally {
    cancelLoading.value = false
  }
}

const checkEnrollmentStatus = async () => {
  if (!order.value || !order.value.courseId) return
  checkEnrollLoading.value = true
  try {
    // 检查课程报名状态
    const response = await enrollmentApi.checkEnrollment(order.value.courseId)
    if (response && response.data) {
      isEnrolled.value = response.data.enrolled
    }
  } catch (error) {
    console.error('检查报名状态失败:', error)
  } finally {
    checkEnrollLoading.value = false
  }
}

const manualEnroll = async () => {
  if (!order.value || !order.value.courseId) return
  enrollLoading.value = true
  try {
    // 手动报名课程
    const response = await enrollmentApi.enrollCourse(order.value.courseId, order.value.id)
    
    // 检查报名结果
    if (response && response.data) {
      const enrollData = response.data
      // 处理返回数据结构，可能是直接返回对象或包含在list中
      const actualData = enrollData.list || enrollData
      // 检查返回数据中的 id 和 status
      if (actualData.id > 0 && actualData.status === 'active') {
        alert('报名成功')
        // 刷新订单详情，更新报名状态
        await fetchOrderDetail()
        await checkEnrollmentStatus()
      } else {
        throw new Error('报名失败：返回数据不符合预期')
      }
    } else {
      throw new Error('报名失败：返回数据为空')
    }
  } catch (err: any) {
    console.error('手动报名失败:', err)
    // 显示友好的错误信息
    if (err.response && err.response.data) {
      alert(`报名失败: ${err.response.data.message || '未知错误'}`)
    } else {
      alert('报名失败，请稍后重试')
    }
  } finally {
    enrollLoading.value = false
  }
}

onMounted(async () => {
  await fetchOrderDetail()
  await checkEnrollmentStatus()
})
</script>

<style scoped>
.order-detail {
  padding: 20px 0;
}

.loading-state,
.error-state {
  padding: 60px 20px;
  text-align: center;
  font-size: 14px;
}

.loading-state {
  color: #606266;
}

.error-state {
  color: #f56c6c;
}

.order-card {
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  padding: 16px;
  transition: all 0.3s ease;
}

.order-card:hover {
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

.order-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 16px;
  padding-bottom: 16px;
  border-bottom: 1px solid #ebeef5;
}

.order-info {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.order-no {
  font-size: 16px;
  color: #303133;
  font-weight: 500;
}

.order-time {
  font-size: 14px;
  color: #909399;
}

.order-status {
  padding: 4px 12px;
  border-radius: 12px;
  font-size: 14px;
  font-weight: 500;
}

.order-status.pending {
  background-color: #fdf6ec;
  color: #e6a23c;
}

.order-status.paid {
  background-color: #ecf5ff;
  color: #409eff;
}

.order-status.completed {
  background-color: #f0f9eb;
  color: #67c23a;
}

.order-status.cancelled {
  background-color: #fef0f0;
  color: #f56c6c;
}

.section {
  margin-bottom: 20px;
  padding-bottom: 20px;
  border-bottom: 1px solid #ebeef5;
}

.section:last-child {
  border-bottom: none;
  margin-bottom: 0;
  padding-bottom: 0;
}

.section h3 {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 16px;
}

.order-item {
  display: flex;
  margin-bottom: 12px;
  font-size: 14px;
}

.item-title {
  width: 100px;
  color: #909399;
  flex-shrink: 0;
}

.item-value {
  color: #303133;
  flex: 1;
}

.item-value.price {
  color: #f56c6c;
  font-weight: 500;
  font-size: 16px;
}

.item-value.enrolled {
  color: #67c23a;
  font-weight: 500;
}

.item-value.not-enrolled {
  color: #e6a23c;
  font-weight: 500;
}

.order-actions {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
  margin-top: 20px;
}

.btn {
  padding: 10px 20px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.3s ease;
}

.btn-primary {
  background-color: #409eff;
  color: #fff;
}

.btn-primary:hover {
  background-color: #66b1ff;
}

.btn-default {
  background-color: #f5f7fa;
  color: #606266;
  border: 1px solid #dcdfe6;
}

.btn-default:hover {
  background-color: #e4e7ed;
}

.btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

@media (max-width: 768px) {
  .order-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }
  
  .order-status {
    align-self: flex-end;
  }
  
  .order-actions {
    flex-direction: column;
  }
  
  .btn {
    width: 100%;
  }
  
  .item-title {
    width: 80px;
  }
}
</style>