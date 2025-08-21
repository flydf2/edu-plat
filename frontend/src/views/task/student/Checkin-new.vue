<template>
  <div class="student-checkin-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>课程签到</h1>
        </div>
        <p>确认您已参加本节课并完成签到</p>
      </div>

      <div v-if="loading" class="loading-container">
        <el-loading :fullscreen="false" />
        <p>加载中...</p>
      </div>

      <div v-else-if="error" class="error-container">
        <el-alert
          title="错误"
          :message="error"
          type="error"
          show-icon
          closable
          @close="error = ''"
        />
        <el-button type="primary" @click="fetchTransactionDetail">重新加载</el-button>
      </div>

      <div v-else-if="transaction" class="checkin-container">
        <el-card class="transaction-card">
          <template #header>
            <div class="card-header">
              <span>课程信息</span>
            </div>
          </template>

          <div class="transaction-info">
            <div class="info-row">
              <span class="label">课程名称：</span>
              <span class="value">{{ transaction?.task?.title }}</span>
            </div>
            <div class="info-row">
              <span class="label">教师姓名：</span>
              <span class="value">{{ transaction?.teacher?.name }}</span>
            </div>
            <div class="info-row">
              <span class="label">上课时间：</span>
              <span class="value">{{ formatDateTime(transaction?.schedule?.start_time) }} - {{ formatDateTime(transaction?.schedule?.end_time) }}</span>
            </div>
            <div class="info-row">
              <span class="label">上课地点：</span>
              <span class="value">{{ transaction?.schedule?.location?.address || '线上教学' }}</span>
            </div>
            <div class="info-row">
              <span class="label">课时长度：</span>
              <span class="value">{{ transaction?.schedule?.hours || 2 }} 小时</span>
            </div>
          </div>
        </el-card>

        <div class="checkin-method-container">
          <el-card class="checkin-card">
            <template #header>
              <div class="card-header">
                <span>签到方式</span>
              </div>
            </template>

            <div class="checkin-options">
              <div class="option-item" :class="{ 'selected': checkinMethod === 'qr_code' }" @click="selectCheckinMethod('qr_code')">
                <div class="option-icon"><el-icon><Scan /></el-icon></div>
                <div class="option-text">扫码签到</div>
              </div>
              <div class="option-item" :class="{ 'selected': checkinMethod === 'location' }" @click="selectCheckinMethod('location')">
                <div class="option-icon"><el-icon><Location /></el-icon></div>
                <div class="option-text">位置签到</div>
              </div>
              <div class="option-item" :class="{ 'selected': checkinMethod === 'code' }" @click="selectCheckinMethod('code')">
                <div class="option-icon"><el-icon><Key /></el-icon></div>
                <div class="option-text">验证码签到</div>
              </div>
            </div>
          </el-card>
        </div>

        <!-- 扫码签到 -->
        <div v-if="checkinMethod === 'qr_code'" class="qr-code-container">
          <el-card class="qr-card">
            <div class="qr-content">
              <p class="instruction">请使用教师端扫码设备扫描下方二维码</p>
              <div class="qr-code" v-if="qrCodeUrl">
                <img :src="qrCodeUrl" alt="签到二维码" class="qr-image" />
              </div>
              <div v-else class="qr-loading">
                <el-loading :fullscreen="false" />
                <p>生成二维码中...</p>
              </div>
              <p class="expiry-text">二维码有效期：3分钟</p>
            </div>
          </el-card>
        </div>

        <!-- 位置签到 -->
        <div v-if="checkinMethod === 'location'" class="location-container">
          <el-card class="location-card">
            <div class="location-content">
              <p class="instruction">请确认您已到达上课地点</p>
              <div class="map-container">
                <!-- 这里应该是地图组件 -->
                <div class="map-placeholder">
                  <el-icon><MapIcon /></el-icon>
                  <p>地图加载中...</p>
                </div>
              </div>
              <div class="location-info">
                <p><span class="label">当前位置：</span> <span class="value">{{ currentLocation || '定位中...' }}</span></p>
                <p><span class="label">距离上课地点：</span> <span class="value">{{ distance || '计算中...' }}</span></p>
              </div>
              <div class="location-actions">
                <el-button type="primary" @click="refreshLocation">刷新位置</el-button>
                <el-button type="success" :loading="isCheckingIn" @click="submitCheckin" :disabled="!canCheckinByLocation">确认签到</el-button>
              </div>
            </div>
          </el-card>
        </div>

        <!-- 验证码签到 -->
        <div v-if="checkinMethod === 'code'" class="code-container">
          <el-card class="code-card">
            <div class="code-content">
              <p class="instruction">请输入教师提供的签到验证码</p>
              <el-input
                v-model="checkinCode"
                placeholder="请输入6位数字验证码"
                type="text"
                maxlength="6"
                show-word-limit
                class="code-input"
              />
              <div class="code-actions">
                <el-button type="success" :loading="isCheckingIn" @click="submitCheckin" :disabled="!checkinCode || checkinCode.length !== 6">提交验证码</el-button>
              </div>
            </div>
          </el-card>
        </div>

        <!-- 签到结果 -->
        <div v-if="checkinResult" class="result-container">
          <el-card :class="checkinResult.success ? 'success-card' : 'error-card'">
            <div class="result-content">
              <div class="result-icon">
                <el-icon v-if="checkinResult.success"><CheckCircle /></el-icon>
                <el-icon v-else><CloseCircle /></el-icon>
              </div>
              <h3 class="result-title">{{ checkinResult.title }}</h3>
              <p class="result-message">{{ checkinResult.message }}</p>
              <div class="result-actions">
                <el-button type="primary" @click="goToTransactionDetail">查看交易详情</el-button>
                <el-button @click="goToTransactionList">返回交易列表</el-button>
              </div>
            </div>
          </el-card>
        </div>
      </div>

      <div v-else class="empty-state">
        <el-empty description="未找到相关课程信息" />
        <el-button type="primary" @click="goToTransactionList" style="margin-top: 20px;">查看我的交易</el-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { ElMessage } from 'element-plus';
