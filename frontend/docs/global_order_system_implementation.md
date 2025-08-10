# 全局订单系统实现文档

## 功能概述
本文档详细记录了家教平台订单系统的前端实现方案，包括订单创建、订单管理、支付流程、退款处理和课时记录等核心功能模块的设计与实现。

## 技术栈
- Vue.js 3.x
- TypeScript
- Vuex/Pinia
- Element Plus
- Axios
- 支付宝/微信支付SDK

## 目录结构
```
src/
├── api/
│   └── order.ts              # 订单相关API
├── components/
│   ├── Order/                # 订单相关组件
│   ├── OrderCard.vue         # 订单卡片组件
│   └── PaymentDialog.vue     # 支付对话框组件
├── views/
│   ├── student/
│   │   ├── OrderList.vue     # 学生订单列表
│   │   ├── OrderDetail.vue   # 学生订单详情
│   │   └── RefundApply.vue   # 退款申请页面
│   ├── teacher/
│   │   ├── OrderList.vue     # 教师订单列表
│   │   └── LessonRecord.vue  # 课时记录页面
│   └── admin/
│       ├── OrderList.vue     # 管理员订单列表
│       └── RefundManage.vue  # 退款管理页面
├── store/
│   └── modules/
│       └── order.ts          # 订单状态
└── utils/
    ├── request.ts            # 请求工具
    └── payment.ts            # 支付相关工具函数
```

## 核心功能实现

### 1. 订单创建流程

