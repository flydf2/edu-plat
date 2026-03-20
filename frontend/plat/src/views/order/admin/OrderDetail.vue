<template>
  <div class="admin-order-detail">
    <h2>订单详情</h2>
    
    <!-- 加载状态 -->
    <el-loading v-if="loading" :fullscreen="true" />
    
    <!-- 错误提示 -->
    <el-alert v-else-if="error" type="error" :message="error" show-icon />
    
    <!-- 订单详情内容 -->
    <div v-else>
      <!-- 订单基本信息卡片 -->
      <el-card class="mb-4">
        <template #header>
          <div class="card-header">
            <span>基本信息</span>
          </div>
        </template>
        
        <div class="order-basic-info">
          <div class="info-row">
            <span class="label">订单编号：</span>
            <span class="value">{{ order?.order_no }}</span>
          </div>
          <div class="info-row">
            <span class="label">用户ID：</span>
            <span class="value">{{ order?.user_id }}</span>
          </div>
          <div class="info-row">
            <span class="label">订单金额：</span>
            <span class="value price">{{ order?.total_amount }} 元</span>
          </div>
          <div class="info-row">
            <span class="label">支付方式：</span>
            <span class="value">{{ order?.payment_method }}</span>
          </div>
          <div class="info-row">
            <span class="label">交易ID：</span>
            <span class="value">{{ order?.transaction_id || '无' }}</span>
          </div>
          <div class="info-row">
            <span class="label">订单状态：</span>
            <span class="value">
              <el-tag :type="getStatusTagType(order?.status)">{{ getStatusText(order?.status) }}</el-tag>
            </span>
          </div>
          <div class="info-row">
            <span class="label">创建时间：</span>
            <span class="value">{{ formatDate(order?.created_at) }}</span>
          </div>
          <div class="info-row">
            <span class="label">更新时间：</span>
            <span class="value">{{ formatDate(order?.updated_at) }}</span>
          </div>
        </div>
      </el-card>

      <!-- 订单商品列表 -->
      <el-card class="mb-4">
        <template #header>
          <div class="card-header">
            <span>订单商品</span>
          </div>
        </template>
        
        <el-table v-loading="loadingItems" :data="order?.items || []" border stripe>
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column prop="course_id" label="课程ID" width="100" />
          <el-table-column label="课程封面" width="120">
            <template #default="{ row }">
              <img v-if="row.course_cover" :src="row.course_cover" alt="课程封面" class="course-cover" />
              <span v-else>无封面</span>
            </template>
          </el-table-column>
          <el-table-column prop="course_title" label="课程名称" />
          <el-table-column prop="price" label="单价" width="100">
            <template #default="{ row }">
              {{ row.price }} 元
            </template>
          </el-table-column>
          <el-table-column prop="quantity" label="数量" width="80" />
          <el-table-column label="小计" width="100">
            <template #default="{ row }">
              {{ row.price * row.quantity }} 元
            </template>
          </el-table-column>
        </el-table>
      </el-card>

      <!-- 订单操作 -->
      <el-card class="mb-4" v-if="showActionButtons">
        <template #header>
          <div class="card-header">
            <span>订单操作</span>
          </div>
        </template>
        
        <div class="order-actions">
          <el-button v-if="canCancel" type="danger" @click="handleCancelOrder">取消订单</el-button>
          <el-button v-if="canConfirm" type="primary" @click="handleConfirmOrder">确认订单</el-button>
          <el-button v-if="canComplete" type="success" @click="handleCompleteOrder">完成订单</el-button>
          <el-button v-if="canRefund" type="warning" @click="handleApplyRefund">申请退款</el-button>
        </div>
      </el-card>

      <!-- 退款信息 -->
      <el-card v-if="refundVisible">
        <template #header>
          <div class="card-header">
            <span>退款申请</span>
          </div>
        </template>
        
        <el-form :model="refundForm" label-width="120px" class="refund-form">
          <el-form-item label="退款金额" prop="refund_amount">
            <el-input v-model.number="refundForm.refund_amount" placeholder="请输入退款金额" />
          </el-form-item>
          <el-form-item label="退款原因" prop="reason">
            <el-input v-model="refundForm.reason" type="textarea" placeholder="请输入退款原因" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="submitRefund">提交申请</el-button>
            <el-button @click="cancelRefund">取消</el-button>
          </el-form-item>
        </el-form>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { orderAPI } from '@/api/order'
import { OrderStatus } from '@/api/order'
import type { Order } from '@/api/order'
import { ElMessage, ElMessageBox } from 'element-plus'

// 订单数据
const order = ref<Order | null>(null)
const loading = ref(false)
const loadingItems = ref(false)
const error = ref('')

// 退款相关
const refundVisible = ref(false)
const refundForm = ref({
  refund_amount: 0,
  reason: ''
})

// 路由参数
const route = useRoute()
const orderId = computed(() => Number(route.params.id))

// 页面加载时获取订单详情
onMounted(() => {
  fetchOrderDetail()
})

// 获取订单详情
const fetchOrderDetail = async () => {
  loading.value = true
  try {
    const response = await orderAPI.getOrderDetail(orderId.value)
    order.value = response.data
    refundForm.value.refund_amount = response.data.total_amount
  } catch (err) {
    error.value = '获取订单详情失败'
    console.error('Failed to fetch order detail:', err)
  } finally {
    loading.value = false
  }
}

