<template>
  <div class="video-stream-receiver-test">
    <div class="test-header">
      <h1>视频流接收测试</h1>
      <p>用于测试和验证从服务器接收的视频流</p>
    </div>

    <div class="test-content">
      <!-- 配置面板 -->
      <div class="config-panel">
        <el-card>
          <template #header>
            <span>流配置</span>
          </template>
          <el-form :model="streamConfig" label-width="120px">
            <el-form-item label="房间ID">
              <el-input v-model="streamConfig.roomId" placeholder="请输入房间ID" />
            </el-form-item>
            <el-form-item label="流类型">
              <el-select v-model="streamConfig.streamType" placeholder="请选择流类型">
                <el-option label="HLS" value="hls" />
                <el-option label="FLV" value="flv" />
                <el-option label="WebRTC" value="webrtc" />
              </el-select>
            </el-form-item>
            <el-form-item label="自动播放">
              <el-switch v-model="streamConfig.autoplay" />
            </el-form-item>
            <el-form-item label="静音">
              <el-switch v-model="streamConfig.muted" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="startStream">开始播放</el-button>
              <el-button type="danger" @click="stopStream" :disabled="!isPlaying">停止播放</el-button>
              <el-button type="warning" @click="pauseStream" :disabled="!isPlaying || isPaused">暂停</el-button>
              <el-button type="success" @click="resumeStream" :disabled="!isPaused">恢复</el-button>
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
              :autoplay="streamConfig.autoplay"
              :muted="streamConfig.muted"
              controls
              v-if="isPlaying"
            ></video>
            <div v-else class="no-stream">
              <el-icon class="stream-icon"><VideoPlay /></el-icon>
              <p>配置流参数后开始播放</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 状态面板 -->
      <div class="status-panel">
        <el-card>
          <template #header>
            <span>播放状态</span>
          </template>
          <div class="status-info">
            <el-tag :type="getStatusType()">
              {{ getStatusText() }}
            </el-tag>
            <div class="status-details">
              <p><strong>流类型:</strong> {{ streamConfig.streamType.toUpperCase() }}</p>
              <p><strong>房间ID:</strong> {{ streamConfig.roomId }}</p>
              <p><strong>播放地址:</strong> {{ streamUrl }}</p>
              <p><strong>缓冲区:</strong> {{ bufferLength }} ms</p>
              <p><strong>当前时间:</strong> {{ currentTime }} s</p>
              <p><strong>播放速率:</strong> {{ playbackRate }}x</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 日志面板 -->
      <div class="log-panel">
        <el-card>
          <template #header>
            <span>播放日志</span>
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
import Hls from 'hls.js'
import flvjs from 'flv.js'
import { WebSocketWatcherTest } from '@/utils/websocketWatcherTest.js'

// 视频播放器引用
const videoPlayerRef = ref<HTMLVideoElement | null>(null)

// 响应式数据
const streamConfig = reactive({
  roomId: '1756192783_9bf75d38',
  streamType: 'hls',
  autoplay: true,
  muted: true
})

const isPlaying = ref(false)
const isPaused = ref(false)
const streamUrl = ref('')
const bufferLength = ref(0)
const currentTime = ref(0)
const playbackRate = ref(1.0)
const logs = ref<Array<{ time: string; message: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])

// HLS实例
let hlsInstance: Hls | null = null
// FLV实例
let flvInstance: flvjs.Player | null = null
// WebSocket观看测试实例
let webRtcWatcher: WebSocketWatcherTest | null = null
// 播放状态更新定时器
let statusUpdateTimer: number | null = null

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
  if (isPlaying.value) {
    return isPaused.value ? 'warning' : 'success'
  }
  return 'info'
}

// 获取状态文本
const getStatusText = () => {
  if (isPlaying.value) {
    return isPaused.value ? '已暂停' : '正在播放'
  }
  return '未播放'
}

// 构建流URL
const buildStreamUrl = () => {
  const baseUrl = import.meta.env.VITE_STREAM_SERVER_URL || 'http://localhost:8080'
  
  switch (streamConfig.streamType) {
    case 'hls':
      return `${baseUrl}/hls/${streamConfig.roomId}.m3u8`
    case 'flv':
      return `${baseUrl}/flv/${streamConfig.roomId}.flv`
    case 'webrtc':
      // 使用正确的WebRTC观看端点
      const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098'
      // 修复WebSocket URL构建逻辑
      // 环境变量中的/ws前缀需要移除，因为端点已经包含/ws路径
      const baseUrlWithoutWs = wsBaseUrl.replace('/ws', '');
      return `${baseUrlWithoutWs}/api/v1/live/ws/watch/${streamConfig.roomId}`
    default:
      return ''
  }
}