import { Scan, Map as MapIcon, CheckCircle, CloseCircle, Location, Key } from '@element-plus/icons-vue';
import { transactionAPIMock } from '@/api/mock/transaction-mock';
import { checkinAPI } from '@/api/mock/checkin-mock';
import type { Transaction } from '@/api/transaction';

const router = useRouter();
const route = useRoute();

// 状态定义
const loading = ref(true);
const error = ref('');
const transaction = ref<Transaction | null>(null);
const checkinMethod = ref('qr_code'); // qr_code, location, code
const qrCodeUrl = ref('');
const currentLocation = ref('');
const distance = ref('');
const canCheckinByLocation = ref(false);
const checkinCode = ref('');
const isCheckingIn = ref(false);
const checkinResult = ref<{
  success: boolean;
  title: string;
  message: string;
} | null>(null);

// 获取交易ID
const transactionId = computed(() => {
  return route.params.transactionId as string;
});

// 格式化日期时间
const formatDateTime = (dateString: string) => {
  if (!dateString) return '';
  const date = new Date(dateString);
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  }).format(date);
};

// 选择签到方式
const selectCheckinMethod = (method: string) => {
  checkinMethod.value = method;
  // 重置签到结果
  checkinResult.value = null;
  
  // 根据选择的签到方式初始化
  if (method === 'qr_code') {
    generateQrCode();
  } else if (method === 'location') {
    getCurrentLocation();
  }
};

// 获取交易详情
const fetchTransactionDetail = async () => {
  try {
    loading.value = true;
    error.value = '';
    
    const response = await transactionAPIMock.getTransactionDetail(Number(transactionId.value));
    transaction.value = response;
    
    // 初始化默认签到方式
    generateQrCode();
  } catch (err: any) {
    error.value = '获取课程信息失败：' + (err.message || '未知错误');
  } finally {
    loading.value = false;
  }
};

