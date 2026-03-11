<template>
  <div class="order-list-container">
    <h1>支付订单管理</h1>
    
    <!-- 搜索和筛选 -->
    <el-card class="search-card">
      <el-row :gutter="20">
        <el-col :span="12">
          <el-input v-model="searchQuery" placeholder="搜索订单" prefix-icon="el-icon-search">
            <template #append>
              <el-button type="primary" @click="handleSearch">搜索</el-button>
            </template>
          </el-input>
        </el-col>
        <el-col :span="8">
          <el-select v-model="statusFilter" placeholder="筛选状态">
            <el-option label="全部" value="" />
            <el-option label="待处理" value="pending" />
            <el-option label="已接受" value="accepted" />
            <el-option label="已完成" value="completed" />
            <el-option label="已拒绝" value="rejected" />
          </el-select>
        </el-col>
      </el-row>
    </el-card>
    
    <!-- 订单列表 -->
    <el-card class="orders-card">
      <!-- 卡片布局 -->
      <div class="card-list">
        <el-card v-for="order in orders" :key="order.id" class="order-card">
          <div class="order-card-content">
            <div class="order-header">
              <h4>{{ order.taskTitle }}</h4>
              <el-tag :type="getStatusType(order.status)">
                {{ order.status }}
              </el-tag>
            </div>
            <div class="order-body">
              <div class="order-info">
                <span class="info-label">订单号:</span>
                <span class="info-value">{{ order.id }}</span>
              </div>
              <div class="order-info">
                <span class="info-label">学生姓名:</span>
                <span class="info-value">{{ order.studentName }}</span>
              </div>
              <div class="order-info">
                <span class="info-label">金额:</span>
                <span class="info-value amount">¥{{ order.amount }}</span>
              </div>
              <div class="order-info">
                <span class="info-label">创建时间:</span>
                <span class="info-value">{{ order.createTime }}</span>
              </div>
              <div class="order-actions">
                <el-button type="primary" size="small" @click="navigateTo(`/teacher/orders/${order.id}`)">
                  查看
                </el-button>
                <el-button 
                  v-if="order.status === 'pending'" 
                  type="success" 
                  size="small" 
                  @click="handleAccept(order.id)"
                >
                  接受
                </el-button>
                <el-button 
                  v-if="order.status === 'pending'" 
                  type="danger" 
                  size="small" 
                  @click="handleReject(order.id)"
                >
                  拒绝
                </el-button>
              </div>
            </div>
          </div>
        </el-card>
      </div>
      
      <!-- 分页 -->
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
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { orderApi } from '../../api/order'
import type { Order } from '../../api/order'

const router = useRouter()
const searchQuery = ref('')
const statusFilter = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const loading = ref(false)

// 订单数据
const orders = reactive<Array<{
  id: string
  studentName: string
  taskTitle: string
  amount: number
  createTime: string
  status: string
}>>([])

// 获取状态对应的标签类型
const getStatusType = (status: string) => {
  switch (status) {
    case 'pending': return 'info'
    case 'accepted': return 'success'
    case 'completed': return 'warning'
    case 'rejected': return 'danger'
    default: return 'info'
  }
}

// 加载订单列表
const loadOrders = async () => {
  loading.value = true
  try {
    console.log('开始加载订单列表', {
      page: currentPage.value,
      limit: pageSize.value,
      status: statusFilter.value
    })
    const response = await orderApi.getOrders({
      page: currentPage.value,
      limit: pageSize.value,
      status: statusFilter.value as any
    })
    console.log('订单列表响应:', response)
    orders.length = 0
    if (response.list && Array.isArray(response.list)) {
      response.list.forEach((order: any) => {
        orders.push({
          id: order.id.toString(),
          studentName: '学生', // 实际项目中应该从API返回
          taskTitle: `课程 ${order.course_id}`, // 实际项目中应该根据course_id获取课程名称
          amount: order.total_amount,
          createTime: order.created_at,
          status: order.status
        })
      })
      total.value = response.total || 0
    } else {
      console.error('订单列表数据格式错误:', response)
      ElMessage.error('获取订单列表失败：数据格式错误')
    }
  } catch (error: any) {
    console.error('获取订单列表失败:', error)
    ElMessage.error(error.message || '获取订单列表失败')
  } finally {
    loading.value = false
  }
}

// 搜索订单
const handleSearch = () => {
  // 实际项目中这里会调用 API 搜索订单
  console.log('Searching for:', searchQuery.value)
  loadOrders()
}

// 接受订单
const handleAccept = async (id: string) => {
  try {
    await orderApi.confirmOrder(id)
    ElMessage.success('订单接受成功')
    loadOrders()
  } catch (error: any) {
    ElMessage.error(error.message || '接受订单失败')
  }
}

// 拒绝订单
const handleReject = async (id: string) => {
  try {
    await orderApi.cancelOrder(id)
    ElMessage.success('订单拒绝成功')
    loadOrders()
  } catch (error: any) {
    ElMessage.error(error.message || '拒绝订单失败')
  }
}

// 分页处理
const handleSizeChange = (size: number) => {
  pageSize.value = size
  currentPage.value = 1
  loadOrders()
}

const handleCurrentChange = (current: number) => {
  currentPage.value = current
  loadOrders()
}

// 导航到指定页面
const navigateTo = (path: string) => {
  router.push(path)
}

// 初始加载
onMounted(() => {
  loadOrders()
})
</script>

<style scoped>
.order-list-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.order-list-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.search-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.orders-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

/* 卡片布局样式 */
.card-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 15px;
  margin-bottom: 20px;
}

.order-card {
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.order-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.order-card-content {
  padding: 15px;
}

.order-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 15px;
}

.order-header h4 {
  margin: 0;
  color: #303133;
  font-size: 16px;
  flex: 1;
  margin-right: 10px;
}

.order-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.order-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.info-label {
  font-size: 14px;
  color: #606266;
  min-width: 80px;
}

.info-value {
  font-size: 14px;
  color: #303133;
  word-break: break-word;
}

.info-value.amount {
  color: #f56c6c;
  font-weight: 500;
}

.order-actions {
  display: flex;
  gap: 8px;
  margin-top: 15px;
  padding-top: 10px;
  border-top: 1px solid #f0f0f0;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .order-list-container {
    padding: 10px;
  }
  
  .order-list-container h1 {
    font-size: 20px;
    margin-bottom: 20px;
  }
  
  .search-card {
    margin-bottom: 15px;
  }
  
  .card-list {
    grid-template-columns: 1fr;
    gap: 10px;
  }
  
  .order-card-content {
    padding: 12px;
  }
  
  .order-header h4 {
    font-size: 14px;
  }
  
  .info-label {
    font-size: 13px;
    min-width: 70px;
  }
  
  .info-value {
    font-size: 13px;
  }
  
  .order-actions {
    flex-wrap: wrap;
  }
  
  .order-actions .el-button {
    flex: 1;
    min-width: 80px;
  }
}

@media (min-width: 769px) and (max-width: 1024px) {
  .card-list {
    grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
  }
}
</style>