// 初始化HLS播放
const initHlsPlayer = () => {
  if (!videoPlayerRef.value) return
  
  // 检查浏览器是否支持HLS
  if (Hls.isSupported()) {
    hlsInstance = new Hls()
    
    hlsInstance.on(Hls.Events.MEDIA_ATTACHED, () => {
      addLog('HLS媒体已附加', 'success')
    })
    
    hlsInstance.on(Hls.Events.MANIFEST_PARSED, () => {
      addLog('HLS清单已解析', 'success')
    })
    
    hlsInstance.on(Hls.Events.ERROR, (event, data) => {
      addLog(`HLS错误: ${data.type} - ${data.details}`, 'error')
      ElMessage.error(`HLS播放错误: ${data.details}`)
    })
    
    hlsInstance.loadSource(streamUrl.value)
    hlsInstance.attachMedia(videoPlayerRef.value)
  } else if (videoPlayerRef.value.canPlayType('application/vnd.apple.mpegurl')) {
    // Safari原生支持HLS
    videoPlayerRef.value.src = streamUrl.value
    addLog('使用Safari原生HLS支持', 'info')
  } else {
    addLog('浏览器不支持HLS', 'error')
    ElMessage.error('您的浏览器不支持HLS播放')
  }
}

// 初始化FLV播放
const initFlvPlayer = () => {
  if (!videoPlayerRef.value) return
  
  if (flvjs.isSupported()) {
    flvInstance = flvjs.createPlayer({
      type: 'flv',
      url: streamUrl.value
    }, {
      enableWorker: true,
      lazyLoadMaxDuration: 3 * 60,
      seekType: 'range'
    })
    
    flvInstance.on(flvjs.Events.LOADED_METADATA, () => {
      addLog('FLV元数据已加载', 'success')
    })
    
    flvInstance.on(flvjs.Events.ERROR, (e) => {
      addLog(`FLV错误: ${e}`, 'error')
      ElMessage.error(`FLV播放错误: ${e}`)
    })
    
    flvInstance.attachMediaElement(videoPlayerRef.value)
    flvInstance.load()
  } else {
    addLog('浏览器不支持FLV', 'error')
    ElMessage.error('您的浏览器不支持FLV播放')
  }
}

// 初始化WebRTC播放（使用WebSocket测试工具）
const initWebRtcPlayer = () => {
  try {
    if (!streamConfig.roomId) {
      addLog('请输入房间ID', 'error')
      ElMessage.error('请输入房间ID')
      return
    }
    
    addLog(`连接WebRTC观看端点: ${streamUrl.value}`)
    
    // 优先使用增强版WebRTC接收器
    if (typeof window !== 'undefined' && window.RTCPeerConnection) {
      // 动态导入增强版WebRTC接收器
      import('@/utils/enhancedWebRTCReceiver.js').then(({ EnhancedWebRTCReceiver }) => {
        // 创建增强版WebRTC接收器实例
        webRtcWatcher = new EnhancedWebRTCReceiver()
        
        // 连接到观看端点
        webRtcWatcher.connect(
          streamConfig.roomId,
          (message) => {
            // 消息回调
            addLog(`收到消息: ${typeof message === 'object' ? message.type : message}`, 'info')
          },
          (status, description) => {
            // 状态变化回调
            addLog(`连接状态: ${status} - ${description}`, status === 'error' ? 'error' : 'info')
            
            if (status === 'connected') {
              ElMessage.success('WebRTC观看端点连接已建立')
            } else if (status === 'error') {
              ElMessage.error(`WebRTC连接错误: ${description}`)
            }
          },
          (stream) => {
            // 媒体流回调 - 将远程流附加到视频元素
            addLog('收到远程媒体流', 'success')
            if (videoPlayerRef.value) {
              videoPlayerRef.value.srcObject = stream
              addLog('媒体流已附加到视频元素', 'success')
            }
          }
        ).then(() => {
          addLog('WebRTC观看端点连接成功', 'success')
        }).catch((error) => {
          addLog(`WebRTC连接失败: ${error.message}`, 'error')
          ElMessage.error(`WebRTC连接失败: ${error.message}`)
        })
      }).catch((error) => {
        addLog(`加载增强版WebRTC接收器失败: ${error.message}`, 'error')
        // 如果增强版接收器加载失败，回退到原来的实现
        fallbackToSimpleWebRTC()
      })
    } else {
      // 如果浏览器不支持WebRTC，回退到原来的实现
      fallbackToSimpleWebRTC()
    }
  } catch (error: any) {
    addLog(`初始化WebRTC播放失败: ${error.message}`, 'error')
    ElMessage.error(`初始化WebRTC播放失败: ${error.message}`)
  }
}

// 回退到简单WebRTC实现
const fallbackToSimpleWebRTC = () => {
  try {
    import('@/utils/websocketWatcherTest.js').then(({ WebSocketWatcherTest }) => {
      // 创建WebSocket观看测试实例
      webRtcWatcher = new WebSocketWatcherTest()
      
      // 连接到观看端点
      webRtcWatcher.connect(
        streamConfig.roomId,
        (message) => {
          // 消息回调
          addLog(`收到消息: ${typeof message === 'object' ? message.type : message}`, 'info')
        },
        (status, description) => {
          // 状态变化回调
          addLog(`连接状态: ${status} - ${description}`, status === 'error' ? 'error' : 'info')
          
          if (status === 'connected') {
            ElMessage.success('WebRTC观看端点连接已建立')
          } else if (status === 'error') {
            ElMessage.error(`WebRTC连接错误: ${description}`)
          }
        }
      ).then(() => {
        addLog('WebRTC观看端点连接成功', 'success')
      }).catch((error) => {
        addLog(`WebRTC连接失败: ${error.message}`, 'error')
        ElMessage.error(`WebRTC连接失败: ${error.message}`)
      })
    }).catch((error) => {
      addLog(`加载WebSocket观看测试工具失败: ${error.message}`, 'error')
      ElMessage.error(`加载WebSocket观看测试工具失败: ${error.message}`)
    })
  } catch (error: any) {
    addLog(`回退到简单WebRTC实现失败: ${error.message}`, 'error')
    ElMessage.error(`回退到简单WebRTC实现失败: ${error.message}`)
  }
}

