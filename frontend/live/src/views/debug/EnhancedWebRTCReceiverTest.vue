<template>
  <div class="enhanced-webrtc-receiver-test">
    <div class="test-header">
      <h1>增强版WebRTC流接收测试</h1>
      <p>用于测试和验证WebRTC观看端点的完整信令和媒体流处理</p>
    </div>

    <div class="test-content">
      <!-- 配置面板 -->
      <div class="config-panel">
        <el-card>
          <template #header>
            <span>连接配置</span>
          </template>
          <el-form :model="connectionConfig" label-width="120px">
            <el-form-item label="房间ID">
              <el-input v-model="connectionConfig.roomId" placeholder="请输入房间ID" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="connect" :disabled="isConnected || isConnecting">连接</el-button>
              <el-button type="danger" @click="disconnect" :disabled="!isConnected">断开连接</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <!-- 视频播放器 -->
      <div class="video-panel">
        <el-card>
          <template #header>
            <span>视频播放器</span>
          </template>
          <div class="video-container">
            <video 
              ref="videoPlayerRef"
              class="video-player"
              autoplay
              muted
              controls
              v-if="isConnected && remoteStream"
            ></video>
            <div v-else class="no-stream">
              <el-icon class="stream-icon"><VideoPlay /></el-icon>
              <p v-if="!isConnected">连接后显示视频流</p>
              <p v-else>等待视频流...</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 状态面板 -->
      <div class="status-panel">
        <el-card>
          <template #header>
            <span>连接状态</span>
          </template>
          <div class="status-info">
            <el-tag :type="getConnectionStatusType()">
              {{ getConnectionStatusText() }}
            </el-tag>
            <div class="status-details">
              <p><strong>房间ID:</strong> {{ connectionConfig.roomId }}</p>
              <p><strong>WebSocket状态:</strong> {{ webSocketStatus }}</p>
              <p><strong>PeerConnection状态:</strong> {{ peerConnectionStatus }}</p>
              <p><strong>ICE连接状态:</strong> {{ iceConnectionStatus }}</p>
              <p><strong>连接时间:</strong> {{ connectionTime }}</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 日志面板 -->
      <div class="log-panel">
        <el-card>
          <template #header>
            <span>测试日志</span>
            <el-button size="small" @click="clearLogs" style="float: right;">清空日志</el-button>
          </template>
          <div class="log-container">
            <div 
              v-for="(log, index) in logs" 
              :key="index" 
              :class="['log-item', log.type]"
            >
              <span class="log-time">[{{ log.time }}]</span>
              <span class="log-message">{{ log.message }}</span>
            </div>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { VideoPlay } from '@element-plus/icons-vue'
import { EnhancedWebRTCReceiver } from '@/utils/enhancedWebRTCReceiver.js'

// 视频播放器引用
const videoPlayerRef = ref<HTMLVideoElement | null>(null)

// 响应式数据
const connectionConfig = reactive({
  roomId: '1756192783_9bf75d38'
})

const isConnected = ref(false)
const isConnecting = ref(false)
const webSocketStatus = ref('未连接')
const peerConnectionStatus = ref('未初始化')
const iceConnectionStatus = ref('未初始化')
const connectionTime = ref('')
const remoteStream = ref<MediaStream | null>(null)
const logs = ref<Array<{ time: string; message: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])

// WebRTC接收器实例
let webRtcReceiver: EnhancedWebRTCReceiver | null = null

