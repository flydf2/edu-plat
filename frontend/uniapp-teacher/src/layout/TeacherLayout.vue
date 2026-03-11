<template>
  <div class="teacher-layout">
    <!-- 顶部导航栏 -->
    <header class="header">
      <div class="header-content">
        <div class="logo">
          <h1>教师端</h1>
        </div>
        <div class="user-info">
          <div class="avatar" @click="toggleUserMenu">
            <img :src="userAvatar" alt="用户头像">
          </div>
          <div v-if="showUserMenu" class="user-menu">
            <div class="menu-item" @click="goToProfile">个人资料</div>
            <div class="menu-item" @click="logout">退出登录</div>
          </div>
        </div>
      </div>
    </header>

    <!-- 主要内容区域 -->
    <main class="main">
      <!-- 侧边导航 -->
      <aside class="sidebar">
        <nav class="nav">
          <div 
            class="nav-item" 
            :class="{ active: currentRoute === '/teacher/dashboard' }"
            @click="navigate('/teacher/dashboard')"
          >
            <div class="nav-icon">🏠</div>
            <div class="nav-text">仪表板</div>
          </div>
          <div 
            class="nav-item" 
            :class="{ active: currentRoute === '/teacher/workflow' }"
            @click="navigate('/teacher/workflow')"
          >
            <div class="nav-icon">📋</div>
            <div class="nav-text">教学全流程</div>
          </div>
          <div 
            class="nav-item" 
            :class="{ active: currentRoute === '/teacher/tasks' }"
            @click="navigate('/teacher/tasks')"
          >
            <div class="nav-icon">✏️</div>
            <div class="nav-text">任务管理</div>
          </div>
          <div 
            class="nav-item" 
            :class="{ active: currentRoute === '/teacher/orders' }"
            @click="navigate('/teacher/orders')"
          >
            <div class="nav-icon">📦</div>
            <div class="nav-text">支付订单管理</div>
          </div>
          <div 
            class="nav-item" 
            :class="{ active: currentRoute === '/teacher/applications' }"
            @click="navigate('/teacher/applications')"
          >
            <div class="nav-icon">📄</div>
            <div class="nav-text">家教订单管理</div>
          </div>

          <div 
            class="nav-item" 
            :class="{ active: currentRoute === '/teacher/interviews' }"
            @click="navigate('/teacher/interviews')"
          >
            <div class="nav-icon">🎯</div>
            <div class="nav-text">面试管理</div>
          </div>

          <div 
            class="nav-item" 
            :class="{ active: currentRoute === '/teacher/teacher-students' }"
            @click="navigate('/teacher/teacher-students')"
          >
            <div class="nav-icon">👥</div>
            <div class="nav-text">我的学生</div>
          </div>
          <div 
            class="nav-item" 
            :class="{ active: currentRoute === '/teacher/courses' }"
            @click="navigate('/teacher/courses')"
          >
            <div class="nav-icon">📚</div>
            <div class="nav-text">课程管理</div>
          </div>
          <div class="nav-divider"></div>
          <div 
            class="nav-item" 
            :class="{ active: currentRoute === '/teacher/analytics/courses' || currentRoute === '/teacher/analytics/income' }"
            @click="navigate('/teacher/analytics/courses')"
          >
            <div class="nav-icon">📊</div>
            <div class="nav-text">数据分析</div>
          </div>
          <div 
            class="nav-item" 
            :class="{ active: currentRoute === '/teacher/messages' || currentRoute === '/teacher/notifications' }"
            @click="navigate('/teacher/messages')"
          >
            <div class="nav-icon">💬</div>
            <div class="nav-text">消息通知</div>
            <div v-if="unreadMessageCount > 0" class="badge">{{ unreadMessageCount }}</div>
          </div>
          <div 
            class="nav-item" 
            :class="{ active: currentRoute === '/teacher/schedule' }"
            @click="navigate('/teacher/schedule')"
          >
            <div class="nav-icon">📅</div>
            <div class="nav-text">日程提醒</div>
          </div>
        </nav>
      </aside>

      <!-- 内容区域 -->
      <section class="content">
        <router-view v-slot="{ Component }">
          <transition name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '../store/modules/auth'