```vue
<!-- src/views/student/OrderCreate.vue -->
<template>
  <div class="order-create-page">
    <el-card v-if="course" class="course-info-card">
      <div class="course-header">
        <img :src="course.coverImage" alt="课程封面" class="course-cover" />
        <div class="course-basic-info">
          <h1 class="course-title">{{ course.name }}</h1>
          <div class="course-teacher">
            <img :src="course.teacherAvatar" alt="教师头像" class="teacher-avatar" />
            <span>{{ course.teacherName }} ({{ course.teacherTitle }})</span>
          </div>
          <div class="course-meta">
            <span class="meta-item">{{ course.subjectName }}</span>
            <span class="meta-item">{{ course.level }}</span>
          </div>
        </div>
      </div>
    </el-card>

    <el-card class="order-form-card">
      <el-form :model="orderForm" ref="orderFormRef" :rules="orderRules" label-width="120px">
        <el-form-item label="联系人" prop="contactName">
          <el-input v-model="orderForm.contactName" placeholder="请输入联系人姓名" />
        </el-form-item>
        <el-form-item label="联系电话" prop="contactPhone">
          <el-input v-model="orderForm.contactPhone" placeholder="请输入联系电话" />
        </el-form-item>
        <el-form-item label="上课地址" prop="address">
          <el-input v-model="orderForm.address" type="textarea" placeholder="请输入上课地址" />
        </el-form-item>
        <el-form-item label="预约时间" prop="preferredTime">
          <el-date-picker
            v-model="orderForm.preferredTime"
            type="datetime"
            placeholder="选择预约时间"
            :disabled-date="disabledDate"
          />
        </el-form-item>
        <el-form-item label="备注信息" prop="notes">
          <el-input v-model="orderForm.notes" type="textarea" placeholder="请输入备注信息" />
        </el-form-item>
        <el-form-item label="支付方式" prop="paymentMethod">
          <el-radio-group v-model="orderForm.paymentMethod">
            <el-radio label="alipay">支付宝</el-radio>
            <el-radio label="wechat">微信支付</el-radio>
            <el-radio label="offline">线下支付</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>

      <div class="order-summary">
        <div class="summary-item">
          <span>课程单价:</span>
          <span class="price">{{ course?.price || 0 }}元/课时</span>
        </div>
        <div class="summary-item">
          <span>课时数量:</span>
          <span>{{ orderForm.quantity }}课时</span>
        </div>
        <div class="summary-item total">
          <span>订单总价:</span>
          <span class="total-price">{{ (course?.price || 0) * orderForm.quantity }}元</span>
        </div>
      </div>

      <div class="action-buttons">
        <el-button type="primary" size="large" @click="submitOrder">提交订单</el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, reactive, computed } from 'vue'
import { ElMessage, ElLoading, ElForm } from 'element-plus'
import { useRoute } from 'vue-router'
import { orderAPI } from '@/api/order'
import { courseAPI } from '@/api/course'
import { useAuthStore } from '@/store/modules/auth'
import { useOrderStore } from '@/store/modules/order'

const authStore = useAuthStore()
const orderStore = useOrderStore()
const route = useRoute()
const courseId = Number(route.params.id)
const course = ref<any>(null)
const orderFormRef = ref<InstanceType<typeof ElForm>>()

const orderForm = reactive({
  contactName: '',
  contactPhone: '',
  address: '',
  preferredTime: '',
  notes: '',
  paymentMethod: 'alipay',
  quantity: 1
})

const orderRules = reactive({
  contactName: [{ required: true, message: '请输入联系人姓名', trigger: 'blur' }],
  contactPhone: [
    { required: true, message: '请输入联系电话', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号码', trigger: 'blur' }
  ],
  address: [{ required: true, message: '请输入上课地址', trigger: 'blur' }],
  preferredTime: [{ required: true, message: '请选择预约时间', trigger: 'change' }],
  paymentMethod: [{ required: true, message: '请选择支付方式', trigger: 'change' }]
})

const totalAmount = computed(() => {
  return (course.value?.price || 0) * orderForm.quantity
})

onMounted(async () => {
  const loading = ElLoading.service({
    lock: true,
    text: '加载中...',
    background: 'rgba(0, 0, 0, 0.7)'
  })

  try {
    // 获取课程详情
    const courseDetail = await courseAPI.getCourseDetail(courseId)
    course.value = courseDetail
  } catch (error) {
    console.error('Failed to load course detail:', error)
    ElMessage.error('加载课程详情失败')
  } finally {
    loading.close()
  }
})

const disabledDate = (time: Date) => {
  // 只能选择今天及以后的日期
  return time.getTime() < Date.now() - 8.64e7
}

const submitOrder = async () => {
  try {
    // 表单验证
    await orderFormRef?.validate()

    const loading = ElLoading.service({
      lock: true,
      text: '创建订单中...',
      background: 'rgba(0, 0, 0, 0.7)'
    })

    // 创建订单
    const createParams = {
      course_id: courseId,
      payment_method: orderForm.paymentMethod,
      quantity: orderForm.quantity,
      contact_name: orderForm.contactName,
      contact_phone: orderForm.contactPhone,
      address: orderForm.address,
      preferred_time: orderForm.preferredTime,
      notes: orderForm.notes
    }

    const response = await orderAPI.createOrder(createParams)
    const order = response.data

    if (order) {
      // 存储订单信息
      orderStore.setCurrentOrder(order)

      // 根据支付方式进行不同处理
      if (orderForm.paymentMethod === 'alipay' || orderForm.paymentMethod === 'wechat') {
        // 跳转到支付页面
        window.location.href = `/student/order/${order.id}/payment`
      } else {
        // 线下支付，跳转到订单详情
        ElMessage.success('订单创建成功，请尽快完成支付')
        window.location.href = `/student/order/${order.id}`
      }
    }
  } catch (error: any) {
    console.error('Failed to create order:', error)
    ElMessage.error(error.message || '创建订单失败')
  } finally {
    // 关闭加载
    ElLoading.service().close()
  }
}
</script>

<style scoped lang="scss">
.order-create-page {
  padding: 20px;
  .course-info-card {
    margin-bottom: 20px;
    .course-header {
      display: flex;
      margin-bottom: 20px;
      .course-cover {
        width: 300px;
        height: 180px;
        object-fit: cover;
        margin-right: 20px;
      }
      .course-basic-info {
        flex: 1;
        .course-title {
          font-size: 20px;
          font-weight: bold;
          margin-bottom: 10px;
        }
        .course-teacher {
          display: flex;
          align-items: center;
          margin-bottom: 10px;
          .teacher-avatar {
            width: 30px;
            height: 30px;
            border-radius: 50%;
            margin-right: 10px;
          }
        }
        .course-meta {
          display: flex;
          .meta-item {
            background-color: #f5f5f5;
            color: #666;
            padding: 2px 6px;
            border-radius: 4px;
            font-size: 12px;
            margin-right: 10px;
          }
        }
      }
    }
  }
  .order-form-card {
    .order-summary {
      margin: 20px 0;
      padding: 15px;
      background-color: #f9f9f9;
      border-radius: 4px;
      .summary-item {
        display: flex;
        justify-content: space-between;
        margin-bottom: 10px;
        .price {
          font-weight: bold;
        }
      }
      .total {
        margin-top: 15px;
        padding-top: 15px;
        border-top: 1px solid #eee;
        .total-price {
          color: #ff4d4f;
          font-size: 18px;
          font-weight: bold;
        }
      }
    }
    .action-buttons {
      text-align: center;
      margin-top: 30px;
      button {
        width: 200px;
      }
    }
  }
}
</style>
```

