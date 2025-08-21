<template>
  <div class="teacher-layout">
    <!-- 顶部导航栏 -->
    <header class="navbar">
      <div class="logo">
        <router-link to="/home">家教平台</router-link>
        -
        <router-link to="/teacher">教师中心</router-link>

      </div>
      <nav class="main-nav">
        <ul>
          <!-- 📊 仪表板 -->
          <li class="nav-group">
            <div class="nav-group-title" @click="toggleNavGroup('dashboard')">仪表板</div>
            <div class="nav-group-content" :class="{ 'show': activeNavGroup === 'dashboard' }">
              <router-link to="/teacher/dashboard">教师仪表板</router-link>
            </div>
          </li>

          <!-- 📚 任务管理 -->
          <li class="nav-group">
            <div class="nav-group-title" @click="toggleNavGroup('tasks')">任务管理</div>
            <div class="nav-group-content" :class="{ 'show': activeNavGroup === 'tasks' }">
              <router-link to="/teacher/tasks">我的任务</router-link>
              <router-link to="/teacher/tasks/create">发布任务</router-link>
              <router-link to="/teacher/tasks/:id/edit">编辑任务</router-link>
              <router-link to="/teacher/tasks/:id">任务详情</router-link>
            </div>
          </li>

          <!-- 💼 接单管理 -->
          <li class="nav-group">
            <div class="nav-group-title" @click="toggleNavGroup('orders')">接单管理</div>
            <div class="nav-group-content" :class="{ 'show': activeNavGroup === 'orders' }">
              <router-link to="/teacher/orders">接单管理</router-link>
              <router-link to="/teacher/orders/:id">接单详情</router-link>
            </div>
          </li>

          <!-- 📋 申请管理 -->
          <li class="nav-group">
            <div class="nav-group-title" @click="toggleNavGroup('applications')">申请管理</div>
            <div class="nav-group-content" :class="{ 'show': activeNavGroup === 'applications' }">
              <router-link to="/teacher/applications">申请管理</router-link>
            </div>
          </li>

          <!-- 💰 交易管理 -->
          <li class="nav-group">
            <div class="nav-group-title" @click="toggleNavGroup('transactions')">交易管理</div>
            <div class="nav-group-content" :class="{ 'show': activeNavGroup === 'transactions' }">
              <router-link to="/teacher/transactions">教学交易</router-link>
              <router-link to="/teacher/transaction-complete/:id">交易完成确认</router-link>
              <router-link to="/teacher/transaction-control">交易控制</router-link>
            </div>
          </li>

          <!-- 👥 面试管理 -->
          <li class="nav-group">
            <div class="nav-group-title" @click="toggleNavGroup('interviews')">面试管理</div>
            <div class="nav-group-content" :class="{ 'show': activeNavGroup === 'interviews' }">
              <router-link to="/teacher/interviews">面试安排</router-link>
            </div>
          </li>

          <!-- 👨‍🎓 学生管理 -->
          <li class="nav-group">
            <div class="nav-group-title" @click="toggleNavGroup('students')">学生管理</div>
            <div class="nav-group-content" :class="{ 'show': activeNavGroup === 'students' }">
              <router-link to="/teacher/students">学生列表</router-link>
              <router-link to="/teacher/students/:id">学生详情</router-link>
            </div>
          </li>

          <!-- 📖 课程管理 -->
          <li class="nav-group">
            <div class="nav-group-title" @click="toggleNavGroup('courses')">课程管理</div>
            <div class="nav-group-content" :class="{ 'show': activeNavGroup === 'courses' }">
              <router-link to="/teacher/courses">课程列表</router-link>
              <router-link to="/teacher/courses/create">创建课程</router-link>
              <router-link to="/teacher/courses/new/content">创建课程内容</router-link>
            </div>
          </li>

          <!-- 📊 数据分析 -->
          <li class="nav-group">
            <div class="nav-group-title" @click="toggleNavGroup('analytics')">数据分析</div>
            <div class="nav-group-content" :class="{ 'show': activeNavGroup === 'analytics' }">
              <router-link to="/teacher/analytics">课程分析</router-link>
              <router-link to="/teacher/earnings">收入统计</router-link>
            </div>
          </li>

          <!-- 👤 个人管理 -->
          <li class="nav-group">
            <div class="nav-group-title" @click="toggleNavGroup('profile')">个人管理</div>
            <div class="nav-group-content" :class="{ 'show': activeNavGroup === 'profile' }">
              <router-link to="/teacher/profile">个人资料</router-link>
              <router-link to="/teacher/profile-setup">个人资料设置</router-link>
              <router-link to="/teacher/certification">教师认证</router-link>
            </div>
          </li>

          <!-- 💬 消息通知 -->
          <li class="nav-group">
            <div class="nav-group-title" @click="toggleNavGroup('messages')">消息通知</div>
            <div class="nav-group-content" :class="{ 'show': activeNavGroup === 'messages' }">
              <router-link to="/teacher/messages">消息中心</router-link>
              <router-link to="/teacher/notifications">通知管理</router-link>
            </div>
          </li>

          <!-- 📅 日程提醒 -->
          <li class="nav-group">
            <div class="nav-group-title" @click="toggleNavGroup('reminder')">日程提醒</div>
            <div class="nav-group-content" :class="{ 'show': activeNavGroup === 'reminder' }">
              <router-link to="/teacher/reminder">日程提醒</router-link>
            </div>
          </li>

          <!-- 🎯 社交互动 -->
          <li class="nav-group">
            <div class="nav-group-title" @click="toggleNavGroup('social')">社交互动</div>
            <div class="nav-group-content" :class="{ 'show': activeNavGroup === 'social' }">
              <router-link to="/teacher/collects">我的收藏</router-link>
              <router-link to="/teacher/likes">我的点赞</router-link>
              <router-link to="/teacher/relations/follows">我的关注</router-link>
              <router-link to="/teacher/relations/blocks">黑名单管理</router-link>
            </div>
          </li>
        </ul>
      </nav>
      <div class="user-menu">
        <div class="avatar" @click="toggleDropdown">
          <img :src="userInfo.avatar || 'https://picsum.photos/40/40'" alt="用户头像">
        </div>
        <div class="dropdown-menu" v-if="dropdownOpen">
          <router-link to="/teacher/profile">个人资料</router-link>
          <a href="#" @click="logout">退出登录</a>
        </div>
      </div>
    </header>

    <!-- 主内容区域 -->
    <main class="content">
      <router-view />
    </main>

    <!-- 活动侧边栏 -->
    <ActivitySidebar />

    <!-- 页脚 -->
    <footer class="footer">
      <p>© 2023 家教平台 版权所有</p>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import ActivitySidebar from '@/components/Common/ActivitySidebar.vue'