// 添加日志
const addLog = (message: string, type: 'info' | 'success' | 'error' | 'warn' = 'info') => {
  const now = new Date()
  const time = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`
  
  logs.value.push({
    time,
    message,
    type
  })
  
  // 限制日志数量
  if (logs.value.length > 200) {
    logs.value.shift()
  }
  
  console.log(`[${time}] ${message}`)
}

// 清空日志
const clearLogs = () => {
  logs.value = []
}

// 获取连接状态类型
const getConnectionStatusType = () => {
  if (isConnected.value) {
    return 'success'
  } else if (isConnecting.value) {
    return 'warning'
  }
  return 'info'
}

// 获取连接状态文本
const getConnectionStatusText = () => {
  if (isConnected.value) {
    return '已连接'
  } else if (isConnecting.value) {
    return '连接中'
  }
  return '未连接'
}

// 连接
const connect = async () => {
  try {
    if (!connectionConfig.roomId) {
      addLog('请输入房间ID', 'error')
      ElMessage.error('请输入房间ID')
      return
    }
    
    isConnecting.value = true
    addLog(`尝试连接到房间: ${connectionConfig.roomId}`)
    
    // 创建WebRTC接收器实例
    webRtcReceiver = new EnhancedWebRTCReceiver()
    
    // 连接到观看端点
    await webRtcReceiver.connect(
      connectionConfig.roomId,
      // 消息回调
      (message) => {
        addLog(`收到消息: ${typeof message === 'object' ? message.type : message}`, 'info')
      },
      // 状态变化回调
      (status, description) => {
        addLog(`状态变化: ${status} - ${description}`, 'info')
        
        switch (status) {
          case 'connecting':
            webSocketStatus.value = '连接中'
            break
          case 'connected':
            isConnected.value = true
            isConnecting.value = false
            webSocketStatus.value = '已连接'
            connectionTime.value = new Date().toLocaleString()
            ElMessage.success('WebSocket连接已建立')
            break
          case 'disconnected':
            isConnected.value = false
            isConnecting.value = false
            webSocketStatus.value = '已断开'
            ElMessage.info('WebSocket连接已断开')
            break
          case 'error':
            isConnecting.value = false
            webSocketStatus.value = '错误'
            ElMessage.error(`连接错误: ${description}`)
            break
          case 'ice-state':
            iceConnectionStatus.value = description
            break
          case 'connection-state':
            peerConnectionStatus.value = description
            break
          case 'ended':
            ElMessage.info('流已结束')
            break
        }
      },
      // 媒体流回调
      (stream) => {
        addLog('收到远程媒体流', 'success')
        remoteStream.value = stream
        
        // 将媒体流设置到视频元素
        if (videoPlayerRef.value) {
          videoPlayerRef.value.srcObject = stream
          addLog('媒体流已附加到视频元素', 'success')
        }
      }
    )
    
    addLog('连接请求已发送', 'info')
  } catch (error: any) {
    isConnecting.value = false
    addLog(`连接失败: ${error.message}`, 'error')
    ElMessage.error(`连接失败: ${error.message}`)
  }
}

// 断开连接
const disconnect = () => {
  try {
    if (webRtcReceiver) {
      webRtcReceiver.disconnect()
      webRtcReceiver = null
    }
    
    isConnected.value = false
    isConnecting.value = false
    webSocketStatus.value = '未连接'
    peerConnectionStatus.value = '未初始化'
    iceConnectionStatus.value = '未初始化'
    connectionTime.value = ''
    remoteStream.value = null
    
    // 清理视频元素
    if (videoPlayerRef.value) {
      videoPlayerRef.value.srcObject = null
    }
    
    addLog('连接已断开', 'info')
    ElMessage.info('连接已断开')
  } catch (error: any) {
    addLog(`断开连接失败: ${error.message}`, 'error')
    ElMessage.error(`断开连接失败: ${error.message}`)
  }
}

// 组件卸载时清理资源
onUnmounted(() => {
  disconnect()
})
</script>

<style lang="scss" scoped>
.enhanced-webrtc-receiver-test {
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;
  
  .test-header {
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
  
  .test-content {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 20px;
    
    .config-panel {
      grid-column: 1 / 3;
    }
    
    .video-panel {
      .video-container {
        height: 300px;
        background: #000;
        border-radius: 8px;
        overflow: hidden;
        display: flex;
        align-items: center;
        justify-content: center;
        
        .video-player {
          width: 100%;
          height: 100%;
          object-fit: cover;
        }
        
        .no-stream {
          text-align: center;
          color: #9ca3af;
          
          .stream-icon {
            font-size: 48px;
            margin-bottom: 16px;
          }
        }
      }
    }
    
    .status-panel {
      .status-info {
        .el-tag {
          margin-bottom: 16px;
        }
        
        .status-details {
          p {
            margin: 8px 0;
            font-size: 14px;
            
            strong {
              color: #374151;
            }
          }
        }
      }
    }
    
    .log-panel {
      grid-column: 1 / 3;
      
      .log-container {
        max-height: 300px;
        overflow-y: auto;
        background: #1f2937;
        border-radius: 4px;
        padding: 12px;
        
        .log-item {
          margin-bottom: 4px;
          font-family: monospace;
          font-size: 12px;
          color: #e5e7eb;
          
          &.success {
            color: #4ade80;
          }
          
          &.error {
            color: #f87171;
          }
          
          &.warn {
            color: #fbbf24;
          }
          
          .log-time {
            color: #9ca3af;
            margin-right: 8px;
          }
        }
      }
    }
  }
}

@media (max-width: 768px) {
  .enhanced-webrtc-receiver-test {
    .test-content {
      grid-template-columns: 1fr;
      
      .config-panel,
      .log-panel {
        grid-column: 1;
      }
    }
  }
}
</style>