### 2. 订单列表页面

```vue
<!-- src/views/student/OrderList.vue -->
<template>
  <div class="order-list-page">
    <el-card class="filter-card">
      <el-form :model="filterForm" inline>
        <el-form-item label="订单状态">
          <el-select v-model="filterForm.status" placeholder="全部">
            <el-option value="" label="全部" />
            <el-option value="pending" label="待支付" />
            <el-option value="paid" label="已支付" />
            <el-option value="cancelled" label="已取消" />
            <el-option value="confirmed" label="已确认" />
            <el-option value="completed" label="已完成" />
            <el-option value="refunded" label="已退款" />
          </el-select>
        </el-form-item>
        <el-form-item label="订单编号">
          <el-input v-model="filterForm.orderNo" placeholder="请输入订单编号" />
        </el-form-item>
        <el-form-item label="课程名称">
          <el-input v-model="filterForm.courseName" placeholder="请输入课程名称" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="fetchOrders">查询</el-button>
          <el-button @click="resetFilter">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="order-table-card">
      <el-table v-loading="loading" :data="orders" style="width: 100%">
        <el-table-column prop="order_no" label="订单编号" width="180" />
        <el-table-column label="课程信息" width="250">
          <template #default="scope">
            <div class="course-info">
              <img :src="scope.row.items[0]?.course_cover" alt="课程封面" class="course-cover" />
              <div class="course-text">
                <p class="course-title">{{ scope.row.items[0]?.course_title }}</p>
                <p class="course-price">{{ scope.row.items[0]?.price }}元/课时 × {{ scope.row.items[0]?.quantity }}课时</p>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="total_amount" label="订单金额" width="100">
          <template #default="scope">
            <span>¥{{ scope.row.total_amount }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="订单状态" width="100">
          <template #default="scope">
            <el-tag
              :type="getStatusTagType(scope.row.status)"
              size="small"
            >
              {{ getStatusText(scope.row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="scope">
            <el-button size="small" @click="viewOrder(scope.row.id)">查看详情</el-button>
            <el-button
              v-if="scope.row.status === 'pending'"
              type="primary"
              size="small"
              @click="goToPayment(scope.row.id)"
            >
              去支付
            </el-button>
            <el-button
              v-if="scope.row.status === 'paid' && scope.row.status !== 'cancelled' && scope.row.status !== 'completed'"
              type="danger"
              size="small"
              @click="applyRefund(scope.row.id)"
            >
              申请退款
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="pagination.currentPage"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 30, 50]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="pagination.total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { orderAPI, OrderStatus } from '@/api/order'
import { useOrderStore } from '@/store/modules/order'

const orderStore = useOrderStore()
const loading = ref(false)
const orders = ref<any[]>([])

const filterForm = reactive({
  status: '',
  orderNo: '',
  courseName: ''
})

const pagination = reactive({
  currentPage: 1,
  pageSize: 10,
  total: 0
})

onMounted(async () => {
  await fetchOrders()
})

const fetchOrders = async () => {
  try {
    loading.value = true
    const params = {
      page: pagination.currentPage,
      page_size: pagination.pageSize,
      status: filterForm.status as OrderStatus | '',
      order_no: filterForm.orderNo,
      course_name: filterForm.courseName
    }

    const response = await orderAPI.getOrderList(params)
    orders.value = response.data.list
    pagination.total = response.data.total
  } catch (error) {
    console.error('Failed to fetch orders:', error)
    ElMessage.error('加载订单列表失败')
  } finally {
    loading.value = false
  }
}

const resetFilter = () => {
  filterForm.status = ''
  filterForm.orderNo = ''
  filterForm.courseName = ''
  pagination.currentPage = 1
  fetchOrders()
}

const handleSizeChange = (size: number) => {
  pagination.pageSize = size
  fetchOrders()
}

const handleCurrentChange = (current: number) => {
  pagination.currentPage = current
  fetchOrders()
}

const getStatusText = (status: string) => {
  switch (status) {
    case OrderStatus.PENDING: return '待支付'
    case OrderStatus.PAID: return '已支付'
    case OrderStatus.CANCELLED: return '已取消'
    case OrderStatus.CONFIRMED: return '已确认'
    case OrderStatus.COMPLETED: return '已完成'
    case OrderStatus.REFUNDED: return '已退款'
    case OrderStatus.REFUND_FAILED: return '退款失败'
    default: return status
  }
}

const getStatusTagType = (status: string) => {
  switch (status) {
    case OrderStatus.PENDING: return 'warning'
    case OrderStatus.PAID: return 'success'
    case OrderStatus.CANCELLED: return 'default'
    case OrderStatus.CONFIRMED: return 'primary'
    case OrderStatus.COMPLETED: return 'success'
    case OrderStatus.REFUNDED: return 'info'
    case OrderStatus.REFUND_FAILED: return 'danger'
    default: return 'default'
  }
}

const viewOrder = (orderId: number) => {
  window.location.href = `/student/order/${orderId}`
}

const goToPayment = (orderId: number) => {
  window.location.href = `/student/order/${orderId}/payment`
}

const applyRefund = (orderId: number) => {
  window.location.href = `/student/order/${orderId}/refund`
}
</script>

<style scoped lang="scss">
.order-list-page {
  padding: 20px;
  .filter-card {
    margin-bottom: 20px;
  }
  .order-table-card {
    .course-info {
      display: flex;
      align-items: center;
      .course-cover {
        width: 40px;
        height: 40px;
        object-fit: cover;
        border-radius: 4px;
        margin-right: 10px;
      }
      .course-text {
        .course-title {
          font-size: 14px;
          font-weight: bold;
          margin-bottom: 5px;
          display: -webkit-box;
          -webkit-line-clamp: 1;
          -webkit-box-orient: vertical;
          overflow: hidden;
        }
        .course-price {
          font-size: 12px;
          color: #666;
        }
      }
    }
    .pagination-container {
      margin-top: 20px;
      text-align: center;
    }
  }
}
</style>
```

