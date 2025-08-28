<template>
  <div class="simple-websocket-binary-test">
    <div class="test-header">
      <h1>WebSocket v2 二进制数据传输测试</h1>
      <p>用于快速诊断和测试WebSocket v2二进制数据传输问题，支持新的扁平化消息结构</p>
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
              <el-input v-model="connectionConfig.roomId" placeholder="请输入流密钥" />
            </el-form-item>
            <el-form-item label="WebSocket URL">
              <el-input v-model="connectionConfig.wsUrl" placeholder="请输入WebSocket URL" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="connect" :disabled="isConnected">连接</el-button>
              <el-button type="danger" @click="disconnect" :disabled="!isConnected">断开连接</el-button>
              <el-button type="warning" @click="clearLogs">清空日志</el-button>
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
                          <p><strong>连接状态:</strong> {{ connectionStatus }}</p>
            <p><strong>流密钥:</strong> {{ connectionConfig.roomId }}</p>
            <p><strong>二进制数据包:</strong> {{ binaryPacketCount }}</p>
            <p><strong>文本消息:</strong> {{ textMessageCount }}</p>
            <p><strong>总接收数据:</strong> {{ formatBytes(totalReceivedBytes) }}</p>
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
  roomId: '10_1e76d60919da9f2b41421ff38c9d1511',
  wsUrl: ''
})

const isConnected = ref(false)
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
  // 修复WebSocket URL构建逻辑 - 使用新的v2接口
  const baseUrlWithoutWs = wsBaseUrl.replace('/ws', '')
  return `${baseUrlWithoutWs}/api/v2/live/ws`
}

// 连接
const connect = () => {
  try {
    if (!connectionConfig.roomId) {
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
      addLog('WebSocket连接已建立', 'success')
      ElMessage.success('WebSocket连接已建立')
      
              // 发送加入消息 - 使用新的v2消息结构
        if (ws && ws.readyState === WebSocket.OPEN) {
          const joinMessage = {
            type: 'watcher_join',
            stream_key: connectionConfig.roomId,
            timestamp: Date.now()
          }
          ws.send(JSON.stringify(joinMessage))
          addLog('观看者加入消息已发送', 'success')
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
        addLog(`收到消息: ${data.type}`, 'info')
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

// 断开连接
const disconnect = () => {
  try {
    addLog('断开连接', 'info')
    
    // 发送离开消息 - 使用新的v2消息结构
    if (ws && ws.readyState === WebSocket.OPEN) {
      const leaveMessage = {
        type: 'watcher_leave',
        stream_key: connectionConfig.roomId,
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
.simple-websocket-binary-test {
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
  .simple-websocket-binary-test {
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