declare interface UserInfo {
  avatar: string
  name: string
}

const router = useRouter()
const dropdownOpen = ref(false)
const userInfo = reactive<UserInfo>({
  avatar: '',
  name: '教师用户'
})
// 新增：用于控制导航组的显示状态
const activeNavGroup = ref<string | null>(null)

// 切换下拉菜单
const toggleDropdown = () => {
  dropdownOpen.value = !dropdownOpen.value
}

// 退出登录
const logout = () => {
  // 实际应用中，这里应该清除token和用户信息
  ElMessage.success('退出登录成功')
  localStorage.removeItem('token')
  localStorage.setItem('auth', '')
  localStorage.removeItem('userInfo')
  sessionStorage.remove('auth')
  userInfo.avatar = ''
  userInfo.name = '教师用户'
  router.push('/teacher/login')
}

// 新增：切换导航组的显示状态
const toggleNavGroup = (groupName: string) => {
  if (activeNavGroup.value === groupName) {
    activeNavGroup.value = null
  } else {
    activeNavGroup.value = groupName
  }
}

// 点击其他区域关闭下拉菜单和导航组
const handleClickOutside = (event: MouseEvent) => {
  const target = event.target as HTMLElement
  if (!target.closest('.user-menu') && !target.closest('.nav-group-title')) {
    dropdownOpen.value = false
  }
}

document.addEventListener('click', handleClickOutside)

// 组件卸载时移除事件监听
onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style lang="scss" scoped>
.teacher-layout {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
}

.navbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background-color: #1f883d;
  color: white;
  padding: 0 20px;
  height: 60px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);

  .logo {
    font-size: 1.5rem;
    font-weight: bold;

    a {
      color: white;
      text-decoration: none;
    }
  }

  .main-nav {
    ul {
      display: flex;
      list-style: none;
      gap: 20px;
      margin: 0;
      padding: 0;

      .nav-group {
        position: relative;
        cursor: pointer;

        .nav-group-title {
          color: white;
          text-decoration: none;
          padding: 8px 12px;
          border-radius: 4px;
          transition: background-color 0.3s;
          font-size: 0.95rem;
          white-space: nowrap;

          &:hover {
            background-color: rgba(255, 255, 255, 0.2);
          }
        }

        .nav-group-content {
          position: absolute;
          top: 100%;
          left: 0;
          background-color: white;
          color: #333;
          border-radius: 4px;
          box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
          min-width: 150px;
          z-index: 100;
          display: none;
          margin-top: 5px;
          opacity: 0;
          transform: translateY(-10px);
          transition: opacity 0.3s ease, transform 0.3s ease, display 0.3s step-end;
        }

        // 改进1：添加延迟，让子菜单在鼠标离开后保持显示一段时间
        &:hover .nav-group-content,
        // 改进2：添加show类，通过点击控制显示/隐藏
        .nav-group-content.show {
          display: block;
          opacity: 1;
          transform: translateY(0);
          transition: opacity 0.3s ease, transform 0.3s ease, display 0.3s step-start;
        }

        .nav-group-content a {
          display: block;
          padding: 10px 15px;
          color: #333;
          text-decoration: none;
          transition: background-color 0.3s;
          white-space: nowrap;

          &:hover {
            background-color: #f5f5f5;
          }
        }
      }
    }
  }

  .user-menu {
    position: relative;

    .avatar {
      width: 40px;
      height: 40px;
      border-radius: 50%;
      overflow: hidden;
      cursor: pointer;

      img {
        width: 100%;
        height: 100%;
        object-fit: cover;
      }
    }

    .dropdown-menu {
      position: absolute;
      right: 0;
      top: 50px;
      background-color: white;
      color: #333;
      border-radius: 4px;
      box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
      min-width: 150px;
      z-index: 100;

      a {
        display: block;
        padding: 10px 15px;
        color: #333;
        text-decoration: none;
        transition: background-color 0.3s;

        &:hover {
          background-color: #f5f5f5;
        }
      }
    }
  }
}

.content {
  flex: 1;
  padding: 20px;
  background-color: #f5f7fa;
}

.footer {
  text-align: center;
  padding: 20px;
  background-color: #f0f0f0;
  color: #666;
}
</style>