<template>
  <div class="webrtc-connection-diagnostics">
    <div class="diagnostics-header">
      <h1>WebRTC连接诊断工具</h1>
      <p>用于深入分析和诊断WebRTC连接问题</p>
    </div>

    <div class="diagnostics-content">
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
            <el-form-item label="详细日志">
              <el-switch v-model="connectionConfig.verboseLogging" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="startConnectionTest">开始连接测试</el-button>
              <el-button type="danger" @click="disconnect" :disabled="!isConnected">断开连接</el-button>
              <el-button type="warning" @click="resetTest">重置测试</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <!-- 连接状态面板 -->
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
              <p><strong>WebSocket连接:</strong> {{ wsConnectionStatus }}</p>
              <p><strong>PeerConnection状态:</strong> {{ peerConnectionState }}</p>
              <p><strong>ICE连接状态:</strong> {{ iceConnectionState }}</p>
              <p><strong>信令状态:</strong> {{ signalingState }}</p>
              <p><strong>连接时间:</strong> {{ connectionTime }}</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 信令交换面板 -->
      <div class="signaling-panel">
        <el-card>
          <template #header>
            <span>信令交换</span>
          </template>
          <div class="signaling-info">
            <div class="signaling-section">
              <h3>发送的消息</h3>
              <div class="message-list sent-messages">
                <div 
                  v-for="(message, index) in sentMessages" 
                  :key="index" 
                  class="message-item sent"
                >
                  <span class="message-time">[{{ message.time }}]</span>
                  <span class="message-content">{{ message.content }}</span>
                </div>
              </div>
            </div>
            <div class="signaling-section">
              <h3>接收的消息</h3>
              <div class="message-list received-messages">
                <div 
                  v-for="(message, index) in receivedMessages" 
                  :key="index" 
                  class="message-item received"
                >
                  <span class="message-time">[{{ message.time }}]</span>
                  <span class="message-content">{{ message.content }}</span>
                </div>
              </div>
            </div>
          </div>
        </el-card>
      </div>

      <!-- ICE候选面板 -->
      <div class="ice-panel">
        <el-card>
          <template #header>
            <span>ICE候选信息</span>
          </template>
          <div class="ice-info">
            <div class="ice-section">
              <h3>本地候选</h3>
              <div class="candidate-list local-candidates">
                <div 
                  v-for="(candidate, index) in localCandidates" 
                  :key="index" 
                  class="candidate-item"
                >
                  <p><strong>类型:</strong> {{ candidate.type }}</p>
                  <p><strong>协议:</strong> {{ candidate.protocol }}</p>
                  <p><strong>地址:</strong> {{ candidate.address }}</p>
                  <p><strong>端口:</strong> {{ candidate.port }}</p>
                </div>
              </div>
            </div>
            <div class="ice-section">
              <h3>远程候选</h3>
              <div class="candidate-list remote-candidates">
                <div 
                  v-for="(candidate, index) in remoteCandidates" 
                  :key="index" 
                  class="candidate-item"
                >
                  <p><strong>类型:</strong> {{ candidate.type }}</p>
                  <p><strong>协议:</strong> {{ candidate.protocol }}</p>
                  <p><strong>地址:</strong> {{ candidate.address }}</p>
                  <p><strong>端口:</strong> {{ candidate.port }}</p>
                </div>
              </div>
            </div>
          </div>
        </el-card>
      </div>

      <!-- SDP信息面板 -->
      <div class="sdp-panel">
        <el-card>
          <template #header>
            <span>SDP信息</span>
          </template>
          <div class="sdp-info">
            <div class="sdp-section">
              <h3>本地SDP</h3>
              <pre class="sdp-content">{{ localSdp }}</pre>
            </div>
            <div class="sdp-section">
              <h3>远程SDP</h3>
              <pre class="sdp-content">{{ remoteSdp }}</pre>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 日志面板 -->
      <div class="log-panel">
        <el-card>
          <template #header>
            <span>诊断日志</span>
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

