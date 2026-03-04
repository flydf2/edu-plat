<template>
  <template v-if="isAuthRoute(route.path)">
    <router-view v-slot="{ Component }">
      <transition name="fade" mode="out-in">
        <component :is="Component" />
      </transition>
    </router-view>
  </template>
  <template v-else>
    <div class="layout-container">
      <!-- 侧边栏 -->
      <aside class="sidebar" :class="{ collapsed: sidebarCollapsed }">
        <div class="sidebar-header">
          <h2 v-if="!sidebarCollapsed">教师管理系统</h2>
        </div>
        <nav class="sidebar-menu">
          <el-menu
            :default-active="activeMenu"
            class="el-menu-vertical-demo"
            @select="handleMenuSelect"
          >
            <el-menu-item index="/teacher/dashboard">
              <el-icon><House /></el-icon>
              <span v-if="!sidebarCollapsed">仪表板</span>
            </el-menu-item>
            <el-menu-item index="/teacher/workflow">
              <el-icon><Operation /></el-icon>
              <span v-if="!sidebarCollapsed">教学全流程</span>
            </el-menu-item>
            <el-menu-item index="/teacher/tasks">
              <el-icon><Tickets /></el-icon>
              <span v-if="!sidebarCollapsed">任务管理</span>
            </el-menu-item>
            <el-menu-item index="/teacher/orders">
              <el-icon><ShoppingCart /></el-icon>
              <span v-if="!sidebarCollapsed">接单管理</span>
            </el-menu-item>
            <el-menu-item index="/teacher/applications">
              <el-icon><Document /></el-icon>
              <span v-if="!sidebarCollapsed">申请管理</span>
            </el-menu-item>
            <el-menu-item index="/teacher/transactions">
              <el-icon><Money /></el-icon>
              <span v-if="!sidebarCollapsed">交易管理</span>
            </el-menu-item>
            <el-menu-item index="/teacher/interviews">
              <el-icon><ChatLineRound /></el-icon>
              <span v-if="!sidebarCollapsed">面试管理</span>
            </el-menu-item>
            <el-menu-item index="/teacher/students">
              <el-icon><User /></el-icon>
              <span v-if="!sidebarCollapsed">学生管理</span>
            </el-menu-item>
            <el-menu-item index="/teacher/courses">
              <el-icon><Collection /></el-icon>
              <span v-if="!sidebarCollapsed">课程管理</span>
            </el-menu-item>
            <el-sub-menu index="analytics">
              <template #title>
                <el-icon><DataAnalysis /></el-icon>
                <span v-if="!sidebarCollapsed">数据分析</span>
              </template>
              <el-menu-item index="/teacher/analytics/courses"><span v-if="!sidebarCollapsed">课程分析</span></el-menu-item>
              <el-menu-item index="/teacher/analytics/income"><span v-if="!sidebarCollapsed">收入统计</span></el-menu-item>
            </el-sub-menu>
            <el-sub-menu index="profile">
              <template #title>
                <el-icon><UserFilled /></el-icon>
                <span v-if="!sidebarCollapsed">个人管理</span>
              </template>
              <el-menu-item index="/teacher/profile"><span v-if="!sidebarCollapsed">个人资料</span></el-menu-item>
              <el-menu-item index="/teacher/profile/settings"><span v-if="!sidebarCollapsed">个人设置</span></el-menu-item>
              <el-menu-item index="/teacher/profile/certification"><span v-if="!sidebarCollapsed">教师认证</span></el-menu-item>
            </el-sub-menu>
            <el-sub-menu index="message">
              <template #title>
                <el-icon><Message /></el-icon>
                <span v-if="!sidebarCollapsed">消息通知</span>
              </template>
              <el-menu-item index="/teacher/messages"><span v-if="!sidebarCollapsed">消息中心</span></el-menu-item>
              <el-menu-item index="/teacher/notifications"><span v-if="!sidebarCollapsed">通知管理</span></el-menu-item>
            </el-sub-menu>
            <el-menu-item index="/teacher/schedule">
              <el-icon><Calendar /></el-icon>
              <span v-if="!sidebarCollapsed">日程提醒</span>
            </el-menu-item>
          </el-menu>
        </nav>
      </aside>
      
      <!-- 主内容区域 -->
      <main class="main-content">
        <!-- 顶部导航栏 -->
        <header class="top-nav">
          <div class="nav-left">
            <el-button link @click="toggleSidebar" class="menu-toggle">
              <el-icon><Menu /></el-icon>
            </el-button>
          </div>
          <div class="nav-right">
            <el-dropdown>
              <span class="user-dropdown">
                <el-avatar size="small" :src="userAvatar"></el-avatar>
                <span class="user-name">{{ userName }}</span>
                <el-icon class="el-icon--right"><ArrowDown /></el-icon>
              </span>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item @click="navigateTo('/teacher/profile')">个人资料</el-dropdown-item>
                  <el-dropdown-item @click="navigateTo('/teacher/profile/settings')">设置</el-dropdown-item>
                  <el-dropdown-item divided @click="handleLogout">退出登录</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </header>
        
        <!-- 页面内容 -->
        <div class="page-content">
          <router-view v-slot="{ Component }">
            <transition name="fade" mode="out-in">
              <component :is="Component" />
            </transition>
          </router-view>
        </div>
      </main>
    </div>
  </template>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '../store/modules/auth'
