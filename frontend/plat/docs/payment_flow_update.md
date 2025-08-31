# 支付流程更新记录

## 更新日期
2023年11月15日

## 概述
本次更新实现了课程详情页面的支付流程优化，主要包括：
1. 添加支付渠道选择功能（微信支付二维码和线下确认支付两种方式）
2. 实现线下确认支付的5秒倒计时功能
3. 添加相关UI组件和CSS样式美化

## 具体变更

### 1. 支付服务API扩展
在`@/api/payment.ts`中添加：
- 在`PaymentChannel`枚举中添加`OFFLINE`支付方式
- 新增`getPaymentCredentials`接口用于获取支付渠道凭证
- 新增`confirmOfflinePayment`接口用于确认线下支付

### 2. 课程详情页面修改
在`CourseDetail.vue`中：
- 添加支付渠道选择弹窗组件
- 实现微信支付二维码展示功能
- 实现线下支付5秒倒计时功能
- 添加支付状态管理和显示逻辑
- 更新报名和支付流程逻辑

### 3. CSS样式添加
添加了支付弹窗、支付渠道选择、二维码展示和倒计时的相关样式，提升用户体验。

## 技术要点与注意事项

1. **支付流程**：
   - 创建订单后获取订单ID
   - 调用`getPaymentCredentials`获取支付渠道凭证
   - 对于线下支付，实现5秒倒计时并自动调用`confirmOfflinePayment`
   - 支付完成后更新订单状态并完成报名

2. **状态管理**：
   - 使用`paymentStatus`跟踪支付状态
   - 使用`selectedPaymentChannel`管理选中的支付方式
   - 使用`countdown`变量管理倒计时时间

3. **UI交互**：
   - 支付渠道选择项使用高亮样式区分选中状态
   - 倒计时期间显示动态更新的剩余时间
   - 支付完成后提供明确的成功提示

4. **错误处理**：
   - 添加支付过程中的错误捕获和提示
   - 确保API调用失败时提供友好的错误信息

## 代码示例

### 支付渠道选择弹窗
```vue
<el-dialog title="选择支付方式" v-model="showPaymentChannels">
  <div class="payment-methods">
    <div
      v-for="method in PaymentChannels"
      :key="method.value"
      :class="['payment-method-item', { selected: selectedPaymentChannel === method.value }]"
      @click="handlePaymentChannelSelect(method.value)"
    >
      <span class="method-icon">{{ method.icon }}</span>
      <span>{{ method.label }}</span>
    </div>
  </div>

  <div class="payment-content" v-if="selectedPaymentChannel">
    <div v-if="selectedPaymentChannel === PaymentChannel.WECHAT">
      <div class="qr-code-container">
        <img :src="paymentCredentials.qr_code" alt="微信支付二维码" class="qr-code" />
        <p>请使用微信扫描二维码支付</p>
      </div>
    </div>
    <div v-else-if="selectedPaymentChannel === PaymentChannel.OFFLINE">
      <p>确认线下支付后，系统将在5秒后自动完成支付流程</p>
      <div class="countdown-container" v-if="showCountdown">
        <p>倒计时: {{ countdown }} 秒</p>
      </div>
    </div>
  </div>

  <template #footer>
    <el-button @click="showPaymentChannels = false">关闭</el-button>
    <el-button type="primary" @click="confirmPaymentChannel"
      >确认支付方式</el-button
    >
  </template>
</el-dialog>
```

### 线下支付倒计时实现
```typescript
const startCountdown = () => {
  countdown.value = 5;
  showCountdown.value = true;

  const timer = setInterval(() => {
    countdown.value--;
    if (countdown.value <= 0) {
      clearInterval(timer);
      showCountdown.value = false;
      confirmOfflinePayment();
    }
  }, 1000);
};

const confirmOfflinePayment = async () => {
  try {
    loading.value = true;
    await paymentAPI.confirmOfflinePayment(orderId.value);
    await fetchPaymentStatus();
    ElMessage.success('线下支付已确认');
    showPaymentChannels.value = false;
  } catch (error) {
    console.error('确认线下支付失败:', error);
    ElMessage.error('确认支付失败，请重试');
  } finally {
    loading.value = false;
  }
};
```