// 响应式数据
const connectionConfig = reactive({
  roomId: '1756192783_9bf75d38',
  wsUrl: '',
  verboseLogging: true
})

const isConnected = ref(false)
const wsConnectionStatus = ref('未连接')
const peerConnectionState = ref('未初始化')
const iceConnectionState = ref('未初始化')
const signalingState = ref('未初始化')
const connectionTime = ref('')
const localSdp = ref('')
const remoteSdp = ref('')
const logs = ref<Array<{ time: string; message: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])
const sentMessages = ref<Array<{ time: string; content: string }>>([])
const receivedMessages = ref<Array<{ time: string; content: string }>>([])
const localCandidates = ref<Array<any>>([])
const remoteCandidates = ref<Array<any>>([])

// WebSocket和PeerConnection实例
let ws: WebSocket | null = null
let peerConnection: RTCPeerConnection | null = null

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
  if (logs.value.length > 500) {
    logs.value.shift()
  }
  
  console.log(`[${time}] ${message}`)
}

// 清空日志
const clearLogs = () => {
  logs.value = []
  sentMessages.value = []
  receivedMessages.value = []
  localCandidates.value = []
  remoteCandidates.value = []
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
  // 如果用户手动输入了WebSocket URL，则使用用户输入的
  if (connectionConfig.wsUrl) {
    return connectionConfig.wsUrl
  }
  
  // 否则自动构建
  const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098'
  // 修复WebSocket URL构建逻辑
  const baseUrlWithoutWs = wsBaseUrl.replace('/ws', '')
  return `${baseUrlWithoutWs}/api/v1/live/ws/watch/${connectionConfig.roomId}`
}

// 添加发送消息记录
const addSentMessage = (content: string) => {
  const now = new Date()
  const time = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`
  
  sentMessages.value.push({
    time,
    content
  })
  
  // 限制消息数量
  if (sentMessages.value.length > 100) {
    sentMessages.value.shift()
  }
}

// 添加接收消息记录
const addReceivedMessage = (content: string) => {
  const now = new Date()
  const time = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`
  
  receivedMessages.value.push({
    time,
    content
  })
  
  // 限制消息数量
  if (receivedMessages.value.length > 100) {
    receivedMessages.value.shift()
  }
}

// 添加ICE候选
const addLocalCandidate = (candidate: any) => {
  localCandidates.value.push({
    type: candidate.type || 'unknown',
    protocol: candidate.protocol || 'unknown',
    address: candidate.address || candidate.ip || 'unknown',
    port: candidate.port || 'unknown'
  })
  
  // 限制候选数量
  if (localCandidates.value.length > 50) {
    localCandidates.value.shift()
  }
}

// 添加远程ICE候选
const addRemoteCandidate = (candidate: any) => {
  remoteCandidates.value.push({
    type: candidate.type || 'unknown',
    protocol: candidate.protocol || 'unknown',
    address: candidate.address || candidate.ip || 'unknown',
    port: candidate.port || 'unknown'
  })
  
  // 限制候选数量
  if (remoteCandidates.value.length > 50) {
    remoteCandidates.value.shift()
  }
}

