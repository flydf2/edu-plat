<template>
  <div class="websocket-v2-viewer-test">
    <div class="test-header">
      <h1>WebSocket v2 观看测试 (支持二进制视频流)</h1>
      <p>用于测试和验证WebSocket v2观看API，支持文本消息和二进制视频流数据</p>
    </div>

    <div class="test-content">
      <!-- 配置面板 -->
      <div class="config-panel">
        <el-card>
          <template #header>
            <span>观看配置</span>
          </template>
          <el-form :model="viewerConfig" label-width="120px">
            <el-form-item label="房间ID">
              <el-input v-model="viewerConfig.roomId" placeholder="请输入房间ID" />
            </el-form-item>
            <el-form-item label="自动播放">
              <el-switch v-model="viewerConfig.autoplay" />
            </el-form-item>
            <el-form-item label="静音">
              <el-switch v-model="viewerConfig.muted" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="connect" :disabled="isConnected">连接</el-button>
              <el-button type="danger" @click="disconnect" :disabled="!isConnected">断开</el-button>
              <el-button type="success" @click="startPlayback" :disabled="!isConnected || isPlaying">开始播放</el-button>
              <el-button type="warning" @click="stopPlayback" :disabled="!isPlaying">停止播放</el-button>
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
              :autoplay="viewerConfig.autoplay"
              :muted="viewerConfig.muted"
              controls
              v-if="isConnected"
            ></video>
            <div v-else class="no-stream">
              <el-icon class="stream-icon"><VideoPlay /></el-icon>
              <p>连接后显示视频</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 状态面板 -->
      <div class="status-panel">
        <el-card>
          <template #header>
            <span>观看状态</span>
          </template>
          <div class="status-info">
            <el-tag :type="getConnectionStatusType()">
              {{ getConnectionStatusText() }}
            </el-tag>
            <div class="status-details">
              <p><strong>WebSocket URL:</strong> {{ wsUrl }}</p>
              <p><strong>连接状态:</strong> {{ connectionStatus }}</p>
              <p><strong>播放状态:</strong> {{ playbackStatus }}</p>
              <p><strong>二进制流数据:</strong> {{ binaryStreamCount }} 包</p>
              <p><strong>文本消息:</strong> {{ textMessageCount }} 条</p>
              <p><strong>检测到的视频格式:</strong> {{ detectedVideoFormat }}</p>
              <p v-if="roomInfo"><strong>房间信息:</strong> {{ roomInfo }}</p>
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
import { ref, reactive, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { VideoPlay } from '@element-plus/icons-vue'

// 视频播放器引用
const videoPlayerRef = ref<HTMLVideoElement | null>(null)

// 响应式数据
const viewerConfig = reactive({
  roomId: '1756192783_9bf75d38',
  autoplay: true,
  muted: true
})

const isConnected = ref(false)
const isPlaying = ref(false)
const wsUrl = ref('')
const connectionStatus = ref('未连接')
const playbackStatus = ref('未播放')
const roomInfo = ref('')
const currentVideoUrl = ref('') // 当前视频URL，用于清理
const binaryStreamCount = ref(0) // 二进制流数据包计数
const textMessageCount = ref(0) // 文本消息计数
const detectedVideoFormat = ref('未知') // 检测到的视频格式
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

// 格式化字节数
const formatBytes = (bytes: number): string => {
  if (bytes === 0) return '0 Bytes'
  if (bytes === undefined || bytes === null) return '0 Bytes'
  
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// 获取连接状态类型
const getConnectionStatusType = () => {
  if (isConnected.value) {
    return isPlaying.value ? 'success' : 'info'
  }
  return 'info'
}

// 获取连接状态文本
const getConnectionStatusText = () => {
  if (isConnected.value) {
    return isPlaying.value ? '已连接 - 播放中' : '已连接'
  }
  return '未连接'
}

// 构建WebSocket URL
const buildWebSocketUrl = () => {
  const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098'
  return `${wsBaseUrl}/api/v2/live/ws/watch/${viewerConfig.roomId}`
}

// 连接WebSocket
const connect = async () => {
  try {
    // 构建WebSocket URL
    wsUrl.value = buildWebSocketUrl()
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
        // 检查是否为二进制数据（视频流）
        if (event.data instanceof ArrayBuffer || event.data instanceof Blob) {
          handleBinaryStream(event.data)
          return
        }
        
        // 处理文本消息
        const message = JSON.parse(event.data)
        textMessageCount.value++ // 增加文本消息计数
        addMessage(`收到消息: ${JSON.stringify(message)}`, 'info')
        handleMessage(message)
      } catch (error) {
        addMessage(`解析消息失败: ${event.data}`, 'error')
      }
    }
    
    ws.onerror = (error: Event) => {
      addMessage('WebSocket错误', 'error')
      ElMessage.error('WebSocket错误')
    }
    
    ws.onclose = () => {
      isConnected.value = false
      isPlaying.value = false
      connectionStatus.value = '已断开'
      playbackStatus.value = '未播放'
      addMessage('WebSocket连接已关闭', 'info')
      ElMessage.info('WebSocket连接已关闭')
    }
  } catch (error: any) {
    addMessage(`连接失败: ${error.message}`, 'error')
    ElMessage.error(`连接失败: ${error.message}`)
  }
}

