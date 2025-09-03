<template>
  <div class="websocket-v2-stream-test">
    <div class="test-header">
      <h1>WebSocket v2 推流测试</h1>
      <p>用于测试和验证WebSocket v2推流API</p>
    </div>

    <div class="test-content">
      <!-- 配置面板 -->
      <div class="config-panel">
        <el-card>
          <template #header>
            <span>推流配置</span>
          </template>
          <el-form :model="streamConfig" label-width="120px">
            <el-form-item label="房间ID">
              <el-input v-model="streamConfig.roomId" placeholder="请输入房间ID" />
            </el-form-item>
            <el-form-item label="推流密钥">
              <el-input v-model="streamConfig.streamKey" placeholder="请输入推流密钥" />
            </el-form-item>
            <el-form-item label="推流类型">
              <el-select v-model="streamConfig.streamType" placeholder="请选择推流类型">
                <el-option label="RTMP" value="rtmp" />
                <el-option label="WebRTC" value="webrtc" />
              </el-select>
            </el-form-item>
            <el-form-item label="自动开始">
              <el-switch v-model="streamConfig.autoStart" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="connect" :disabled="isConnected">连接</el-button>
              <el-button type="danger" @click="disconnect" :disabled="!isConnected">断开</el-button>
              <el-button type="success" @click="startStream" :disabled="!isConnected || isStreaming">开始推流</el-button>
              <el-button type="warning" @click="stopStream" :disabled="!isStreaming">停止推流</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <!-- 视频预览 -->
      <div class="video-panel">
        <el-card>
          <template #header>
            <span>视频预览</span>
          </template>
          <div class="video-container">
            <video 
              ref="previewVideoRef"
              class="preview-video"
              autoplay
              muted
              playsinline
              v-if="isConnected"
            ></video>
            <div v-else class="no-preview">
              <el-icon class="preview-icon"><VideoCamera /></el-icon>
              <p>连接后显示预览</p>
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
              <p><strong>WebSocket URL:</strong> {{ wsUrl }}</p>
              <p><strong>连接状态:</strong> {{ connectionStatus }}</p>
              <p><strong>推流状态:</strong> {{ streamingStatus }}</p>
              <p v-if="rtmpUrl"><strong>RTMP URL:</strong> {{ rtmpUrl }}</p>
              <p v-if="webrtcPort"><strong>WebRTC端口:</strong> {{ webrtcPort }}</p>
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
import { ref, reactive, onUnmounted, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { VideoCamera } from '@element-plus/icons-vue'

// 视频预览引用
const previewVideoRef = ref<HTMLVideoElement | null>(null)

// 响应式数据
const streamConfig = reactive({
  roomId: '1756192783_9bf75d38',
  streamKey: '10_1e76d60919da9f2b41421ff38c9d1511',
  streamType: 'rtmp',
  autoStart: true
})

const isConnected = ref(false)
const isStreaming = ref(false)
const wsUrl = ref('')
const connectionStatus = ref('未连接')
const streamingStatus = ref('未推流')
const rtmpUrl = ref('')
const webrtcPort = ref('')
const messages = ref<Array<{ time: string; content: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])

// WebSocket实例
let ws: WebSocket | null = null
// 媒体流
let mediaStream: MediaStream | null = null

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
    return isStreaming.value ? 'success' : 'info'
  }
  return 'info'
}

// 获取连接状态文本
const getConnectionStatusText = () => {
  if (isConnected.value) {
    return isStreaming.value ? '已连接 - 推流中' : '已连接'
  }
  return '未连接'
}

// 构建WebSocket URL
const buildWebSocketUrl = () => {
  const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098'
  return `${wsBaseUrl}/api/v2/live/ws/publish/${streamConfig.streamKey}`
}

