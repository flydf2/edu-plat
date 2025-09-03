<template>
  <component :is="currentLayout" />
</template>

<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import CommonLayout from './CommonLayout.vue'
import SimpleCommonLayout from './SimpleCommonLayout.vue'

const route = useRoute()

// 动态选择布局组件
const currentLayout = computed(() => {
  // 检查URL参数中是否有iframe=Simple
  const iframeParam = route.query.iframe
  
  if (iframeParam === 'Simple') {
    return SimpleCommonLayout
  }
  
  // 默认使用CommonLayout
  return CommonLayout
})
</script>

<style scoped>
/* 确保布局容器占满整个视窗 */
</style>