import { useUserStore } from '../store/modules/user'
import { House, Operation, Tickets, ShoppingCart, Document, Money, ChatLineRound, User, Collection, DataAnalysis, UserFilled, Message, Calendar, Menu, ArrowDown } from '@element-plus/icons-vue'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const userStore = useUserStore()

// 检查是否为认证路由（登录、注册）
const isAuthRoute = (path: string) => {
  return path === '/login' || path === '/register'
}

const sidebarCollapsed = ref(false)
const userAvatar = ref('https://via.placeholder.com/40')
const userName = ref('教师用户')

// 计算当前激活的菜单
const activeMenu = computed(() => {
  return route.path
})

// 处理菜单选择
const handleMenuSelect = (key: string) => {
  router.push(key)
}

// 切换侧边栏
const toggleSidebar = () => {
  sidebarCollapsed.value = !sidebarCollapsed.value
}

// 导航到指定页面
const navigateTo = (path: string) => {
  router.push(path)
}

// 退出登录
const handleLogout = () => {
  authStore.reset()
  userStore.clearUser()
  router.push('/login')
}

// 页面加载时获取用户信息
onMounted(() => {
  if (userStore.user) {
    userName.value = userStore.user.name
    if (userStore.user.avatar) {
      userAvatar.value = userStore.user.avatar
    }
  }
})
</script>

<style scoped>
.layout-container {
  display: flex;
  height: 100vh;
  overflow: hidden;
}

/* 侧边栏 */
.sidebar {
  width: 240px;
  background-color: #304156;
  color: #fff;
  transition: width 0.3s ease, transform 0.3s ease;
  overflow-y: auto;
  z-index: 1000;
}

.sidebar.collapsed {
  width: 80px;
}

.sidebar-header {
  padding: 20px;
  border-bottom: 1px solid #40546b;
  display: flex;
  align-items: center;
  justify-content: center;
}

.sidebar-header h2 {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
}

.sidebar-menu {
  padding: 20px 0;
}

.el-menu-vertical-demo {
  background-color: transparent;
  border-right: none;
}

.el-menu-vertical-demo .el-menu-item {
  color: #c0c4cc;
  height: 50px;
  line-height: 50px;
  margin: 0 10px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.el-menu-vertical-demo .el-menu-item:hover {
  background-color: rgba(255, 255, 255, 0.1);
  color: #fff;
}

.el-menu-vertical-demo .el-menu-item.is-active {
  background-color: #409eff;
  color: #fff;
}

.el-menu-vertical-demo .el-sub-menu__title {
  color: #c0c4cc;
  height: 50px;
  line-height: 50px;
  margin: 0 10px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.el-menu-vertical-demo .el-sub-menu__title:hover {
  background-color: rgba(255, 255, 255, 0.1);
  color: #fff;
}

/* 主内容区域 */
.main-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  background-color: #f5f7fa;
  overflow: hidden;
}

/* 顶部导航栏 */
.top-nav {
  height: 60px;
  background-color: #fff;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 15px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.nav-left .menu-toggle {
  font-size: 20px;
  margin-right: 15px;
}

.user-dropdown {
  display: flex;
  align-items: center;
  cursor: pointer;
  padding: 8px 12px;
  border-radius: 20px;
  transition: background-color 0.3s ease;
}

.user-dropdown:hover {
  background-color: #f0f2f5;
}

.user-name {
  margin: 0 10px;
  font-size: 14px;
  font-weight: 500;
  display: none;
}

/* 页面内容 */
.page-content {
  flex: 1;
  overflow-y: auto;
  padding: 15px;
}

/* 过渡动画 */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .sidebar {
    position: fixed;
    left: 0;
    top: 0;
    height: 100vh;
    transform: translateX(-100%);
    z-index: 1000;
  }
  
  .sidebar.collapsed {
    transform: translateX(0);
  }
  
  .main-content {
    margin-left: 0;
    width: 100%;
  }
  
  .user-name {
    display: none;
  }
  
  .page-content {
    padding: 10px;
  }
  
  .top-nav {
    padding: 0 10px;
  }
  
  .el-menu-vertical-demo .el-menu-item,
  .el-menu-vertical-demo .el-sub-menu__title {
    justify-content: center;
  }
  
  .el-menu-vertical-demo .el-menu-item span,
  .el-menu-vertical-demo .el-sub-menu__title span {
    display: none;
  }
  
  .el-menu-vertical-demo .el-menu-item {
    padding: 0;
  }
  
  .el-menu-vertical-demo .el-sub-menu__title {
    padding: 0;
  }
}

/* 移动端优化 */
@media (max-width: 480px) {
  .sidebar.collapsed {
    width: 70px;
  }
  
  .el-menu-vertical-demo .el-menu-item,
  .el-menu-vertical-demo .el-sub-menu__title {
    height: 45px;
    line-height: 45px;
  }
  
  .top-nav {
    height: 50px;
  }
  
  .page-content {
    padding: 8px;
  }
  
  .layout-container {
    overflow-x: hidden;
  }
}
</style>