// 格式化日期
const formatDate = (dateString?: string) => {
  if (!dateString) return '无'
  const date = new Date(dateString)
  return date.toLocaleString()
}

// 获取订单状态文本
const getStatusText = (status?: OrderStatus) => {
  switch (status) {
    case OrderStatus.PENDING:
      return '待支付'
    case OrderStatus.PAID:
      return '已支付'
    case OrderStatus.CANCELLED:
      return '已取消'
    case OrderStatus.CONFIRMED:
      return '已确认'
    case OrderStatus.COMPLETED:
      return '已完成'
    case OrderStatus.REFUNDED:
      return '已退款'
    case OrderStatus.REFUND_FAILED:
      return '退款失败'
    default:
      return '未知状态'
  }
}

// 获取订单状态标签类型
const getStatusTagType = (status?: OrderStatus) => {
  switch (status) {
    case OrderStatus.PENDING:
      return 'warning'
    case OrderStatus.PAID:
      return 'primary'
    case OrderStatus.CANCELLED:
      return 'danger'
    case OrderStatus.CONFIRMED:
      return 'success'
    case OrderStatus.COMPLETED:
      return 'success'
    case OrderStatus.REFUNDED:
      return 'info'
    case OrderStatus.REFUND_FAILED:
      return 'danger'
    default:
      return 'default'
  }
}

// 是否显示操作按钮
const showActionButtons = computed(() => {
  return order.value?.status !== OrderStatus.CANCELLED && 
         order.value?.status !== OrderStatus.COMPLETED && 
         order.value?.status !== OrderStatus.REFUNDED
})

// 能否取消订单
const canCancel = computed(() => {
  return order.value?.status === OrderStatus.PENDING
})

// 能否确认订单
const canConfirm = computed(() => {
  return order.value?.status === OrderStatus.PAID
})

// 能否完成订单
const canComplete = computed(() => {
  return order.value?.status === OrderStatus.CONFIRMED
})

// 能否申请退款
const canRefund = computed(() => {
  return order.value?.status === OrderStatus.PAID || 
         order.value?.status === OrderStatus.CONFIRMED
})

// 处理取消订单
const handleCancelOrder = async () => {
  try {
    await ElMessageBox.confirm('确定要取消此订单吗？', '确认取消', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    loading.value = true
    await orderAPI.cancelOrder(orderId.value)
    ElMessage.success('订单已取消')
    fetchOrderDetail() // 重新获取订单详情
  } catch (err) {
    if (err !== 'cancel') {
      ElMessage.error('取消订单失败')
      console.error('Failed to cancel order:', err)
    }
  } finally {
    loading.value = false
  }
}

// 处理确认订单
const handleConfirmOrder = async () => {
  try {
    await ElMessageBox.confirm('确定要确认此订单吗？', '确认订单', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'primary'
    })

    loading.value = true
    await orderAPI.confirmOrder(orderId.value)
    ElMessage.success('订单已确认')
    fetchOrderDetail() // 重新获取订单详情
  } catch (err) {
    if (err !== 'cancel') {
      ElMessage.error('确认订单失败')
      console.error('Failed to confirm order:', err)
    }
  } finally {
    loading.value = false
  }
}

// 处理完成订单
const handleCompleteOrder = async () => {
  try {
    await ElMessageBox.confirm('确定要标记此订单为已完成吗？', '完成订单', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'success'
    })

    loading.value = true
    await orderAPI.completeOrder(orderId.value)
    ElMessage.success('订单已标记为完成')
    fetchOrderDetail() // 重新获取订单详情
  } catch (err) {
    if (err !== 'cancel') {
      ElMessage.error('标记订单完成失败')
      console.error('Failed to complete order:', err)
    }
  } finally {
    loading.value = false
  }
}

// 处理申请退款
const handleApplyRefund = () => {
  refundVisible.value = true
}

// 提交退款申请
const submitRefund = async () => {
  try {
    if (refundForm.value.refund_amount <= 0) {
      ElMessage.warning('退款金额必须大于0')
      return
    }

    if (!refundForm.value.reason) {
      ElMessage.warning('请输入退款原因')
      return
    }

    loading.value = true
    await orderAPI.applyRefund({
      order_id: orderId.value,
      refund_amount: refundForm.value.refund_amount,
      reason: refundForm.value.reason
    })
    ElMessage.success('退款申请已提交')
    refundVisible.value = false
    fetchOrderDetail() // 重新获取订单详情
  } catch (err) {
    ElMessage.error('提交退款申请失败')
    console.error('Failed to apply refund:', err)
  } finally {
    loading.value = false
  }
}

// 取消退款申请
const cancelRefund = () => {
  refundVisible.value = false
}
</script>

<style scoped>
.admin-order-detail {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.order-basic-info {
  display: flex;
  flex-wrap: wrap;
  gap: 16px 32px;
  margin-top: 16px;
}

.info-row {
  display: flex;
  align-items: center;
  min-width: 250px;
}

.label {
  color: #909399;
  width: 100px;
}

.value {
  color: #303133;
}

.price {
  color: #f56c6c;
  font-weight: bold;
}

.course-cover {
  width: 80px;
  height: 45px;
  object-fit: cover;
  border-radius: 4px;
}

.order-actions {
  display: flex;
  gap: 12px;
  padding: 16px 0;
}

.refund-form {
  padding: 16px 0;
}
</style>