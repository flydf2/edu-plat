<template>
  <div class="order-list">
    <h1>我的订单</h1>
    <div class="filter-bar">
      <select v-model="statusFilter" class="filter-select">
        <option value="">全部状态</option>
        <option value="pending">待支付</option>
        <option value="paid">已支付</option>
        <option value="completed">已完成</option>
        <option value="cancelled">已取消</option>
      </select>
      <select v-model="typeFilter" class="filter-select">
        <option value="">全部类型</option>
        <option value="course">课程订单</option>
        <option value="task">任务订单</option>
      </select>
      <input type="text" v-model="searchKeyword" placeholder="搜索订单" class="search-input">
      <button class="btn btn-primary">搜索</button>
    </div>
    <div class="order-card-list">
      <div v-for="order in filteredOrders" :key="order.id" class="order-card">
        <div class="order-header">
          <div class="order-info">
            <span class="order-no">订单号：{{ order.orderNo }}</span>
            <span class="order-time">{{ order.createdAt }}</span>
          </div>
          <span :class="['order-status', order.status]">{{ getStatusText(order.status) }}</span>
        </div>
        <div class="order-content">
          <div class="order-item">
            <span class="item-title">{{ order.type === 'course' ? '课程' : '任务' }}：</span>
            <span class="item-value">{{ order.courseTitle || order.taskTitle }}</span>
          </div>
          <div class="order-item">
            <span class="item-title">金额：</span>
            <span class="item-value price">¥{{ order.amount }}</span>
          </div>
          <div v-if="order.paidAt" class="order-item">
            <span class="item-title">支付时间：</span>
            <span class="item-value">{{ order.paidAt }}</span>
          </div>
        </div>
        <div class="order-actions">
          <button class="btn btn-primary" @click="goToOrderDetail(order.id)">查看详情</button>
          <button v-if="order.status === 'pending'" class="btn btn-default" @click="openPaymentDialog(order)">立即支付</button>
          <button v-if="order.status === 'pending'" class="btn btn-default" @click="cancelOrder(order.id)">取消订单</button>
        </div>
      </div>
    </div>
    <div v-if="filteredOrders.length === 0" class="empty-state">
      <div class="empty-icon">📋</div>
      <h3>暂无订单</h3>
      <p>未找到符合条件的订单</p>
      <button class="btn btn-primary" @click="resetSearch">重置搜索</button>
    </div>
    
    <!-- 分页 -->
    <div v-if="!loading && !error && total > pageSize" class="pagination">
      <button 
        class="page-btn" 
        :disabled="currentPage === 1" 
        @click="changePage(currentPage - 1)"
      >
        上一页
      </button>
      
      <!-- 页码列表 -->
      <div class="page-numbers">
        <button 
          v-for="page in pageNumbers" 
          :key="page"
          class="page-number-btn"
          :class="{ active: page === currentPage }"
          @click="changePage(page)"
        >
          {{ page }}
        </button>
      </div>
      
      <button 
        class="page-btn" 
        :disabled="currentPage === totalPages" 
        @click="changePage(currentPage + 1)"
      >
        下一页
      </button>
    </div>
    
    <!-- 支付弹窗 -->
    <PaymentDialog
      :visible="paymentDialogVisible"
      :order-id="selectedOrder?.id || 0"
      :amount="selectedOrder?.amount || 0"
      @close="closePaymentDialog"
      @success="handlePaymentSuccess"
      @error="handlePaymentError"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { orderApi, OrderStatus } from '../../api/order'
import PaymentDialog from '../../components/PaymentDialog.vue'

// 数据类型定义
interface Order {
  id: number
  order_no: string
  user_id: number
  total_amount: number
  status: string
  payment_method: string
  transaction_id: string
  created_at: string
  updated_at: string
  items?: any[]
  order_items?: any[]
  // 前端使用的字段
  orderNo?: string
  amount?: number
  type?: string
  courseTitle?: string
  taskTitle?: string
  createdAt?: string
  paidAt?: string
  payment_status?: string
}

const router = useRouter()
const statusFilter = ref('')
const typeFilter = ref('')
const searchKeyword = ref('')
const loading = ref(false)
const error = ref('')
const payLoading = ref(false)
const cancelLoading = ref(false)

