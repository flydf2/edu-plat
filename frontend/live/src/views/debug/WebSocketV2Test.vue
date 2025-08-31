<template>
  <div class="websocket-v2-test">
    <div class="test-header">
      <h1>WebSocket v2 完整功能测试</h1>
      <p>测试新的扁平化消息结构，支持RTMP和WebRTC推流，以及观看功能</p>
    </div>

    <div class="test-content">
      <!-- 配置面板 -->
      <div class="config-panel">
        <el-card>
          <template #header>
            <span>连接配置</span>
          </template>
          <el-form :model="connectionConfig" label-width="120px">
            <el-form-item label="流密钥">
              <el-input v-model="connectionConfig.streamKey" placeholder="请输入流密钥" />
            </el-form-item>
            <el-form-item label="WebSocket URL">
              <el-input v-model="connectionConfig.wsUrl" placeholder="请输入WebSocket URL" />
            </el-form-item>
            <el-form-item label="连接类型">
              <el-select v-model="connectionConfig.connectionType" placeholder="选择连接类型">
                <el-option label="通用连接" value="general" />
                <el-option label="推流连接" value="publish" />
                <el-option label="观看连接" value="watch" />
              </el-select>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="connect" :disabled="isConnected">连接</el-button>
              <el-button type="danger" @click="disconnect" :disabled="!isConnected">断开连接</el-button>
              <el-button type="warning" @click="clearLogs">清空日志</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <!-- 推流控制面板 -->
      <div class="stream-control-panel" v-if="isConnected && connectionConfig.connectionType === 'publish'">
        <el-card>
          <template #header>
            <span>推流控制</span>
          </template>
          <div class="stream-controls">
            <el-button type="success" @click="startRTMPPush" :disabled="isRTMPStreaming">开始RTMP推流</el-button>
            <el-button type="warning" @click="stopRTMPPush" :disabled="!isRTMPStreaming">停止RTMP推流</el-button>
            <el-button type="success" @click="startWebRTCPush" :disabled="isWebRTCStreaming">开始WebRTC推流</el-button>
            <el-button type="warning" @click="stopWebRTCPush" :disabled="!isWebRTCStreaming">停止WebRTC推流</el-button>
          </div>
          <div class="stream-status">
            <p><strong>RTMP状态:</strong> <el-tag :type="isRTMPStreaming ? 'success' : 'info'">{{ isRTMPStreaming ? '推流中' : '未推流' }}</el-tag></p>
            <p><strong>WebRTC状态:</strong> <el-tag :type="isWebRTCStreaming ? 'success' : 'info'">{{ isWebRTCStreaming ? '推流中' : '未推流' }}</el-tag></p>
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
              <p><strong>连接状态:</strong> {{ connectionStatus }}</p>
              <p><strong>流密钥:</strong> {{ connectionConfig.streamKey }}</p>
              <p><strong>连接类型:</strong> {{ getConnectionTypeText() }}</p>
              <p><strong>二进制数据包:</strong> {{ binaryPacketCount }}</p>
              <p><strong>文本消息:</strong> {{ textMessageCount }}</p>
              <p><strong>总接收数据:</strong> {{ formatBytes(totalReceivedBytes) }}</p>
              <p><strong>连接时间:</strong> {{ connectionTime }}</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 消息发送面板 -->
      <div class="message-panel" v-if="isConnected">
        <el-card>
          <template #header>
            <span>消息发送</span>
          </template>
          <el-form :model="messageForm" label-width="120px">
            <el-form-item label="消息类型">
              <el-select v-model="messageForm.type" placeholder="选择消息类型">
                <el-option label="心跳" value="heartbeat" />
                <el-option label="自定义消息" value="custom" />
              </el-select>
            </el-form-item>
            <el-form-item label="消息内容" v-if="messageForm.type === 'custom'">
              <el-input v-model="messageForm.payload" placeholder="请输入消息内容" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="sendMessage">发送消息</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <!-- 日志面板 -->
      <div class="log-panel">
        <el-card>
          <template #header>
            <span>测试日志</span>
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

// 响应式数据
const connectionConfig = reactive({
  streamKey: '10_1e76d60919da9f2b41421ff38c9d1511',
  wsUrl: '',
  connectionType: 'general'
})

const messageForm = reactive({
  type: 'heartbeat',
  payload: ''
})

const isConnected = ref(false)
const isRTMPStreaming = ref(false)
const isWebRTCStreaming = ref(false)
const connectionStatus = ref('未连接')
const binaryPacketCount = ref(0)
const textMessageCount = ref(0)
const totalReceivedBytes = ref(0)
const connectionTime = ref('')
const logs = ref<Array<{ time: string; message: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])

// WebSocket实例
let ws: WebSocket | null = null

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

// 获取连接类型文本
const getConnectionTypeText = () => {
  const typeMap = {
    general: '通用连接',
    publish: '推流连接',
    watch: '观看连接'
  }
  return typeMap[connectionConfig.connectionType as keyof typeof typeMap] || '未知'
}

