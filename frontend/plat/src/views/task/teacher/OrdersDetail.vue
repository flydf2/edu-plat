<template>
  <div class="orders-detail-container">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-left">
        <el-button @click="goBack">
          <el-icon><ArrowLeft /></el-icon> 返回
        </el-button>
        <h1>任务详情</h1>
      </div>
      <div class="header-actions">
        <el-button v-if="orderData.status === 'active' && !orderData.applied" type="primary" @click="applyForTask">
          申请接单
        </el-button>
        <el-button v-if="orderData.status === 'pending_confirm'" type="primary" @click="confirmOrder">
          确认接单
        </el-button>
        <el-button v-if="orderData.status === 'in_progress'" type="primary" @click="signIn">
          <el-icon><CircleCheck /></el-icon> 签到
        </el-button>
        <el-button v-if="orderData.status === 'in_progress'" type="primary" @click="completeTask">
          完成任务
        </el-button>
        <el-button v-if="orderData.status === 'completed'" type="primary" @click="leaveReview">
          评价
        </el-button>
      </div>
    </div>

    <!-- 任务基本信息卡片 -->
    <div class="info-card-section">
      <el-card class="basic-info-card">
        <div class="basic-info">
          <div class="task-title">
            <h2>{{ orderData.title }}</h2>
            <el-tag :type="getStatusTagType(orderData.status)">{{ formatStatus(orderData.status) }}</el-tag>
          </div>
          <div class="task-meta">
            <div class="meta-item">
              <span class="meta-label">科目：</span>
              <span class="meta-value">{{ orderData.subject }}</span>
            </div>
            <div class="meta-item">
              <span class="meta-label">年级：</span>
              <span class="meta-value">{{ orderData.grade }}</span>
            </div>
            <div class="meta-item">
              <span class="meta-label">课时：</span>
              <span class="meta-value">{{ orderData.hours }} 小时</span>
            </div>
            <div class="meta-item">
              <span class="meta-label">预算：</span>
              <span class="meta-value price">{{ orderData.price?.amount || 0 }}{{ formatPriceUnit(orderData.price?.unit) }}</span>
            </div>
            <div class="meta-item">
              <span class="meta-label">发布时间：</span>
              <span class="meta-value">{{ orderData.created_at }}</span>
            </div>
          </div>
        </div>
      </el-card>

      <!-- 教学地点信息 -->
      <el-card class="location-card">
        <div class="card-header">
          <h3>教学地点</h3>
        </div>
        <div class="location-info">
          <div class="location-icon">
            <el-icon><MapLocation /></el-icon>
          </div>
          <div class="location-details">
            <div class="address">{{ orderData.location?.address }}</div>
            <div class="distance">距离：{{ orderData.location?.distance || 0 }} 公里</div>
          </div>
        </div>
      </el-card>

      <!-- 任务描述 -->
      <el-card class="description-card">
        <div class="card-header">
          <h3>任务描述</h3>
        </div>
        <div class="description-content">
          <div v-html="orderData.description"></div>
        </div>
      </el-card>

      <!-- 时间安排 -->
      <el-card class="schedule-card">
        <div class="card-header">
          <h3>时间安排</h3>
        </div>
        <div class="schedule-info">
          <div v-if="orderData.schedule">
            <div class="schedule-item">
              <span class="schedule-label">开始时间：</span>
              <span class="schedule-value">{{ orderData.schedule.start_time }}</span>
            </div>
            <div class="schedule-item">
              <span class="schedule-label">结束时间：</span>
              <span class="schedule-value">{{ orderData.schedule.end_time }}</span>
            </div>
            <div class="schedule-item">
              <span class="schedule-label">频次：</span>
              <span class="schedule-value">{{ formatFrequency(orderData.schedule.frequency) }}</span>
            </div>
          </div>
          <div v-else>
            <p class="no-data">暂无时间安排信息</p>
          </div>
        </div>
      </el-card>

      <!-- 收费标准 -->
      <el-card class="payment-card">
        <div class="card-header">
          <h3>收费标准</h3>
        </div>
        <div class="payment-info">
          <div class="payment-item">
            <span class="payment-label">总费用：</span>
            <span class="payment-value price">{{ orderData.price?.amount || 0 }}{{ formatPriceUnit(orderData.price?.unit) }}</span>
          </div>
          <div class="payment-item">
            <span class="payment-label">支付方式：</span>
            <span class="payment-value">{{ formatPaymentMethod(orderData.payment?.method) }}</span>
          </div>
          <div class="payment-item">
            <span class="payment-label">支付状态：</span>
            <span class="payment-value">{{ formatPaymentStatus(orderData.payment?.status) }}</span>
          </div>
        </div>
      </el-card>

      <!-- 教学承诺 -->
      <el-card class="commitment-card">
        <div class="card-header">
          <h3>教学承诺</h3>
        </div>
        <div class="commitment-info">
          <ul class="commitment-list">
            <li v-for="(item, index) in orderData.commitments" :key="index">{{ item }}</li>
          </ul>
          <div v-if="orderData.commitments.length === 0">
            <p class="no-data">暂无教学承诺信息</p>
          </div>
        </div>
      </el-card>

      <!-- 学员信息 -->
      <el-card class="student-info-card">
        <div class="card-header">
          <h3>学员信息</h3>
        </div>
        <div class="student-info">
          <div class="student-avatar">
            <img :src="orderData.student?.avatar || 'default-avatar.png'" alt="学员头像">
          </div>
          <div class="student-details">
            <div class="student-name">{{ orderData.student?.name }}</div>
            <div class="student-contact">联系方式：{{ orderData.student?.phone }}</div>
          </div>
        </div>
      </el-card>
    </div>

    <!-- 历史记录 -->
    <el-card class="history-card">
      <div class="card-header">
        <h3>任务历史记录</h3>
      </div>
      <div class="history-list">
        <div v-for="(record, index) in orderData.history" :key="index" class="history-item">
          <div class="history-time">{{ record.time }}</div>
          <div class="history-action">{{ record.action }}</div>
          <div class="history-desc">{{ record.description }}</div>
        </div>
        <div v-if="orderData.history.length === 0">
          <p class="no-data">暂无历史记录</p>
        </div>
      </div>
    </el-card>

    <!-- 聊天按钮 -->
    <div class="chat-button-container">
      <el-button type="primary" size="large" @click="openChatDialog">
        <el-icon><Message /></el-icon> 与学员沟通
      </el-button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { ArrowLeft, CircleCheck, MapLocation, Message } from '@element-plus/icons-vue';