### 3. 订单详情页面

```vue
<!-- src/views/student/OrderDetail.vue -->
<template>
  <div class="order-detail-page">
    <el-card class="order-status-card">
      <div class="status-header">
        <div class="status-icon">
          <el-icon v-if="order?.status === 'pending'"><Clock /></el-icon>
          <el-icon v-else-if="order?.status === 'paid'"><Check /></el-icon>
          <el-icon v-else-if="order?.status === 'cancelled'"><Close /></el-icon>
          <el-icon v-else-if="order?.status === 'confirmed'"><Message /></el-icon>
          <el-icon v-else-if="order?.status === 'completed'"><Success /></el-icon>
          <el-icon v-else-if="order?.status === 'refunded'"><Refresh /></el-icon>
          <el-icon v-else><Help /></el-icon>
        </div>
        <div class="status-info">
          <h2 class="status-title">{{ getStatusText(order?.status) }}</h2>
          <p class="status-desc">{{ getStatusDesc(order?.status) }}</p>
        </div>
      </div>
      <div class="status-actions" v-if="order?.status === 'pending'"><el-button type="primary" @click="goToPayment">立即支付</el-button></div>
      <div class="status-actions" v-else-if="order?.status === 'paid' && order?.status !== 'cancelled' && order?.status !== 'completed'"><el-button type="danger" @click="applyRefund">申请退款</el-button></div>
    </el-card>

    <el-card class="order-info-card">
      <h3 class="card-title">订单信息</h3>
      <div class="info-item">
        <span class="info-label">订单编号:</span>
        <span class="info-value">{{ order?.order_no }}</span>
      </div>
      <div class="info-item">
        <span class="info-label">创建时间:</span>
        <span class="info-value">{{ order?.created_at }}</span>
      </div>
      <div class="info-item">
        <span class="info-label">支付方式:</span>
        <span class="info-value">{{ getPaymentMethodText(order?.payment_method) }}</span>
      </div>
      <div class="info-item" v-if="order?.payment_method !== 'offline'">
        <span class="info-label">交易编号:</span>
        <span class="info-value">{{ order?.transaction_id || '未支付' }}</span>
      </div>
      <div class="info-item" v-if="order?.status === 'paid'">
        <span class="info-label">支付时间:</span>
        <span class="info-value">{{ order?.paid_at || '未知' }}</span>
      </div>
    </el-card>

    <el-card class="course-info-card">
      <h3 class="card-title">课程信息</h3>
      <div v-for="item in order?.items" :key="item.id" class="course-item">
        <img :src="item.course_cover" alt="课程封面" class="course-cover" />
        <div class="course-info">
          <h4 class="course-title">{{ item.course_title }}</h4>
          <div class="course-price">
            <span class="price">{{ item.price }}元/课时</span>
            <span class="quantity">× {{ item.quantity }}课时</span>
            <span class="subtotal">= ¥{{ item.price * item.quantity }}</span>
          </div>
        </div>
      </div>
    </el-card>

    <el-card class="contact-info-card">
      <h3 class="card-title">联系方式</h3>
      <div class="info-item">
        <span class="info-label">联系人:</span>
        <span class="info-value">{{ order?.contact_name }}</span>
      </div>
      <div class="info-item">
        <span class="info-label">联系电话:</span>
        <span class="info-value">{{ order?.contact_phone }}</span>
      </div>
      <div class="info-item">
        <span class="info-label">上课地址:</span>
        <span class="info-value">{{ order?.address }}</span>
      </div>
      <div class="info-item">
        <span class="info-label">预约时间:</span>
        <span class="info-value">{{ order?.preferred_time }}</span>
      </div>
      <div class="info-item" v-if="order?.notes">
        <span class="info-label">备注信息:</span>
        <span class="info-value">{{ order?.notes }}</span>
      </div>
    </el-card>

    <el-card class="payment-info-card">
      <h3 class="card-title">支付信息</h3>
      <div class="info-item total">
        <span class="info-label">订单总价:</span>
        <span class="info-value total-price">¥{{ order?.total_amount }}</span>
      </div>
    </el-card>

    <el-card v-if="order?.status === 'refunded' || order?.status === 'refund_failed'" class="refund-info-card">
      <h3 class="card-title">退款信息</h3>
      <div class="info-item">
        <span class="info-label">退款金额:</span>
        <span class="info-value">{{ order?.refund_amount }}元</span>
      </div>
      <div class="info-item">
        <span class="info-label">退款原因:</span>
        <span class="info-value">{{ order?.refund_reason }}</span>
      </div>
      <div class="info-item">
        <span class="info-label">处理状态:</span>
        <span class="info-value">{{ order?.status === 'refunded' ? '已完成' : '已拒绝' }}</span>
      </div>
      <div class="info-item" v-if="order?.refund_time">
        <span class="info-label">处理时间:</span>
        <span class="info-value">{{ order?.refund_time }}</span>
      </div>
      <div class="info-item" v-if="order?.refund_note">
        <span class="info-label">商家备注:</span>
        <span class="info-value">{{ order?.refund_note }}</span>
      </div>
    </el-card>

    <el-card v-if="order?.status === 'confirmed' || order?.status === 'completed'" class="lesson-records-card">
      <h3 class="card-title">课时记录</h3>
      <el-table :data="lessonRecords" style="width: 100%">
        <el-table-column prop="lesson_title" label="课时名称" width="200" />
        <el-table-column prop="start_time" label="开始时间" width="180" />
        <el-table-column prop="end_time" label="结束时间" width="180" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag
              :type="getLessonStatusTagType(scope.row.status)"
              size="small"
            >
              {{ getLessonStatusText(scope.row.status) }}
            </el-tag>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElLoading } from 'element-plus'
import { useRoute } from 'vue-router'
import { orderAPI, OrderStatus } from '@/api/order'
import { Clock, Check, Close, Message, Success, Refresh, Help } from '@element-plus/icons-vue'

const route = useRoute()
const orderId = Number(route.params.id)
const order = ref<any>(null)
const lessonRecords = ref<any[]>([])
const loading = ref(false)

onMounted(async () => {
  const loading = ElLoading.service({
    lock: true,
    text: '加载中...',
    background: 'rgba(0, 0, 0, 0.7)'
  })

  try {
    // 获取订单详情
    const orderDetail = await orderAPI.getOrderDetail(orderId)
    order.value = orderDetail.data

    // 如果订单已确认或已完成，获取课时记录
    if (order.value && (order.value.status === 'confirmed' || order.value.status === 'completed')) {
      const records = await orderAPI.getLessonRecords(orderId)
      lessonRecords.value = records.data
    }
  } catch (error) {
    console.error('Failed to load order detail:', error)
    ElMessage.error('加载订单详情失败')
  } finally {
    loading.close()
  }
})

const getStatusText = (status?: string) => {
  if (!status) return ''
  switch (status) {
    case OrderStatus.PENDING: return '待支付'
    case OrderStatus.PAID: return '已支付'
    case OrderStatus.CANCELLED: return '已取消'
    case OrderStatus.CONFIRMED: return '已确认'
    case OrderStatus.COMPLETED: return '已完成'
    case OrderStatus.REFUNDED: return '已退款'
    case OrderStatus.REFUND_FAILED: return '退款失败'
    default: return status
  }
}

const getStatusDesc = (status?: string) => {
  if (!status) return ''
  switch (status) {
    case OrderStatus.PENDING: return '您的订单已创建，请尽快完成支付'
    case OrderStatus.PAID: return '支付成功，等待教师确认'
    case OrderStatus.CANCELLED: return '订单已取消'
    case OrderStatus.CONFIRMED: return '教师已确认，等待上课'
    case OrderStatus.COMPLETED: return '订单已完成，感谢您的使用'
    case OrderStatus.REFUNDED: return '退款已完成，资金将按原路径退回'
    case OrderStatus.REFUND_FAILED: return '退款申请未通过，请联系客服'
    default: return ''
  }
}

const getPaymentMethodText = (method?: string) => {
  if (!method) return ''
  switch (method) {
    case 'alipay': return '支付宝'
    case 'wechat': return '微信支付'
    case 'offline': return '线下支付'
    default: return method
  }
}

const getLessonStatusText = (status?: string) => {
  if (!status) return ''
  switch (status) {
    case 'scheduled': return '已排课'
    case 'ongoing': return '进行中'
    case 'completed': return '已完成'
    case 'cancelled': return '已取消'
    default: return status
  }
}

const getLessonStatusTagType = (status?: string) => {
  if (!status) return 'default'
  switch (status) {
    case 'scheduled': return 'primary'
    case 'ongoing': return 'warning'
    case 'completed': return 'success'
    case 'cancelled': return 'default'
    default: return 'default'
  }
}

const goToPayment = () => {
  window.location.href = `/student/order/${orderId}/payment`
}

const applyRefund = () => {
  window.location.href = `/student/order/${orderId}/refund`
}
</script>

<style scoped lang="scss">
.order-detail-page {
  padding: 20px;
  .order-status-card {
    margin-bottom: 20px;
    .status-header {
      display: flex;
      align-items: center;
      padding: 20px;
      .status-icon {
        font-size: 48px;
        margin-right: 20px;
        color: #1890ff;
      }
      .status-info {
        .status-title {
          font-size: 20px;
          font-weight: bold;
          margin-bottom: 5px;
        }
        .status-desc {
          color: #666;
        }
      }
    }
    .status-actions {
      padding: 0 20px 20px;
      text-align: right;
    }
  }
  .order-info-card,
  .course-info-card,
  .contact-info-card,
  .payment-info-card,
  .refund-info-card,
  .lesson-records-card {
    margin-bottom: 20px;
    .card-title {
      font-size: 16px;
      font-weight: bold;
      margin-bottom: 15px;
      padding-bottom: 10px;
      border-bottom: 1px solid #eee;
    }
    .info-item {
      display: flex;
      margin-bottom: 15px;
      .info-label {
        width: 100px;
        color: #666;
      }
      .info-value {
        flex: 1;
      }
      &.total {
        margin-top: 20px;
        padding-top: 15px;
        border-top: 1px dashed #eee;
        .total-price {
          color: #ff4d4f;
          font-size: 18px;
          font-weight: bold;
        }
      }
    }
    .course-item {
      display: flex;
      padding: 10px 0;
      border-bottom: 1px dashed #eee;
      &:last-child {
        border-bottom: none;
      }
      .course-cover {
        width: 80px;
        height: 80px;
        object-fit: cover;
        border-radius: 4px;
        margin-right: 15px;
      }
      .course-info {
        flex: 1;
        .course-title {
          font-size: 16px;
          font-weight: bold;
          margin-bottom: 10px;
        }
        .course-price {
          display: flex;
          align-items: center;
          .price {
            color: #ff4d4f;
            font-weight: bold;
          }
          .quantity {
            margin: 0 10px;
            color: #666;
          }
          .subtotal {
            font-weight: bold;
          }
        }
      }
    }
  }
}
</style>
```