// 开始播放
const startStream = () => {
  try {
    if (!streamConfig.roomId) {
      addLog('请输入房间ID', 'error')
      ElMessage.error('请输入房间ID')
      return
    }
    
    // 构建流URL
    streamUrl.value = buildStreamUrl()
    
    if (!streamUrl.value) {
      addLog('无法构建流URL', 'error')
      ElMessage.error('无法构建流URL')
      return
    }
    
    addLog(`开始播放${streamConfig.streamType.toUpperCase()}流: ${streamUrl.value}`)
    
    // 根据流类型初始化播放器
    switch (streamConfig.streamType) {
      case 'hls':
        initHlsPlayer()
        break
      case 'flv':
        initFlvPlayer()
        break
      case 'webrtc':
        initWebRtcPlayer()
        break
      default:
        addLog('不支持的流类型', 'error')
        ElMessage.error('不支持的流类型')
        return
    }
    
    isPlaying.value = true
    isPaused.value = false
    
    // 开始状态更新定时器
    startStatusUpdate()
    
    addLog('流播放已开始', 'success')
    ElMessage.success('流播放已开始')
  } catch (error: any) {
    addLog(`开始播放失败: ${error.message}`, 'error')
    ElMessage.error(`开始播放失败: ${error.message}`)
  }
}

// 停止播放
const stopStream = () => {
  try {
    addLog('停止流播放')
    
    // 停止状态更新定时器
    stopStatusUpdate()
    
    // 清理HLS实例
    if (hlsInstance) {
      hlsInstance.destroy()
      hlsInstance = null
    }
    
    // 清理FLV实例
    if (flvInstance) {
      flvInstance.unload()
      flvInstance.detachMediaElement()
      flvInstance.destroy()
      flvInstance = null
    }
    
    // 清理WebRTC连接
    if (webRtcWatcher) {
      webRtcWatcher.disconnect()
      webRtcWatcher = null
    }
    
    // 清理视频元素
    if (videoPlayerRef.value) {
      videoPlayerRef.value.src = ''
      videoPlayerRef.value.load()
    }
    
    isPlaying.value = false
    isPaused.value = false
    streamUrl.value = ''
    bufferLength.value = 0
    currentTime.value = 0
    
    addLog('流播放已停止', 'info')
    ElMessage.info('流播放已停止')
  } catch (error: any) {
    addLog(`停止播放失败: ${error.message}`, 'error')
    ElMessage.error(`停止播放失败: ${error.message}`)
  }
}

// 暂停播放
const pauseStream = () => {
  try {
    if (videoPlayerRef.value) {
      videoPlayerRef.value.pause()
      isPaused.value = true
      addLog('流播放已暂停', 'info')
      ElMessage.info('流播放已暂停')
    }
  } catch (error: any) {
    addLog(`暂停播放失败: ${error.message}`, 'error')
    ElMessage.error(`暂停播放失败: ${error.message}`)
  }
}

// 恢复播放
const resumeStream = () => {
  try {
    if (videoPlayerRef.value) {
      videoPlayerRef.value.play()
      isPaused.value = false
      addLog('流播放已恢复', 'info')
      ElMessage.info('流播放已恢复')
    }
  } catch (error: any) {
    addLog(`恢复播放失败: ${error.message}`, 'error')
    ElMessage.error(`恢复播放失败: ${error.message}`)
  }
}

// 开始状态更新
const startStatusUpdate = () => {
  stopStatusUpdate()
  
  statusUpdateTimer = window.setInterval(() => {
    if (videoPlayerRef.value) {
      currentTime.value = videoPlayerRef.value.currentTime
      playbackRate.value = videoPlayerRef.value.playbackRate
      
      // 获取缓冲区信息
      if (videoPlayerRef.value.buffered.length > 0) {
        const bufferedEnd = videoPlayerRef.value.buffered.end(0)
        bufferLength.value = Math.round((bufferedEnd - videoPlayerRef.value.currentTime) * 1000)
      }
    }
  }, 1000)
}

// 停止状态更新
const stopStatusUpdate = () => {
  if (statusUpdateTimer) {
    clearInterval(statusUpdateTimer)
    statusUpdateTimer = null
  }
}

// 组件卸载时清理资源
onUnmounted(() => {
  stopStream()
})
</script>

<style lang="scss" scoped>
.video-stream-receiver-test {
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
  .video-stream-receiver-test {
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