// 初始化PeerConnection
const initPeerConnection = () => {
  try {
    addLog('初始化PeerConnection', 'info')
    
    // 创建RTCPeerConnection配置
    const configuration = {
      iceServers: [
        { urls: 'stun:stun.l.google.com:19302' },
        { urls: 'stun:stun1.l.google.com:19302' }
      ]
    }
    
    // 创建RTCPeerConnection
    peerConnection = new RTCPeerConnection(configuration)
    
    // 设置事件处理
    peerConnection.onicecandidate = (event) => {
      if (event.candidate) {
        addLog(`生成本地ICE候选: ${event.candidate.type} ${event.candidate.address}:${event.candidate.port}`, 'info')
        addLocalCandidate(event.candidate)
        
        // 发送ICE候选到服务器
        if (ws && ws.readyState === WebSocket.OPEN) {
          const message = {
            type: 'ice-candidate',
            payload: event.candidate
          }
          ws.send(JSON.stringify(message))
          addSentMessage(`ICE候选: ${event.candidate.type}`)
        }
      }
    }
    
    peerConnection.oniceconnectionstatechange = () => {
      iceConnectionState.value = peerConnection?.iceConnectionState || 'unknown'
      addLog(`ICE连接状态变化: ${iceConnectionState.value}`, 'info')
    }
    
    peerConnection.onsignalingstatechange = () => {
      signalingState.value = peerConnection?.signalingState || 'unknown'
      addLog(`信令状态变化: ${signalingState.value}`, 'info')
    }
    
    peerConnection.onconnectionstatechange = () => {
      peerConnectionState.value = peerConnection?.connectionState || 'unknown'
      addLog(`PeerConnection状态变化: ${peerConnectionState.value}`, 'info')
      
      if (peerConnection?.connectionState === 'connected') {
        isConnected.value = true
        connectionTime.value = new Date().toLocaleString()
        addLog('PeerConnection连接已建立', 'success')
        ElMessage.success('PeerConnection连接已建立')
      } else if (peerConnection?.connectionState === 'failed') {
        addLog('PeerConnection连接失败', 'error')
        ElMessage.error('PeerConnection连接失败')
      }
    }
    
    peerConnection.ontrack = (event) => {
      addLog(`收到远程媒体轨道: ${event.track.kind}`, 'info')
    }
    
    addLog('PeerConnection初始化完成', 'success')
    return true
  } catch (error: any) {
    addLog(`PeerConnection初始化失败: ${error.message}`, 'error')
    ElMessage.error(`PeerConnection初始化失败: ${error.message}`)
    return false
  }
}

// 处理SDP Offer
const handleOffer = async (offer: any) => {
  try {
    if (!peerConnection) {
      addLog('PeerConnection未初始化', 'error')
      return
    }
    
    addLog('收到SDP Offer', 'info')
    remoteSdp.value = JSON.stringify(offer, null, 2)
    addReceivedMessage('SDP Offer')
    
    // 设置远程描述
    await peerConnection.setRemoteDescription(new RTCSessionDescription(offer))
    addLog('远程SDP设置完成', 'success')
    
    // 创建Answer
    const answer = await peerConnection.createAnswer()
    addLog('SDP Answer创建完成', 'success')
    localSdp.value = JSON.stringify(answer, null, 2)
    
    // 设置本地描述
    await peerConnection.setLocalDescription(answer)
    addLog('本地SDP设置完成', 'success')
    
    // 发送Answer到服务器
    if (ws && ws.readyState === WebSocket.OPEN) {
      const message = {
        type: 'answer',
        payload: answer
      }
      ws.send(JSON.stringify(message))
      addSentMessage('SDP Answer')
      addLog('SDP Answer已发送', 'success')
    }
  } catch (error: any) {
    addLog(`处理SDP Offer失败: ${error.message}`, 'error')
    ElMessage.error(`处理SDP Offer失败: ${error.message}`)
  }
}

// 处理ICE候选
const handleIceCandidate = async (candidate: any) => {
  try {
    if (!peerConnection) {
      addLog('PeerConnection未初始化', 'error')
      return
    }
    
    addLog(`收到远程ICE候选: ${candidate.type} ${candidate.address}:${candidate.port}`, 'info')
    addRemoteCandidate(candidate)
    addReceivedMessage(`ICE候选: ${candidate.type}`)
    
    // 添加远程候选
    await peerConnection.addIceCandidate(new RTCIceCandidate(candidate))
    addLog('远程ICE候选添加完成', 'success')
  } catch (error: any) {
    addLog(`处理ICE候选失败: ${error.message}`, 'error')
    ElMessage.error(`处理ICE候选失败: ${error.message}`)
  }
}