// 获取媒体流
const getMediaStream = async (): Promise<MediaStream | null> => {
  try {
    if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
      addMessage('浏览器不支持媒体设备访问', 'error')
      ElMessage.error('您的浏览器不支持摄像头访问')
      return null
    }

    addMessage('开始获取媒体流', 'info')
    const stream = await navigator.mediaDevices.getUserMedia({
      video: {
        width: { ideal: 1280 },
        height: { ideal: 720 },
        frameRate: { ideal: 30 }
      },
      audio: true
    })

    addMessage('成功获取媒体流', 'success')
    addMessage(`媒体流轨道数: ${stream.getTracks().length}`, 'info')
    stream.getTracks().forEach((track, index) => {
      addMessage(`轨道${index}: ${track.kind} - ${track.readyState}`, 'info')
    })
    return stream
  } catch (error: any) {
    addMessage(`获取媒体流失败: ${error.message}`, 'error')
    ElMessage.error(`获取媒体流失败: ${error.message}`)
    return null
  }
}

// 连接WebSocket
const connect = async () => {
  try {
    // 获取媒体流
    const stream = await getMediaStream()
    if (!stream) {
      addMessage('获取媒体流失败，无法建立连接', 'error')
      ElMessage.error('获取媒体流失败，无法建立连接')
      return
    }
    
    mediaStream = stream
    
    // 设置视频预览
    if (previewVideoRef.value) {
      previewVideoRef.value.srcObject = stream
      // 确保视频元素已加载数据
      previewVideoRef.value.onloadedmetadata = () => {
        addMessage('视频预览已加载元数据', 'success')
      }
      
      previewVideoRef.value.onloadeddata = () => {
        addMessage('视频预览已加载数据', 'success')
      }
      
      previewVideoRef.value.onplay = () => {
        addMessage('视频预览开始播放', 'success')
      }
      
      previewVideoRef.value.onerror = (e) => {
        addMessage(`视频预览错误: ${e}`, 'error')
      }
      
      addMessage('视频预览已设置', 'success')
    } else {
      addMessage('视频预览元素未找到', 'error')
    }
    
    // 构建WebSocket URL
    wsUrl.value = buildWebSocketUrl()
    addMessage(`连接WebSocket: ${wsUrl.value}`)
    
    // 创建WebSocket连接
    ws = new WebSocket(wsUrl.value)
    
    ws.onopen = () => {
      isConnected.value = true
      connectionStatus.value = '已连接'
      addMessage('WebSocket连接已建立', 'success')
      
      // 确保视频预览已设置
      if (mediaStream && previewVideoRef.value) {
        previewVideoRef.value.srcObject = mediaStream
        addMessage('视频预览已设置', 'success')
      }
      
      ElMessage.success('WebSocket连接已建立')
      
      // 如果启用自动开始，则开始推流
      if (streamConfig.autoStart) {
        // 使用setTimeout确保连接完全建立后再开始推流
        setTimeout(() => {
          startStream()
        }, 100)
      }
    }
    
    ws.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data)
        addMessage(`收到消息: ${JSON.stringify(message)}`, 'info')
        addMessage(`消息类型: ${message.type}`, 'info')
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
      isStreaming.value = false
      connectionStatus.value = '已断开'
      streamingStatus.value = '未推流'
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
      // 连接成功后如果启用自动开始，则开始推流
      if (streamConfig.autoStart && !isStreaming.value) {
        setTimeout(() => {
          startStream()
        }, 100)
      }
      break
    case 'rtmp_push_started':
      isStreaming.value = true
      streamingStatus.value = 'RTMP推流中'
      rtmpUrl.value = message.rtmp_url
      addMessage(`RTMP推流开始: ${message.rtmp_url}`, 'success')
      break
    case 'webrtc_push_started':
      isStreaming.value = true
      streamingStatus.value = 'WebRTC推流中'
      webrtcPort.value = message.webrtc_port
      addMessage(`WebRTC推流准备就绪: ${message.webrtc_port}`, 'success')
      // 启动WebRTC推流
      startWebRTCStream()
      break
    case 'webrtc_answer':
      addMessage(`收到WebRTC应答: ${message.sdp}`, 'info')
      handleWebRTCAnswer(message.sdp)
      break
    case 'stream-ready':
      addMessage('推流服务已准备就绪', 'success')
      break
    case 'stream-started':
      isStreaming.value = true
      streamingStatus.value = '推流中'
      addMessage('推流已开始', 'success')
      break
    case 'stream-stopped':
      isStreaming.value = false
      streamingStatus.value = '已停止'
      addMessage('推流已停止', 'info')
      break
    case 'error':
      addMessage(`错误: ${message.payload}`, 'error')
      ElMessage.error(`推流错误: ${message.payload}`)
      break
    default:
      addMessage(`未知消息类型: ${message.type}`, 'warn')
      // 尝试解析可能的其他消息格式
      if (message.payload) {
        addMessage(`消息内容: ${JSON.stringify(message.payload)}`, 'info')
      }
  }
}

