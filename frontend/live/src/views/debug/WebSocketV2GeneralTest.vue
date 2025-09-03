<template>
  <div class="websocket-v2-general-test">
    <div class="test-header">
      <h1>WebSocket v2 通用测试</h1>
      <p>用于测试和验证WebSocket v2通用API</p>
    </div>

    <div class="test-content">
      <!-- 配置面板 -->
      <div class="config-panel">
        <el-card>
          <template #header>
            <span>连接配置</span>
          </template>
          <el-form :model="config" label-width="120px">
            <el-form-item label="连接类型">
              <el-select v-model="config.connectionType" placeholder="请选择连接类型">
                <el-option label="通用连接" value="general" />
                <el-option label="推流连接" value="publish" />
                <el-option label="观看连接" value="watch" />
              </el-select>
            </el-form-item>
            <el-form-item label="房间ID" v-if="config.connectionType === 'watch'">
              <el-input v-model="config.roomId" placeholder="请输入房间ID" />
            </el-form-item>
            <el-form-item label="推流密钥" v-if="config.connectionType === 'publish'">
              <el-input v-model="config.streamKey" placeholder="请输入推流密钥" />
            </el-form-item>
            <el-form-item label="消息类型">
              <el-select v-model="config.messageType" placeholder="请选择消息类型">
                <el-option label="初始化" value="init" />
                <el-option label="开始" value="start" />
                <el-option label="停止" value="stop" />
                <el-option label="心跳" value="ping" />
                <el-option label="RTMP推流开始" value="rtmp_push_start" />
                <el-option label="RTMP推流停止" value="rtmp_push_stop" />
                <el-option label="WebRTC推流开始" value="webrtc_push_start" />
                <el-option label="WebRTC推流停止" value="webrtc_push_stop" />
              </el-select>
            </el-form-item>
            <el-form-item label="自定义消息">
              <el-input 
                v-model="config.customMessage" 
                type="textarea" 
                placeholder='请输入自定义JSON消息，例如: {"type": "init"}'
                :rows="3"
              />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="connect" :disabled="isConnected">连接</el-button>
              <el-button type="danger" @click="disconnect" :disabled="!isConnected">断开</el-button>
              <el-button type="success" @click="sendMessage">发送消息</el-button>
              <el-button type="warning" @click="sendHeartbeat" :disabled="!isConnected">发送心跳</el-button>
            </el-form-item>
          </el-form>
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
              <p><strong>WebSocket URL:</strong> {{ wsUrl }}</p>
              <p><strong>连接状态:</strong> {{ connectionStatus }}</p>
              <p><strong>最后发送:</strong> {{ lastSentMessage }}</p>
              <p><strong>最后接收:</strong> {{ lastReceivedMessage }}</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 消息面板 -->
      <div class="message-panel">
        <el-card>
          <template #header>
            <span>WebSocket消息</span>
            <el-button size="small" @click="clearMessages" style="float: right;">清空消息</el-button>
          </template>
          <div class="message-container">
            <div 
              v-for="(message, index) in messages" 
              :key="index" 
              :class="['message-item', message.type]"
            >
              <span class="message-time">[{{ message.time }}]</span>
              <span class="message-content">{{ message.content }}</span>
            </div>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onUnmounted, computed } from 'vue'
import { ElMessage } from 'element-plus'

// 响应式数据
const config = reactive({
  connectionType: 'general',
  roomId: '1756192783_9bf75d38',
  streamKey: '10_1e76d60919da9f2b41421ff38c9d1511',
  messageType: 'init',
  customMessage: ''
})

const isConnected = ref(false)
const wsUrl = ref('')
const connectionStatus = ref('未连接')
const lastSentMessage = ref('')
const lastReceivedMessage = ref('')
const messages = ref<Array<{ time: string; content: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])

// WebSocket实例
let ws: WebSocket | null = null