import * as orderApi from '@/api/order';

const router = useRouter();
const route = useRoute();
const orderId = route.params.id;

// 状态
const loading = ref(false);
const error = ref('');
const orderData = ref({
  id: '',
  title: '',
  subject: '',
  grade: '',
  hours: 0,
  price: {
    amount: 0,
    unit: 'per_hour'
  },
  status: '',
  created_at: '',
  location: {
    address: '',
    distance: 0
  },
  description: '',
  schedule: null,
  payment: null,
  commitments: [],
  student: null,
  history: [],
  applied: false
});

// 获取订单详情
const fetchOrderDetail = async () => {
  loading.value = true;
  try {
    const response = await orderApi.getOrderDetail(orderId);
    orderData.value = response.data;
  } catch (err) {
    error.value = '获取任务详情失败，请重试';
    console.error('Failed to fetch order detail:', err);
  } finally {
    loading.value = false;
  }
};

// 返回上一页
const goBack = () => {
  router.back();
};

// 申请接单
const applyForTask = async () => {
  try {
    await orderApi.applyForOrder(orderId);
    ElMessage.success('申请成功');
    fetchOrderDetail();
  } catch (err) {
    ElMessage.error('申请失败，请重试');
    console.error('Failed to apply for order:', err);
  }
};

// 确认接单
const confirmOrder = async () => {
  try {
    await orderApi.confirmOrder(orderId);
    ElMessage.success('已确认接单');
    fetchOrderDetail();
  } catch (err) {
    ElMessage.error('确认失败，请重试');
    console.error('Failed to confirm order:', err);
  }
};

// 签到
const signIn = async () => {
  try {
    await orderApi.signInForOrder(orderId);
    ElMessage.success('签到成功');
    fetchOrderDetail();
  } catch (err) {
    ElMessage.error('签到失败，请重试');
    console.error('Failed to sign in for order:', err);
  }
};

// 完成任务
const completeTask = async () => {
  try {
    await orderApi.completeOrder(orderId);
    ElMessage.success('任务已完成');
    fetchOrderDetail();
  } catch (err) {
    ElMessage.error('操作失败，请重试');
    console.error('Failed to complete order:', err);
  }
};

// 评价
const leaveReview = () => {
  // 这里应该实现评价功能
  console.log('Leave review for order:', orderId);
  ElMessage.info('评价功能待实现');
};

