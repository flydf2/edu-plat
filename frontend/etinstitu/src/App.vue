<template>
  <router-view />
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'

const router = useRouter()

onMounted(() => {
  // 应用启动时的初始化逻辑
  console.log('教培机构平台前端应用启动成功')
  
  // 监听路由变化
  router.afterEach((to) => {
    // 设置页面标题
    document.title = to.meta.title ? `${to.meta.title} - 教培机构平台` : '教培机构平台'
  })
})

// 全局错误处理
window.addEventListener('error', (event) => {
  console.error('全局未捕获错误:', event.error)
  if (import.meta.env.PROD) {
    ElMessage.error('系统发生错误，请刷新页面重试')
  }
})

// 处理未处理的Promise拒绝
window.addEventListener('unhandledrejection', (event) => {
  console.error('未处理的Promise拒绝:', event.reason)
  if (import.meta.env.PROD) {
    ElMessage.error('系统发生错误，请刷新页面重试')
  }
})
</script>

<style scoped>
/* 全局样式将在 styles 目录中定义 */
</style>