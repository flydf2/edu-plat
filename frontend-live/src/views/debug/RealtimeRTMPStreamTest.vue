<template>
  <div class="realtime-rtmp-stream-test">
    <div class="test-header">
      <h1>实时RTMP推流测试</h1>
      <p>用于测试和调试实时RTMP推流功能</p>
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
            <el-form-item label="数据块间隔(ms)">
              <el-slider 
                v-model="streamConfig.chunkInterval" 
                :min="50" 
                :max="1000" 
                :step="50"
                show-input
              />
            </el-form-item>
            <el-form-item label="视频码率(bps)">
              <el-slider 
                v-model="streamConfig.videoBitrate" 
                :min="500000" 
                :max="5000000" 
                :step="100000"
                show-input
              />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="startTest">开始测试</el-button>
              <el-button type="danger" @click="stopTest" :disabled="!isStreaming">停止测试</el-button>
              <el-button type="warning" @click="pauseTest" :disabled="!isStreaming || isPaused">暂停</el-button>
              <el-button type="success" @click="resumeTest" :disabled="!isPaused">恢复</el-button>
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
            <el-tag :type="getStatusType()">
              {{ getStatusText() }}
            </el-tag>
            <div class="status-details">
              <p><strong>WebSocket连接:</strong> {{ wsStatus }}</p>
              <p><strong>MediaRecorder状态:</strong> {{ mediaRecorderStatus }}</p>
              <p><strong>数据块间隔:</strong> {{ streamConfig.chunkInterval }}ms</p>
              <p><strong>视频码率:</strong> {{ formatBitrate(streamConfig.videoBitrate) }}</p>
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
import { RealtimeRTMPStreamer } from '@/utils/realtimeRTMPStreamer'

// 视频预览引用
const previewVideoRef = ref<HTMLVideoElement | null>(null)

// 响应式数据
const streamConfig = reactive({
  roomId: '1756192783_9bf75d38',
  pushUrl: 'rtmp://localhost:1935/live/1756192783_9bf75d38_10_1e76d60919da9f2b41421ff38c9d1511',
  streamKey: '10_1e76d60919da9f2b41421ff38c9d1511',
  useWebSocket: true,
  chunkInterval: 100, // 100ms间隔，提高实时性
  videoBitrate: 3000000 // 3Mbps码率
})

const isStreaming = ref(false)
const isPaused = ref(false)
const wsStatus = ref('未连接')
const mediaRecorderStatus = ref('未初始化')
const logs = ref<Array<{ time: string; message: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])

// RTMP推流器
const rtmpStreamerRef = ref<RealtimeRTMPStreamer | null>(null)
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

// 获取状态类型
const getStatusType = () => {
  if (isStreaming.value) {
    return isPaused.value ? 'warning' : 'success'
  }
  return 'info'
}

// 获取状态文本
const getStatusText = () => {
  if (isStreaming.value) {
    return isPaused.value ? '已暂停' : '正在推流'
  }
  return '未推流'
}

// 格式化码率
const formatBitrate = (bitrate: number) => {
  if (bitrate >= 1000000) {
    return `${(bitrate / 1000000).toFixed(1)} Mbps`
  }
  if (bitrate >= 1000) {
    return `${(bitrate / 1000).toFixed(1)} kbps`
  }
  return `${bitrate} bps`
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
    addLog('开始实时RTMP推流测试')
    addLog(`推流配置: ${JSON.stringify({
      roomId: streamConfig.roomId,
      pushUrl: streamConfig.pushUrl,
      streamKey: streamConfig.streamKey,
      chunkInterval: streamConfig.chunkInterval,
      videoBitrate: streamConfig.videoBitrate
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
    
    // 创建实时RTMP推流器
    rtmpStreamerRef.value = new RealtimeRTMPStreamer(
      streamConfig.roomId,
      streamConfig.pushUrl,
      streamConfig.streamKey,
      (streaming) => {
        isStreaming.value = streaming
        addLog(streaming ? '推流已开始' : '推流已停止', streaming ? 'success' : 'info')
      }
    )
    
    // 设置配置
    rtmpStreamerRef.value.setUseWebSocket(streamConfig.useWebSocket)
    rtmpStreamerRef.value.setChunkInterval(streamConfig.chunkInterval)
    
    // 启动推流
    const success = await rtmpStreamerRef.value.startStreamingWithStream(stream)
    
    if (success) {
      isPaused.value = false
      addLog('实时RTMP推流启动成功', 'success')
      ElMessage.success('实时RTMP推流启动成功')
    } else {
      addLog('实时RTMP推流启动失败', 'error')
      ElMessage.error('实时RTMP推流启动失败')
    }
  } catch (error: any) {
    addLog(`启动测试失败: ${error.message}`, 'error')
    ElMessage.error(`启动测试失败: ${error.message}`)
  }
}

// 停止测试
const stopTest = () => {
  try {
    addLog('停止实时RTMP推流测试')
    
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
    isPaused.value = false
    wsStatus.value = '未连接'
    mediaRecorderStatus.value = '未初始化'
    
    addLog('实时RTMP推流测试已停止', 'info')
    ElMessage.info('实时RTMP推流测试已停止')
  } catch (error: any) {
    addLog(`停止测试失败: ${error.message}`, 'error')
    ElMessage.error(`停止测试失败: ${error.message}`)
  }
}

// 暂停测试
const pauseTest = () => {
  try {
    if (rtmpStreamerRef.value) {
      rtmpStreamerRef.value.pauseStreaming()
      isPaused.value = true
      addLog('实时RTMP推流已暂停', 'info')
      ElMessage.info('实时RTMP推流已暂停')
    }
  } catch (error: any) {
    addLog(`暂停测试失败: ${error.message}`, 'error')
    ElMessage.error(`暂停测试失败: ${error.message}`)
  }
}

// 恢复测试
const resumeTest = () => {
  try {
    if (rtmpStreamerRef.value) {
      rtmpStreamerRef.value.resumeStreaming()
      isPaused.value = false
      addLog('实时RTMP推流已恢复', 'info')
      ElMessage.info('实时RTMP推流已恢复')
    }
  } catch (error: any) {
    addLog(`恢复测试失败: ${error.message}`, 'error')
    ElMessage.error(`恢复测试失败: ${error.message}`)
  }
}

// 组件卸载时清理资源
onUnmounted(() => {
  stopTest()
})
</script>

<style lang="scss" scoped>
.realtime-rtmp-stream-test {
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
  .realtime-rtmp-stream-test {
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