// 格式化字节数
const formatBytes = (bytes: number): string => {
  if (bytes === 0) return '0 Bytes'
  if (bytes === undefined || bytes === null) return '0 Bytes'
  
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// 构建WebSocket URL
const buildWebSocketUrl = () => {
  // 如果用户手动输入了WebSocket URL，则使用用户输入的
  if (connectionConfig.wsUrl) {
    return connectionConfig.wsUrl
  }
  
  // 否则自动构建 - 使用新的v2接口地址
  const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098'
  const baseUrlWithoutWs = wsBaseUrl.replace('/ws', '')
  
  // 根据连接类型构建不同的URL
  switch (connectionConfig.connectionType) {
    case 'publish':
      return `${baseUrlWithoutWs}/api/v2/live/ws/publish/${connectionConfig.streamKey}`
    case 'watch':
      return `${baseUrlWithoutWs}/api/v2/live/ws/watch/${connectionConfig.streamKey}`
    default:
      return `${baseUrlWithoutWs}/api/v2/live/ws`
  }
}

// 连接
const connect = () => {
  try {
    if (!connectionConfig.streamKey) {
      addLog('请输入流密钥', 'error')
      ElMessage.error('请输入流密钥')
      return
    }
    
    const wsUrl = buildWebSocketUrl()
    addLog(`尝试连接WebSocket: ${wsUrl}`, 'info')
    connectionStatus.value = '连接中'
    
    // 设置连接超时
    const timeout = setTimeout(() => {
      addLog('WebSocket连接超时', 'error')
      connectionStatus.value = '连接超时'
      if (ws) {
        ws.close()
        ws = null
      }
    }, 10000) // 10秒超时
    
    ws = new WebSocket(wsUrl)
    
    ws.onopen = () => {
      clearTimeout(timeout)
      isConnected.value = true
      connectionStatus.value = '已连接'
      connectionTime.value = new Date().toLocaleString()
      addLog('WebSocket v2连接已建立', 'success')
      ElMessage.success('WebSocket v2连接已建立')
      
      // 发送连接消息
      if (ws && ws.readyState === WebSocket.OPEN) {
        const connectMessage = {
          type: 'connection',
          action: 'connect',
          stream_key: connectionConfig.streamKey,
          timestamp: Date.now()
        }
        ws.send(JSON.stringify(connectMessage))
        addLog('连接消息已发送', 'success')
      }
    }
    
    ws.onerror = (error) => {
      clearTimeout(timeout)
      connectionStatus.value = '连接错误'
      addLog(`WebSocket连接错误: ${JSON.stringify(error)}`, 'error')
      ElMessage.error('WebSocket连接错误')
    }
    
    ws.onmessage = (event) => {
      try {
        // 处理二进制数据
        if (event.data instanceof ArrayBuffer || event.data instanceof Blob) {
          const dataSize = event.data instanceof ArrayBuffer ? event.data.byteLength : 
                          event.data instanceof Blob ? event.data.size : 0
          binaryPacketCount.value++
          totalReceivedBytes.value += dataSize
          addLog(`收到二进制数据: ${formatBytes(dataSize)}`, 'info')
          return
        }
        
        // 处理文本数据
        textMessageCount.value++
        const data = JSON.parse(event.data)
        addLog(`收到消息: ${data.type} - ${JSON.stringify(data)}`, 'info')
        
        // 处理特定的消息类型
        handleWebSocketMessage(data)
      } catch (error) {
        // 如果不是JSON格式，记录原始数据
        const dataStr = typeof event.data === 'string' ? event.data.substring(0, 100) : '[非字符串数据]'
        addLog(`收到原始数据: ${dataStr}`, 'info')
      }
    }
    
    ws.onclose = (event) => {
      clearTimeout(timeout)
      isConnected.value = false
      connectionStatus.value = '已断开'
      addLog(`WebSocket连接已关闭: ${event.code} ${event.reason}`, 'info')
    }
  } catch (error: any) {
    addLog(`连接失败: ${error.message}`, 'error')
    ElMessage.error(`连接失败: ${error.message}`)
  }
}

// 处理WebSocket消息
const handleWebSocketMessage = (message: any) => {
  switch (message.type) {
    case 'rtmp_push_started':
      isRTMPStreaming.value = true
      addLog(`RTMP推流已开始: ${message.rtmp_url}`, 'success')
      break
    case 'rtmp_push_stopped':
      isRTMPStreaming.value = false
      addLog('RTMP推流已停止', 'info')
      break
    case 'webrtc_push_started':
      isWebRTCStreaming.value = true
      addLog(`WebRTC推流已开始: ${message.webrtc_port}`, 'success')
      break
    case 'webrtc_push_stopped':
      isWebRTCStreaming.value = false
      addLog('WebRTC推流已停止', 'info')
      break
    case 'connected':
      addLog(`连接成功: ${message.payload}`, 'success')
      break
    case 'error':
      addLog(`错误: ${message.payload}`, 'error')
      break
    case 'heartbeat':
      addLog('收到心跳消息', 'info')
      // 发送心跳响应
      if (ws && ws.readyState === WebSocket.OPEN) {
        const heartbeatResponse = {
          type: 'heartbeat',
          payload: Date.now(),
          timestamp: Date.now()
        }
        ws.send(JSON.stringify(heartbeatResponse))
        addLog('心跳响应已发送', 'info')
      }
      break
    default:
      addLog(`未知消息类型: ${message.type}`, 'warn')
  }
}

// 开始RTMP推流
const startRTMPPush = () => {
  if (ws && ws.readyState === WebSocket.OPEN) {
    const message = {
      type: 'rtmp_push',
      action: 'start',
      stream_key: connectionConfig.streamKey,
      timestamp: Date.now()
    }
    ws.send(JSON.stringify(message))
    addLog('RTMP推流开始请求已发送', 'info')
  }
}

// 停止RTMP推流
const stopRTMPPush = () => {
  if (ws && ws.readyState === WebSocket.OPEN) {
    const message = {
      type: 'rtmp_push',
      action: 'stop',
      stream_key: connectionConfig.streamKey,
      timestamp: Date.now()
    }
    ws.send(JSON.stringify(message))
    addLog('RTMP推流停止请求已发送', 'info')
  }
}

// 开始WebRTC推流
const startWebRTCPush = () => {
  if (ws && ws.readyState === WebSocket.OPEN) {
    const message = {
      type: 'webrtc_push',
      action: 'start',
      stream_key: connectionConfig.streamKey,
      timestamp: Date.now()
    }
    ws.send(JSON.stringify(message))
    addLog('WebRTC推流开始请求已发送', 'info')
  }
}

// 停止WebRTC推流
const stopWebRTCPush = () => {
  if (ws && ws.readyState === WebSocket.OPEN) {
    const message = {
      type: 'webrtc_push',
      action: 'stop',
      stream_key: connectionConfig.streamKey,
      timestamp: Date.now()
    }
    ws.send(JSON.stringify(message))
    addLog('WebRTC推流停止请求已发送', 'info')
  }
}

// 发送消息
const sendMessage = () => {
  if (!ws || ws.readyState !== WebSocket.OPEN) {
    ElMessage.error('WebSocket未连接')
    return
  }
  
  if (messageForm.type === 'heartbeat') {
    const message = {
      type: 'heartbeat',
      payload: Date.now(),
      timestamp: Date.now()
    }
    ws.send(JSON.stringify(message))
    addLog('心跳消息已发送', 'info')
  } else if (messageForm.type === 'custom' && messageForm.payload) {
    const message = {
      type: 'custom',
      payload: messageForm.payload,
      timestamp: Date.now()
    }
    ws.send(JSON.stringify(message))
    addLog(`自定义消息已发送: ${messageForm.payload}`, 'info')
    messageForm.payload = ''
  }
}

// 断开连接
const disconnect = () => {
  try {
    addLog('断开连接', 'info')
    
    // 发送离开消息
    if (ws && ws.readyState === WebSocket.OPEN) {
      const leaveMessage = {
        type: 'connection',
        action: 'disconnect',
        stream_key: connectionConfig.streamKey,
        timestamp: Date.now()
      }
      ws.send(JSON.stringify(leaveMessage))
    }
    
    // 关闭WebSocket
    if (ws) {
      ws.close()
      ws = null
    }
    
    // 重置状态
    isConnected.value = false
    isRTMPStreaming.value = false
    isWebRTCStreaming.value = false
    connectionStatus.value = '未连接'
    connectionTime.value = ''
    
    addLog('连接已断开', 'info')
    ElMessage.info('连接已断开')
  } catch (error: any) {
    addLog(`断开连接失败: ${error.message}`, 'error')
    ElMessage.error(`断开连接失败: ${error.message}`)
  }
}

// 组件卸载时清理资源
onUnmounted(() => {
  if (ws) {
    ws.close()
    ws = null
  }
})
</script>

<style lang="scss" scoped>
.websocket-v2-test {
  padding: 20px;
  max-width: 1400px;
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
    
    .stream-control-panel {
      grid-column: 1 / 3;
      
      .stream-controls {
        display: flex;
        gap: 10px;
        margin-bottom: 16px;
        flex-wrap: wrap;
      }
      
      .stream-status {
        p {
          margin: 8px 0;
          font-size: 14px;
          
          strong {
            color: #374151;
            margin-right: 8px;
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
    
    .message-panel {
      .el-form-item {
        margin-bottom: 16px;
      }
    }
    
    .log-panel {
      grid-column: 1 / 3;
      
      .log-container {
        max-height: 400px;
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
  .websocket-v2-test {
    .test-content {
      grid-template-columns: 1fr;
      
      .config-panel,
      .stream-control-panel,
      .log-panel {
        grid-column: 1;
      }
    }
  }
}
</style>
