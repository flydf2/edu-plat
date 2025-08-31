<template>
  <div class="layout-container">
    <!-- 顶部导航栏 -->
    <header class="layout-header">
      <div class="header-content">
        <div class="logo-area">
          <router-link to="/" class="logo">
            <i class="el-icon-school"></i>
            <span>教培机构平台</span>
          </router-link>
        </div>
        
        <nav class="nav-menu">
          <ul>
            <li>
              <router-link to="/institution/list" :class="{ active: isActive('/institution/list') }">全部机构</router-link>
            </li>
            <li>
              <router-link to="/institution/hot" :class="{ active: isActive('/institution/hot') }">热门机构</router-link>
            </li>
            <li>
              <router-link to="/institution/recommended" :class="{ active: isActive('/institution/recommended') }">推荐机构</router-link>
            </li>
            <li>
              <router-link to="/institution/nearby" :class="{ active: isActive('/institution/nearby') }">附近机构</router-link>
            </li>
          </ul>
        </nav>
        
        <div class="user-area">
          <div class="search-box">
            <el-input
              v-model="searchKeyword"
              placeholder="搜索机构或课程"
              prefix-icon="el-icon-search"
              :size="'small'"
              @keyup.enter="handleSearch"
            />
          </div>
          
          <div class="user-actions">
            <button v-if="!isLoggedIn" @click="goToLogin" class="btn-login">
              登录
            </button>
            <button v-if="!isLoggedIn" @click="goToRegister" class="btn-register">
              注册
            </button>
            
            <div v-else class="user-dropdown">
              <el-dropdown>
                <div class="user-info">
                  <img :src="userAvatar" alt="用户头像" class="user-avatar">
                  <span class="user-name">{{ userName || '用户' }}</span>
                  <i class="el-icon-arrow-down"></i>
                </div>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item v-if="isAdmin" @click="goToAdminDashboard">
                      <i class="el-icon-setting"></i>
                      <span>管理中心</span>
                    </el-dropdown-item>
                    <el-dropdown-item @click="goToUserProfile">
                      <i class="el-icon-user"></i>
                      <span>个人中心</span>
                    </el-dropdown-item>
                    <el-dropdown-item @click="handleLogout">
                      <i class="el-icon-logout"></i>
                      <span>退出登录</span>
                    </el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
          </div>
        </div>
      </div>
    </header>
    
    <!-- 主要内容区域 -->
    <main class="layout-main">
      <div class="main-content">
        <router-view />
      </div>
    </main>
    
    <!-- 底部信息 -->
    <footer class="layout-footer">
      <div class="footer-content">
        <div class="footer-links">
          <a href="#about">关于我们</a>
          <a href="#contact">联系我们</a>
          <a href="#privacy">隐私政策</a>
          <a href="#terms">服务条款</a>
        </div>
        <div class="footer-copyright">
          © 2024 教培机构平台. 保留所有权利.
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { STORAGE_KEYS, ROUTE_NAMES } from '@/config/constants'

const router = useRouter()
const route = useRoute()

const searchKeyword = ref('')
const userAvatar = ref('/images/default-avatar.jpg')
const userName = ref('')

// 计算属性
const isLoggedIn = computed(() => {
  return localStorage.getItem(STORAGE_KEYS.TOKEN) !== null
})

const isAdmin = computed(() => {
  return localStorage.getItem(STORAGE_KEYS.USER_ROLE) === 'admin'
})

// 方法
const isActive = (path: string): boolean => {
  return route.path.startsWith(path)
}

const handleSearch = () => {
  if (searchKeyword.value.trim()) {
    router.push({
      path: '/institution/list',
      query: { keyword: searchKeyword.value.trim() }
    })
  }
}

const goToLogin = () => {
  router.push({
    name: ROUTE_NAMES.LOGIN,
    query: { redirect: route.fullPath }
  })
}

const goToRegister = () => {
  router.push({
    name: ROUTE_NAMES.REGISTER
  })
}

const goToAdminDashboard = () => {
  router.push({
    name: ROUTE_NAMES.ADMIN_DASHBOARD
  })
}

const goToUserProfile = () => {
  // 跳转到用户个人中心页面
  ElMessage.info('个人中心功能待实现')
}

const handleLogout = () => {
  // 清除本地存储
  localStorage.removeItem(STORAGE_KEYS.TOKEN)
  localStorage.removeItem(STORAGE_KEYS.USER_INFO)
  localStorage.removeItem(STORAGE_KEYS.USER_ROLE)
  
  // 重置用户信息
  userName.value = ''
  
  // 跳转到登录页
  router.push({
    name: ROUTE_NAMES.LOGIN
  })
  
  ElMessage.success('退出登录成功')
}

