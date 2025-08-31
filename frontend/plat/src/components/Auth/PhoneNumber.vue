<template>
  <div class="phone-number-container">
    <el-select
      v-model="selectedCountryCode"
      placeholder="选择国家/地区"
      :disabled="disabled"
      class="country-code-select"
    >
      <el-option
        v-for="country in countries"
        :key="country.code"
        :label="`${country.name} (${country.code})`"
        :value="country.code"
      ></el-option>
    </el-select>
    <el-input
      v-model="phoneNumber"
      placeholder="请输入手机号"
      :disabled="disabled"
      :prefix-icon="Phone"
      class="phone-input"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, defineProps, defineEmits, watchEffect, watch } from 'vue'
import { Phone } from '@element-plus/icons-vue'

// 定义组件属性
const props = defineProps({
  modelValue: {
    type: String,
    default: ''
  },
  disabled: {
    type: Boolean,
    default: false
  }
})

// 定义组件事件
const emit = defineEmits(['update:modelValue', 'input'])

// 国家数据（简化版）
const countries = [
  { name: '中国', code: '+86' },
  { name: '美国', code: '+1' },
  { name: '英国', code: '+44' },
  { name: '加拿大', code: '+1' },
  { name: '澳大利亚', code: '+61' },
  { name: '日本', code: '+81' },
  { name: '韩国', code: '+82' },
  { name: '德国', code: '+49' },
  { name: '法国', code: '+33' },
  { name: '意大利', code: '+39' }
]

// 选中的国家代码
const selectedCountryCode = ref('+86')
// 手机号
const phoneNumber = ref('')

// 组合完整的手机号
const fullPhoneNumber = computed(() => {
  return `${selectedCountryCode.value}${phoneNumber.value}`
})

// 监听完整手机号变化，触发更新事件
watchEffect(() => {
  emit('update:modelValue', fullPhoneNumber.value)
  emit('input', fullPhoneNumber.value)
})

// 监听外部传入的modelValue变化
watch(() => props.modelValue, (newValue: string) => {
  if (newValue) {
    // 解析国家代码和手机号
    const countryCode = countries.find(c => newValue.startsWith(c.code))
    if (countryCode) {
      selectedCountryCode.value = countryCode.code
      phoneNumber.value = newValue.substring(countryCode.code.length)
    } else {
      // 默认使用+86
      selectedCountryCode.value = '+86'
      phoneNumber.value = newValue
    }
  }
}, { immediate: true })
</script>

<style lang="scss" scoped>
.phone-number-container {
  display: flex;
  gap: 10px;
  width: 100%;

  .country-code-select {
    flex: 1;
    min-width: 120px;
  }

  .phone-input {
    flex: 3;
  }
}
</style>