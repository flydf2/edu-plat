<template>
  <div id="app">
    <el-container class="app-container">
      <!-- 侧边栏 -->
      <el-aside width="200px" class="app-aside">
        <div class="logo">
          <h2>Trace Service</h2>
        </div>
        <el-menu
          :default-active="$route.path"
          router
          class="app-menu"
          background-color="#1a1a1a"
          text-color="#e0e0e0"
          active-text-color="#ffffff"
        >
          <el-menu-item index="/dashboard">
            <el-icon><Monitor /></el-icon>
            <span>统计仪表板</span>
          </el-menu-item>
          <el-menu-item index="/traces">
            <el-icon><List /></el-icon>
            <span>链路列表</span>
          </el-menu-item>
          <el-menu-item index="/topology">
            <el-icon><Share /></el-icon>
            <span>服务拓扑</span>
          </el-menu-item>
          <el-menu-item index="/search">
            <el-icon><Search /></el-icon>
            <span>链路搜索</span>
          </el-menu-item>
          <el-menu-item index="/platform" @click="goToPlatform">
            <el-icon><School /></el-icon>
            <span>家教平台</span>
          </el-menu-item>
        </el-menu>
      </el-aside>

      <!-- 主内容区 -->
      <el-container class="app-main">
        <!-- 顶部导航 -->
        <el-header height="60px" class="app-header">
          <div class="header-left">
            <el-breadcrumb separator="/">
              <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
              <el-breadcrumb-item v-if="$route.meta.title">
                {{ $route.meta.title }}
              </el-breadcrumb-item>
            </el-breadcrumb>
          </div>
          <div class="header-right">
            <el-button-group>
              <el-button size="small" @click="refreshData">
                <el-icon><Refresh /></el-icon>
                刷新
              </el-button>
              <el-button size="small" @click="toggleTheme">
                <el-icon><Moon v-if="isDark" /><Sunny v-else /></el-icon>
                {{ isDark ? '浅色' : '深色' }}
              </el-button>
            </el-button-group>
          </div>
        </el-header>

        <!-- 路由视图 -->
        <el-main class="app-content">
          <router-view />
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { useRoute } from 'vue-router';
import { Monitor, List, Share, Search, Refresh, Moon, Sunny, School } from '@element-plus/icons-vue';
import { useAnalyticsStore } from '@/stores/analytics';
import { useTraceStore } from '@/stores/trace';

const route = useRoute();
const analyticsStore = useAnalyticsStore();
const traceStore = useTraceStore();

const isDark = ref(false);

// 刷新数据
const refreshData = async () => {
  try {
    await Promise.all([
      analyticsStore.refreshAllData(true),
      traceStore.fetchTraceList(true)
    ]);
  } catch (error) {
    console.error('刷新数据失败:', error);
  }
};

// 跳转到家教平台
const goToPlatform = () => {
  // 跳转到家教平台主页
  window.open('http://localhost:3000', '_blank');
};

// 切换主题
const toggleTheme = () => {
  isDark.value = !isDark.value;
  document.documentElement.classList.toggle('dark', isDark.value);
};

// 初始化
onMounted(() => {
  // 检查系统主题偏好
  const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
  isDark.value = prefersDark;
  document.documentElement.classList.toggle('dark', isDark.value);
});
</script>

<style lang="scss">
// 已在global.scss中导入variables.scss
.app-container {
  height: 100vh;
}

.app-aside {
  background-color: #1a1a1a;
  color: #e0e0e0;
  
  .logo {
    height: 60px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-bottom: 1px solid #333333;
    
    h2 {
      color: #ffffff;
      margin: 0;
      font-size: 18px;
    }
  }
  
  .app-menu {
    border-right: none;
    
    .el-menu-item {
      &:hover {
        background-color: #333333 !important;
      }
      
      &.is-active {
        background-color: #404040 !important;
      }
    }
  }
}

.app-header {
  background-color: #fff;
  border-bottom: 1px solid #e8e8e8;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  
  .header-left {
    .el-breadcrumb {
      line-height: 60px;
    }
  }
  
  .header-right {
    .el-button-group {
      .el-button {
        border-radius: 4px;
      }
    }
  }
}

.app-content {
  background-color: #f0f2f5;
  padding: 20px;
}

// 深色主题
.dark {
  .app-header {
    background-color: #1a1a1a;
    border-bottom-color: #333333;
    color: #e0e0e0;
  }
  
  .app-content {
    background-color: #0f0f0f;
    color: #e0e0e0;
  }
}

// 响应式设计
@media (max-width: 768px) {
  .app-aside {
    width: 100px !important;
    
    .logo h2 {
      font-size: 14px;
    }
  }
  
  .app-header {
    padding: 0 10px;
    
    .header-left {
      .el-breadcrumb {
        font-size: 12px;
      }
    }
  }
  
  .app-content {
    padding: 10px;
  }
}
</style>