// 打开聊天对话框
const openChatDialog = () => {
  // 这里应该实现打开聊天对话框的功能
  console.log('Open chat with student:', orderData.value.student?.id);
  ElMessage.info('聊天功能待实现');
};

// 获取状态标签类型
const getStatusTagType = (status) => {
  const statusMap = {
    active: 'success',
    pending_confirm: 'warning',
    in_progress: 'primary',
    completed: 'info',
    cancelled: 'danger'
  };
  return statusMap[status] || 'default';
};

// 格式化状态文本
const formatStatus = (status) => {
  const statusMap = {
    active: '招募中',
    pending_confirm: '待确认',
    in_progress: '进行中',
    completed: '已完成',
    cancelled: '已取消'
  };
  return statusMap[status] || status;
};

// 格式化价格单位
const formatPriceUnit = (unit) => {
  const unitMap = {
    per_hour: '元/小时',
    per_session: '元/次',
    per_course: '元/课程'
  };
  return unitMap[unit] || '元';
};

// 格式化频次
const formatFrequency = (frequency) => {
  const frequencyMap = {
    once: '一次性',
    weekly: '每周',
    biweekly: '每两周',
    monthly: '每月'
  };
  return frequencyMap[frequency] || frequency;
};

// 格式化支付方式
const formatPaymentMethod = (method) => {
  const methodMap = {
    wechat: '微信支付',
    alipay: '支付宝',
    cash: '现金支付'
  };
  return methodMap[method] || method;
};

// 格式化支付状态
const formatPaymentStatus = (status) => {
  const statusMap = {
    pending: '待支付',
    paid: '已支付',
    refunded: '已退款'
  };
  return statusMap[status] || status;
};

// 初始加载
onMounted(() => {
  fetchOrderDetail();
});
</script>

<style scoped>
.orders-detail-container {
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 15px;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.info-card-section {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
  margin-bottom: 20px;
}

.basic-info-card {
  grid-column: 1 / -1;
}

.basic-info {
  padding: 10px 0;
}

.task-title {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 20px;
}

.task-title h2 {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
}

.task-meta {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 15px;
}

.meta-item {
  display: flex;
  gap: 10px;
}

.meta-label {
  color: #606266;
  min-width: 60px;
}

.meta-value {
  color: #303133;
}

.price {
  color: #f56c6c;
  font-weight: 600;
}

.location-card, .description-card, .schedule-card, .payment-card, .commitment-card, .student-info-card {
  height: 100%;
}

.card-header {
  margin-bottom: 15px;
}

.card-header h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.location-info {
  display: flex;
  gap: 15px;
  align-items: flex-start;
}

.location-icon {
  color: #f56c6c;
  font-size: 20px;
  margin-top: 3px;
}

.location-details {
  flex: 1;
}

.address {
  margin-bottom: 5px;
  color: #303133;
}

.distance {
  color: #606266;
  font-size: 14px;
}

.description-content {
  white-space: pre-wrap;
  word-wrap: break-word;
  line-height: 1.6;
}

.schedule-info, .payment-info {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.schedule-item, .payment-item {
  display: flex;
  gap: 10px;
}

.schedule-label, .payment-label {
  color: #606266;
  min-width: 80px;
}

.schedule-value, .payment-value {
  color: #303133;
}

.commitment-list {
  margin: 0;
  padding-left: 20px;
}

.commitment-list li {
  margin-bottom: 5px;
  color: #303133;
}

.student-info {
  display: flex;
  gap: 15px;
  align-items: center;
}

.student-avatar img {
  width: 60px;
  height: 60px;
  border-radius: 50%;
  object-fit: cover;
}

.student-details {
  flex: 1;
}

.student-name {
  font-weight: 600;
  margin-bottom: 5px;
  color: #303133;
}

.student-contact {
  color: #606266;
  font-size: 14px;
}

.history-card {
  margin-bottom: 30px;
}

.history-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.history-item {
  padding: 10px;
  background-color: #fafafa;
  border-radius: 4px;
}

.history-time {
  font-size: 12px;
  color: #909399;
  margin-bottom: 5px;
}

.history-action {
  font-weight: 600;
  color: #303133;
  margin-bottom: 5px;
}

.history-desc {
  color: #606266;
  font-size: 14px;
}

.chat-button-container {
  text-align: center;
  margin-bottom: 20px;
}

.no-data {
  color: #909399;
  text-align: center;
  padding: 20px;
  margin: 0;
}
</style>