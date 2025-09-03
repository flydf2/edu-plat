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
              v-model="searchForm.transactionId	"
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
          <el-table-column prop="transactionId" label="订单号" width="180" />
          <el-table-column prop="courseTitle" label="课程名称" width="200" />
          <el-table-column label="课程图片" width="100">
            <template #default="scope">
              <img :src="scope.row.courseImage" alt="课程图片" class="course-image" />
            </template>
          </el-table-column>
          <el-table-column prop="teacherName" label="教师" width="120" />
          <el-table-column prop="price" label="金额" width="100" :formatter="formatPrice" />
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <span class="el-tag" :class="getStatusStyle(scope.row.status)">
                {{ getStatusName(scope.row.status) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column prop="createdAt" label="创建时间" width="180" :formatter="formatDate" />
          <el-table-column label="操作" width="150" fixed="right">
            <template #default="scope">
              <div class="order-actions">
                <el-button
                  type="primary"
                  size="small"
                  @click="viewCourse(scope.row.courseId)"
                >
                  学习
                </el-button>


                <el-button
                  v-if="scope.row.status === 'pending' || scope.row.status === 'unpaid'"
                  type="primary"
                  size="small"
                  @click="openPaymentDialog(scope.row.id)"
                >
                  支付
                </el-button>
                
                <el-button
                  v-if="scope.row.status === 'pending' || scope.row.status === 'unpaid'"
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

  <!-- 支付方式选择弹窗 -->
  <el-dialog
    v-model="showPaymentDialog"
    title="选择支付方式"
    width="500px"
    @close="showPaymentDialog = false"
  >
    <div v-if="paymentChannels.length > 0">
      <div class="payment-methods">
        <div
          v-for="method in paymentChannels"
          :key="method.id"
          class="payment-method-item"
          :class="{ 'selected': selectedPaymentChannel === method.code }"
          @click="handlePaymentChannelSelect(method.code)"
        >
          <div class="method-name">{{ method.name }}</div>
        </div>
      </div>

      <div v-if="selectedPaymentChannel === 'wechat'" class="payment-content">
        <h3>微信支付</h3>
        <div v-if="qrCodeUrl" class="qr-code-container">
          <img :src="qrCodeUrl" alt="微信支付二维码" class="qr-code" />
          <p>请使用微信扫描二维码支付</p>
        </div>
        <div v-else>加载二维码中...</div>
      </div>

      <div v-else-if="selectedPaymentChannel === 'offline'" class="payment-content">
        <h3>线下支付</h3>
        <p>请联系客服完成支付，或等待系统自动确认。</p>
        <div v-if="isCountdownVisible" class="countdown-container">
          <p>系统将在 <el-countdown :seconds="offlinePaymentCountdown" @finish="handleOfflinePaymentConfirm" /></p>
        </div>
        <el-button @click="handleOfflinePaymentConfirm" v-else>
          确认已支付
        </el-button>
      </div>
    </div>
    <div v-else>加载支付方式中...</div>
    <template #footer>
      <el-button @click="showPaymentDialog = false">取消</el-button>
      <el-button type="primary" @click="handlePaymentConfirm">确认支付</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, nextTick, watch, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { Search } from '@element-plus/icons-vue'
import { ElMessage, ElLoading, ElMessageBox } from 'element-plus'
import * as echarts from 'echarts'
import { orderAPI, OrderStatus } from '@/api/order'
import { enrollmentAPI } from '@/api/enrollment'
import { paymentAPI, PaymentChannel } from '@/api/payment'

declare interface SearchForm {
  transactionId	: string
  status: string
  dateRange: [Date | null, Date | null]
}

declare interface Order {
  id: number
  transactionId	: string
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
  transactionId	: '',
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
const showPaymentDialog = ref(false)
const selectedOrderId = ref<number | null>(null)
const paymentChannels = ref<{id: number, name: string, code: string, icon: string}[]>([])
const selectedPaymentChannel = ref<string>('wechat')
const qrCodeUrl = ref('')
const isCountdownVisible = ref(false)
const offlinePaymentCountdown = ref(180)
const paymentStatus = ref<string>('')

// 状态名称映射
const statusMap: Record<string, string> = {
  'pending': '待支付',
  'paid': '已支付',
  'unpaid': '未支付',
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
  'refunded': 'el-tag--info',
  'unpaid': 'el-tag--danger'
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
const getStatusName = (status: string) => {
  return statusMap[status] || status
}
const getStatusStyle = (status: string) => {
  return statusStyleMap[status] || 'el-tag--default'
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
  const params = {
    page: pagination.currentPage,
    pageSize: pagination.pageSize,
    ...(searchForm.status && { status: searchForm.status as OrderStatus }),
    ...(searchForm.dateRange && searchForm.dateRange[0] && searchForm.dateRange[1] && {
      start_date: searchForm.dateRange[0].toISOString(),
      end_date: searchForm.dateRange[1].toISOString()
    }),
    ...(searchForm.transactionId && { order_no: searchForm.transactionId })
  }

  // 调用API获取订单数据
  orderAPI.getOrderList(params)
    .then(response => {
      // 转换API返回的数据结构以匹配我们的Order接口
      orders.value = response.data.list.map((item: any) => ({
        id: item.id,
        transactionId	: item.transaction_id,
        courseId: item.items?.course_id || 0,
        courseTitle: item.items?.course_title || '未知课程',
        courseImage: item.items?.course_cover || '',
        teacherName: item.teacher_name || '未知教师',
        price: item.total_amount,
        status: item.payment_status	,
        createdAt: item.created_at,
        isRefunded: item.payment_status	 === OrderStatus.REFUNDED
      }))
      pagination.total = response.data.total
      loading.value = false
      // 更新图表
      updateStatsChart()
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
  loadOrders()
}

// 重置搜索
const resetSearch = () => {
  searchForm.transactionId	 = ''
  searchForm.status = ''
  searchForm.dateRange = [null, null]
  searchOrders()
}

// 打开支付对话框
const openPaymentDialog = (orderId: number) => {
  selectedOrderId.value = orderId
  // 获取支付渠道
  paymentAPI.getPaymentChannels()
    .then((response: any) => {
      paymentChannels.value = response.data.list.filter((method: any) => 
        method.code === 'wechat' || method.code === 'offline'
      )
      selectedPaymentChannel.value = 'wechat'
      showPaymentDialog.value = true
    })
    .catch((error: any) => {
      console.error('获取支付渠道失败:', error)
      ElMessage.error('获取支付渠道失败')
    })
}

// 处理支付方式选择
const handlePaymentChannelSelect = (channel: PaymentChannel) => {
  selectedPaymentChannel.value = channel
}

// 处理支付确认
const handlePaymentConfirm = () => {
  if (!selectedOrderId.value) return

  try {
    // 创建支付
    paymentAPI.createPayment({
      order_id: selectedOrderId.value,
      channel: selectedPaymentChannel.value,
      amount: orders.value.find(o => o.id === selectedOrderId.value)?.price || 0
    })
    .then((response: any) => {
      if (selectedPaymentChannel.value === 'wechat') {
        qrCodeUrl.value = response.data.qr_code || ''
      } else if (selectedPaymentChannel.value === 'offline') {
        isCountdownVisible.value = true
        offlinePaymentCountdown.value = 180
      }
    })
  } catch (error) {
    console.error('创建支付失败:', error)
    ElMessage.error('创建支付失败')
  }
}

// 处理线下支付确认
const handleOfflinePaymentConfirm = () => {
  if (!selectedOrderId.value) return

  try {
    // 调用线下支付确认接口
    paymentAPI.confirmOfflinePayment(selectedOrderId.value,1)
      .then(() => {
        // 确认订单
        orderAPI.confirmOrder(selectedOrderId.value)
          .then(() => {
            paymentStatus.value = 'paid'
            ElMessage.success('支付成功！')
            // 关闭弹窗
            showPaymentDialog.value = false
            isCountdownVisible.value = false
            // 支付成功后，自动报名课程
            const order = orders.value.find(o => o.id === selectedOrderId.value)
            if (order) {
              enrollmentAPI.enrollCourse(order.courseId)
                .then(() => {
                  ElMessage.success('已成功加入课程，现在可以开始学习了')
                  loadOrders() // 重新加载订单数据
                })
                .catch((error: any) => {
                  console.error('报名课程失败:', error)
                  ElMessage.error('报名课程失败，请联系客服')
                })
            }
          })
      })
  } catch (error) {
    console.error('确认线下支付失败:', error)
    ElMessage.error('确认支付失败，请重试')
  }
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
      .catch((error: any) => {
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
  loadOrders()
}

// 当前页码变化
const handleCurrentChange = (current: number) => {
  pagination.currentPage = current
  loadOrders()
}

// 生成订单状态统计数据
const generateOrderStats = (orders: Order[]): OrderStats[] => {
  const statusCounts: Record<string, number> = {};
  const total = orders.length;
  
  // 初始化所有可能的状态
  Object.values(OrderStatus).forEach(status => {
    statusCounts[status] = 0;
  });
  
  // 计算各状态订单数量
  orders.forEach(order => {
    if (statusCounts.hasOwnProperty(order.status)) {
      statusCounts[order.status]++;
    }
  });
  
  // 转换为统计数据
  return Object.entries(statusCounts)
    .filter(([_, count]) => count > 0)
    .map(([status, count]) => ({
      status,
      count,
      percentage: total > 0 ? Math.round((count / total) * 100) : 0
    }));
}

// 初始化统计图表
const initStatsChart = () => {
  if (!statsChartRef.value) return
  
  // 销毁已存在的图表实例
  if (statsChartInstance.value) {
    statsChartInstance.value.dispose()
  }
  
  // 创建新的图表实例
  statsChartInstance.value = echarts.init(statsChartRef.value)
  
  // 更新图表数据
  updateStatsChart()
}

// 更新图表数据
const updateStatsChart = () => {
  if (!statsChartInstance.value || orders.value.length === 0) return
  
  // 准备图表数据
  const statsData = generateOrderStats(orders.value)
  const colors = ['#E6A23C', '#67C23A', '#F56C6C', '#409EFF', '#909399', '#722ED1', '#13C2C2']
  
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

// 页面加载时初始化图表
onMounted(() => {
  nextTick(() => {
    initStatsChart()
    window.addEventListener('resize', handleResize)
  })
  // 初始加载数据
  loadOrders()
})

// 组件卸载时清理
onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  if (statsChartInstance.value) {
    statsChartInstance.value.dispose()
    statsChartInstance.value = null
  }
})

// 监听订单数据变化，更新图表
watch(orders, (newOrders) => {
  if (newOrders.length > 0) {
    updateStatsChart()
  }
})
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