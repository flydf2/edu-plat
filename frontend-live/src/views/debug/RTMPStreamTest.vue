<template>
  <div class="rtmp-stream-test">
    <div class="test-header">
      <h1>RTMP推流测试</h1>
      <p>用于测试和调试RTMP推流功能</p>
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
            <el-form-item label="推流地址">
              <el-input v-model="streamConfig.pushUrl" placeholder="请输入RTMP推流地址" />
            </el-form-item>
            <el-form-item label="推流密钥">
              <el-input v-model="streamConfig.streamKey" placeholder="请输入推流密钥" />
            </el-form-item>
            <el-form-item label="使用WebSocket">
              <el-switch v-model="streamConfig.useWebSocket" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="startTest">开始测试</el-button>
              <el-button type="danger" @click="stopTest" :disabled="!isStreaming">停止测试</el-button>
              <el-button type="info" @click="testWebSocketConnection">测试WebSocket连接</el-button>
            </el-form-item>
            <el-form-item>
              <el-button type="warning" @click="testPublishEndpoint">测试推流端点</el-button>
              <el-button type="warning" @click="testWatchEndpoint">测试观看端点</el-button>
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
              v-if="isStreaming"
            ></video>
            <div v-else class="no-preview">
              <el-icon class="preview-icon"><VideoCamera /></el-icon>
              <p>开始推流后显示预览</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 状态面板 -->
      <div class="status-panel">
        <el-card>
          <template #header>
            <span>推流状态</span>
          </template>
          <div class="status-info">
            <el-tag :type="isStreaming ? 'success' : 'info'">
              {{ isStreaming ? '正在推流' : '未推流' }}
            </el-tag>
            <div class="status-details">
              <p><strong>WebSocket连接:</strong> {{ wsStatus }}</p>
              <p><strong>MediaRecorder状态:</strong> {{ mediaRecorderStatus }}</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 日志面板 -->
      <div class="log-panel">
        <el-card>
          <template #header>
            <span>推流日志</span>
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
import { VideoCamera } from '@element-plus/icons-vue'
import { RTMPStreamer } from '@/utils/rtmpStreamer'
import { websocketTester } from '@/utils/websocketTest'

// 视频预览引用
const previewVideoRef = ref<HTMLVideoElement | null>(null)

// 响应式数据
const streamConfig = reactive({
  roomId: '1756192783_9bf75d38',
  pushUrl: 'rtmp://localhost:1935/live/1756192783_9bf75d38_10_1e76d60919da9f2b41421ff38c9d1511',
  streamKey: '10_1e76d60919da9f2b41421ff38c9d1511',
  useWebSocket: true
})

const isStreaming = ref(false)
const wsStatus = ref('未连接')
const mediaRecorderStatus = ref('未初始化')
const logs = ref<Array<{ time: string; message: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])

// RTMP推流器
const rtmpStreamerRef = ref<RTMPStreamer | null>(null)
const mediaStreamRef = ref<MediaStream | null>(null)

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
  if (logs.value.length > 100) {
    logs.value.shift()
  }
  
  console.log(`[${time}] ${message}`)
}

// 清空日志
const clearLogs = () => {
  logs.value = []
}

// 测试WebSocket连接
const testWebSocketConnection = async () => {
  try {
    addLog('测试WebSocket连接...')
    const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098'
    // 使用正确的URL格式，移除/ws前缀，因为端点已经包含/ws路径
    const baseUrl = wsBaseUrl.replace('/ws', '');
    // 使用正确的推流端点：ws://localhost:8098/api/v1/live/ws/publish/{streamKey}
    const wsUrl = `${baseUrl}/api/v1/live/ws/publish/${streamConfig.streamKey}`
    
    addLog(`尝试连接到: ${wsUrl}`)
    
    const ws = new WebSocket(wsUrl)
    
    const timeout = setTimeout(() => {
      addLog('WebSocket连接超时', 'error')
      if (ws.readyState === WebSocket.CONNECTING) {
        ws.close()
      }
    }, 5000)
    
    ws.onopen = () => {
      clearTimeout(timeout)
      addLog('WebSocket连接成功', 'success')
      ws.send(JSON.stringify({
        type: 'test',
        message: '连接测试',
        roomId: streamConfig.roomId,
        streamKey: streamConfig.streamKey
      }))
      ws.close()
    }
    
    ws.onerror = (error) => {
      clearTimeout(timeout)
      addLog(`WebSocket连接错误: ${JSON.stringify(error)}`, 'error')
    }
    
    ws.onclose = () => {
      addLog('WebSocket连接已关闭')
    }
  } catch (error: any) {
    addLog(`WebSocket测试失败: ${error.message}`, 'error')
  }
}