// 添加消息
const addMessage = (content: string, type: 'info' | 'success' | 'error' | 'warn' = 'info') => {
  const now = new Date()
  const time = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`
  
  messages.value.push({
    time,
    content,
    type
  })
  
  // 限制消息数量
  if (messages.value.length > 100) {
    messages.value.shift()
  }
  
  console.log(`[${time}] ${content}`)
}

// 清空消息
const clearMessages = () => {
  messages.value = []
}

// 获取连接状态类型
const getConnectionStatusType = () => {
  if (isConnected.value) {
    return 'success'
  }
  return 'info'
}

// 获取连接状态文本
const getConnectionStatusText = () => {
  if (isConnected.value) {
    return '已连接'
  }
  return '未连接'
}

// 构建WebSocket URL
const buildWebSocketUrl = computed(() => {
  const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098'
  
  switch (config.connectionType) {
    case 'general':
      return `${wsBaseUrl}/api/v2/live/ws`
    case 'publish':
      return `${wsBaseUrl}/api/v2/live/ws/publish/${config.streamKey}`
    case 'watch':
      return `${wsBaseUrl}/api/v2/live/ws/watch/${config.roomId}`
    default:
      return `${wsBaseUrl}/api/v2/live/ws`
  }
})

// 连接WebSocket
const connect = async () => {
  try {
    // 构建WebSocket URL
    wsUrl.value = buildWebSocketUrl.value
    addMessage(`连接WebSocket: ${wsUrl.value}`)
    
    // 创建WebSocket连接
    ws = new WebSocket(wsUrl.value)
    
    ws.onopen = () => {
      isConnected.value = true
      connectionStatus.value = '已连接'
      addMessage('WebSocket连接已建立', 'success')
      ElMessage.success('WebSocket连接已建立')
    }
    
    ws.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data)
        lastReceivedMessage.value = JSON.stringify(message)
        addMessage(`收到消息: ${JSON.stringify(message)}`, 'info')
        handleMessage(message)
      } catch (error) {
        lastReceivedMessage.value = event.data
        addMessage(`解析消息失败: ${event.data}`, 'error')
      }
    }
    
    ws.onerror = (error: Event) => {
      addMessage('WebSocket错误', 'error')
      ElMessage.error('WebSocket错误')
    }
    
    ws.onclose = () => {
      isConnected.value = false
      connectionStatus.value = '已断开'
      addMessage('WebSocket连接已关闭', 'info')
      ElMessage.info('WebSocket连接已关闭')
    }
  } catch (error: any) {
    addMessage(`连接失败: ${error.message}`, 'error')
    ElMessage.error(`连接失败: ${error.message}`)
  }
}

// 处理WebSocket消息
const handleMessage = (message: any) => {
  switch (message.type) {
    case 'connected':
      connectionStatus.value = '已连接'
      addMessage(`连接成功: ${message.payload}`, 'success')
      break
    case 'room_info':
      addMessage(`房间信息: ${JSON.stringify(message.payload)}`, 'info')
      break
    case 'heartbeat':
      addMessage(`心跳响应: ${message.timestamp}`, 'info')
      break
    case 'stream-ready':
      addMessage('推流服务已准备就绪', 'success')
      break
    case 'stream-started':
      addMessage('推流已开始', 'success')
      break
    case 'stream-stopped':
      addMessage('推流已停止', 'info')
      break
    case 'rtmp_push_started':
      addMessage(`RTMP推流开始: ${JSON.stringify(message.payload)}`, 'success')
      break
    case 'webrtc_push_started':
      addMessage(`WebRTC推流准备就绪: ${JSON.stringify(message.payload)}`, 'success')
      break
    case 'webrtc_answer':
      addMessage(`收到WebRTC应答: ${JSON.stringify(message.payload)}`, 'info')
      break
    case 'stream_started':
      addMessage('直播开始', 'success')
      break
    case 'stream_stopped':
      addMessage('直播结束', 'info')
      break
    case 'pong':
      addMessage('心跳响应', 'info')
      break
    case 'error':
      addMessage(`错误: ${message.payload}`, 'error')
      ElMessage.error(`WebSocket错误: ${message.payload}`)
      break
    default:
      addMessage(`未知消息类型: ${message.type}`, 'warn')
  }
}

// 发送消息
const sendMessage = () => {
  try {
    if (!isConnected.value) {
      addMessage('请先连接WebSocket', 'error')
      ElMessage.error('请先连接WebSocket')
      return
    }
    
    let message: any = null
    
    // 如果有自定义消息，优先使用自定义消息
    if (config.customMessage.trim()) {
      try {
        message = JSON.parse(config.customMessage.trim())
      } catch (error) {
        addMessage('自定义消息格式错误，请输入有效的JSON', 'error')
        ElMessage.error('自定义消息格式错误，请输入有效的JSON')
        return
      }
    } else {
      // 根据消息类型构建消息
      switch (config.messageType) {
        case 'init':
          message = { type: 'init' }
          break
        case 'start':
          message = { type: 'start' }
          break
        case 'stop':
          message = { type: 'stop' }
          break
        case 'ping':
          message = { type: 'ping' }
          break
        case 'rtmp_push_start':
          message = {
            type: 'rtmp_push',
            stream_key: config.streamKey,
            action: 'start'
          }
          break
        case 'rtmp_push_stop':
          message = {
            type: 'rtmp_push',
            stream_key: config.streamKey,
            action: 'stop'
          }
          break
        case 'webrtc_push_start':
          message = {
            type: 'webrtc_push',
            stream_key: config.streamKey,
            action: 'start'
          }
          break
        case 'webrtc_push_stop':
          message = {
            type: 'webrtc_push',
            stream_key: config.streamKey,
            action: 'stop'
          }
          break
        default:
          message = { type: 'init' }
      }
    }
    
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify(message))
      lastSentMessage.value = JSON.stringify(message)
      addMessage(`发送消息: ${JSON.stringify(message)}`, 'success')
    } else {
      addMessage('WebSocket连接未建立', 'error')
      ElMessage.error('WebSocket连接未建立')
    }
  } catch (error: any) {
    addMessage(`发送消息失败: ${error.message}`, 'error')
    ElMessage.error(`发送消息失败: ${error.message}`)
  }
}

// 发送心跳
const sendHeartbeat = () => {
  try {
    if (!isConnected.value) {
      addMessage('请先连接WebSocket', 'error')
      ElMessage.error('请先连接WebSocket')
      return
    }
    
    const message = { type: 'ping' }
    
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify(message))
      lastSentMessage.value = JSON.stringify(message)
      addMessage('发送心跳消息', 'info')
    } else {
      addMessage('WebSocket连接未建立', 'error')
      ElMessage.error('WebSocket连接未建立')
    }
  } catch (error: any) {
    addMessage(`发送心跳失败: ${error.message}`, 'error')
    ElMessage.error(`发送心跳失败: ${error.message}`)
  }
}

// 断开连接
const disconnect = () => {
  try {
    addMessage('断开WebSocket连接')
    
    // 关闭WebSocket连接
    if (ws) {
      ws.close()
      ws = null
    }
    
    isConnected.value = false
    connectionStatus.value = '已断开'
    wsUrl.value = ''
    
    addMessage('WebSocket连接已断开', 'info')
    ElMessage.info('WebSocket连接已断开')
  } catch (error: any) {
    addMessage(`断开连接失败: ${error.message}`, 'error')
    ElMessage.error(`断开连接失败: ${error.message}`)
  }
}

// 组件卸载时清理资源
onUnmounted(() => {
  disconnect()
})
</script>

<style lang="scss" scoped>
.websocket-v2-general-test {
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
    
    .message-panel {
      grid-column: 1 / 3;
      
      .message-container {
        max-height: 300px;
        overflow-y: auto;
        background: #1f2937;
        border-radius: 4px;
        padding: 12px;
        
        .message-item {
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
          
          .message-time {
            color: #9ca3af;
            margin-right: 8px;
          }
        }
      }
    }
  }
}

@media (max-width: 768px) {
  .websocket-v2-general-test {
    .test-content {
      grid-template-columns: 1fr;
      
      .config-panel,
      .message-panel {
        grid-column: 1;
      }
    }
  }
}
</style>