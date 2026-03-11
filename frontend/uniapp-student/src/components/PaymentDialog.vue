<template>
  <div class="payment-dialog" v-if="visible">
    <div class="dialog-overlay" @click="close"></div>
    <div class="dialog-content">
      <div class="dialog-header">
        <h3>选择支付方式</h3>
        <button class="close-btn" @click="close">&times;</button>
      </div>
      <div class="dialog-body">
        <div class="payment-amount">
          <span class="label">支付金额：</span>
          <span class="amount">¥{{ amount }}</span>
        </div>
        <div class="payment-channels">
          <div 
            v-for="channel in paymentChannels" 
            :key="channel.code"
            :class="['channel-item', { active: selectedChannel === channel.code }]"
            @click="selectChannel(channel.code)"
          >
            <div class="channel-icon">{{ channel.name }}</div>
            <div class="channel-name">{{ channel.name }}</div>
            <div class="channel-description">{{ channel.description }}</div>
          </div>
        </div>
      </div>
      <div class="dialog-footer">
        <button class="btn btn-default" @click="close">取消</button>
        <button class="btn btn-primary" @click="submitPayment" :disabled="loading">
          {{ loading ? '处理中...' : '确认支付' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { paymentApi, PaymentChannel } from '../api/payment'
import type { PaymentChannelItem } from '../api/payment'

// Props
const props = defineProps({
  visible: {
    type: Boolean,
    default: false
  },
  orderId: {
    type: Number,
    required: true
  },
  amount: {
    type: Number,
    required: true
  }
})

// Emits
const emit = defineEmits(['close', 'success', 'error'])

// State
const loading = ref(false)
const paymentChannels = ref<PaymentChannelItem[]>([])
const selectedChannel = ref<PaymentChannel>(PaymentChannel.ALIPAY)

// Methods
const close = () => {
  emit('close')
}

const selectChannel = (channel: PaymentChannel) => {
  selectedChannel.value = channel
}

const submitPayment = async () => {
  loading.value = true
  try {
    // 处理线下支付
    if (selectedChannel.value === PaymentChannel.OFFLINE) {
      // 显示线下支付信息
      const confirmOffline = confirm('线下支付说明：\n\n1. 请通过银行转账或现金支付\n2. 转账后请联系客服确认\n3. 确认后我们会为您处理订单\n\n是否确认选择线下支付？')
      
      if (confirmOffline) {
        // 创建支付订单
        const paymentResponse = await paymentApi.createPayment({
          order_id: props.orderId,
          channel: PaymentChannel.OFFLINE,
          amount: props.amount,
          description: `订单线下支付`
        })
        
        if (paymentResponse && paymentResponse.data) {
          const paymentResult = paymentResponse.data
          
          // 调用确认线下支付接口
          try {
            await paymentApi.confirmOfflinePayment(props.orderId, paymentResult.id)
            emit('success', paymentResult)
            alert('线下支付已确认，请等待处理')
            close()
          } catch (confirmError) {
            console.error('确认线下支付失败:', confirmError)
            // 即使确认失败，也视为支付流程已启动
            emit('success', paymentResult)
            alert('线下支付已提交，请等待客服确认')
            close()
          }
        }
      } else {
        // 用户取消线下支付
        loading.value = false
        return
      }
    } else {
      // 处理在线支付
      const response = await paymentApi.createPayment({
        order_id: props.orderId,
        channel: selectedChannel.value,
        amount: props.amount,
        description: `订单支付`
      })
      
      if (response && response.data) {
        const paymentResult = response.data
        
        // 处理支付结果
        if (paymentResult.pay_url) {
          // 跳转到支付页面
          window.location.href = paymentResult.pay_url
        } else if (paymentResult.qr_code) {
          // 显示二维码支付
          alert('请扫描二维码支付')
        }
        
        emit('success', paymentResult)
        close()
      }
    }
  } catch (error: any) {
    console.error('创建支付失败:', error)
    let errorMessage = '支付失败，请稍后重试'
    if (error.response && error.response.data) {
      errorMessage = error.response.data.message || errorMessage
    }
    emit('error', errorMessage)
  } finally {
    loading.value = false
  }
}

const fetchPaymentChannels = async () => {
  try {
    const response = await paymentApi.getPaymentChannels()
    if (response && response.data) {
      paymentChannels.value = response.data.list || []
    }
  } catch (error) {
    console.error('获取支付方式失败:', error)
    // 使用默认支付方式
    paymentChannels.value = [
      {
        id: 1,
        name: '支付宝',
        code: PaymentChannel.ALIPAY,
        icon: '',
        description: '推荐使用支付宝支付',
        is_active: true,
        created_at: '',
        updated_at: ''
      },
      {
        id: 2,
        name: '微信支付',
        code: PaymentChannel.WECHAT,
        icon: '',
        description: '使用微信扫码支付',
        is_active: true,
        created_at: '',
        updated_at: ''
      },
      {
        id: 3,
        name: '线下支付',
        code: PaymentChannel.OFFLINE,
        icon: '',
        description: '银行转账或现金支付',
        is_active: true,
        created_at: '',
        updated_at: ''
      }
    ]
  }
}

// Lifecycle
onMounted(() => {
  if (props.visible) {
    fetchPaymentChannels()
  }
})

// Watchers
watch(() => props.visible, (newVisible) => {
  if (newVisible) {
    fetchPaymentChannels()
  }
})
</script>

<style scoped>
.payment-dialog {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
}

.dialog-overlay {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background-color: rgba(0, 0, 0, 0.5);
}

.dialog-content {
  position: relative;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
  width: 90%;
  max-width: 400px;
  z-index: 1001;
}

.dialog-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px;
  border-bottom: 1px solid #ebeef5;
}

.dialog-header h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 500;
  color: #303133;
}