// 初始化WebSocket连接
const initWebSocket = (): Promise<boolean> => {
  return new Promise((resolve, reject) => {
    try {
      const wsUrl = buildWebSocketUrl()
      addLog(`尝试连接WebSocket: ${wsUrl}`, 'info')
      wsConnectionStatus.value = '连接中'
      
      // 设置连接超时
      const timeout = setTimeout(() => {
        addLog('WebSocket连接超时', 'error')
        wsConnectionStatus.value = '连接超时'
        if (ws) {
          ws.close()
          ws = null
        }
        reject(new Error('连接超时'))
      }, 10000) // 10秒超时
      
      ws = new WebSocket(wsUrl)
      
      ws.onopen = () => {
        clearTimeout(timeout)
        wsConnectionStatus.value = '已连接'
        addLog('WebSocket连接已建立', 'success')
        ElMessage.success('WebSocket连接已建立')
        resolve(true)
      }
      
      ws.onerror = (error) => {
        clearTimeout(timeout)
        wsConnectionStatus.value = '连接错误'
        addLog(`WebSocket连接错误: ${JSON.stringify(error)}`, 'error')
        ElMessage.error('WebSocket连接错误')
        reject(new Error('WebSocket连接错误'))
      }
      
      ws.onmessage = (event) => {
        try {
          // 首先检查是否为二进制数据
          if (event.data instanceof ArrayBuffer || event.data instanceof Blob) {
            const dataSize = event.data instanceof ArrayBuffer ? event.data.byteLength : 
                            event.data instanceof Blob ? event.data.size : 0;
            
            if (connectionConfig.verboseLogging) {
              addLog(`收到WebSocket二进制数据: ${dataSize} bytes`, 'info');
            }
            
            // 如果是媒体流数据，可以进一步处理
            if (dataSize > 0) {
              // 这里可以添加对媒体数据的处理逻辑
              // 例如：统计、分析等
            }
            
            return;
          }
          
          // 处理文本数据（JSON格式）
          const data = JSON.parse(event.data);
          addReceivedMessage(data.type);
          
          if (connectionConfig.verboseLogging) {
            addLog(`收到WebSocket消息: ${data.type}`, 'info');
          }
          
          // 处理不同类型的消息（根据您整理的WebSocket消息类型）
          switch (data.type) {
            // 系统连接相关类型
            case 'connected':
              addLog('观看者已连接', 'success');
              addReceivedMessage('connected');
              break;
            case 'error':
              addLog(`服务端错误: ${data.payload}`, 'error');
              ElMessage.error(`服务端错误: ${data.payload}`);
              addReceivedMessage(`error: ${data.payload}`);
              break;
            case 'heartbeat':
              addLog('收到心跳消息', 'info');
              addReceivedMessage('heartbeat');
              break;
              
            // 房间信息相关类型
            case 'room_info':
              addLog(`房间信息: ${JSON.stringify(data.payload)}`, 'info');
              addReceivedMessage(`room_info: ${JSON.stringify(data.payload)}`);
              break;
              
            // 推流控制相关类型
            case 'init':
              addLog('推流初始化', 'info');
              addReceivedMessage('init');
              break;
            case 'start':
              addLog('开始推流', 'info');
              addReceivedMessage('start');
              break;
            case 'stop':
              addLog('停止推流', 'info');
              addReceivedMessage('stop');
              break;
            case 'pause':
              addLog('暂停推流', 'info');
              addReceivedMessage('pause');
              break;
            case 'resume':
              addLog('恢复推流', 'info');
              addReceivedMessage('resume');
              break;
            case 'watcher_join':
              addLog('观看者加入', 'info');
              addReceivedMessage('watcher_join');
              break;
            case 'watcher_leave':
              addLog('观看者离开', 'info');
              addReceivedMessage('watcher_leave');
              break;
              
            // 推流状态相关类型
            case 'stream-ready':
              addLog('流已准备就绪，初始化PeerConnection', 'info');
              addReceivedMessage('stream-ready');
              initPeerConnection();
              break;
            case 'stream-started':
              addLog('推流已开始', 'success');
              addReceivedMessage('stream-started');
              break;
            case 'stream-stopped':
              addLog('推流已停止', 'warn');
              addReceivedMessage('stream-stopped');
              break;
            case 'stream-paused':
              addLog('推流已暂停', 'warn');
              addReceivedMessage('stream-paused');
              break;
            case 'stream-resumed':
              addLog('推流已恢复', 'success');
              addReceivedMessage('stream-resumed');
              break;
              
            // 直播状态相关类型
            case 'stream_started':
              addLog('直播开始', 'success');
              addReceivedMessage('stream_started');
              break;
            case 'stream_stopped':
              addLog('直播结束', 'warn');
              addReceivedMessage('stream_stopped');
              break;
              
            // WebRTC相关类型
            case 'offer':
              addLog('收到SDP Offer', 'info');
              addReceivedMessage('offer');
              handleOffer(data.payload);
              break;
            case 'answer':
              addLog('收到SDP Answer', 'info');
              addReceivedMessage('answer');
              // 在观看端通常不会收到answer，但为了完整性保留
              break;
            case 'ice-candidate':
              addLog('收到ICE候选', 'info');
              addReceivedMessage('ice-candidate');
              handleIceCandidate(data.payload);
              break;
              
            default:
              addLog(`未知消息类型: ${data.type}`, 'warn');
              addReceivedMessage(`unknown: ${data.type}`);
          }
        } catch (error) {
          // 如果不是JSON格式，且不是二进制数据，记录原始数据
          const dataStr = typeof event.data === 'string' ? event.data.substring(0, 100) : '[非字符串数据]';
          if (connectionConfig.verboseLogging) {
            addLog(`收到WebSocket原始数据: ${dataStr}`, 'info');
          }
        }
      }
      
      ws.onclose = (event) => {
        clearTimeout(timeout)
        wsConnectionStatus.value = '已断开'
        isConnected.value = false
        addLog(`WebSocket连接已关闭: ${event.code} ${event.reason}`, 'info')
        
        // 清理资源
        cleanup()
      }
    } catch (error: any) {
      addLog(`初始化WebSocket失败: ${error.message}`, 'error')
      ElMessage.error(`初始化WebSocket失败: ${error.message}`)
      reject(error)
    }
  })
}