// 生成签到二维码
const generateQrCode = async () => {
  try {
    qrCodeUrl.value = '';
    
    const response = await checkinAPI.generateCheckinQrCode(transactionId.value);
    qrCodeUrl.value = response.qr_code_url;
    
    // 设置二维码过期时间
    setTimeout(() => {
      if (checkinMethod.value === 'qr_code' && !checkinResult.value) {
        generateQrCode(); // 重新生成二维码
      }
    }, 3 * 60 * 1000); // 3分钟后过期
  } catch (err: any) {
    ElMessage.error('生成二维码失败：' + (err.message || '未知错误'));
  }
};

// 获取当前位置
const getCurrentLocation = async () => {
  try {
    currentLocation.value = '定位中...';
    distance.value = '计算中...';
    canCheckinByLocation.value = false;
    
    // 模拟获取位置信息（实际项目中应该使用真实的地理位置API）
    // 这里使用模拟数据来避免依赖浏览器定位权限
    await new Promise(resolve => setTimeout(resolve, 1000));
    
    // 模拟数据
    const mockLatitude = 39.9042;
    const mockLongitude = 116.4074;
    currentLocation.value = `纬度: ${mockLatitude.toFixed(6)}, 经度: ${mockLongitude.toFixed(6)}`;
    
    // 计算与上课地点的距离
    if (transaction.value?.schedule?.location?.latitude && transaction.value?.schedule?.location?.longitude) {
      const distanceInMeters = calculateDistance(
        mockLatitude, mockLongitude,
        transaction.value?.schedule?.location?.latitude || 0,
        transaction.value?.schedule?.location?.longitude || 0
      );
      
      distance.value = distanceInMeters < 1000
        ? `${distanceInMeters.toFixed(1)} 米`
        : `${(distanceInMeters / 1000).toFixed(2)} 公里`;
      
      // 如果距离小于100米，允许签到
      canCheckinByLocation.value = distanceInMeters < 100;
    }
  } catch (err: any) {
    currentLocation.value = '定位失败';
    distance.value = '无法计算';
    ElMessage.error('获取位置信息失败：' + (err.message || '请确保已授权位置权限'));
  }
};

// 计算两点之间的距离（Haversine公式）
const calculateDistance = (lat1: number, lon1: number, lat2: number, lon2: number) => {
  const R = 6371e3; // 地球半径（米）
  const φ1 = lat1 * Math.PI / 180;
  const φ2 = lat2 * Math.PI / 180;
  const Δφ = (lat2 - lat1) * Math.PI / 180;
  const Δλ = (lon2 - lon1) * Math.PI / 180;
  
  const a = Math.sin(Δφ/2) * Math.sin(Δφ/2) +
            Math.cos(φ1) * Math.cos(φ2) *
            Math.sin(Δλ/2) * Math.sin(Δλ/2);
  const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1-a));
  
  return R * c; // 距离（米）
};

// 刷新位置
const refreshLocation = () => {
  getCurrentLocation();
};

// 提交签到
const submitCheckin = async () => {
  try {
    isCheckingIn.value = true;
    checkinResult.value = null;
    
    let params: any = {
      transaction_id: transactionId.value,
      method: checkinMethod.value
    };
    
    if (checkinMethod.value === 'code') {
      params.code = checkinCode.value;
    } else if (checkinMethod.value === 'location') {
      // 获取最新位置
      await getCurrentLocation();
      if (!canCheckinByLocation.value) {
        throw new Error('您当前位置距离上课地点过远，无法完成签到');
      }
      params.location = {
        latitude: 39.9042,
        longitude: 116.4074
      };
    }
    
    const response = await checkinAPI.submitCheckin(params);
    
    checkinResult.value = {
      success: response.success,
      title: response.success ? '签到成功' : '签到失败',
      message: response.message
    };
  } catch (err: any) {
    checkinResult.value = {
      success: false,
      title: '签到失败',
      message: err.message || '签到过程中发生错误'
    };
  } finally {
    isCheckingIn.value = false;
  }
};

// 前往交易详情
const goToTransactionDetail = () => {
  router.push(`/student/transactions/${transactionId.value}`);
};

// 前往交易列表
const goToTransactionList = () => {
  router.push('/student/transactions');
};

// 组件挂载时加载数据
onMounted(() => {
  fetchTransactionDetail();
});
</script>

<style scoped lang="scss">
.student-checkin-page {
  min-height: 100vh;
  background-color: #f5f7fa;
}

