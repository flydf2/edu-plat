<template>
  <div class="order-list-page">
    <div class="container">
      <div class="page-header">
        <h1>订单管理</h1>
        <p>查看和管理您的所有订单</p>
      </div>

      <div class="search-filter">
        <el-form :model="searchForm" class="search-form">
          <el-form-item>
            <el-input
              v-model="searchForm.orderNo"
              placeholder="搜索订单号"
              :prefix-icon="Search"
              class="order-no-input"
            />
          </el-form-item>
          <el-form-item>
            <el-select
              v-model="searchForm.status"
              placeholder="选择订单状态"
              class="status-select"
            >
              <el-option label="全部状态" value=""></el-option>
              <el-option label="待支付" value="pending"></el-option>
              <el-option label="已支付" value="paid"></el-option>
              <el-option label="已取消" value="cancelled"></el-option>
              <el-option label="已完成" value="completed"></el-option>
              <el-option label="已退款" value="refunded"></el-option>
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-date-picker
              v-model="searchForm.dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              class="date-range-picker"
            />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="searchOrders">搜索</el-button>
            <el-button @click="resetSearch">重置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <div class="order-table-container">
        <el-table
          v-loading="loading"
          :data="orders"
          border
          style="width: 100%"
          class="order-table"
        >
          <el-table-column prop="orderNo" label="订单号" width="180" />
          <el-table-column prop="courseTitle" label="课程名称" width="200" />
          <el-table-column label="课程图片" width="100">
            <template #default="scope">
              <img :src="scope.row.courseImage" alt="课程图片" class="course-image" />
            </template>
          </el-table-column>
          <el-table-column prop="teacherName" label="教师" width="120" />
          <el-table-column prop="price" label="金额" width="100" formatter="formatPrice" />
          <el-table-column prop="status" label="状态" width="100" formatter="formatStatus" />
          <el-table-column prop="createdAt" label="创建时间" width="180" formatter="formatDate" />
          <el-table-column label="操作" width="150" fixed="right">
            <template #default="scope">
              <div class="order-actions">
                <el-button
                  v-if="scope.row.status === 'pending'"
                  type="primary"
                  size="small"
                  @click="payOrder(scope.row.id)"
                >
                  支付
                </el-button>
                <el-button
                  v-else-if="scope.row.status === 'paid' || scope.row.status === 'completed'"
                  type="primary"
                  size="small"
                  @click="viewCourse(scope.row.courseId)"
                >
                  学习
                </el-button>
                <el-button
                  v-if="scope.row.status === 'pending'"
                  type="danger"
                  size="small"
                  @click="cancelOrder(scope.row.id)"
                >
                  取消
                </el-button>
                <el-button
                  v-if="scope.row.status === 'paid' && !scope.row.isRefunded"
                  type="text"
                  size="small"
                  @click="applyRefund(scope.row.id)"
                >
                  申请退款
                </el-button>
                <el-button type="text" size="small" @click="viewOrderDetail(scope.row.id)">
                  详情
                </el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="pagination.currentPage"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="pagination.total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { Search } from '@element-plus/icons-vue'
import { ElMessage, ElLoading } from 'element-plus'

declare interface SearchForm {
  orderNo: string
  status: string
  dateRange: [Date | null, Date | null]
}

declare interface Order {
  id: number
  orderNo: string
  courseId: number
  courseTitle: string
  courseImage: string
  teacherName: string
  price: number
  status: string
  createdAt: string
  isRefunded: boolean
}

declare interface Pagination {
  currentPage: number
  pageSize: number
  total: number
}

const router = useRouter()
const searchForm = reactive<SearchForm>({
  orderNo: '',
  status: '',
  dateRange: [null, null]
})
const orders = ref<Order[]>([])
const pagination = reactive<Pagination>({
  currentPage: 1,
  pageSize: 10,
  total: 0
})
const loading = ref(false)

// 状态名称映射
const statusMap: Record<string, string> = {
  'pending': '待支付',
  'paid': '已支付',
  'cancelled': '已取消',
  'completed': '已完成',
  'refunded': '已退款'
}

// 状态样式映射
const statusStyleMap: Record<string, string> = {
  'pending': 'el-tag--warning',
  'paid': 'el-tag--success',
  'cancelled': 'el-tag--danger',
  'completed': 'el-tag--primary',
  'refunded': 'el-tag--info'
}

// 格式化价格
const formatPrice = (row: Order) => {
  return '￥' + row.price
}

// 格式化状态
const formatStatus = (row: Order) => {
  const statusName = statusMap[row.status] || row.status
  const statusStyle = statusStyleMap[row.status] || 'el-tag--default'
  return `<span class="el-tag ${statusStyle}">${statusName}</span>`
}

// 格式化日期
const formatDate = (row: Order) => {
  const date = new Date(row.createdAt)
  return date.toLocaleString()
}