### 4. 支付流程实现

```typescript
// src/utils/payment.ts
import { orderAPI } from '@/api/order'
import { ElMessage } from 'element-plus'

// 支付宝支付
export const alipay = async (orderId: number) => {
  try {
    const response = await orderAPI.createPayment({ order_id: orderId, payment_method: 'alipay' })
    if (response.data && response.data.pay_url) {
      // 打开支付宝支付页面
      window.open(response.data.pay_url, '_blank')
      return true
    }
    ElMessage.error('获取支付链接失败')
    return false
  } catch (error) {
    console.error('Alipay payment failed:', error)
    ElMessage.error('支付失败，请重试')
    return false
  }
}

// 微信支付
export const wechatPay = async (orderId: number) => {
  try {
    const response = await orderAPI.createPayment({ order_id: orderId, payment_method: 'wechat' })
    if (response.data && response.data.qr_code) {
      // 返回二维码数据，由调用者显示
      return response.data.qr_code
    }
    ElMessage.error('获取支付二维码失败')
    return null
  } catch (error) {
    console.error('Wechat payment failed:', error)
    ElMessage.error('支付失败，请重试')
    return null
  }
}

// 轮询支付结果
export const pollPaymentResult = async (orderId: number, callback: (success: boolean) => void) => {
  let attempts = 0
  const maxAttempts = 30 // 最多轮询30次
  const interval = 3000 // 每3秒轮询一次

  const checkPayment = async () => {
    attempts++
    try {
      const response = await orderAPI.getOrderDetail(orderId)
      const order = response.data
      if (order.status === 'paid') {
        callback(true)
        return
      } else if (order.status === 'cancelled') {
        callback(false)
        return
      }

      if (attempts < maxAttempts) {
        setTimeout(checkPayment, interval)
      } else {
        callback(false)
      }
    } catch (error) {
      console.error('Check payment result failed:', error)
      if (attempts < maxAttempts) {
        setTimeout(checkPayment, interval)
      } else {
        callback(false)
      }
    }
  }

  // 开始轮询
  setTimeout(checkPayment, interval)
}
```