.container {
  max-width: 1000px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  margin-bottom: 20px;
  .header-content {
    h1 {
      font-size: 24px;
      font-weight: 600;
      color: #303133;
      margin: 0;
    }
  }
  p {
    font-size: 14px;
    color: #606266;
  }
}

.loading-container,
.error-container,
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
  min-height: 200px;
  p {
    margin-top: 10px;
    color: #909399;
  }
}

.error-container {
  .el-alert {
    width: 100%;
    margin-bottom: 20px;
  }
}

.checkin-container {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.transaction-card,
.checkin-card,
.qr-card,
.location-card,
.code-card,
.success-card,
.error-card {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
}

.transaction-info {
  padding: 20px;
  .info-row {
    display: flex;
    margin-bottom: 12px;
    .label {
      width: 120px;
      font-weight: 500;
      color: #606266;
    }
    .value {
      flex: 1;
      color: #303133;
    }
  }
  .info-row:last-child {
    margin-bottom: 0;
  }
}

.checkin-options {
  display: flex;
  justify-content: space-around;
  padding: 20px 0;
  flex-wrap: wrap;
  gap: 20px;
  .option-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    width: 120px;
    height: 120px;
    border: 2px solid #e4e7ed;
    border-radius: 8px;
    cursor: pointer;
    transition: all 0.3s;
    .option-icon {
      font-size: 24px;
      color: #606266;
      margin-bottom: 10px;
    }
    .option-text {
      font-size: 14px;
      color: #606266;
    }
    &:hover {
      border-color: #409eff;
      background-color: #ecf5ff;
    }
    &.selected {
      border-color: #409eff;
      background-color: #ecf5ff;
      .option-icon,
      .option-text {
        color: #409eff;
      }
    }
  }
}

.qr-content,
.location-content,
.code-content {
  padding: 20px;
  .instruction {
    font-size: 16px;
    color: #303133;
    margin-bottom: 20px;
    text-align: center;
  }
}

.qr-code {
  display: flex;
  justify-content: center;
  margin-bottom: 20px;
  .qr-image {
    width: 200px;
    height: 200px;
    object-fit: contain;
  }
}

.qr-loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 200px;
  p {
    margin-top: 10px;
    color: #909399;
  }
}

.expiry-text {
  text-align: center;
  font-size: 14px;
  color: #909399;
}

.map-container {
  width: 100%;
  height: 300px;
  margin-bottom: 20px;
  border-radius: 8px;
  overflow: hidden;
  background-color: #f5f7fa;
  .map-placeholder {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 100%;
    .el-icon {
      font-size: 48px;
      color: #c0c4cc;
      margin-bottom: 10px;
    }
    p {
      color: #909399;
    }
  }
}

.location-info {
  margin-bottom: 20px;
  p {
    margin-bottom: 10px;
    .label {
      font-weight: 500;
      color: #606266;
    }
    .value {
      color: #303133;
    }
  }
}

.location-actions,
.code-actions {
  display: flex;
  justify-content: center;
  gap: 10px;
  margin-top: 20px;
}

.code-input {
  width: 100%;
  max-width: 300px;
  margin: 0 auto 20px;
}

.result-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
  .result-icon {
    font-size: 48px;
    margin-bottom: 20px;
  }
  .success-card .result-icon {
    color: #67c23a;
  }
  .error-card .result-icon {
    color: #f56c6c;
  }
  .result-title {
    font-size: 20px;
    font-weight: 600;
    margin-bottom: 10px;
  }
  .success-card .result-title {
    color: #67c23a;
  }
  .error-card .result-title {
    color: #f56c6c;
  }
  .result-message {
    font-size: 14px;
    color: #606266;
    margin-bottom: 20px;
    text-align: center;
  }
  .result-actions {
    display: flex;
    gap: 10px;
  }
}

@media (max-width: 768px) {
  .checkin-options {
    flex-direction: column;
    align-items: center;
  }
  .option-item {
    width: 100%;
    max-width: 200px;
  }
  .qr-image {
    width: 150px;
    height: 150px;
  }
  .map-container {
    height: 200px;
  }
}
</style>