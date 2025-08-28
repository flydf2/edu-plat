<template>
  <div class="websocket-watcher-test">
    <div class="test-header">
      <h1>WebSocket观看端点测试</h1>
      <p>用于测试和验证WebRTC观看端点连接 (支持V1/V2协议)</p>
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
            <el-form-item label="WebSocket URL">
              <el-input v-model="connectionConfig.wsUrl" placeholder="请输入WebSocket URL" />
            </el-form-item>
            <el-form-item label="协议版本">
              <el-radio-group v-model="connectionConfig.protocolVersion">
                <el-radio label="v1">V1</el-radio>
                <el-radio label="v2">V2 (推荐)</el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="connect" :disabled="isConnected">连接</el-button>
              <el-button type="danger" @click="disconnect" :disabled="!isConnected">断开连接</el-button>
              <el-button type="warning" @click="sendTestMessage" :disabled="!isConnected">发送测试消息</el-button>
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
              <p><strong>房间ID:</strong> {{ connectionConfig.roomId }}</p>
              <p><strong>WebSocket URL:</strong> {{ connectionConfig.wsUrl }}</p>
              <p><strong>连接时间:</strong> {{ connectionTime }}</p>
              <p><strong>消息计数:</strong> {{ messageCount }}</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 消息面板 -->
      <div class="message-panel">
        <el-card>
          <template #header>
            <span>消息记录</span>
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
import { ref, reactive, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { WebSocketWatcherTest } from '@/utils/websocketWatcherTest.js'

// 响应式数据
const connectionConfig = reactive({
  roomId: '1756192783_9bf75d38',
  wsUrl: '',
  protocolVersion: 'v2'
})

const isConnected = ref(false)
const connectionTime = ref('')
const messageCount = ref(0)
const messages = ref<Array<{ time: string; content: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])

// WebSocket观看测试实例
let webRtcWatcher: WebSocketWatcherTest | null = null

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
  if (messages.value.length > 200) {
    messages.value.shift()
  }
  
  console.log(`[${time}] ${content}`)
}

// 清空消息
const clearMessages = () => {
  messages.value = []
  messageCount.value = 0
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
const buildWebSocketUrl = () => {
  // 使用环境变量中的WebSocket URL作为基础
  const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098'
  // 修复WebSocket URL构建逻辑
  const baseUrlWithoutWs = wsBaseUrl.replace('/ws', '');
  const apiVersion = connectionConfig.protocolVersion === 'v2' ? 'v2' : 'v1'
  return `${baseUrlWithoutWs}/api/${apiVersion}/live/ws/watch/${connectionConfig.roomId}`
}

// 连接
const connect = async () => {
  try {
    if (!connectionConfig.roomId) {
      addMessage('请输入房间ID', 'error')
      ElMessage.error('请输入房间ID')
      return
    }
    
    // 如果没有手动输入WebSocket URL，则自动构建
    if (!connectionConfig.wsUrl) {
      connectionConfig.wsUrl = buildWebSocketUrl()
    }
    
    addMessage(`尝试连接WebSocket观看端点: ${connectionConfig.wsUrl}`)
    
    // 创建WebSocket观看测试实例
    webRtcWatcher = new WebSocketWatcherTest()
    
    // 连接到观看端点
    await webRtcWatcher.connect(
      connectionConfig.roomId,
      (message) => {
        // 消息回调
        messageCount.value++
        const messageStr = typeof message === 'object' ? JSON.stringify(message) : message
        addMessage(`收到消息: ${messageStr}`, 'info')
      },
      (status, description) => {
        // 状态变化回调
        addMessage(`连接状态: ${status} - ${description}`, status === 'error' ? 'error' : 'info')
        
        if (status === 'connected') {
          isConnected.value = true
          connectionTime.value = new Date().toLocaleString()
          ElMessage.success('WebSocket观看端点连接已建立')
        } else if (status === 'error') {
          isConnected.value = false
          ElMessage.error(`连接错误: ${description}`)
        } else if (status === 'disconnected') {
          isConnected.value = false
          ElMessage.info('连接已断开')
        }
      }
    )
    
    addMessage('WebSocket观看端点连接成功', 'success')
  } catch (error: any) {
    addMessage(`连接失败: ${error.message}`, 'error')
    ElMessage.error(`连接失败: ${error.message}`)
  }
}

// 断开连接
const disconnect = () => {
  try {
    if (webRtcWatcher) {
      webRtcWatcher.disconnect()
      webRtcWatcher = null
    }
    
    isConnected.value = false
    connectionTime.value = ''
    
    addMessage('WebSocket观看端点连接已断开', 'info')
    ElMessage.info('WebSocket观看端点连接已断开')
  } catch (error: any) {
    addMessage(`断开连接失败: ${error.message}`, 'error')
    ElMessage.error(`断开连接失败: ${error.message}`)
  }
}

// 发送测试消息
const sendTestMessage = () => {
  try {
    if (webRtcWatcher) {
      let message = {}
      
      if (connectionConfig.protocolVersion === 'v2') {
        // V2协议消息格式
        message = {
          type: 'test',
          action: 'echo',
          data: {
            message: 'Hello from WebSocket watcher test (V2)',
            timestamp: Date.now()
          }
        }
      } else {
        // V1协议消息格式
        message = {
          type: 'test',
          message: 'Hello from WebSocket watcher test',
          timestamp: Date.now()
        }
      }
      
      const success = webRtcWatcher.sendMessage(message)
      
      if (success) {
        addMessage('测试消息发送成功', 'success')
        ElMessage.success('测试消息发送成功')
      } else {
        addMessage('测试消息发送失败，连接可能已断开', 'error')
        ElMessage.error('测试消息发送失败，连接可能已断开')
      }
    }
  } catch (error: any) {
    addMessage(`发送测试消息失败: ${error.message}`, 'error')
    ElMessage.error(`发送测试消息失败: ${error.message}`)
  }
}

// 组件卸载时清理资源
onUnmounted(() => {
  disconnect()
})
</script>

<style lang="scss" scoped>
.websocket-watcher-test {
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
        max-height: 400px;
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
  .websocket-watcher-test {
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