// 开始连接测试
const startConnectionTest = async () => {
  try {
    if (!connectionConfig.roomId) {
      addLog('请输入房间ID', 'error')
      ElMessage.error('请输入房间ID')
      return
    }
    
    addLog('开始WebRTC连接测试', 'info')
    
    // 初始化WebSocket连接
    await initWebSocket()
    
    // 发送加入消息
    if (ws && ws.readyState === WebSocket.OPEN) {
      const joinMessage = {
        type: 'watcher_join',
        roomId: connectionConfig.roomId,
        timestamp: Date.now()
      }
      ws.send(JSON.stringify(joinMessage))
      addSentMessage('观看者加入')
      addLog('观看者加入消息已发送', 'success')
    }
  } catch (error: any) {
    addLog(`连接测试失败: ${error.message}`, 'error')
    ElMessage.error(`连接测试失败: ${error.message}`)
  }
}

// 断开连接
const disconnect = () => {
  try {
    addLog('断开连接', 'info')
    
    // 发送离开消息
    if (ws && ws.readyState === WebSocket.OPEN) {
      const leaveMessage = {
        type: 'watcher_leave',
        roomId: connectionConfig.roomId,
        timestamp: Date.now()
      }
      ws.send(JSON.stringify(leaveMessage))
      addSentMessage('观看者离开')
    }
    
    // 清理资源
    cleanup()
    
    addLog('连接已断开', 'info')
    ElMessage.info('连接已断开')
  } catch (error: any) {
    addLog(`断开连接失败: ${error.message}`, 'error')
    ElMessage.error(`断开连接失败: ${error.message}`)
  }
}