## API集成

### 订单相关API
```typescript
// src/api/order.ts
import request from '@/utils/request'

// 订单状态枚举
export enum OrderStatus {
  PENDING = 'pending',
  PAID = 'paid',
  CANCELLED = 'cancelled',
  CONFIRMED = 'confirmed',
  COMPLETED = 'completed',
  REFUNDED = 'refunded',
  REFUND_FAILED = 'refund_failed'
}

// 订单项目接口
export interface OrderItem {
  id: number
  order_id: number
  course_id: number
  course_title: string
  course_cover: string
  price: number
  quantity: number
  created_at: string
  updated_at: string
}

// 订单信息接口
export interface Order {
  id: number
  order_no: string
  user_id: number
  total_amount: number
  status: OrderStatus
  payment_method: string
  transaction_id: string
  created_at: string
  updated_at: string
  items: OrderItem[]
}

// 创建订单参数接口
export interface CreateOrderParams {
  course_id: number
  payment_method: string
  quantity?: number
  contact_name?: string
  contact_phone?: string
  address?: string
  preferred_time?: string
  notes?: string
}

// 退款申请参数接口
export interface ApplyRefundParams {
  order_id: number
  refund_amount: number
  reason: string
}

// 课时记录接口
export interface LessonRecord {
  id: number
  order_id: number
  lesson_id: number
  lesson_title: string
  start_time: string
  end_time: string
  status: string
  created_at: string
  updated_at: string
}

// 创建课时记录参数接口
export interface CreateLessonRecordParams {
  order_id: number
  lesson_id: number
  start_time: string
  end_time: string
}

// 更新课时状态参数接口
export interface UpdateLessonStatusParams {
  order_id: number
  lesson_id: number
  status: string
}

export const orderAPI = {
  // 创建订单
  createOrder: (data: CreateOrderParams) => {
    return request<{ data: Order }>({
      url: '/api/v1/orders',
      method: 'post',
      data
    })
  },

  // 获取订单列表
  getOrderList: (params: { page: number, page_size: number, status?: OrderStatus, order_no?: string, course_name?: string }) => {
    return request<{ data: { list: Order[], total: number } }>({
      url: '/api/v1/orders',
      method: 'get',
      params
    })
  },

  // 获取订单详情
  getOrderDetail: (id: number) => {
    return request<{ data: Order }>({
      url: `/api/v1/orders/${id}`,
      method: 'get'
    })
  },

  // 取消订单
  cancelOrder: (id: number) => {
    return request({
      url: `/api/v1/orders/${id}/cancel`,
      method: 'put'
    })
  },

  // 确认订单
  confirmOrder: (id: number) => {
    return request({
      url: `/api/v1/orders/${id}/confirm`,
      method: 'put'
    })
  },

  // 完成订单
  completeOrder: (id: number) => {
    return request({
      url: `/api/v1/orders/${id}/complete`,
      method: 'put'
    })
  },

  // 申请退款
  applyRefund: (data: ApplyRefundParams) => {
    return request({
      url: `/api/v1/orders/${data.order_id}/refund`,
      method: 'post',
      data
    })
  },

  // 获取退款列表
  getRefundList: (params: { page: number, page_size: number }) => {
    return request<{ data: { list: any[], total: number } }>({
      url: '/api/v1/orders/refunds',
      method: 'get',
      params
    })
  },

  // 处理退款
  handleRefund: (id: number, data: { status: string, reason?: string }) => {
    return request({
      url: `/api/v1/orders/refunds/${id}`,
      method: 'put',
      data
    })
  },

  // 获取课时记录
  getLessonRecords: (orderId: number) => {
    return request<{ data: LessonRecord[] }>({
      url: `/api/v1/orders/${orderId}/lessons`,
      method: 'get'
    })
  },

  // 创建课时记录
  createLessonRecord: (data: CreateLessonRecordParams) => {
    return request<{ data: LessonRecord }>({
      url: `/api/v1/orders/${data.order_id}/lessons`,
      method: 'post',
      data
    })
  },

  // 更新课时状态
  updateLessonStatus: (data: UpdateLessonStatusParams) => {
    return request(
      {
        url: `/api/v1/orders/${data.order_id}/lessons/${data.lesson_id}`,
        method: 'put',
        data: {
          status: data.status
        }
      }
    )
  }
}
```

