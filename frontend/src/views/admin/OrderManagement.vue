<template>
  <div class="admin-order-management">
    <div class="page-header">
      <h2>订单管理</h2>
      <div class="header-actions">
        <el-select v-model="statusFilter" placeholder="全部状态" class="status-filter">
          <el-option label="全部状态" value=""></el-option>
          <el-option v-for="status in orderStatuses" :key="status" :label="statusMap[status]" :value="status"></el-option>
        </el-select>
      </div>
    </div>

    <el-card class="order-card">
      <template #header>
        <div class="card-header">
          <span>订单列表</span>
          <div class="pagination-info">
            共 {{ total }} 条记录
          </div>
        </div>
      </template>

      <el-table v-loading="loading" :data="orderList" style="width: 100%">
        <el-table-column prop="id" label="订单ID" width="80" />
        <el-table-column prop="order_no" label="订单编号" width="180" />
        <el-table-column prop="user_id" label="用户ID" width="80" />
        <el-table-column prop="total_amount" label="订单金额" width="100" :formatter="formatPrice" />
        <el-table-column prop="status" label="订单状态" width="100">
          <template #default="scope">
            <el-tag :type="statusTagType[scope.row.status as keyof typeof statusTagType]">{{ statusMap[scope.row.status as keyof typeof statusMap] }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="payment_method" label="支付方式" width="100" />
        <el-table-column prop="created_at" label="创建时间" width="180" />
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="scope">
            <el-button type="primary" size="small" @click="viewOrderDetail(scope.row.id)">详情</el-button>
            <el-button v-if="canCancel(scope.row.status)" type="danger" size="small" @click="cancelOrder(scope.row.id)">取消</el-button>
            <el-button v-if="canConfirm(scope.row.status)" type="success" size="small" @click="confirmOrder(scope.row.id)">确认</el-button>
            <el-button v-if="canComplete(scope.row.status)" type="info" size="small" @click="completeOrder(scope.row.id)">完成</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useRouter } from 'vue-router'
import type { Order } from '@/api/order'
import { orderAPI, OrderStatus } from '@/api/order'

// 订单状态列表，用于模板渲染
const orderStatuses = [
  OrderStatus.PENDING,
  OrderStatus.PAID,
  OrderStatus.CANCELLED,
  OrderStatus.CONFIRMED,
  OrderStatus.COMPLETED,
  OrderStatus.REFUNDED,
  OrderStatus.REFUND_FAILED
]

// 订单状态映射
const statusMap = {
  [OrderStatus.PENDING]: '待支付',
  [OrderStatus.PAID]: '已支付',
  [OrderStatus.CANCELLED]: '已取消',
  [OrderStatus.CONFIRMED]: '已确认',
  [OrderStatus.COMPLETED]: '已完成',
  [OrderStatus.REFUNDED]: '已退款',
  [OrderStatus.REFUND_FAILED]: '退款失败'
}

// 订单状态标签类型
const statusTagType = {
  [OrderStatus.PENDING]: 'warning',
  [OrderStatus.PAID]: 'primary',
  [OrderStatus.CANCELLED]: 'default',
  [OrderStatus.CONFIRMED]: 'success',
  [OrderStatus.COMPLETED]: 'info',
  [OrderStatus.REFUNDED]: 'danger',
  [OrderStatus.REFUND_FAILED]: 'error'
}

// 响应式数据
const orderList = ref<Order[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const loading = ref(false)
const statusFilter = ref('')
const router = useRouter()

// 格式化价格
const formatPrice = ({ total_amount }: Order) => {
  return `¥${total_amount.toFixed(2)}`
}

// 判断是否可以取消订单
const canCancel = (status: string) => {
  return status === OrderStatus.PENDING || status === OrderStatus.PAID
}

// 判断是否可以确认订单
const canConfirm = (status: string) => {
  return status === OrderStatus.PAID
}

// 判断是否可以完成订单
const canComplete = (status: string) => {
  return status === OrderStatus.CONFIRMED
}

// 获取订单列表
const getOrderList = async () => {
  loading.value = true
  try {
    const params: { page: number; page_size: number; status?: OrderStatus } = {
      page: currentPage.value,
      page_size: pageSize.value
    }

    // 添加状态筛选
    if (statusFilter.value) {
      params.status = statusFilter.value as OrderStatus
    }

    const response = await orderAPI.getOrderList(params)
    orderList.value = response.data.list
    total.value = response.data.total
  } catch (error) {
    ElMessage.error('获取订单列表失败')
    console.error('Failed to get order list:', error)
  } finally {
    loading.value = false
  }
}

// 查看订单详情
const viewOrderDetail = (orderId: number) => {
  router.push(`/admin/order/detail/${orderId}`)
}

// 取消订单
const cancelOrder = async (orderId: number) => {
  try {
    await orderAPI.cancelOrder(orderId)
    ElMessage.success('订单已取消')
    // 刷新订单列表
    getOrderList()
  } catch (error) {
    ElMessage.error('取消订单失败')
    console.error('Failed to cancel order:', error)
  }
}

// 确认订单
const confirmOrder = async (orderId: number) => {
  try {
    await orderAPI.confirmOrder(orderId)
    ElMessage.success('订单已确认')
    // 刷新订单列表
    getOrderList()
  } catch (error) {
    ElMessage.error('确认订单失败')
    console.error('Failed to confirm order:', error)
  }
}

// 完成订单
const completeOrder = async (orderId: number) => {
  try {
    await orderAPI.completeOrder(orderId)
    ElMessage.success('订单已完成')
    // 刷新订单列表
    getOrderList()
  } catch (error) {
    ElMessage.error('完成订单失败')
    console.error('Failed to complete order:', error)
  }
}

// 处理分页大小变化
const handleSizeChange = (size: number) => {
  pageSize.value = size
  getOrderList()
}

// 处理当前页变化
const handleCurrentChange = (current: number) => {
  currentPage.value = current
  getOrderList()
}

// 监听状态筛选变化
const handleStatusFilterChange = () => {
  currentPage.value = 1
  getOrderList()
}

// 初始加载
onMounted(() => {
  getOrderList()
})
</script>

<style scoped lang="scss">
.admin-order-management {
  padding: 20px;

  .page-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 20px;
  }

  .header-actions {
    display: flex;
    gap: 10px;
  }

  .status-filter {
    width: 160px;
  }

  .order-card {
    margin-bottom: 20px;
  }

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .pagination-info {
    color: #909399;
    font-size: 14px;
  }

  .pagination-container {
    display: flex;
    justify-content: flex-end;
    margin-top: 20px;
  }

  .action-buttons {
    display: flex;
    gap: 5px;
  }
}
</style>