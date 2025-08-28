<template>
  <div class="test-navigation">
    <div class="nav-header">
      <h1>测试页面导航</h1>
      <p>所有可用的测试和调试页面，方便快速访问</p>
    </div>

    <div class="nav-content">
      <!-- 核心功能测试 -->
      <el-card class="nav-section">
        <template #header>
          <span class="section-title">
            <el-icon><Monitor /></el-icon>
            核心功能测试
          </span>
        </template>
        <div class="nav-grid">
          <el-button 
            type="primary" 
            @click="$router.push('/api-debug')"
            class="nav-button"
          >
            <el-icon><Connection /></el-icon>
            API调试
          </el-button>
        </div>
      </el-card>

      <!-- 推流功能测试 -->
      <el-card class="nav-section">
        <template #header>
          <span class="section-title">
            <el-icon><VideoCamera /></el-icon>
            推流功能测试
          </span>
        </template>
        <div class="nav-grid">
          <el-button 
            type="success" 
            @click="$router.push('/improved-realtime-rtmp-stream-test')"
            class="nav-button"
          >
            <el-icon><VideoPlay /></el-icon>
            改进的实时RTMP推流测试
          </el-button>
          
          <el-button 
            type="success" 
            @click="$router.push('/websocket-v2-stream-test')"
            class="nav-button"
          >
            <el-icon><Connection /></el-icon>
            WebSocket v2推流测试
          </el-button>
        </div>
      </el-card>

      <!-- 观看功能测试 -->
      <el-card class="nav-section">
        <template #header>
          <span class="section-title">
            <el-icon><View /></el-icon>
            观看功能测试
          </span>
        </template>
        <div class="nav-grid">
          <el-button 
            type="warning" 
            @click="$router.push('/websocket-v2-viewer-test')"
            class="nav-button"
          >
            <el-icon><VideoPlay /></el-icon>
            WebSocket v2观看测试
          </el-button>
          
          <el-button 
            type="warning" 
            @click="$router.push('/websocket-watcher-test')"
            class="nav-button"
          >
            <el-icon><View /></el-icon>
            WebSocket观看测试
          </el-button>
        </div>
      </el-card>

      <!-- WebSocket功能测试 -->
      <el-card class="nav-section">
        <template #header>
          <span class="section-title">
            <el-icon><Connection /></el-icon>
            WebSocket功能测试
          </span>
        </template>
        <div class="nav-grid">
          <el-button 
            type="info" 
            @click="$router.push('/websocket-v2-test')"
            class="nav-button"
          >
            <el-icon><Connection /></el-icon>
            WebSocket v2完整功能测试
          </el-button>
          
          <el-button 
            type="info" 
            @click="$router.push('/websocket-v2-general-test')"
            class="nav-button"
          >
            <el-icon><Connection /></el-icon>
            WebSocket v2通用测试
          </el-button>
        </div>
      </el-card>

      <!-- 诊断和分析工具 -->
      <el-card class="nav-section">
        <template #header>
          <span class="section-title">
            <el-icon><Tools /></el-icon>
            诊断和分析工具
          </span>
        </template>
        <div class="nav-grid">
          <el-button 
            type="danger" 
            @click="$router.push('/enhanced-stream-receiver-diagnostics')"
            class="nav-button"
          >
            <el-icon><Monitor /></el-icon>
            增强版视频流接收诊断
          </el-button>
          
          <el-button 
            type="danger" 
            @click="$router.push('/enhanced-webrtc-receiver-test')"
            class="nav-button"
          >
            <el-icon><VideoPlay /></el-icon>
            增强版WebRTC流接收测试
          </el-button>
        </div>
      </el-card>

      <!-- 快速操作 -->
      <el-card class="nav-section">
        <template #header>
          <span class="section-title">
            <el-icon><Operation /></el-icon>
            快速操作
          </span>
        </template>
        <div class="nav-grid">
          <el-button 
            type="primary" 
            @click="openAllTests"
            class="nav-button"
          >
            <el-icon><Open /></el-icon>
            在新标签页打开所有测试
          </el-button>
          
          <el-button 
            type="success" 
            @click="copyAllUrls"
            class="nav-button"
          >
            <el-icon><CopyDocument /></el-icon>
            复制所有测试页面URL
          </el-button>
        </div>
      </el-card>
    </div>

    <!-- 页面状态信息 -->
    <div class="page-status">
      <el-card>
        <template #header>
          <span>页面状态信息</span>
        </template>
        <div class="status-grid">
          <div class="status-item">
            <strong>可用测试页面:</strong> {{ totalTestPages }}
          </div>
          <div class="status-item">
            <strong>已配置路由:</strong> {{ configuredRoutes }}
          </div>
          <div class="status-item">
            <strong>环境:</strong> {{ isDevelopment ? '开发环境' : '生产环境' }}
          </div>
          <div class="status-item">
            <strong>最后更新:</strong> {{ lastUpdateTime }}
          </div>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { 
  Monitor, 
  Connection, 
  VideoPlay, 
  User, 
  VideoCamera, 
  View, 
  Tools, 
  Operation, 
  Open, 
  CopyDocument 
} from '@element-plus/icons-vue'