// 清理资源
const cleanup = () => {
  try {
    // 关闭WebSocket
    if (ws) {
      ws.close()
      ws = null
    }
    
    // 关闭PeerConnection
    if (peerConnection) {
      peerConnection.close()
      peerConnection = null
    }
    
    // 重置状态
    isConnected.value = false
    wsConnectionStatus.value = '未连接'
    peerConnectionState.value = '未初始化'
    iceConnectionState.value = '未初始化'
    signalingState.value = '未初始化'
    connectionTime.value = ''
    localSdp.value = ''
    remoteSdp.value = ''
  } catch (error: any) {
    addLog(`清理资源失败: ${error.message}`, 'error')
  }
}

// 重置测试
const resetTest = () => {
  try {
    disconnect()
    clearLogs()
    addLog('测试已重置', 'info')
    ElMessage.info('测试已重置')
  } catch (error: any) {
    addLog(`重置测试失败: ${error.message}`, 'error')
    ElMessage.error(`重置测试失败: ${error.message}`)
  }
}

// 组件卸载时清理资源
onUnmounted(() => {
  cleanup()
})
</script>

<style lang="scss" scoped>
.webrtc-connection-diagnostics {
  padding: 20px;
  max-width: 1400px;
  margin: 0 auto;
  
  .diagnostics-header {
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
  
  .diagnostics-content {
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
    
    .signaling-panel {
      grid-column: 1 / 3;
      
      .signaling-info {
        display: grid;
        grid-template-columns: 1fr 1fr;
        gap: 20px;
        
        .signaling-section {
          h3 {
            margin: 0 0 12px 0;
            color: #374151;
            font-size: 16px;
          }
          
          .message-list {
            max-height: 200px;
            overflow-y: auto;
            background: #1f2937;
            border-radius: 4px;
            padding: 12px;
            
            .message-item {
              margin-bottom: 4px;
              font-family: monospace;
              font-size: 12px;
              color: #e5e7eb;
              
              &.sent {
                color: #60a5fa;
              }
              
              &.received {
                color: #4ade80;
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
    
    .ice-panel {
      grid-column: 1 / 3;
      
      .ice-info {
        display: grid;
        grid-template-columns: 1fr 1fr;
        gap: 20px;
        
        .ice-section {
          h3 {
            margin: 0 0 12px 0;
            color: #374151;
            font-size: 16px;
          }
          
          .candidate-list {
            max-height: 200px;
            overflow-y: auto;
            
            .candidate-item {
              padding: 8px;
              border: 1px solid #e5e7eb;
              border-radius: 4px;
              margin-bottom: 8px;
              
              p {
                margin: 4px 0;
                font-size: 12px;
                
                strong {
                  color: #374151;
                }
              }
            }
          }
        }
      }
    }
    
    .sdp-panel {
      grid-column: 1 / 3;
      
      .sdp-info {
        display: grid;
        grid-template-columns: 1fr 1fr;
        gap: 20px;
        
        .sdp-section {
          h3 {
            margin: 0 0 12px 0;
            color: #374151;
            font-size: 16px;
          }
          
          .sdp-content {
            max-height: 200px;
            overflow-y: auto;
            background: #1f2937;
            border-radius: 4px;
            padding: 12px;
            color: #e5e7eb;
            font-family: monospace;
            font-size: 12px;
            white-space: pre-wrap;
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
  .webrtc-connection-diagnostics {
    .diagnostics-content {
      grid-template-columns: 1fr;
      
      .config-panel,
      .signaling-panel,
      .ice-panel,
      .sdp-panel,
      .log-panel {
        grid-column: 1;
      }
      
      .signaling-info,
      .ice-info,
      .sdp-info {
        grid-template-columns: 1fr;
      }
    }
  }
}
</style>