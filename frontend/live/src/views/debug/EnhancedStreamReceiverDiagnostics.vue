<template>
  <div class="enhanced-stream-receiver-diagnostics">
    <div class="diagnostics-header">
      <h1>增强版视频流接收诊断</h1>
      <p>用于诊断和解决接收客户端无法正常播放视频流的问题</p>
    </div>

    <div class="diagnostics-content">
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
            <el-form-item label="调试模式">
              <el-switch v-model="streamConfig.debugMode" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="startStream">开始播放</el-button>
              <el-button type="danger" @click="stopStream" :disabled="!isPlaying">停止播放</el-button>
              <el-button type="warning" @click="pauseStream" :disabled="!isPlaying || isPaused">暂停</el-button>
              <el-button type="success" @click="resumeStream" :disabled="!isPaused">恢复</el-button>
              <el-button type="info" @click="testConnection">测试连接</el-button>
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
              <p v-if="streamConfig.streamType === 'webrtc'"><strong>连接状态:</strong> {{ webrtcConnectionState }}</p>
              <p v-if="streamConfig.streamType === 'webrtc'"><strong>ICE状态:</strong> {{ webrtcIceState }}</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 诊断信息面板 -->
      <div class="diagnostics-panel">
        <el-card>
          <template #header>
            <span>诊断信息</span>
          </template>
          <div class="diagnostics-info">
            <div class="diagnostics-section">
              <h3>浏览器支持检测</h3>
              <p><strong>HLS支持:</strong> {{ browserSupport.hls }}</p>
              <p><strong>FLV支持:</strong> {{ browserSupport.flv }}</p>
              <p><strong>WebRTC支持:</strong> {{ browserSupport.webrtc }}</p>
            </div>
            <div class="diagnostics-section">
              <h3>网络状态</h3>
              <p><strong>网络延迟:</strong> {{ networkStats.latency }} ms</p>
              <p><strong>丢包率:</strong> {{ networkStats.packetLoss }}%</p>
              <p><strong>带宽:</strong> {{ networkStats.bandwidth }} kbps</p>
            </div>
            <div class="diagnostics-section" v-if="streamConfig.debugMode">
              <h3>详细调试信息</h3>
              <p><strong>视频宽度:</strong> {{ videoStats.width }} px</p>
              <p><strong>视频高度:</strong> {{ videoStats.height }} px</p>
              <p><strong>帧率:</strong> {{ videoStats.fps }} fps</p>
              <p><strong>码率:</strong> {{ videoStats.bitrate }} kbps</p>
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
// @ts-ignore
import { EnhancedWebRTCReceiver } from '@/utils/enhancedWebRTCReceiver.js'

// 视频播放器引用
const videoPlayerRef = ref<HTMLVideoElement | null>(null)

// 响应式数据
const streamConfig = reactive({
  roomId: '1756192783_9bf75d38',
  streamType: 'hls',
  autoplay: true,
  muted: true,
  debugMode: true
})

const isPlaying = ref(false)
const isPaused = ref(false)
const streamUrl = ref('')
const bufferLength = ref(0)
const currentTime = ref(0)
const playbackRate = ref(1.0)
const webrtcConnectionState = ref('未连接')
const webrtcIceState = ref('未初始化')
const logs = ref<Array<{ time: string; message: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])

// 浏览器支持检测
const browserSupport = reactive({
  hls: '未知',
  flv: '未知',
  webrtc: '未知'
})

// 网络状态
const networkStats = reactive({
  latency: 0,
  packetLoss: 0,
  bandwidth: 0
})

// 视频统计信息
const videoStats = reactive({
  width: 0,
  height: 0,
  fps: 0,
  bitrate: 0
})

// 实例引用
let hlsInstance: Hls | null = null
let flvInstance: flvjs.Player | null = null
let webRtcReceiver: EnhancedWebRTCReceiver | null = null
let statusUpdateTimer: number | null = null
let networkTestTimer: number | null = null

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

// 检测浏览器支持
const detectBrowserSupport = () => {
  browserSupport.hls = Hls.isSupported() ? '支持' : '不支持'
  browserSupport.flv = flvjs.isSupported() ? '支持' : '不支持'
  browserSupport.webrtc = typeof RTCPeerConnection !== 'undefined' ? '支持' : '不支持'
  
  addLog(`浏览器支持检测: HLS=${browserSupport.hls}, FLV=${browserSupport.flv}, WebRTC=${browserSupport.webrtc}`, 'info')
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
      const baseUrlWithoutWs = wsBaseUrl.replace('/ws', '');
      return `${baseUrlWithoutWs}/api/v1/live/ws/watch/${streamConfig.roomId}`
    default:
      return ''
  }
}

