<template>
  <div class="order-list-page">
    <div class="container">
      <div class="page-header">
        <h1>订单管理</h1>
        <p>查看和管理您的所有订单</p>
      </div>

      <div class="order-stats-container">
        <el-card class="stats-card">
          <template #header>
            <div class="card-header">
              <span>订单状态统计</span>
            </div>
          </template>
          <div class="chart-container" ref="statsChartRef"></div>
        </el-card>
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
import { ref, reactive, onMounted, nextTick, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Search } from '@element-plus/icons-vue'
import { ElMessage, ElLoading, ElMessageBox } from 'element-plus'
import * as echarts from 'echarts'
import { orderAPI, OrderStatus } from '@/api/order'
import { enrollmentAPI } from '@/api/enrollment'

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

declare interface OrderStats {
  status: string
  count: number
  percentage: number
}

// 图表引用
const statsChartRef = ref<HTMLDivElement | null>(null)
const statsChartInstance = ref<echarts.ECharts | null>(null)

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

// 加载订单数据
const loadOrders = () => {
  loading.value = true
  // 准备请求参数
  const params: Record<string, any> = {
    page: pagination.currentPage,
    pageSize: pagination.pageSize
  }

  // 如果有状态筛选，添加到参数中
  if (searchForm.status) {
    params.status = searchForm.status as OrderStatus
  }

  // 添加日期范围筛选
  if (searchForm.dateRange && searchForm.dateRange[0] && searchForm.dateRange[1]) {
    params.start_date = searchForm.dateRange[0].toISOString()
    params.end_date = searchForm.dateRange[1].toISOString()
  }

  // 添加订单号搜索
  if (searchForm.orderNo) {
    params.order_no = searchForm.orderNo
  }

  // 调用API获取订单数据
  orderAPI.getOrderList(params)
    .then(response => {
      // 转换API返回的数据结构以匹配我们的Order接口
      orders.value = response.data.list.map((item: any) => ({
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
      pagination.total = response.data.total
      loading.value = false
    })
    .catch(error => {
      console.error('获取订单数据失败:', error)
      loading.value = false
      ElMessage.error('获取订单数据失败')
    })
}

// 搜索订单
const searchOrders = () => {
  pagination.currentPage = 1
  loadOrders() // 调用加载数据函数，它会处理搜索参数
}

// 当搜索结果加载完成后更新图表
const originalLoadOrders = loadOrders
const loadOrdersWithChartUpdate = () => {
  originalLoadOrders()
  // 使用setTimeout确保在orders数据更新后再更新图表
  setTimeout(() => {
    updateStatsChart()
  }, 600)
}

// 替换原始的loadOrders函数
Object.defineProperty(window, 'loadOrders', {
  value: loadOrdersWithChartUpdate
})

// 初始加载数据使用带图表更新的版本
loadOrdersWithChartUpdate()

// 重置搜索
const resetSearch = () => {
  searchForm.orderNo = ''
  searchForm.status = ''
  searchForm.dateRange = [null, null]
  searchOrders()
}

// 支付订单
const payOrder = (orderId: number) => {
  // 查找订单信息
  const order = orders.value.find(o => o.id === orderId)
  if (!order) {
    ElMessage.error('未找到该订单')
    return
  }

  // 实际应用中，这里应该调用支付API或跳转到支付页面
  orderAPI.getOrderDetail(orderId)
    .then(orderDetail => {
      // 这里模拟跳转到支付页面
      ElMessage.info(`跳转到支付页面，订单号: ${orderDetail.data.order_no}，金额: ￥${orderDetail.data.total_amount}`)
      // 实际项目中，这里可以使用window.location.href跳转到支付页面
      // window.location.href = `/payment?orderNo=${orderDetail.data.order_no}&amount=${orderDetail.data.total_amount}`

      // 模拟支付成功后的回调处理
      setTimeout(() => {
        // 调用支付成功API
        orderAPI.confirmOrder(orderId)
          .then(() => {
            ElMessage.success('订单支付成功')
            // 支付成功后，自动报名课程
            const courseId = orderDetail.data.items[0].course_id
            enrollmentAPI.enrollCourse(courseId)
              .then(() => {
                ElMessage.success('已成功加入课程，现在可以开始学习了')
                loadOrders() // 重新加载订单数据
              })
              .catch(error => {
                console.error('报名课程失败:', error)
                ElMessage.error('报名课程失败，请联系客服')
              })
          })
          .catch(error => {
            console.error('确认订单支付失败:', error)
            ElMessage.error('支付失败，请重试')
          })
      }, 3000) // 模拟3秒后支付成功
    })
    .catch(error => {
        console.error('获取订单详情失败:', error)
        ElMessage.error('获取订单详情失败')
      })
}

// 取消订单
const cancelOrder = (orderId: number) => {
  ElMessageBox.confirm('确定要取消此订单吗？', '取消订单', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(() => {
    orderAPI.cancelOrder(orderId)
      .then(() => {
        ElMessage.success('订单已取消')
        loadOrders() // 重新加载订单数据
      })
      .catch(error => {
        console.error('取消订单失败:', error)
        ElMessage.error('取消订单失败')
      })
  }).catch(() => {
    // 取消操作
  })
}

// 申请退款
const applyRefund = (orderId: number) => {
  // 查找订单信息以获取订单金额
  const order = orders.value.find(o => o.id === orderId)
  if (!order) {
    ElMessage.error('未找到该订单')
    return
  }

  ElMessageBox.prompt('请输入退款原因', '申请退款', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    inputPlaceholder: '请输入退款原因'
  }).then(({ value }) => {
    const refundParams = {
      order_id: orderId,
      refund_amount: order.price,
      reason: value
    }

    orderAPI.applyRefund(refundParams)
      .then(() => {
        ElMessage.success('退款申请已提交')
        loadOrders() // 重新加载订单数据
      })
      .catch(error => {
        console.error('申请退款失败:', error)
        ElMessage.error('申请退款失败')
      })
  }).catch(() => {
    // 取消操作
  })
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

// 生成订单状态统计数据
const generateOrderStats = (orders: Order[]): OrderStats[] => {
  const statusCounts: Record<string, number> = {}
  const total = orders.length
  
  // 计算各状态订单数量
  orders.forEach(order => {
    statusCounts[order.status] = (statusCounts[order.status] || 0) + 1
  })
  
  // 转换为统计数据
  return Object.entries(statusCounts).map(([status, count]) => ({
    status,
    count,
    percentage: total > 0 ? Math.round((count / total) * 100) : 0
  }))
}

// 初始化统计图表
const initStatsChart = (orders: Order[]) => {
  if (!statsChartRef.value) return
  
  // 销毁已存在的图表实例
  if (statsChartInstance.value) {
    statsChartInstance.value.dispose()
  }
  
  // 创建新的图表实例
  statsChartInstance.value = echarts.init(statsChartRef.value)
  
  // 准备图表数据
  const statsData = generateOrderStats(orders)
  const statusMap: Record<string, string> = {
    'pending': '待支付',
    'paid': '已支付',
    'cancelled': '已取消',
    'completed': '已完成',
    'refunded': '已退款'
  }
  const colors = ['#E6A23C', '#67C23A', '#F56C6C', '#409EFF', '#909399']
  
  // 配置图表选项
  const option = {
    tooltip: {
      trigger: 'item',
      formatter: '{b}: {c} ({d}%)'
    },
    legend: {
      orient: 'vertical',
      left: 10,
      data: statsData.map(item => statusMap[item.status] || item.status)
    },
    series: [
      {
        name: '订单状态',
        type: 'pie',
        radius: ['40%', '70%'],
        center: ['60%', '50%'],
        avoidLabelOverlap: false,
        itemStyle: {
          borderRadius: 10,
          borderColor: '#fff',
          borderWidth: 2
        },
        label: {
          show: false,
          position: 'center'
        },
        emphasis: {
          label: {
            show: true,
            fontSize: 20,
            fontWeight: 'bold'
          }
        },
        labelLine: {
          show: false
        },
        data: statsData.map((item, index) => ({
          value: item.count,
          name: statusMap[item.status] || item.status,
          itemStyle: {
            color: colors[index % colors.length]
          }
        }))
      }
    ]
  }
  
  // 设置图表选项
  statsChartInstance.value.setOption(option)
}

// 处理窗口大小变化
const handleResize = () => {
  if (statsChartInstance.value) {
    statsChartInstance.value.resize()
  }
}

// 监听窗口大小变化
watch(
  () => window.innerWidth,
  () => {
    handleResize()
  }
)

// 页面加载时初始化图表
onMounted(() => {
  nextTick(() => {
    if (orders.value.length > 0) {
      initStatsChart(orders.value)
    }
    window.addEventListener('resize', handleResize)
  })
})

// 组件卸载时清理
onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  if (statsChartInstance.value) {
    statsChartInstance.value.dispose()
    statsChartInstance.value = null
  }
})

// 更新图表数据
const updateStatsChart = () => {
  if (orders.value.length > 0) {
    initStatsChart(orders.value)
  }
}

// 初始加载数据
loadOrders()

// 监听订单数据变化，更新图表
watch(orders, (newOrders) => {
  if (newOrders.length > 0) {
    updateStatsChart()
  }
})

// 导入onUnmounted以支持组件卸载时的清理
import { onUnmounted } from 'vue'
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
.order-stats-container {
  margin-bottom: 30px;
}

.stats-card {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.chart-container {
  width: 100%;
  height: 300px;
}

@media (max-width: 768px) {
  .chart-container {
    height: 250px;
  }
}

</style>