// 响应式数据
const totalTestPages = ref(0)
const configuredRoutes = ref(0)
const lastUpdateTime = ref('')

// 计算属性
const isDevelopment = computed(() => import.meta.env.DEV)

// 测试页面配置
const testPages = [
  { name: 'API调试', path: '/api-debug', icon: 'Connection' },
  { name: '改进的实时RTMP推流测试', path: '/improved-realtime-rtmp-stream-test', icon: 'VideoPlay' },
  { name: 'WebSocket v2推流测试', path: '/websocket-v2-stream-test', icon: 'Connection' },
  { name: 'WebSocket v2观看测试', path: '/websocket-v2-viewer-test', icon: 'VideoPlay' },
  { name: 'WebSocket观看测试', path: '/websocket-watcher-test', icon: 'View' },
  { name: 'WebSocket v2完整功能测试', path: '/websocket-v2-test', icon: 'Connection' },
  { name: 'WebSocket v2通用测试', path: '/websocket-v2-general-test', icon: 'Connection' },
  { name: '增强版视频流接收诊断', path: '/enhanced-stream-receiver-diagnostics', icon: 'Monitor' },
  { name: '增强版WebRTC流接收测试', path: '/enhanced-webrtc-receiver-test', icon: 'VideoPlay' }
]

// 在新标签页打开所有测试
const openAllTests = () => {
  try {
    testPages.forEach(page => {
      const url = `${window.location.origin}${page.path}`
      window.open(url, '_blank')
    })
    ElMessage.success(`已在新标签页打开 ${testPages.length} 个测试页面`)
  } catch (error: any) {
    ElMessage.error(`打开测试页面失败: ${error.message}`)
  }
}

// 复制所有测试页面URL
const copyAllUrls = async () => {
  try {
    const urls = testPages.map(page => `${window.location.origin}${page.path}`).join('\n')
    await navigator.clipboard.writeText(urls)
    ElMessage.success('已复制所有测试页面URL到剪贴板')
  } catch (error: any) {
    ElMessage.error(`复制URL失败: ${error.message}`)
  }
}

// 组件挂载时初始化
onMounted(() => {
  totalTestPages.value = testPages.length
  configuredRoutes.value = testPages.length
  
  // 设置最后更新时间
  const now = new Date()
  lastUpdateTime.value = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')} ${String(now.getHours()).padStart(2, '0')}:${String(now.getMinutes()).padStart(2, '0')}`
})
</script>

<style lang="scss" scoped>
.test-navigation {
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;
  
  .nav-header {
    text-align: center;
    margin-bottom: 30px;
    
    h1 {
      color: #1f2937;
      margin-bottom: 8px;
    }
    
    p {
      color: #6b7280;
    }
  }
  
  .nav-content {
    display: grid;
    gap: 20px;
    margin-bottom: 30px;
    
    .nav-section {
      .section-title {
        display: flex;
        align-items: center;
        gap: 8px;
        font-weight: 600;
        color: #374151;
      }
      
      .nav-grid {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
        gap: 12px;
        
        .nav-button {
          height: 60px;
          display: flex;
          flex-direction: column;
          align-items: center;
          justify-content: center;
          gap: 8px;
          font-size: 14px;
          
          .el-icon {
            font-size: 20px;
          }
        }
      }
    }
  }
  
  .page-status {
    .status-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
      gap: 16px;
      
      .status-item {
        padding: 12px;
        background: #f9fafb;
        border-radius: 6px;
        text-align: center;
        
        strong {
          color: #374151;
        }
      }
    }
  }
}

@media (max-width: 768px) {
  .test-navigation {
    .nav-content {
      .nav-section {
        .nav-grid {
          grid-template-columns: 1fr;
        }
      }
    }
    
    .page-status {
      .status-grid {
        grid-template-columns: 1fr;
      }
    }
  }
}
</style>
