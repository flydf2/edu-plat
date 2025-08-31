<template>
  <div class="admin-layout-container">
    <!-- 顶部导航栏 -->
    <header class="admin-header">
      <div class="header-content">
        <div class="logo-area">
          <router-link to="/admin/dashboard" class="logo">
            <i class="el-icon-setting"></i>
            <span>管理中心</span>
          </router-link>
        </div>
        
        <div class="header-info">
          <div class="welcome-message">
            欢迎，{{ adminName || '管理员' }}
          </div>
          <div class="header-actions">
            <button @click="handleLogout" class="btn-logout">
              <i class="el-icon-logout"></i>
              <span>退出登录</span>
            </button>
          </div>
        </div>
      </div>
    </header>
    
    <!-- 主体内容区 -->
    <div class="admin-body">
      <!-- 侧边栏导航 -->
      <aside class="admin-sidebar">
        <nav class="sidebar-menu">
          <ul>
            <li>
              <router-link 
                to="/admin/dashboard" 
                :class="{ active: isActive('/admin/dashboard') }"
              >
                <i class="el-icon-s-home"></i>
                <span>仪表盘</span>
              </router-link>
            </li>
            <li>
              <router-link 
                to="/admin/all-institutions" 
                :class="{ active: isActive('/admin/all-institutions') }"
              >
                <i class="el-icon-school"></i>
                <span>机构管理</span>
              </router-link>
            </li>
            <li>
              <router-link 
                to="/admin/users" 
                :class="{ active: isActive('/admin/users') }"
              >
                <i class="el-icon-user"></i>
                <span>用户管理</span>
              </router-link>
            </li>
            <li>
              <router-link 
                to="/admin/settings" 
                :class="{ active: isActive('/admin/settings') }"
              >
                <i class="el-icon-cog"></i>
                <span>系统设置</span>
              </router-link>
            </li>
          </ul>
        </nav>
      </aside>
      
      <!-- 主要内容区 -->
      <main class="admin-main">
        <div class="main-header">
          <h2 class="page-title">{{ pageTitle || '管理页面' }}</h2>
          <div class="breadcrumb">
            <el-breadcrumb separator="/">
              <el-breadcrumb-item><router-link to="/admin/dashboard">首页</router-link></el-breadcrumb-item>
              <el-breadcrumb-item v-for="(item, index) in breadcrumbItems" :key="index">
                {{ item }}
              </el-breadcrumb-item>
            </el-breadcrumb>
          </div>
        </div>
        
        <div class="main-content">
          <router-view />
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { STORAGE_KEYS } from '@/config/constants'

const router = useRouter()
const route = useRoute()

const adminName = ref('')
const pageTitle = ref('')
const breadcrumbItems = ref<string[]>([])

// 计算属性
const isLoggedIn = computed(() => {
  return localStorage.getItem(STORAGE_KEYS.TOKEN) !== null
})

// 方法
const isActive = (path: string): boolean => {
  return route.path.startsWith(path)
}

const handleLogout = () => {
  // 清除本地存储
  localStorage.removeItem(STORAGE_KEYS.TOKEN)
  localStorage.removeItem(STORAGE_KEYS.USER_INFO)
  localStorage.removeItem(STORAGE_KEYS.USER_ROLE)
  
  // 重置用户信息
  adminName.value = ''
  
  // 跳转到登录页
  router.push({
    name: 'Login'
  })
  
  ElMessage.success('退出登录成功')
}

const updatePageTitle = () => {
  // 根据路由设置页面标题
  const currentRoute = route.matched[route.matched.length - 1]
  if (currentRoute && currentRoute.meta && currentRoute.meta.title) {
    pageTitle.value = currentRoute.meta.title as string
  }
  
  // 更新面包屑
  updateBreadcrumb()
}

const updateBreadcrumb = () => {
  const items: string[] = []
  
  // 从路由中提取面包屑
  for (let i = 1; i < route.matched.length; i++) {
    const matchedRoute = route.matched[i]
    if (matchedRoute.meta && matchedRoute.meta.title) {
      items.push(matchedRoute.meta.title as string)
    }
  }
  
  breadcrumbItems.value = items
}