// RTMP推流
const sendRTMPPushMessage = (action: 'start' | 'stop') => {
  if (ws && ws.readyState === WebSocket.OPEN) {
    const message = {
      type: 'rtmp_push',
      stream_key: streamConfig.streamKey,
      action: action
    }
    ws.send(JSON.stringify(message))
    addMessage(`发送RTMP推流消息: ${action}`, 'info')
    addMessage(`消息内容: ${JSON.stringify(message)}`, 'info')
  } else {
    addMessage(`无法发送RTMP推流消息，WebSocket状态: ${ws?.readyState}`, 'error')
    ElMessage.error('WebSocket连接未建立')
  }
}

// WebRTC推流
const sendWebRTCPushMessage = (action: 'start' | 'stop' | 'offer', sdp?: string) => {
  if (ws && ws.readyState === WebSocket.OPEN) {
    const message: any = {
      type: 'webrtc_push',
      stream_key: streamConfig.streamKey,
      action: action
    }
    
    if (sdp) {
      message.sdp = sdp
    }
    
    ws.send(JSON.stringify(message))
    addMessage(`发送WebRTC推流消息: ${action}`, 'info')
    addMessage(`消息内容: ${JSON.stringify(message)}`, 'info')
  } else {
    addMessage(`无法发送WebRTC推流消息，WebSocket状态: ${ws?.readyState}`, 'error')
    ElMessage.error('WebSocket连接未建立')
  }
}

// WebRTC PeerConnection
let peerConnection: RTCPeerConnection | null = null

// 启动WebRTC推流
const startWebRTCStream = async () => {
  try {
    addMessage('开始启动WebRTC推流', 'info')
    if (!mediaStream) {
      addMessage('没有可用的媒体流', 'error')
      return
    }
    
    addMessage(`媒体流轨道数: ${mediaStream.getTracks().length}`, 'info')
    
    // 创建PeerConnection
    peerConnection = new RTCPeerConnection({
      iceServers: [
        { urls: 'stun:stun.l.google.com:19302' }
      ]
    })
    
    addMessage('PeerConnection已创建', 'success')
    
    // 添加本地流
    mediaStream.getTracks().forEach(track => {
      peerConnection!.addTrack(track, mediaStream!)
      addMessage(`添加轨道: ${track.kind}`, 'info')
    })
    
    // 创建Offer
    const offer = await peerConnection.createOffer()
    addMessage('Offer已创建', 'success')
    await peerConnection.setLocalDescription(offer)
    addMessage('本地描述已设置', 'success')
    
    // 发送Offer
    sendWebRTCPushMessage('offer', offer.sdp)
  } catch (error: any) {
    addMessage(`启动WebRTC流失败: ${error.message}`, 'error')
    ElMessage.error(`启动WebRTC流失败: ${error.message}`)
  }
}