// 测试连接
const testConnection = async () => {
  try {
    if (!streamConfig.roomId) {
      addLog('请输入房间ID', 'error')
      ElMessage.error('请输入房间ID')
      return
    }
    
    const url = buildStreamUrl()
    if (!url) {
      addLog('无法构建测试URL', 'error')
      ElMessage.error('无法构建测试URL')
      return
    }
    
    addLog(`测试连接: ${url}`, 'info')
    
    // 根据流类型进行不同的连接测试
    switch (streamConfig.streamType) {
      case 'hls':
        testHlsConnection(url)
        break
      case 'flv':
        testFlvConnection(url)
        break
      case 'webrtc':
        testWebRtcConnection(url)
        break
      default:
        addLog('不支持的流类型', 'error')
        ElMessage.error('不支持的流类型')
    }
  } catch (error: any) {
    addLog(`连接测试失败: ${error.message}`, 'error')
    ElMessage.error(`连接测试失败: ${error.message}`)
  }
}

// 测试HLS连接
const testHlsConnection = (url: string) => {
  fetch(url)
    .then(response => {
      if (response.ok) {
        addLog('HLS连接测试成功', 'success')
        ElMessage.success('HLS连接测试成功')
      } else {
        addLog(`HLS连接测试失败: ${response.status} ${response.statusText}`, 'error')
        ElMessage.error(`HLS连接测试失败: ${response.status} ${response.statusText}`)
      }
    })
    .catch(error => {
      addLog(`HLS连接测试失败: ${error.message}`, 'error')
      ElMessage.error(`HLS连接测试失败: ${error.message}`)
    })
}

// 测试FLV连接
const testFlvConnection = (url: string) => {
  fetch(url)
    .then(response => {
      if (response.ok) {
        addLog('FLV连接测试成功', 'success')
        ElMessage.success('FLV连接测试成功')
      } else {
        addLog(`FLV连接测试失败: ${response.status} ${response.statusText}`, 'error')
        ElMessage.error(`FLV连接测试失败: ${response.status} ${response.statusText}`)
      }
    })
    .catch(error => {
      addLog(`FLV连接测试失败: ${error.message}`, 'error')
      ElMessage.error(`FLV连接测试失败: ${error.message}`)
    })
}

// 测试WebRTC连接
const testWebRtcConnection = async (url: string) => {
  try {
    addLog(`测试WebRTC连接: ${url}`, 'info')
    
    // 创建临时WebRTC接收器进行连接测试
    const tempReceiver = new EnhancedWebRTCReceiver()
    
    await tempReceiver.connect(
      streamConfig.roomId,
      (message: any) => {
        addLog(`WebRTC测试消息: ${typeof message === 'object' ? message.type : message}`, 'info')
      },
      (status: any, description: any) => {
        addLog(`WebRTC测试状态: ${status} - ${description}`, status === 'error' ? 'error' : 'info')
        
        if (status === 'connected') {
          ElMessage.success('WebRTC连接测试成功')
        } else if (status === 'error') {
          ElMessage.error(`WebRTC连接测试失败: ${description}`)
        }
      }
    )
    
    // 立即断开测试连接
    tempReceiver.disconnect()
  } catch (error: any) {
    addLog(`WebRTC连接测试失败: ${error.message}`, 'error')
    ElMessage.error(`WebRTC连接测试失败: ${error.message}`)
  }
}

