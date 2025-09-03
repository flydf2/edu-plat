<template>
  <div class="live-layout">
    <!-- 顶部导航 -->
    <header class="live-header">
      <div class="header-left">
        <router-link to="/live/home" class="logo">
          <el-icon><VideoCamera /></el-icon>
          <span>家教直播</span>
        </router-link>
        
        <nav class="nav-menu">
          <router-link to="/live/home" class="nav-item">
            <el-icon><House /></el-icon>
            <span>首页</span>
          </router-link>
          
          <router-link 
            v-if="authStore.canCreateLive" 
            to="/live/create" 
            class="nav-item"
          >
            <el-icon><Plus /></el-icon>
            <span>创建直播</span>
          </router-link>
          
          <router-link 
            v-if="authStore.canManageLive" 
            to="/live/manage" 
            class="nav-item"
          >
            <el-icon><Setting /></el-icon>
            <span>直播管理</span>
          </router-link>
        </nav>
      </div>
      
      <div class="header-right">
        <!-- 搜索框 -->
        <div class="search-box">
          <el-input
            v-model="searchKeyword"
            placeholder="搜索直播间..."
            :prefix-icon="Search"
            @keyup.enter="handleSearch"
            clearable
          />
        </div>
        
        <!-- 用户信息 -->
        <div v-if="authStore.isAuthenticated" class="user-info">
          <el-dropdown @command="handleUserCommand">
            <div class="user-avatar">
              <el-avatar :src="authStore.user?.avatar" :size="32">
                <el-icon><UserFilled /></el-icon>
              </el-avatar>
              <span class="username">{{ authStore.userName }}</span>
              <el-icon class="arrow-down"><ArrowDown /></el-icon>
            </div>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">
                  <el-icon><User /></el-icon>
                  个人资料
                </el-dropdown-item>
                <el-dropdown-item command="settings">
                  <el-icon><Setting /></el-icon>
                  设置
                </el-dropdown-item>
                <el-dropdown-item divided command="logout">
                  <el-icon><SwitchButton /></el-icon>
                  退出登录
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
        
        <!-- 未登录状态 -->
        <div v-else class="auth-buttons">
          <router-link to="/auth/login" class="login-btn">登录</router-link>
          <router-link to="/auth/register" class="register-btn">注册</router-link>
        </div>
      </div>
    </header>
    
    <!-- 主要内容区域 -->
    <main class="live-main">
      <router-view />
    </main>
    
    <!-- 底部信息 -->
    <footer class="live-footer">
      <div class="footer-content">
        <p>&copy; 2024 家教平台直播. All rights reserved.</p>
        <div class="footer-links">
          <a href="#">帮助中心</a>
          <a href="#">使用条款</a>
          <a href="#">隐私政策</a>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  VideoCamera, House, Plus, Setting, Search, UserFilled, 
  ArrowDown, User, SwitchButton
} from '@element-plus/icons-vue'

const router = useRouter()
const authStore = useAuthStore()
const searchKeyword = ref('')

// 搜索直播间
const handleSearch = () => {
  if (searchKeyword.value.trim()) {
    router.push({
      name: 'LiveHome',
      query: { search: searchKeyword.value.trim() }
    })
  }
}

// 用户下拉菜单操作
const handleUserCommand = async (command: string) => {
  switch (command) {
    case 'profile':
      // 跳转到个人资料页面
      ElMessage.info('个人资料功能开发中...')
      break
    case 'settings':
      // 跳转到设置页面
      ElMessage.info('设置功能开发中...')
      break
    case 'logout':
      try {
        await ElMessageBox.confirm(
          '确定要退出登录吗？',
          '退出确认',
          {
            confirmButtonText: '确定',
            cancelButtonText: '取消',
            type: 'warning',
          }
        )
        await authStore.logout()
        ElMessage.success('已退出登录')
        router.push('/auth/login')
      } catch {
        // 用户取消操作
      }
      break
  }
}
</script>

<style lang="scss" scoped>
.live-layout {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.live-header {
  height: 60px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.1);
  position: sticky;
  top: 0;
  z-index: 1000;

  .header-left {
    display: flex;
    align-items: center;
    gap: 30px;

    .logo {
      display: flex;
      align-items: center;
      gap: 8px;
      color: white;
      text-decoration: none;
      font-size: 20px;
      font-weight: 600;

      .el-icon {
        font-size: 24px;
      }
    }

    .nav-menu {
      display: flex;
      align-items: center;
      gap: 20px;

      .nav-item {
        display: flex;
        align-items: center;
        gap: 6px;
        color: white;
        text-decoration: none;
        padding: 8px 12px;
        border-radius: 6px;
        transition: all 0.3s;
        font-size: 14px;

        &:hover, &.router-link-active {
          background: rgba(255, 255, 255, 0.2);
        }

        .el-icon {
          font-size: 16px;
        }
      }
    }
  }

  .header-right {
    display: flex;
    align-items: center;
    gap: 20px;

    .search-box {
      width: 300px;

      :deep(.el-input__wrapper) {
        background: rgba(255, 255, 255, 0.9);
      }
    }

    .user-info {
      .user-avatar {
        display: flex;
        align-items: center;
        gap: 8px;
        cursor: pointer;
        padding: 4px 8px;
        border-radius: 6px;
        transition: all 0.3s;

        &:hover {
          background: rgba(255, 255, 255, 0.1);
        }

        .username {
          font-size: 14px;
          max-width: 100px;
          overflow: hidden;
          text-overflow: ellipsis;
          white-space: nowrap;
        }

        .arrow-down {
          font-size: 12px;
          opacity: 0.7;
        }
      }
    }

    .auth-buttons {
      display: flex;
      gap: 12px;

      .login-btn, .register-btn {
        padding: 8px 16px;
        border-radius: 6px;
        text-decoration: none;
        font-size: 14px;
        transition: all 0.3s;
      }

      .login-btn {
        color: white;
        border: 1px solid rgba(255, 255, 255, 0.3);

        &:hover {
          background: rgba(255, 255, 255, 0.1);
        }
      }

      .register-btn {
        color: #667eea;
        background: white;

        &:hover {
          background: #f8fafc;
        }
      }
    }
  }
}

.live-main {
  flex: 1;
  background: #f5f7fa;
}

.live-footer {
  background: #1f2937;
  color: white;
  padding: 20px 0;

  .footer-content {
    max-width: 1200px;
    margin: 0 auto;
    padding: 0 20px;
    display: flex;
    justify-content: space-between;
    align-items: center;

    p {
      margin: 0;
      font-size: 14px;
      opacity: 0.8;
    }

    .footer-links {
      display: flex;
      gap: 20px;

      a {
        color: white;
        text-decoration: none;
        font-size: 14px;
        opacity: 0.8;
        transition: opacity 0.3s;

        &:hover {
          opacity: 1;
        }
      }
    }
  }
}

// 响应式设计
@media (max-width: 768px) {
  .live-header {
    padding: 0 15px;

    .header-left {
      gap: 15px;

      .nav-menu {
        gap: 10px;

        .nav-item span {
          display: none;
        }
      }
    }

    .header-right {
      gap: 10px;

      .search-box {
        width: 200px;
      }

      .user-info .user-avatar .username {
        display: none;
      }
    }
  }

  .live-footer .footer-content {
    flex-direction: column;
    gap: 10px;
    text-align: center;
  }
}
</style>