## 状态管理

### 订单状态管理
```typescript
// src/store/modules/order.ts
import { defineStore } from 'pinia'
import { orderAPI, type Order, type OrderStatus } from '@/api/order'

export interface OrderState {
  orderList: Order[]
  currentOrder: Order | null
  total: number
  loading: boolean
}

export const useOrderStore = defineStore('order', {
  state: (): OrderState => ({
    orderList: [],
    currentOrder: null,
    total: 0,
    loading: false
  }),
  
  actions: {
    // 获取订单列表
    async fetchOrders(params?: any) {
      try {
        this.loading = true
        const response = await orderAPI.getOrderList(params)
        this.orderList = response.data.list
        this.total = response.data.total
        return response
      } catch (error) {
        console.error('Failed to fetch orders:', error)
        throw error
      } finally {
        this.loading = false
      }
    },
    
    // 获取订单详情
    async fetchOrderDetail(orderId: number) {
      try {
        this.loading = true
        const response = await orderAPI.getOrderDetail(orderId)
        this.currentOrder = response.data
        return response
      } catch (error) {
        console.error('Failed to fetch order detail:', error)
        throw error
      } finally {
        this.loading = false
      }
    },
    
    // 设置当前订单
    setCurrentOrder(order: Order) {
      this.currentOrder = order
    },
    
    // 清除当前订单
    clearCurrentOrder() {
      this.currentOrder = null
    },
    
    // 取消订单
    async cancelOrder(orderId: number) {
      try {
        const response = await orderAPI.cancelOrder(orderId)
        // 更新本地订单状态
        if (this.currentOrder && this.currentOrder.id === orderId) {
          this.currentOrder.status = OrderStatus.CANCELLED
        }
        // 更新订单列表中的状态
        const index = this.orderList.findIndex(item => item.id === orderId)
        if (index !== -1) {
          this.orderList[index].status = OrderStatus.CANCELLED
        }
        return response
      } catch (error) {
        console.error('Failed to cancel order:', error)
        throw error
      }
    }
  }
})
```