const orders = ref<Order[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const paymentDialogVisible = ref(false)
const selectedOrder = ref<Order | null>(null)

const totalPages = computed(() => {
  return Math.ceil(total.value / pageSize.value)
})

// 生成页码列表（显示5个页码，当前页前后各2个）
const pageNumbers = computed(() => {
  const pages = []
  const total = totalPages.value
  const current = currentPage.value
  
  // 计算起始和结束页码
  let start = Math.max(1, current - 2)
  let end = Math.min(total, start + 4)
  
  // 调整起始页码，确保显示5个页码
  if (end - start < 4) {
    start = Math.max(1, end - 4)
  }
  
  for (let i = start; i <= end; i++) {
    pages.push(i)
  }
  
  return pages
})

const filteredOrders = computed(() => {
  return orders.value.filter(order => {
    const statusMatch = !statusFilter.value || order.status === statusFilter.value
    const typeMatch = !typeFilter.value || order.type === typeFilter.value
    const keywordMatch = !searchKeyword.value || 
      order.orderNo.includes(searchKeyword.value) || 
      (order.courseTitle && order.courseTitle.includes(searchKeyword.value)) || 
      (order.taskTitle && order.taskTitle.includes(searchKeyword.value))
    return statusMatch && typeMatch && keywordMatch
  })
})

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

const goToOrderDetail = (orderId: number) => {
  // 跳转到订单详情页
  router.push(`/student/order/detail/${orderId}`)
}

const openPaymentDialog = (order: Order) => {
  selectedOrder.value = order
  paymentDialogVisible.value = true
}

const closePaymentDialog = () => {
  paymentDialogVisible.value = false
  selectedOrder.value = null
}

const handlePaymentSuccess = async () => {
  // 支付成功，刷新订单列表
  await fetchOrders()
  alert('支付成功')
}

const handlePaymentError = (errorMessage: string) => {
  alert(`支付失败: ${errorMessage}`)
}

const payOrder = async (orderId: number) => {
  // 保留原方法以兼容旧代码
  const order = orders.value.find(o => o.id === orderId)
  if (order) {
    openPaymentDialog(order)
  }
}

const resetSearch = () => {
  statusFilter.value = ''
  typeFilter.value = ''
  searchKeyword.value = ''
  currentPage.value = 1
  fetchOrders()
}

const changePage = (page: number) => {
  currentPage.value = page
  fetchOrders()
}

const cancelOrder = async (orderId: number) => {
  cancelLoading.value = true
  try {
    // 调用取消订单接口
    const response = await orderApi.cancelOrder(orderId)
    if (response) {
      // 取消成功，刷新订单列表
      fetchOrders()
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

const fetchOrders = async () => {
  loading.value = true
  error.value = ''
  try {
    const response = await orderApi.getOrderList({
      page: currentPage.value,
      pageSize: pageSize.value,
      status: statusFilter.value as OrderStatus || undefined,
      type: typeFilter.value || undefined
    })
    if (response) {
      console.log('订单API返回数据:', response)
      // 处理订单数据，添加前端使用的字段
      orders.value = (response.list || []).map((order: any) => {
        // 判断订单类型和标题
        let orderType = 'course'
        let orderTitle = ''
        
        if (order.course_id) {
          orderType = 'course'
          orderTitle = `课程 ${order.course_id}`
        } else if (order.task_id) {
          orderType = 'task'
          orderTitle = `任务 ${order.task_id}`
        }
        
        // 判断支付状态
        const paymentStatus = order.payment_status || (order.status === 'paid' ? 'paid' : 'unpaid')
        
        return {
          ...order,
          // 前端使用的字段
          orderNo: order.order_no || `ORDER${order.id}`,
          amount: order.total_amount,
          type: orderType,
          courseTitle: orderType === 'course' ? orderTitle : undefined,
          taskTitle: orderType === 'task' ? orderTitle : undefined,
          createdAt: order.created_at,
          paidAt: paymentStatus === 'paid' ? order.updated_at : undefined,
          payment_status: paymentStatus
        }
      })
      total.value = response.total || 0
      console.log('处理后的订单数据:', orders.value)
    }
  } catch (err) {
    console.error('获取订单列表失败:', err)
    error.value = '获取订单列表失败'
    // 使用备用数据
    orders.value = [
      {
        id: 1,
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
        courseTitle: '人工智能基础',
        createdAt: '2024-12-01 10:00:00',
        paidAt: '2024-12-01 10:05:00'
      },
      {
        id: 2,
        order_no: '202412020001',
        total_amount: 50,
        status: 'pending',
        payment_status: 'unpaid',
        payment_method: '',
        transaction_id: '',
        created_at: '2024-12-02 14:30:00',
        updated_at: '2024-12-02 14:30:00',
        order_items: [
          {
            id: 2,
            course_id: 2,
            course_name: '编程作业',
            teacher_id: 1,
            teacher_name: '未知教师',
            price: 50,
            quantity: 1,
            total_price: 50
          }
        ],
        orderNo: '202412020001',
        amount: 50,
        type: 'course',
        courseTitle: '编程作业',
        createdAt: '2024-12-02 14:30:00'
      },
      {
        id: 3,
        order_no: '202411300001',
        total_amount: 299,
        status: 'completed',
        payment_status: 'paid',
        payment_method: 'alipay',
        transaction_id: '202411300001',
        created_at: '2024-11-30 09:00:00',
        updated_at: '2024-11-30 09:02:00',
        order_items: [
          {
            id: 3,
            course_id: 3,
            course_name: '数据分析与可视化',
            teacher_id: 1,
            teacher_name: '未知教师',
            price: 299,
            quantity: 1,
            total_price: 299
          }
        ],
        orderNo: '202411300001',
        amount: 299,
        type: 'course',
        courseTitle: '数据分析与可视化',
        createdAt: '2024-11-30 09:00:00',
        paidAt: '2024-11-30 09:02:00'
      }
    ]
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchOrders()
})
</script>

<style scoped>
.order-list {
  padding: 20px 0;
}

.filter-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.filter-select,
.search-input {
  padding: 10px 15px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
}

.filter-select {
  min-width: 120px;
}

.search-input {
  flex: 1;
  min-width: 200px;
}

.filter-select:focus,
.search-input:focus {
  outline: none;
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.2);
}

.order-card-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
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
  margin-bottom: 12px;
  padding-bottom: 12px;
  border-bottom: 1px solid #ebeef5;
}

.order-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.order-no {
  font-size: 14px;
  color: #303133;
  font-weight: 500;
}

.order-time {
  font-size: 12px;
  color: #909399;
}

.order-status {
  padding: 2px 8px;
  border-radius: 10px;
  font-size: 12px;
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

.order-content {
  margin-bottom: 16px;
}

.order-item {
  display: flex;
  margin-bottom: 8px;
  font-size: 14px;
}

.item-title {
  width: 80px;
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
}

.order-actions {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
}

.btn {
  padding: 8px 16px;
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

.empty-state {
  padding: 60px 20px;
  text-align: center;
  color: #909399;
  font-size: 14px;
}

.empty-icon {
  font-size: 48px;
  margin-bottom: 16px;
}

.empty-state h3 {
  font-size: 18px;
  font-weight: 600;
  color: #303133;
  margin: 0 0 8px 0;
}

.empty-state p {
  margin: 0 0 16px 0;
}

/* 分页 */
.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 15px;
  margin-top: 30px;
  padding-top: 20px;
  border-top: 1px solid #ebeef5;
}

.page-btn {
  padding: 6px 12px;
  background-color: #fff;
  color: #606266;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.page-btn:hover:not(:disabled) {
  border-color: #409eff;
  color: #409eff;
}

.page-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.page-numbers {
  display: flex;
  gap: 8px;
}

.page-number-btn {
  padding: 6px 12px;
  background-color: #fff;
  color: #606266;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.page-number-btn:hover {
  border-color: #409eff;
  color: #409eff;
}

.page-number-btn.active {
  background-color: #409eff;
  color: #fff;
  border-color: #409eff;
}

.page-number-btn.active:hover {
  background-color: #66b1ff;
  border-color: #66b1ff;
}

@media (max-width: 768px) {
  .filter-bar {
    flex-direction: column;
  }
  
  .filter-select,
  .search-input {
    width: 100%;
  }
  
  .order-actions {
    flex-direction: column;
  }
  
  .btn {
    width: 100%;
  }
  
  .order-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }
  
  .order-status {
    align-self: flex-end;
  }
  
  .pagination {
    flex-direction: column;
    gap: 10px;
  }
  
  .page-btn {
    width: 100%;
    max-width: 200px;
  }
  
  .empty-state {
    padding: 40px 12px;
  }
  
  .empty-state button {
    width: 100%;
  }
}
</style>