// 测试推流端点
const testPublishEndpoint = async () => {
  try {
    addLog('测试推流端点...')
    const result = await websocketTester.testPublishEndpoint(streamConfig.streamKey)
    addLog(`推流端点测试${result ? '成功' : '失败'}`, result ? 'success' : 'error')
    ElMessage[result ? 'success' : 'error'](`推流端点测试${result ? '成功' : '失败'}`)
  } catch (error: any) {
    addLog(`推流端点测试失败: ${error.message}`, 'error')
    ElMessage.error(`推流端点测试失败: ${error.message}`)
  }
}

// 测试观看端点
const testWatchEndpoint = async () => {
  try {
    addLog('测试观看端点...')
    const result = await websocketTester.testWatchEndpoint(streamConfig.roomId)
    addLog(`观看端点测试${result ? '成功' : '失败'}`, result ? 'success' : 'error')
    ElMessage[result ? 'success' : 'error'](`观看端点测试${result ? '成功' : '失败'}`)
  } catch (error: any) {
    addLog(`观看端点测试失败: ${error.message}`, 'error')
    ElMessage.error(`观看端点测试失败: ${error.message}`)
  }
}

// 获取媒体流
const getMediaStream = async (): Promise<MediaStream | null> => {
  try {
    if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
      addLog('浏览器不支持媒体设备访问', 'error')
      ElMessage.error('您的浏览器不支持摄像头访问')
      return null
    }

    const stream = await navigator.mediaDevices.getUserMedia({
      video: {
        width: { ideal: 1280 },
        height: { ideal: 720 },
        frameRate: { ideal: 30 }
      },
      audio: true
    })

    addLog('成功获取媒体流', 'success')
    return stream
  } catch (error: any) {
    addLog(`获取媒体流失败: ${error.message}`, 'error')
    ElMessage.error(`获取媒体流失败: ${error.message}`)
    return null
  }
}

// 开始测试
const startTest = async () => {
  try {
    addLog('开始RTMP推流测试')
    addLog(`推流配置: ${JSON.stringify({
      roomId: streamConfig.roomId,
      pushUrl: streamConfig.pushUrl,
      streamKey: streamConfig.streamKey
    })}`)
    
    // 获取媒体流
    const stream = await getMediaStream()
    if (!stream) {
      return
    }
    
    mediaStreamRef.value = stream
    
    // 设置视频预览
    if (previewVideoRef.value) {
      previewVideoRef.value.srcObject = stream
    }
    
    // 创建RTMP推流器
    rtmpStreamerRef.value = new RTMPStreamer(
      streamConfig.roomId,
      streamConfig.pushUrl,
      streamConfig.streamKey,
      (streaming) => {
        isStreaming.value = streaming
        addLog(streaming ? '推流已开始' : '推流已停止', streaming ? 'success' : 'info')
      }
    )
    
    // 设置WebSocket使用选项
    rtmpStreamerRef.value.setUseWebSocket(streamConfig.useWebSocket)
    
    // 启动推流
    const success = await rtmpStreamerRef.value.startStreamingWithStream(stream)
    
    if (success) {
      addLog('RTMP推流启动成功', 'success')
      ElMessage.success('RTMP推流启动成功')
    } else {
      addLog('RTMP推流启动失败', 'error')
      ElMessage.error('RTMP推流启动失败')
    }
  } catch (error: any) {
    addLog(`启动测试失败: ${error.message}`, 'error')
    ElMessage.error(`启动测试失败: ${error.message}`)
  }
}

// 停止测试
const stopTest = () => {
  try {
    addLog('停止RTMP推流测试')
    
    // 停止推流
    if (rtmpStreamerRef.value) {
      rtmpStreamerRef.value.stopStreaming()
      rtmpStreamerRef.value = null
    }
    
    // 停止媒体流
    if (mediaStreamRef.value) {
      mediaStreamRef.value.getTracks().forEach(track => track.stop())
      mediaStreamRef.value = null
    }
    
    // 清除视频预览
    if (previewVideoRef.value) {
      previewVideoRef.value.srcObject = null
    }
    
    isStreaming.value = false
    wsStatus.value = '未连接'
    mediaRecorderStatus.value = '未初始化'
    
    addLog('RTMP推流测试已停止', 'info')
    ElMessage.info('RTMP推流测试已停止')
  } catch (error: any) {
    addLog(`停止测试失败: ${error.message}`, 'error')
    ElMessage.error(`停止测试失败: ${error.message}`)
  }
}

// 组件卸载时清理资源
onUnmounted(() => {
  stopTest()
})
</script>

<style lang="scss" scoped>
.rtmp-stream-test {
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
  .rtmp-stream-test {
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