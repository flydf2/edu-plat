<template>
  <el-dialog
    :model-value="visible"
    @update:model-value="handleModelUpdate"
    title="课程支付"
    :width="'500px'"
    :before-close="handleClose"
  >
    <div v-if="!isLoading">
      <div class="payment-methods">
        <div
          v-for="method in PaymentChannels"
          :key="method.code"
          class="payment-method-item"
          :class="{ selected: selectedPaymentChannel === method.code }"
          @click="handlePaymentChannelSelect(method.code)"
        >
          <i :class="method.icon" class="method-icon"></i>
          <span>{{ method.name }}</span>
        </div>
      </div>

      <div class="payment-content">
        <div v-if="selectedPaymentChannel === 'wechat'">
          <div class="qr-code-container">
            <img :src="qrCodeUrl" alt="微信支付二维码" class="qr-code" v-if="qrCodeUrl">
            <p v-else>加载二维码中...</p>
            <p>请使用微信扫描二维码支付</p>
          </div>
        </div>
        <div v-else-if="selectedPaymentChannel === 'offline'">
          <p>请在{{ offlinePaymentCountdown }}秒内完成线下支付</p>
          <div class="countdown-container" v-if="isCountdownVisible">
            <p>剩余时间: {{ minutes }}:{{ seconds < 10 ? '0' + seconds : seconds }}</p>
          </div>
        </div>
      </div>
    </div>
    <div v-else class="loading-container">
      <div class="spinner"></div>
      <p>加载中...</p>
    </div>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handlePaymentCancel">取消</el-button>
        <el-button type="primary" @click="handleOfflinePaymentConfirm" v-if="selectedPaymentChannel === 'offline'">{{ isCountdownVisible ? '确认支付' : '刷新' }}</el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script lang="ts" setup>
import { defineProps, defineEmits, ref, computed, onMounted, onUnmounted } from 'vue'
import { ElDialog, ElButton, ElMessage } from 'element-plus'
import type { PaymentChannel } from '../CourseDetail.vue'

// 定义订单状态类型
type OrderStatus = 'pending' | 'paid' | 'cancelled'

const props = defineProps<{
  visible: boolean
  orderId: number | undefined
  coursePrice: number
  PaymentChannels: {id: number, name: string, code: string, icon: string}[]
  selectedChannel?: string
  qrCodeUrl?: string
  isCountdownVisible?: boolean
  offlinePaymentCountdown?: number
}>()

const emits = defineEmits<{
  (e: 'close'): void
  (e: 'confirm-offline-payment'): void
  (e: 'select-channel', channel: string): void
  (e: 'update:model-value', value: boolean): void
}>()

// 处理模型更新
const handleModelUpdate = (value: boolean) => {
  emits('update:model-value', value);
  if (!value) {
    handleClose();
  }
}

const selectedPaymentChannel = ref('wechat')
const qrCodeUrl = ref('')
const isLoading = ref(false)
const isCountdownVisible = ref(false)
const offlinePaymentCountdown = ref(180)
let countdownTimer: ReturnType<typeof setInterval> | null = null

// 计算倒计时的分和秒
const minutes = computed(() => Math.floor(offlinePaymentCountdown.value / 60))
const seconds = computed(() => offlinePaymentCountdown.value % 60)

// 处理支付方式选择
const handlePaymentChannelSelect = async (method: string) => {
  if (!props.orderId) return

  selectedPaymentChannel.value = method
  emits('select-channel', method)
  isLoading.value = true

  try {
    // 这里应该调用支付API获取支付凭证
    // 为了简化示例，我们使用setTimeout模拟异步请求
    setTimeout(() => {
      isLoading.value = false
      if (method === 'wechat') {
        // 模拟获取二维码
        qrCodeUrl.value = 'https://picsum.photos/200/200?random=1'
      } else if (method === 'offline') {
        // 线下支付显示倒计时
        isCountdownVisible.value = true
        startCountdown()
      }
    }, 1000)
  } catch (error) {
    console.error('获取支付凭证失败:', error)
    ElMessage.error('获取支付凭证失败，请重试')
    isLoading.value = false
  }
}

// 开始倒计时
const startCountdown = () => {
  if (countdownTimer) clearInterval(countdownTimer)
  offlinePaymentCountdown.value = 180

  countdownTimer = setInterval(() => {
    if (offlinePaymentCountdown.value > 0) {
      offlinePaymentCountdown.value--
    } else {
      handleCountdownFinish()
    }
  }, 1000)
}

// 倒计时结束处理
const handleCountdownFinish = () => {
  if (countdownTimer) clearInterval(countdownTimer)
  isCountdownVisible.value = false
  // 可以在这里添加倒计时结束的逻辑
}

// 处理线下支付确认
const handleOfflinePaymentConfirm = () => {
  emits('confirm-offline-payment')
  handleCountdownFinish()
}

// 取消支付
const handlePaymentCancel = () => {
  emits('close')
  handleCountdownFinish()
}

// 对话框关闭前处理
const handleClose = () => {
  emits('close')
  handleCountdownFinish()
}

// 组件卸载时清除定时器
onUnmounted(() => {
  if (countdownTimer) clearInterval(countdownTimer)
})
</script>

<style lang="scss" scoped>
.payment-methods {
  display: flex;
  gap: 15px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.payment-method-item {
  padding: 10px 15px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.3s;
  display: flex;
  align-items: center;
  gap: 8px;
}

.payment-method-item.selected {
  border-color: #409eff;
  background-color: #f0f9ff;
  color: #409eff;
}

.method-icon {
  font-size: 20px;
}

.payment-content {
  padding: 15px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  background-color: #f9f9f9;
}

.qr-code-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 20px 0;
}

.qr-code {
  width: 200px;
  height: 200px;
  margin-bottom: 10px;
}

.countdown-container {
  margin: 15px 0;
  padding: 10px;
  background-color: #fff3cd;
  border-radius: 4px;
  text-align: center;
}

.countdown-container p {
  margin: 0;
  color: #856404;
}

.loading-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 30px 0;
}

.spinner {
  width: 40px;
  height: 40px;
  border: 4px solid #f3f3f3;
  border-top: 4px solid #409eff;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin-bottom: 10px;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>