.close-btn {
  background: none;
  border: none;
  font-size: 20px;
  color: #909399;
  cursor: pointer;
  padding: 0;
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.close-btn:hover {
  color: #606266;
}

.dialog-body {
  padding: 20px;
}

.payment-amount {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
  padding-bottom: 16px;
  border-bottom: 1px solid #ebeef5;
}

.payment-amount .label {
  font-size: 14px;
  color: #606266;
}

.payment-amount .amount {
  font-size: 20px;
  font-weight: 600;
  color: #f56c6c;
}

.payment-channels {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.channel-item {
  display: flex;
  align-items: center;
  padding: 12px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.channel-item:hover {
  border-color: #c6e2ff;
  background-color: #ecf5ff;
}

.channel-item.active {
  border-color: #409eff;
  background-color: #ecf5ff;
}

.channel-icon {
  width: 40px;
  height: 40px;
  border-radius: 4px;
  background-color: #f5f7fa;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 12px;
  font-size: 14px;
  font-weight: 500;
}

.channel-name {
  flex: 1;
  font-size: 14px;
  font-weight: 500;
  color: #303133;
}

.channel-description {
  font-size: 12px;
  color: #909399;
  margin-left: 12px;
}

.dialog-footer {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
  padding: 16px;
  border-top: 1px solid #ebeef5;
}

.btn {
  padding: 8px 16px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.3s ease;
}

.btn-primary {
  background-color: #409eff;
  color: #fff;
}

.btn-primary:hover {
  background-color: #66b1ff;
}

.btn-primary:disabled {
  background-color: #c6e2ff;
  cursor: not-allowed;
}

.btn-default {
  background-color: #f5f7fa;
  color: #606266;
  border: 1px solid #dcdfe6;
}

.btn-default:hover {
  background-color: #e4e7ed;
}

@media (max-width: 768px) {
  .dialog-content {
    width: 95%;
    margin: 20px;
  }
  
  .channel-item {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }
  
  .channel-icon {
    margin-right: 0;
  }
  
  .channel-description {
    margin-left: 0;
  }
  
  .dialog-footer {
    flex-direction: column;
  }
  
  .btn {
    width: 100%;
  }
}
</style>
