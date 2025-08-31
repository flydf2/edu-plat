<template>
  <div id="app">
    <router-view />
  </div>
</template>

<script setup lang="ts">
import { provide, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'
import { ElMessage } from 'element-plus'

// 提供全局状态
const authStore = useAuthStore()
provide('authStore', authStore)

// 设置页面标题
document.title = import.meta.env.VITE_APP_TITLE || '家教平台'

// 路由守卫
const router = useRouter()

router.beforeEach((to, _from, next) => {
  // 检查是否需要登录
  const requiresAuth = to.matched.some(record => record.meta.requiresAuth)
  const isLoggedIn = authStore.isAuthenticated

  if (requiresAuth && !isLoggedIn) {
    // 如果需要登录但未登录，则重定向到登录页
    ElMessage.warning('请先登录')
    // 保存目标路径，登录后可以重定向回来
    next({ path: '/login', query: { redirect: to.fullPath } })
  } else if (isLoggedIn && (to.path.includes('/login') || to.path === '/')) {
    // 如果已登录但试图访问登录页或首页，则重定向到对应仪表板
    const userRole = authStore.user?.role || 'student'
    next(`/${userRole}/dashboard`)
  } else if (to.meta.role && isLoggedIn && authStore.user?.role !== to.meta.role) {
    // 如果用户角色不符合路由要求
    ElMessage.warning('您没有权限访问此页面')
    const userRole = authStore.user?.role || 'student'
    next(`/${userRole}/dashboard`)
  } else {
    next()
  }
})

// 组件挂载时执行
onMounted(() => {
  console.log('家教平台应用已启动')
})
</script>

<style lang="scss">
#app {
  font-family: 'Helvetica Neue', Helvetica, 'PingFang SC', 'Hiragino Sans GB', 
              'Microsoft YaHei', '微软雅黑', Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  min-height: 100vh;
  background-color: var(--el-bg-color-page);
}

// 全局滚动条样式
::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}

::-webkit-scrollbar-track {
  background: var(--el-fill-color-lighter);
}

::-webkit-scrollbar-thumb {
  background: var(--el-border-color);
  border-radius: 3px;
  
  &:hover {
    background: var(--el-border-color-hover);
  }
}

// 通用动画
.fade-enter-active, .fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from, .fade-leave-to {
  opacity: 0;
}

.slide-fade-enter-active {
  transition: all 0.3s ease-out;
}

.slide-fade-leave-active {
  transition: all 0.8s cubic-bezier(1.0, 0.5, 0.8, 1.0);
}

.slide-fade-enter-from, .slide-fade-leave-to {
  transform: translateX(20px);
  opacity: 0;
}
</style>