// 处理二进制视频流数据
const handleBinaryStream = (data: ArrayBuffer | Blob) => {
  try {
    const dataSize = data instanceof ArrayBuffer ? data.byteLength : data.size
    binaryStreamCount.value++ // 增加二进制流计数
    addMessage(`收到二进制视频流数据: ${formatBytes(dataSize)}`, 'info')
    
    // 如果是Blob数据，转换为ArrayBuffer
    if (data instanceof Blob) {
      data.arrayBuffer().then(buffer => {
        processVideoStream(buffer)
      }).catch(error => {
        addMessage(`Blob转换失败: ${error.message}`, 'error')
      })
    } else {
      // 直接处理ArrayBuffer
      processVideoStream(data)
    }
  } catch (error: any) {
    addMessage(`处理二进制流失败: ${error.message}`, 'error')
  }
}

// 处理视频流数据
const processVideoStream = (buffer: ArrayBuffer) => {
  try {
    // 检查是否有视频播放器引用
    if (!videoPlayerRef.value) {
      addMessage('视频播放器未初始化', 'error')
      return
    }
    
    // 创建Blob URL用于视频播放
    // 根据实际数据内容动态确定MIME类型
    let mimeType = 'video/webm'; // 默认使用WebM
    
    // 检查数据头部，尝试识别格式
    const header = new Uint8Array(buffer.slice(0, 12));
    const headerStr = Array.from(header).map(b => String.fromCharCode(b)).join('');
    
    if (headerStr.startsWith('ftyp')) {
      // MP4格式的特征
      mimeType = 'video/mp4';
    } else if (headerStr.startsWith('RIFF') && headerStr.includes('WEBM')) {
      // WebM格式的特征
      mimeType = 'video/webm';
    } else if (headerStr.startsWith('GIF')) {
      // GIF格式的特征
      mimeType = 'image/gif';
    }
    
    console.log('检测到的视频格式:', mimeType, '数据大小:', formatBytes(buffer.byteLength));
    
    // 更新检测到的视频格式
    detectedVideoFormat.value = mimeType;
    
    const blob = new Blob([buffer], { type: mimeType })
    const videoUrl = URL.createObjectURL(blob)
    
    // 设置视频源并播放
    videoPlayerRef.value.src = videoUrl
    videoPlayerRef.value.load()
    
    // 自动播放（如果启用）
    if (viewerConfig.autoplay) {
      videoPlayerRef.value.play().catch(error => {
        addMessage(`自动播放失败: ${error.message}`, 'warn')
      })
    }
    
    // 更新播放状态
    isPlaying.value = true
    playbackStatus.value = '播放中'
    
    addMessage('视频流开始播放', 'success')
    
    // 清理之前的URL
    if (currentVideoUrl.value) {
      URL.revokeObjectURL(currentVideoUrl.value)
    }
    currentVideoUrl.value = videoUrl
    
  } catch (error: any) {
    addMessage(`处理视频流失败: ${error.message}`, 'error')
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
      roomInfo.value = JSON.stringify(message.payload)
      addMessage(`房间信息: ${JSON.stringify(message.payload)}`, 'info')
      break
    case 'stream_started':
      isPlaying.value = true
      playbackStatus.value = '播放中'
      addMessage('直播开始', 'success')
      break
    case 'stream_stopped':
      isPlaying.value = false
      playbackStatus.value = '已停止'
      addMessage('直播结束', 'info')
      break
    case 'heartbeat':
      addMessage(`心跳: ${message.payload}`, 'info')
      break
    case 'error':
      addMessage(`错误: ${message.payload}`, 'error')
      ElMessage.error(`观看错误: ${message.payload}`)
      break
    default:
      addMessage(`未知消息类型: ${message.type}`, 'warn')
  }
}

// 开始播放
const startPlayback = () => {
  try {
    if (!isConnected.value) {
      addMessage('请先连接WebSocket', 'error')
      ElMessage.error('请先连接WebSocket')
      return
    }
    
    addMessage('开始播放')
    playbackStatus.value = '播放中'
    isPlaying.value = true
  } catch (error: any) {
    addMessage(`开始播放失败: ${error.message}`, 'error')
    ElMessage.error(`开始播放失败: ${error.message}`)
  }
}

// 停止播放
const stopPlayback = () => {
  try {
    addMessage('停止播放')
    
    // 清理视频元素
    if (videoPlayerRef.value) {
      videoPlayerRef.value.src = ''
      videoPlayerRef.value.load()
    }
    
    // 清理当前视频URL
    if (currentVideoUrl.value) {
      URL.revokeObjectURL(currentVideoUrl.value)
      currentVideoUrl.value = ''
    }
    
    isPlaying.value = false
    playbackStatus.value = '已停止'
  } catch (error: any) {
    addMessage(`停止播放失败: ${error.message}`, 'error')
    ElMessage.error(`停止播放失败: ${error.message}`)
  }
}

// 断开连接
const disconnect = () => {
  try {
    addMessage('断开WebSocket连接')
    
    // 停止播放
    if (isPlaying.value) {
      stopPlayback()
    }
    
    // 关闭WebSocket连接
    if (ws) {
      ws.close()
      ws = null
    }
    
    // 清理视频元素
    if (videoPlayerRef.value) {
      videoPlayerRef.value.src = ''
      videoPlayerRef.value.load()
    }
    
    // 清理当前视频URL
    if (currentVideoUrl.value) {
      URL.revokeObjectURL(currentVideoUrl.value)
      currentVideoUrl.value = ''
    }
    
    isConnected.value = false
    isPlaying.value = false
    connectionStatus.value = '已断开'
    playbackStatus.value = '未播放'
    wsUrl.value = ''
    roomInfo.value = ''
    binaryStreamCount.value = 0
    textMessageCount.value = 0
    detectedVideoFormat.value = '未知'
    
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
.websocket-v2-viewer-test {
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
        width: 300px;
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
  .websocket-v2-viewer-test {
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