## 实现难点及解决方案

### 1. 支付集成
- **问题**: 对接多种支付方式（支付宝、微信支付）并处理异步支付结果
- **解决方案**: 
  1. 封装支付工具函数，统一处理不同支付方式
  2. 实现支付结果轮询机制，及时更新订单状态
  3. 处理支付失败和用户取消的情况
  4. 微信支付使用二维码展示，支付宝跳转至官方页面

### 2. 订单状态管理
- **问题**: 订单状态复杂，涉及多角色操作和状态流转
- **解决方案**: 
  1. 使用枚举定义所有订单状态
  2. 实现状态转换逻辑和权限控制
  3. 状态变更时提供清晰的用户反馈
  4. 使用Pinia管理订单状态，实现跨组件状态共享

### 3. 并发订单处理
- **问题**: 防止重复创建订单和支付
- **解决方案**: 
  1. 提交订单时添加防重复提交机制
  2. 使用幂等性设计，确保重复请求不会创建多个订单
  3. 支付前检查订单状态，避免重复支付
  4. 实现订单超时自动取消功能

## 后续优化方向
1. 优化支付流程，减少用户跳转
2. 增加订单消息通知系统，及时提醒订单状态变更
3. 实现订单数据分析和统计功能
4. 添加订单评价系统，收集用户反馈
5. 优化退款流程，提高自动化处理率