// 模拟数据加载
const loadOrders = () => {
  loading.value = true
  // 实际应用中，这里应该调用API获取数据
  setTimeout(() => {
    orders.value = [
      {
        id: 1,
        orderNo: 'ORD20230615001',
        courseId: 1,
        courseTitle: '高等数学基础',
        courseImage: 'https://picsum.photos/id/1/100/100',
        teacherName: '李老师',
        price: 299,
        status: 'paid',
        createdAt: '2023-06-15T10:30:00Z',
        isRefunded: false
      },
      {
        id: 2,
        orderNo: 'ORD20230616002',
        courseId: 3,
        courseTitle: 'Python编程入门',
        courseImage: 'https://picsum.photos/id/48/100/100',
        teacherName: '张老师',
        price: 499,
        status: 'pending',
        createdAt: '2023-06-16T14:15:00Z',
        isRefunded: false
      },
      {
        id: 3,
        orderNo: 'ORD20230617003',
        courseId: 2,
        courseTitle: '英语口语提升',
        courseImage: 'https://picsum.photos/id/20/100/100',
        teacherName: '王老师',
        price: 399,
        status: 'completed',
        createdAt: '2023-06-17T09:45:00Z',
        isRefunded: false
      },
      {
        id: 4,
        orderNo: 'ORD20230618004',
        courseId: 4,
        courseTitle: '大学物理',
        courseImage: 'https://picsum.photos/id/96/100/100',
        teacherName: '赵老师',
        price: 349,
        status: 'refunded',
        createdAt: '2023-06-18T16:20:00Z',
        isRefunded: true
      },
      {
        id: 5,
        orderNo: 'ORD20230619005',
        courseId: 5,
        courseTitle: '有机化学',
        courseImage: 'https://picsum.photos/id/225/100/100',
        teacherName: '陈老师',
        price: 399,
        status: 'cancelled',
        createdAt: '2023-06-19T11:05:00Z',
        isRefunded: false
      }
    ]
    pagination.total = 12 // 模拟总数据量
    loading.value = false
  }, 500)
}

// 搜索订单
const searchOrders = () => {
  ElMessage.info('搜索订单: ' + JSON.stringify(searchForm))
  // 实际应用中，这里应该调用API搜索订单
  pagination.currentPage = 1
  loadOrders() // 模拟重新加载数据
}

// 重置搜索
const resetSearch = () => {
  searchForm.orderNo = ''
  searchForm.status = ''
  searchForm.dateRange = [null, null]
  searchOrders()
}

// 支付订单
const payOrder = (orderId: number) => {
  ElMessage.info('跳转到支付页面，订单ID: ' + orderId)
  // 实际应用中，这里应该跳转到支付页面
}

// 取消订单
const cancelOrder = (orderId: number) => {
  ElMessage.confirm('确定要取消此订单吗？', '取消订单', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(() => {
    // 实际应用中，这里应该调用API取消订单
    ElMessage.success('订单已取消')
    loadOrders() // 重新加载订单数据
  }).catch(() => {
    // 取消操作
  })
}

// 申请退款
const applyRefund = (orderId: number) => {
  ElMessage.info('跳转到退款申请页面，订单ID: ' + orderId)
  // 实际应用中，这里应该跳转到退款申请页面
}

// 查看课程
const viewCourse = (courseId: number) => {
  router.push(`/student/courses/${courseId}`)
}

// 查看订单详情
const viewOrderDetail = (orderId: number) => {
  router.push(`/student/orders/${orderId}`)
}

// 分页大小变化
const handleSizeChange = (size: number) => {
  pagination.pageSize = size
  loadOrders() // 模拟重新加载数据
}

// 当前页码变化
const handleCurrentChange = (current: number) => {
  pagination.currentPage = current
  loadOrders() // 模拟重新加载数据
}

// 初始加载数据
loadOrders()
</script>

<style lang="scss" scoped>
.order-list-page {
  min-height: 100vh;
  background-color: #f5f7fa;
  padding: 20px 0;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.page-header {
  margin-bottom: 30px;

  h1 {
    font-size: 2rem;
    color: #303133;
    margin-bottom: 10px;
  }

  p {
    font-size: 1.1rem;
    color: #606266;
  }
}

.search-filter {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 30px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
}

.search-form {
  display: flex;
  flex-wrap: wrap;
  gap: 15px;
  align-items: center;
}

.order-no-input {
  width: 200px;
}

.status-select {
  width: 150px;
}

.date-range-picker {
  width: 250px;
}

.order-table-container {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  overflow: hidden;
  margin-bottom: 30px;
}

.order-table {
  .course-image {
    width: 60px;
    height: 60px;
    object-fit: cover;
    border-radius: 4px;
  }

  .order-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 5px;
  }
}

.pagination-container {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  text-align: center;
}

@media (max-width: 768px) {
  .search-form {
    flex-direction: column;
    align-items: stretch;
  }

  .order-no-input,
  .status-select,
  .date-range-picker {
    width: 100%;
  }

  .order-table {
    display: block;
    overflow-x: auto;
  }
}
</style>