// 生命周期
onMounted(() => {
  // 加载用户信息
  if (isLoggedIn.value) {
    const userInfoStr = localStorage.getItem(STORAGE_KEYS.USER_INFO)
    if (userInfoStr) {
      try {
        const userInfo = JSON.parse(userInfoStr)
        adminName.value = userInfo.name || userInfo.username || ''
      } catch (error) {
        console.error('解析用户信息失败:', error)
      }
    }
  }
  
  // 更新页面标题
  updatePageTitle()
})

// 监听路由变化
watch(() => route.path, () => {
  updatePageTitle()
})
</script>

<style scoped lang="scss">
.admin-layout-container {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
  background-color: #f0f2f5;
}

.admin-header {
  background-color: #1890ff;
  color: white;
  height: 64px;
  display: flex;
  align-items: center;
  padding: 0 24px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
  max-width: 1600px;
  margin: 0 auto;
}

.logo-area {
  flex: 0 0 auto;
}

.logo {
  display: flex;
  align-items: center;
  text-decoration: none;
  color: white;
  font-size: 20px;
  font-weight: bold;
  
  i {
    margin-right: 8px;
    font-size: 24px;
  }
}

.header-info {
  display: flex;
  align-items: center;
  flex: 1;
  justify-content: flex-end;
}

.welcome-message {
  margin-right: 20px;
  font-size: 14px;
}

.header-actions {
  display: flex;
  align-items: center;
}

.btn-logout {
  padding: 6px 16px;
  background-color: rgba(255, 255, 255, 0.2);
  color: white;
  border: 1px solid rgba(255, 255, 255, 0.3);
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.3s;
  display: flex;
  align-items: center;
  font-size: 14px;
  
  i {
    margin-right: 5px;
  }
  
  &:hover {
    background-color: rgba(255, 255, 255, 0.3);
    border-color: rgba(255, 255, 255, 0.5);
  }
}

.admin-body {
  display: flex;
  flex: 1;
  overflow: hidden;
}

.admin-sidebar {
  width: 240px;
  background-color: #ffffff;
  box-shadow: 2px 0 8px rgba(0, 0, 0, 0.06);
  overflow-y: auto;
  flex-shrink: 0;
}

.sidebar-menu {
  padding: 16px 0;
}

.sidebar-menu ul {
  list-style: none;
  margin: 0;
  padding: 0;
}

.sidebar-menu li {
  margin-bottom: 4px;
}

.sidebar-menu a {
  display: flex;
  align-items: center;
  padding: 12px 24px;
  color: #333;
  text-decoration: none;
  transition: all 0.3s;
  border-left: 3px solid transparent;
  
  i {
    margin-right: 12px;
    font-size: 16px;
  }
  
  &:hover {
    background-color: #f5f5f5;
    color: #1890ff;
  }
  
  &.active {
    background-color: #e6f7ff;
    color: #1890ff;
    border-left-color: #1890ff;
    font-weight: 500;
  }
}

.admin-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
  padding: 24px;
}

.main-header {
  margin-bottom: 24px;
}

.page-title {
  font-size: 20px;
  font-weight: 500;
  color: #333;
  margin-bottom: 12px;
}

.breadcrumb {
  font-size: 14px;
}

.main-content {
  background-color: #ffffff;
  border-radius: 8px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  flex: 1;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .admin-sidebar {
    width: 200px;
  }
  
  .sidebar-menu a {
    padding: 10px 16px;
  }
  
  .admin-main {
    padding: 16px;
  }
}

@media (max-width: 768px) {
  .admin-body {
    flex-direction: column;
  }
  
  .admin-sidebar {
    width: 100%;
    height: auto;
  }
  
  .sidebar-menu {
    padding: 8px 0;
  }
  
  .sidebar-menu ul {
    display: flex;
    flex-wrap: wrap;
  }
  
  .sidebar-menu li {
    margin-right: 4px;
    margin-bottom: 4px;
  }
  
  .sidebar-menu a {
    padding: 8px 12px;
    white-space: nowrap;
    border: 1px solid #e8e8e8;
    border-radius: 4px;
    border-left: 3px solid transparent;
  }
  
  .main-header {
    margin-bottom: 16px;
  }
  
  .page-title {
    font-size: 18px;
  }
  
  .main-content {
    padding: 16px;
  }
}
</style>