// 生命周期
onMounted(() => {
  // 加载用户信息
  if (isLoggedIn.value) {
    const userInfoStr = localStorage.getItem(STORAGE_KEYS.USER_INFO)
    if (userInfoStr) {
      try {
        const userInfo = JSON.parse(userInfoStr)
        userName.value = userInfo.name || userInfo.username || ''
        if (userInfo.avatar) {
          userAvatar.value = userInfo.avatar
        }
      } catch (error) {
        console.error('解析用户信息失败:', error)
      }
    }
  }
})
</script>

<style scoped lang="scss">
.layout-container {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
  background-color: #f5f5f5;
}

.layout-header {
  background-color: #ffffff;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  position: sticky;
  top: 0;
  z-index: 1000;
}

.header-content {
  display: flex;
  align-items: center;
  justify-content: space-between;
  max-width: 1400px;
  margin: 0 auto;
  padding: 0 20px;
  height: 60px;
}

.logo-area {
  flex: 0 0 auto;
}

.logo {
  display: flex;
  align-items: center;
  text-decoration: none;
  color: #1890ff;
  font-size: 20px;
  font-weight: bold;
  
  i {
    margin-right: 8px;
    font-size: 24px;
  }
}

.nav-menu {
  flex: 1;
  margin: 0 40px;
}

.nav-menu ul {
  display: flex;
  list-style: none;
  margin: 0;
  padding: 0;
}

.nav-menu li {
  margin-right: 30px;
}

.nav-menu a {
  text-decoration: none;
  color: #333;
  font-size: 16px;
  padding: 8px 0;
  position: relative;
  transition: color 0.3s;
  
  &:hover {
    color: #1890ff;
  }
  
  &.active {
    color: #1890ff;
    
    &::after {
      content: '';
      position: absolute;
      bottom: 0;
      left: 0;
      width: 100%;
      height: 2px;
      background-color: #1890ff;
    }
  }
}

.user-area {
  flex: 0 0 auto;
  display: flex;
  align-items: center;
}

.search-box {
  margin-right: 20px;
  min-width: 200px;
}

.user-actions {
  display: flex;
  align-items: center;
}

.btn-login,
.btn-register {
  padding: 6px 16px;
  border: none;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s;
  margin-left: 8px;
}

.btn-login {
  background-color: transparent;
  color: #1890ff;
  border: 1px solid #1890ff;
  
  &:hover {
    background-color: #e6f7ff;
  }
}

.btn-register {
  background-color: #1890ff;
  color: white;
  
  &:hover {
    background-color: #40a9ff;
  }
}

.user-dropdown {
  cursor: pointer;
}

.user-info {
  display: flex;
  align-items: center;
  padding: 0 10px;
  height: 40px;
  
  &:hover {
    background-color: #f5f5f5;
    border-radius: 4px;
  }
}

.user-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  margin-right: 8px;
}

.user-name {
  margin-right: 8px;
  font-size: 14px;
}

.layout-main {
  flex: 1;
  max-width: 1400px;
  width: 100%;
  margin: 0 auto;
  padding: 20px;
}

.main-content {
  background-color: #ffffff;
  border-radius: 8px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.layout-footer {
  background-color: #ffffff;
  border-top: 1px solid #e8e8e8;
  padding: 20px 0;
}

.footer-content {
  max-width: 1400px;
  margin: 0 auto;
  padding: 0 20px;
  text-align: center;
}

.footer-links {
  margin-bottom: 10px;
}

.footer-links a {
  color: #666;
  text-decoration: none;
  margin: 0 15px;
  font-size: 14px;
  
  &:hover {
    color: #1890ff;
  }
}

.footer-copyright {
  color: #999;
  font-size: 14px;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .header-content {
    padding: 0 16px;
  }
  
  .nav-menu {
    margin: 0 20px;
  }
  
  .nav-menu li {
    margin-right: 20px;
  }
}

@media (max-width: 992px) {
  .nav-menu {
    display: none;
  }
  
  .search-box {
    min-width: 150px;
  }
}

@media (max-width: 768px) {
  .header-content {
    height: 50px;
  }
  
  .logo {
    font-size: 18px;
    
    i {
      font-size: 20px;
    }
  }
  
  .search-box {
    display: none;
  }
  
  .layout-main {
    padding: 10px;
  }
  
  .main-content {
    padding: 16px;
  }
}
</style>