// 处理WebRTC应答
const handleWebRTCAnswer = (sdp: string) => {
  addMessage(`处理WebRTC应答，SDP长度: ${sdp?.length || 0}`, 'info')
  if (peerConnection) {
    const answer = new RTCSessionDescription({
      type: 'answer',
      sdp: sdp
    })
    peerConnection.setRemoteDescription(answer).then(() => {
      addMessage('WebRTC连接已建立', 'success')
    }).catch((error) => {
      addMessage(`设置远程描述失败: ${error.message}`, 'error')
      ElMessage.error(`设置远程描述失败: ${error.message}`)
    })
  } else {
    addMessage('PeerConnection未初始化', 'error')
  }
}

// 开始推流
const startStream = () => {
  try {
    if (!isConnected.value) {
      addMessage('请先连接WebSocket', 'error')
      ElMessage.error('请先连接WebSocket')
      return
    }
    
    addMessage(`开始${streamConfig.streamType.toUpperCase()}推流`)
    addMessage(`当前WebSocket状态: ${ws?.readyState}`, 'info')
    
    switch (streamConfig.streamType) {
      case 'rtmp':
        sendRTMPPushMessage('start')
        break
      case 'webrtc':
        sendWebRTCPushMessage('start')
        break
      default:
        addMessage('不支持的推流类型', 'error')
        ElMessage.error('不支持的推流类型')
    }
  } catch (error: any) {
    addMessage(`开始推流失败: ${error.message}`, 'error')
    ElMessage.error(`开始推流失败: ${error.message}`)
  }
}

// 停止推流
const stopStream = () => {
  try {
    addMessage(`停止${streamConfig.streamType.toUpperCase()}推流`)
    
    switch (streamConfig.streamType) {
      case 'rtmp':
        sendRTMPPushMessage('stop')
        break
      case 'webrtc':
        sendWebRTCPushMessage('stop')
        break
      default:
        addMessage('不支持的推流类型', 'error')
        ElMessage.error('不支持的推流类型')
    }
    
    // 清理WebRTC连接
    if (peerConnection) {
      peerConnection.close()
      peerConnection = null
    }
    
    isStreaming.value = false
    streamingStatus.value = '已停止'
    rtmpUrl.value = ''
    webrtcPort.value = ''
  } catch (error: any) {
    addMessage(`停止推流失败: ${error.message}`, 'error')
    ElMessage.error(`停止推流失败: ${error.message}`)
  }
}

// 断开连接
const disconnect = () => {
  try {
    addMessage('断开WebSocket连接')
    
    // 停止推流
    if (isStreaming.value) {
      stopStream()
    }
    
    // 关闭WebSocket连接
    if (ws) {
      ws.close()
      ws = null
    }
    
    // 停止媒体流
    if (mediaStream) {
      mediaStream.getTracks().forEach(track => track.stop())
      mediaStream = null
    }
    
    // 清理WebRTC连接
    if (peerConnection) {
      peerConnection.close()
      peerConnection = null
    }
    
    // 清除视频预览
    if (previewVideoRef.value) {
      previewVideoRef.value.srcObject = null
    }
    
    isConnected.value = false
    isStreaming.value = false
    connectionStatus.value = '已断开'
    streamingStatus.value = '未推流'
    wsUrl.value = ''
    rtmpUrl.value = ''
    webrtcPort.value = ''
    
    addMessage('WebSocket连接已断开', 'info')
    ElMessage.info('WebSocket连接已断开')
  } catch (error: any) {
    addMessage(`断开连接失败: ${error.message}`, 'error')
    ElMessage.error(`断开连接失败: ${error.message}`)
  }
}

// 组件挂载时的初始化
onMounted(() => {
  addMessage('组件已挂载', 'info')
})

// 组件卸载时清理资源
onUnmounted(() => {
  disconnect()
})
</script>

<style lang="scss" scoped>
.websocket-v2-stream-test {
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
        
        .preview-video {
          width: 100%;
          height: 100%;
          object-fit: cover;
        }
        
        .no-preview {
          text-align: center;
          color: #9ca3af;
          
          .preview-icon {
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
  .websocket-v2-stream-test {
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