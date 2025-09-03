<template>
  <div id="app">
    <router-view />
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useAuthStore } from '@/store/modules/auth'

const authStore = useAuthStore()

onMounted(() => {
  // 应用初始化时检查认证状态
  console.log('直播应用启动，认证状态:', authStore.isAuthenticated)
})
</script>

<style lang="scss">
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

html, body {
  height: 100%;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Hiragino Sans GB', 
    'Microsoft YaHei', 'Helvetica Neue', Helvetica, Arial, sans-serif;
  background-color: #f5f7fa;
}

#app {
  height: 100%;
}

// 直播应用专用样式
.live-container {
  height: 100vh;
  display: flex;
  flex-direction: column;
}

.live-header {
  height: 60px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  display: flex;
  align-items: center;
  padding: 0 20px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.1);
}

.live-main {
  flex: 1;
  display: flex;
  overflow: hidden;
}

// 视频播放器容器
.video-container {
  position: relative;
  background: #000;
  
  .video-player {
    width: 100%;
    height: 100%;
  }
}

// 聊天区域
.chat-container {
  width: 300px;
  background: white;
  border-left: 1px solid #e0e0e0;
  display: flex;
  flex-direction: column;
}

// 响应式设计
@media (max-width: 768px) {
  .live-main {
    flex-direction: column;
  }
  
  .chat-container {
    width: 100%;
    height: 200px;
    border-left: none;
    border-top: 1px solid #e0e0e0;
  }
}
</style>