import { useUserStore } from '../store/modules/user'
import { messageApi } from '../api/message'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const userStore = useUserStore()

const showUserMenu = ref(false)
const unreadMessageCount = ref(0)

const currentRoute = computed(() => route.path)

const userAvatar = computed(() => {
  return userStore.user?.avatar || 'https://via.placeholder.com/40'
})

const toggleUserMenu = () => {
  showUserMenu.value = !showUserMenu.value
}

const navigate = (path: string) => {
  router.push(path)
}

const goToProfile = () => {
  router.push('/teacher/profile')
  showUserMenu.value = false
}

const logout = () => {
  authStore.reset()
  userStore.clearUser()
  router.push('/login')
}

const fetchUnreadMessages = async () => {
  try {
    const response = await messageApi.getTotalUnreadCount()
    unreadMessageCount.value = response.data.data.total_unread_count || 0
  } catch (error) {
    console.error('获取未读消息失败:', error)
  }
}

onMounted(() => {
  fetchUnreadMessages()
  
  // 点击外部关闭用户菜单
  document.addEventListener('click', (e) => {
    const target = e.target as HTMLElement
    if (!target.closest('.user-info')) {
      showUserMenu.value = false
    }
  })
})
</script>

<style scoped>
.teacher-layout {
  display: flex;
  flex-direction: column;
  height: 100vh;
  background-color: #f5f5f5;
}

/* 顶部导航栏 */
.header {
  background-color: #fff;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  position: sticky;
  top: 0;
  z-index: 100;
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 20px;
  height: 60px;
  max-width: 1200px;
  margin: 0 auto;
  width: 100%;
}

.logo h1 {
  font-size: 20px;
  font-weight: 600;
  color: #409eff;
  margin: 0;
}

.user-info {
  position: relative;
}

.avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  overflow: hidden;
  cursor: pointer;
}

.avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.user-menu {
  position: absolute;
  top: 50px;
  right: 0;
  background-color: #fff;
  border-radius: 4px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  min-width: 120px;
  z-index: 101;
}

.menu-item {
  padding: 10px 16px;
  cursor: pointer;
  transition: background-color 0.3s ease;
}

.menu-item:hover {
  background-color: #f5f7fa;
}

/* 主要内容区域 */
.main {
  display: flex;
  flex: 1;
  overflow: hidden;
}

/* 侧边导航 */
.sidebar {
  width: 200px;
  background-color: #fff;
  border-right: 1px solid #ebeef5;
  padding: 20px 0;
}

.nav {
  display: flex;
  flex-direction: column;
}

.nav-item {
  display: flex;
  align-items: center;
  padding: 12px 20px;
  cursor: pointer;
  transition: all 0.3s ease;
  position: relative;
}

.nav-item:hover {
  background-color: #ecf5ff;
  color: #409eff;
}

.nav-item.active {
  background-color: #ecf5ff;
  color: #409eff;
  border-right: 3px solid #409eff;
}

.nav-divider {
  height: 1px;
  background-color: #ebeef5;
  margin: 10px 0;
  width: 80%;
  align-self: center;
}

.nav-icon {
  font-size: 18px;
  margin-right: 12px;
  width: 24px;
  text-align: center;
}

.nav-text {
  font-size: 14px;
  font-weight: 500;
}

.badge {
  position: absolute;
  top: 8px;
  right: 20px;
  background-color: #f56c6c;
  color: #fff;
  font-size: 12px;
  font-weight: 600;
  padding: 1px 6px;
  border-radius: 10px;
  min-width: 20px;
  text-align: center;
}

/* 内容区域 */
.content {
  flex: 1;
  padding: 20px;
  overflow-y: auto;
  max-width: calc(100vw - 200px);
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
    width: 60px;
  }
  
  .nav-text {
    display: none;
  }
  
  .nav-icon {
    margin-right: 0;
  }
  
  .content {
    max-width: calc(100vw - 60px);
    padding: 12px;
  }
  
  .header-content {
    padding: 0 12px;
  }
  
  .logo h1 {
    font-size: 18px;
  }
}
</style>