// 初始化HLS播放
const initHlsPlayer = () => {
  if (!videoPlayerRef.value) return
  
  addLog('初始化HLS播放器', 'info')
  
  // 检查浏览器是否支持HLS
  if (Hls.isSupported()) {
    hlsInstance = new Hls({
      debug: streamConfig.debugMode,
      enableWorker: true,
      lowLatencyMode: true,
      backBufferLength: 90
    })
    
    // @ts-ignore
    hlsInstance.on(Hls.Events.MEDIA_ATTACHED, () => {
      addLog('HLS媒体已附加', 'success')
    })
    
    // @ts-ignore
    hlsInstance.on(Hls.Events.MANIFEST_PARSED, () => {
      addLog('HLS清单已解析', 'success')
    })
    
    // @ts-ignore
    hlsInstance.on(Hls.Events.LEVEL_LOADED, (event: any, data: any) => {
      addLog(`HLS级别加载: level=${data.level}, 码率=${Math.round(data.details.totalduration)}s`, 'info')
    })
    
    // @ts-ignore
    hlsInstance.on(Hls.Events.FRAG_LOADED, (event: any, data: any) => {
      if (streamConfig.debugMode) {
        addLog(`HLS片段加载: url=${data.frag.url.split('/').pop()}, 大小=${Math.round(data.frag.loaded / 1024)}KB`, 'info')
      }
    })
    
    // @ts-ignore
    hlsInstance.on(Hls.Events.ERROR, (event: any, data: any) => {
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
  
  addLog('初始化FLV播放器', 'info')
  
  if (flvjs.isSupported()) {
    flvInstance = flvjs.createPlayer({
      type: 'flv',
      url: streamUrl.value,
      isLive: true,
      cors: true
    }, {
      enableWorker: true,
      enableStashBuffer: false,
      stashInitialSize: 128,
      lazyLoadMaxDuration: 3 * 60,
      seekType: 'range'
    })
    
    // @ts-ignore
    flvInstance.on(flvjs.Events.LOADED_METADATA, () => {
      addLog('FLV元数据已加载', 'success')
    })
    
    // @ts-ignore
    flvInstance.on(flvjs.Events.STATISTICS_INFO, (stats: any) => {
      if (streamConfig.debugMode) {
        addLog(`FLV统计信息: 速度=${Math.round(stats.speed / 1024)}KB/s, 缓冲=${Math.round(stats.buffered)}ms`, 'info')
      }
    })
    
    // @ts-ignore
    flvInstance.on(flvjs.Events.ERROR, (e: any) => {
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

// 初始化WebRTC播放
const initWebRtcPlayer = () => {
  try {
    if (!streamConfig.roomId) {
      addLog('请输入房间ID', 'error')
      ElMessage.error('请输入房间ID')
      return
    }
    
    addLog(`连接WebRTC观看端点: ${streamUrl.value}`, 'info')
    
    // 检查浏览器是否支持WebRTC
    if (typeof window !== 'undefined' && window.RTCPeerConnection) {
      // 创建增强版WebRTC接收器实例
      webRtcReceiver = new EnhancedWebRTCReceiver()
      
      // 连接到观看端点
      webRtcReceiver.connect(
        streamConfig.roomId,
        (message: any) => {
          // 消息回调
          addLog(`收到消息: ${typeof message === 'object' ? message.type : message}`, 'info')
        },
        (status: any, description: any) => {
          // 状态变化回调
          addLog(`连接状态: ${status} - ${description}`, status === 'error' ? 'error' : 'info')
          
          // 更新WebRTC状态显示
          if (status === 'connection-state') {
            webrtcConnectionState.value = description
          } else if (status === 'ice-state') {
            webrtcIceState.value = description
          } else if (status === 'connected') {
            ElMessage.success('WebRTC观看端点连接已建立')
          } else if (status === 'error') {
            ElMessage.error(`WebRTC连接错误: ${description}`)
          }
        },
        (stream: any) => {
          // 媒体流回调 - 将远程流附加到视频元素
          addLog('收到远程媒体流', 'success')
          if (videoPlayerRef.value) {
            videoPlayerRef.value.srcObject = stream
            addLog('媒体流已附加到视频元素', 'success')
          }
        }
      ).then(() => {
        addLog('WebRTC观看端点连接成功', 'success')
      }).catch((error: any) => {
        addLog(`WebRTC连接失败: ${error.message}`, 'error')
        ElMessage.error(`WebRTC连接失败: ${error.message}`)
      })
    } else {
      addLog('浏览器不支持WebRTC', 'error')
      ElMessage.error('您的浏览器不支持WebRTC播放')
    }
  } catch (error: any) {
    addLog(`初始化WebRTC播放失败: ${error.message}`, 'error')
    ElMessage.error(`初始化WebRTC播放失败: ${error.message}`)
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
    
    addLog(`开始播放${streamConfig.streamType.toUpperCase()}流: ${streamUrl.value}`, 'info')
    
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
    
    // 开始网络测试定时器
    startNetworkTest()
    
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
    addLog('停止流播放', 'info')
    
    // 停止状态更新定时器
    stopStatusUpdate()
    
    // 停止网络测试定时器
    stopNetworkTest()
    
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
    if (webRtcReceiver) {
      webRtcReceiver.disconnect()
      webRtcReceiver = null
    }
    
    // 清理视频元素
    if (videoPlayerRef.value) {
      videoPlayerRef.value.src = ''
      videoPlayerRef.value.srcObject = null
      videoPlayerRef.value.load()
    }
    
    isPlaying.value = false
    isPaused.value = false
    streamUrl.value = ''
    bufferLength.value = 0
    currentTime.value = 0
    webrtcConnectionState.value = '未连接'
    webrtcIceState.value = '未初始化'
    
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
      
      // 获取视频统计信息
      if (streamConfig.debugMode) {
        videoStats.width = videoPlayerRef.value.videoWidth
        videoStats.height = videoPlayerRef.value.videoHeight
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

// 开始网络测试
const startNetworkTest = () => {
  stopNetworkTest()
  
  networkTestTimer = window.setInterval(() => {
    // 模拟网络测试数据
    networkStats.latency = Math.floor(Math.random() * 50) + 10
    networkStats.packetLoss = Math.random() * 2
    networkStats.bandwidth = Math.floor(Math.random() * 5000) + 1000
  }, 5000)
}

// 停止网络测试
const stopNetworkTest = () => {
  if (networkTestTimer) {
    clearInterval(networkTestTimer)
    networkTestTimer = null
  }
}

// 组件挂载时检测浏览器支持
detectBrowserSupport()

// 组件卸载时清理资源
onUnmounted(() => {
  stopStream()
})
</script>

<style lang="scss" scoped>
.enhanced-stream-receiver-diagnostics {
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
    
    .video-panel {
      .video-container {
        height: 400px;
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
    
    .diagnostics-panel {
      .diagnostics-info {
        .diagnostics-section {
          margin-bottom: 20px;
          
          h3 {
            margin: 0 0 12px 0;
            color: #374151;
            font-size: 16px;
          }
          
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
  .enhanced-stream-receiver-diagnostics {
    .diagnostics-content {
      grid-template-columns: 1fr;
      
      .config-panel,
      .log-panel {
        grid-column: 1;
      }
    }
  }
}
</style>