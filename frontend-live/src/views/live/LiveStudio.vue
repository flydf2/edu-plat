<template>
  <div class="live-studio">
    <!-- 工作台头部 -->
    <div class="studio-header">
      <div class="header-content">
        <div class="header-info">
          <h1>🎬 直播工作台</h1>
          <div class="room-info">
            <span class="room-id">房间号: {{ roomId }}</span>
            <el-tag v-if="currentRoom" :type="getStatusType(currentRoom.status)" size="small">
              {{ getStatusText(currentRoom.status) }}
            </el-tag>
          </div>
          <p v-if="currentRoom">{{ currentRoom.title }}</p>
        </div>
        <div class="header-actions">
          <el-button 
            v-if="currentRoom?.status === 'created'" 
            type="primary" 
            @click="startStream"
            :loading="loading.stream"
            size="large"
          >
            <el-icon><VideoCamera /></el-icon>
            开始直播
          </el-button>
          <el-button 
            v-else-if="currentRoom?.status === 'live'" 
            type="warning" 
            @click="pauseStream"
            :loading="loading.stream"
            size="large"
          >
            <el-icon><VideoPause /></el-icon>
            暂停直播
          </el-button>
          <el-button 
            v-else-if="currentRoom?.status === 'paused'" 
            type="success" 
            @click="resumeStream"
            :loading="loading.stream"
            size="large"
          >
            <el-icon><VideoPlay /></el-icon>
            恢复直播
          </el-button>
          <el-button 
            v-if="currentRoom?.status === 'live' || currentRoom?.status === 'paused'" 
            type="danger" 
            @click="stopStream"
            :loading="loading.stream"
          >
            <el-icon><SwitchButton /></el-icon>
            结束直播
          </el-button>
        </div>
      </div>
    </div>
    
    <!-- 工作台主体 -->
    <div class="studio-content" v-loading="loading.room">
      <!-- 左侧区域 -->
      <div class="studio-left">
        <!-- 视频预览 -->
        <div class="video-preview">
          <div v-if="!isStreaming" class="preview-placeholder">
            <div class="placeholder-content">
              <el-icon class="placeholder-icon"><VideoCamera /></el-icon>
              <h3>直播预览区域</h3>
              <p>开始直播后将显示视频预览</p>
              <div class="stream-info" v-if="currentRoom">
                <p><strong>推流地址:</strong></p>
                <el-input 
                  v-model="streamInfo.pushUrl" 
                  readonly 
                  size="small"
                  style="margin-bottom: 8px"
                >
                  <template #append>
                    <el-button @click="copyStreamUrl">复制</el-button>
                  </template>
                </el-input>
                <p><strong>推流密钥:</strong></p>
                <el-input 
                  v-model="streamInfo.streamKey" 
                  readonly 
                  size="small"
                  show-password
                >
                  <template #append>
                    <el-button @click="copyStreamKey">复制</el-button>
                  </template>
                </el-input>
              </div>
            </div>
          </div>
          <div v-else class="preview-active">
            <!-- 实际的视频预览组件 -->
            <video 
              ref="previewVideoRef"
              class="preview-video"
              autoplay
              muted
              playsinline
            ></video>
            <div class="live-indicator">
              <span class="live-dot"></span>
              正在直播
            </div>
          </div>
        </div>
        
        <!-- 控制面板 -->
        <div class="control-panel">
          <div class="control-section">
            <div class="section-header">
              <h4>设备控制</h4>
              <div class="device-check-buttons">
                <el-button 
                  size="small" 
                  @click="checkCamera"
                  :loading="loading.cameraCheck"
                >
                  检测摄像头
                </el-button>
                <el-button 
                  size="small" 
                  @click="checkMicrophone"
                  :loading="loading.microphoneCheck"
                >
                  检测麦克风
                </el-button>
                <el-button 
                  size="small" 
                  @click="checkScreenShare"
                  :loading="loading.screenShareCheck"
                >
                  检测屏幕共享
                </el-button>
                <el-button 
                  size="small" 
                  @click="checkAllDevices"
                  :loading="loading.deviceCheck"
                >
                  检测所有设备
                </el-button>
              </div>
            </div>
            <div class="device-controls">
              <el-button 
                :type="controls.camera && deviceStatus.cameraAvailable ? 'primary' : 'default'"
                @click="toggleCamera"
                :disabled="isStreaming"
                :loading="loading.cameraCheck"
              >
                <el-icon><Camera /></el-icon>
                {{ controls.camera ? '关闭摄像头' : '开启摄像头' }}
              </el-button>
              <el-button 
                :type="controls.microphone && deviceStatus.microphoneAvailable ? 'primary' : 'default'"
                @click="toggleMicrophone"
                :disabled="isStreaming"
                :loading="loading.microphoneCheck"
              >
                <el-icon><Microphone /></el-icon>
                {{ controls.microphone ? '关闭麦克风' : '开启麦克风' }}
              </el-button>
              <el-button 
                :type="controls.screenShare && deviceStatus.screenShareAvailable ? 'primary' : 'default'"
                @click="toggleScreenShare"
                :disabled="isStreaming"
                :loading="loading.screenShareCheck"
              >
                <el-icon><Monitor /></el-icon>
                {{ controls.screenShare ? '停止屏幕共享' : '屏幕共享' }}
              </el-button>
            </div>
            <div class="device-status">
              <div class="status-item" :class="{ 'available': deviceStatus.cameraAvailable }">
                <el-icon><Camera /></el-icon>
                <span>摄像头{{ deviceStatus.cameraAvailable ? '可用' : '不可用' }}</span>
              </div>
              <div class="status-item" :class="{ 'available': deviceStatus.microphoneAvailable }">
                <el-icon><Microphone /></el-icon>
                <span>麦克风{{ deviceStatus.microphoneAvailable ? '可用' : '不可用' }}</span>
              </div>
              <div class="status-item" :class="{ 'available': deviceStatus.screenShareAvailable }">
                <el-icon><Monitor /></el-icon>
                <span>屏幕共享{{ deviceStatus.screenShareAvailable ? '可用' : '不可用' }}</span>
              </div>
            </div>
            <div v-if="deviceStatus.permissionDenied" class="permission-warning">
              <el-alert
                title="设备权限被拒绝，请在浏览器设置中允许摄像头和麦克风权限"
                type="warning"
                show-icon
                closable
                :close-text="'我知道了'"
              />
            </div>
          </div>
          
          <div class="control-section">
            <h4>直播设置</h4>
            <div class="stream-settings">
              <div class="setting-item">
                <label>分辨率:</label>
                <el-select v-model="streamSettings.resolution" size="small" style="width: 120px">
                  <el-option label="1080p" value="1920x1080" />
                  <el-option label="720p" value="1280x720" />
                  <el-option label="480p" value="854x480" />
                </el-select>
              </div>
              <div class="setting-item">
                <label>码率:</label>
                <el-select v-model="streamSettings.bitrate" size="small" style="width: 120px">
                  <el-option label="2Mbps" value="2000" />
                  <el-option label="1.5Mbps" value="1500" />
                  <el-option label="1Mbps" value="1000" />
                </el-select>
              </div>
              <div class="setting-item">
                <label>帧率:</label>
                <el-select v-model="streamSettings.framerate" size="small" style="width: 120px">
                  <el-option label="60fps" value="60" />
                  <el-option label="30fps" value="30" />
                  <el-option label="24fps" value="24" />
                </el-select>
              </div>
            </div>
          </div>
        </div>
      </div>
      
      <!-- 右侧区域 -->
      <div class="studio-right">
        <!-- 直播数据 -->
        <div class="stats-panel">
          <h4>直播数据</h4>
          <div class="stats-grid">
            <div class="stat-item">
              <div class="stat-value">{{ formatNumber(currentRoom?.viewer_count || 0) }}</div>
              <div class="stat-label">在线观众</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">{{ formatNumber(currentRoom?.like_count || 0) }}</div>
              <div class="stat-label">获赞数</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">{{ formatDuration() }}</div>
              <div class="stat-label">直播时长</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">{{ currentRoom?.max_viewers || 0 }}</div>
              <div class="stat-label">最高人气</div>
            </div>
          </div>
        </div>
        
        <!-- 聊天区域 -->
        <div class="chat-panel">
          <LiveChat 
            v-if="currentRoom" 
            :room-id="roomId" 
            :enable-gifts="true"
            :max-messages="100"
            mode="host"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'
import { useLiveStore } from '@/store/modules/live'
import { liveAPI } from '@/api/live'
import { publishAPI } from '@/api/publish'
import { extractApiData } from '@/utils/apiHelper'
import { isDevelopmentMode } from '@/config/app'
import { ElMessage, ElMessageBox } from 'element-plus'
import LiveChat from '@/components/LiveChat.vue'
import { ImprovedRealtimeRTMPStreamer as RTMPStreamer } from '@/utils/improvedRealtimeRTMPStreamer'
import type { LiveRoom } from '@/api/live'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const liveStore = useLiveStore()

// 路由参数
const roomId = route.params.roomId as string

// 视频预览引用
const previewVideoRef = ref<HTMLVideoElement | null>(null)
// 媒体流引用
const mediaStreamRef = ref<MediaStream | null>(null)
// RTMP推流器
const rtmpStreamerRef = ref<RTMPStreamer | null>(null)

// 响应式数据
const currentRoom = ref<LiveRoom | null>(null)
const isStreaming = ref(false)
const streamStartTime = ref<Date | null>(null)
const publishInfo = ref<any>(null)
const streamStatus = ref<string>('created')

// 加载状态
const loading = reactive({
  room: false,
  stream: false,
  deviceCheck: false,
  cameraCheck: false,
  microphoneCheck: false,
  screenShareCheck: false
})

// 设备控制状态
const controls = reactive({
  camera: false,
  microphone: false,
  screenShare: false
})

// 设备状态
const deviceStatus = reactive({
  cameraAvailable: false,
  microphoneAvailable: false,
  screenShareAvailable: false,
  permissionDenied: false
})

// 推流信息
const streamInfo = reactive({
  pushUrl: '',
  streamKey: ''
})

// 推流质量设置
const qualitySettings = reactive({
  resolution: '1280x720',
  bitrate: 2000,
  frame_rate: 30,
  audio_bitrate: 128
})

// 直播设置
const streamSettings = reactive({
  resolution: '1280x720',
  bitrate: '1500',
  framerate: '30'
})

// 计算属性
const getStatusType = (status: string) => {
  switch (status) {
    case 'live': return 'success'
    case 'paused': return 'warning'
    case 'created': return 'info'
    default: return 'info'
  }
}

const getStatusText = (status: string) => {
  switch (status) {
    case 'live': return '正在直播'
    case 'paused': return '暂停中'
    case 'created': return '待开播'
    case 'ended': return '已结束'
    default: return '未知状态'
  }
}

// 工具函数
const formatNumber = (num: number): string => {
  if (num >= 10000) return `${(num / 10000).toFixed(1)}万`
  if (num >= 1000) return `${(num / 1000).toFixed(1)}k`
  return num.toString()
}

const formatDuration = (): string => {
  if (!streamStartTime.value) return '00:00:00'
  
  const now = new Date()
  const diff = Math.floor((now.getTime() - streamStartTime.value.getTime()) / 1000)
  const hours = Math.floor(diff / 3600)
  const minutes = Math.floor((diff % 3600) / 60)
  const seconds = diff % 60
  
  return `${hours.toString().padStart(2, '0')}:${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`
}

// 获取并显示视频预览
const startVideoPreview = async () => {
  try {
    if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
      ElMessage.error('您的浏览器不支持摄像头访问，请使用最新版本的Chrome、Firefox或Edge浏览器')
      return false
    }
    
    // 获取媒体流
    const constraints = {
      video: {
        width: { ideal: 1280 },
        height: { ideal: 720 },
        frameRate: { ideal: 30 }
      },
      audio: controls.microphone // 根据设置决定是否启用音频
    }
    
    const stream = await navigator.mediaDevices.getUserMedia(constraints)
    mediaStreamRef.value = stream
    
    // 将媒体流设置到video元素
    if (previewVideoRef.value) {
      previewVideoRef.value.srcObject = stream
      // 优化视频预览设置以提高实时性
      previewVideoRef.value.playsInline = true
      previewVideoRef.value.muted = true
      previewVideoRef.value.autoplay = true
    }
    
    ElMessage.success('视频预览已启动')
    return true
  } catch (error: any) {
    console.error('无法启动视频预览:', error)
    
    let errorMessage = '无法启动视频预览'
    
    // 根据错误类型提供更具体的提示
    if (error.name === 'NotAllowedError') {
      errorMessage = '摄像头访问被拒绝，请在浏览器设置中允许摄像头权限'
    } else if (error.name === 'NotFoundError') {
      errorMessage = '未检测到摄像头设备'
    } else if (error.name === 'NotReadableError') {
      errorMessage = '摄像头正在被其他应用占用'
    } else if (error.name === 'OverconstrainedError') {
      errorMessage = '摄像头不支持请求的分辨率'
    } else if (error.name === 'SecurityError') {
      errorMessage = '安全错误，请确保您在安全的HTTPS环境下访问'
    }
    
    ElMessage.error(errorMessage)
    return false
  }
}

// 启动RTMP推流
const startRTMPStream = async () => {
  try {
    if (!mediaStreamRef.value) {
      ElMessage.error('没有可用的媒体流')
      return false
    }
    
    // 创建RTMP推流器实例
    rtmpStreamerRef.value = new RTMPStreamer(
      roomId, 
      streamInfo.pushUrl, 
      streamInfo.streamKey,
      (streaming) => {
        isStreaming.value = streaming
      }
    )
    
    // 设置优化的推流参数
    rtmpStreamerRef.value.setChunkInterval(50) // 50ms间隔提高实时性
    rtmpStreamerRef.value.setVideoBitrate(3000000) // 3Mbps视频码率
    rtmpStreamerRef.value.setAudioBitrate(128000) // 128kbps音频码率
    
    // 启动推流
    const success = await rtmpStreamerRef.value.startStreamingWithStream(mediaStreamRef.value)
    
    if (success) {
      ElMessage.success('RTMP推流已启动')
      return true
    } else {
      ElMessage.error('RTMP推流启动失败，请检查网络连接和推流地址')
      return false
    }
  } catch (error: any) {
    console.error('启动RTMP推流失败:', error)
    ElMessage.error('启动RTMP推流失败: ' + (error.message || '未知错误，请检查控制台日志'))
    return false
  }
}

// 停止RTMP推流
const stopRTMPStream = () => {
  if (rtmpStreamerRef.value) {
    rtmpStreamerRef.value.stopStreaming()
    rtmpStreamerRef.value = null
  }
}

// 停止视频预览
const stopVideoPreview = () => {
  // 停止RTMP推流
  stopRTMPStream()
  
  if (mediaStreamRef.value) {
    mediaStreamRef.value.getTracks().forEach(track => track.stop())
    mediaStreamRef.value = null
  }
  
  if (previewVideoRef.value) {
    previewVideoRef.value.srcObject = null
  }
}

// 直播控制
const startStream = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要开始直播吗？开始后观众即可进入观看。',
      '开始直播',
      {
        confirmButtonText: '开始',
        cancelButtonText: '取消',
        type: 'info'
      }
    )
    
    loading.stream = true
    
    // 在开始直播前检查摄像头权限并启动预览
    if (controls.camera) {
      const previewStarted = await startVideoPreview();
      if (!previewStarted) {
        loading.stream = false
        return;
      }
    }
    
    // 启动RTMP推流
    const streamStarted = await startRTMPStream();
    if (!streamStarted) {
      loading.stream = false
      stopVideoPreview()
      return;
    }
    
    // 使用真实API通知服务器开始直播
    if (!isDevelopmentMode()) {
      await liveAPI.startLive(roomId)
    } else {
      // 开发环境模拟延迟
      await new Promise(resolve => setTimeout(resolve, 1000))
    }
    
    // 更新状态
    if (currentRoom.value) {
      currentRoom.value.status = 'live'
      currentRoom.value.started_at = new Date().toISOString()
    }
    
    isStreaming.value = true
    streamStartTime.value = new Date()
    
    ElMessage.success('直播已开始')
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('开始直播失败:', error)
      ElMessage.error(error.message || '开始直播失败，请检查网络连接和推流配置')
    }
  } finally {
    loading.stream = false
  }
}

const pauseStream = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要暂停直播吗？',
      '暂停直播',
      {
        confirmButtonText: '暂停',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    loading.stream = true
    
    // 停止RTMP推流
    stopRTMPStream()
    
    // 使用真实API
    if (!isDevelopmentMode()) {
      await liveAPI.pauseLive(roomId)
    } else {
      await new Promise(resolve => setTimeout(resolve, 500))
    }
    
    // 更新状态
    if (currentRoom.value) {
      currentRoom.value.status = 'paused'
    }
    
    // 停止视频预览
    stopVideoPreview()
    
    ElMessage.success('直播已暂停')
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '暂停直播失败')
    }
  } finally {
    loading.stream = false
  }
}

const resumeStream = async () => {
  try {
    loading.stream = true
    
    // 重新启动视频预览
    if (controls.camera) {
      const previewStarted = await startVideoPreview();
      if (!previewStarted) {
        loading.stream = false
        return;
      }
    }
    
    // 重新启动RTMP推流
    const streamStarted = await startRTMPStream();
    if (!streamStarted) {
      loading.stream = false
      stopVideoPreview()
      return;
    }
    
    // 使用真实API
    if (!isDevelopmentMode()) {
      await liveAPI.startLive(roomId) // 恢复直播使用开始接口
    } else {
      await new Promise(resolve => setTimeout(resolve, 500))
    }
    
    // 更新状态
    if (currentRoom.value) {
      currentRoom.value.status = 'live'
    }
    
    isStreaming.value = true
    
    ElMessage.success('直播已恢复')
  } catch (error: any) {
    ElMessage.error(error.message || '恢复直播失败')
    // 出错时停止预览和推流
    stopVideoPreview()
    stopRTMPStream()
  } finally {
    loading.stream = false
  }
}

const stopStream = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要结束直播吗？结束后将无法恢复。',
      '结束直播',
      {
        confirmButtonText: '结束',
        cancelButtonText: '取消',
        type: 'error'
      }
    )
    
    loading.stream = true
    
    // 停止RTMP推流
    stopRTMPStream()
    
    // 使用真实API
    if (!isDevelopmentMode()) {
      await liveAPI.stopLive(roomId)
    } else {
      await new Promise(resolve => setTimeout(resolve, 500))
    }
    
    // 更新状态
    if (currentRoom.value) {
      currentRoom.value.status = 'ended'
      currentRoom.value.ended_at = new Date().toISOString()
    }
    
    isStreaming.value = false
    streamStartTime.value = null
    
    // 停止视频预览
    stopVideoPreview()
    
    ElMessage.success('直播已结束')
    
    // 跳转到管理页面
    setTimeout(() => {
      router.push('/live/manage')
    }, 2000)
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '结束直播失败')
    }
  } finally {
    loading.stream = false
  }
}

// 请求屏幕共享权限的函数
const requestScreenSharePermission = async () => {
  try {
    if (!navigator.mediaDevices || !navigator.mediaDevices.getDisplayMedia) {
      ElMessage.error('您的浏览器不支持屏幕共享功能，请使用最新版本的Chrome、Firefox或Edge浏览器')
      deviceStatus.screenShareAvailable = false
      return false
    }
    
    const stream = await navigator.mediaDevices.getDisplayMedia({ 
      video: true,
      audio: true
    })
    
    console.log('屏幕共享权限已获取')
    deviceStatus.screenShareAvailable = true
    // 停止屏幕共享流以避免持续使用
    stream.getTracks().forEach(track => track.stop())
    return true
  } catch (error: any) {
    console.error('无法获取屏幕共享权限:', error)
    deviceStatus.screenShareAvailable = false
    
    let errorMessage = '请允许屏幕共享权限以进行屏幕直播'
    
    // 根据错误类型提供更具体的提示
    if (error.name === 'NotAllowedError') {
      errorMessage = '屏幕共享被拒绝，请在浏览器提示中允许屏幕共享'
    } else if (error.name === 'NotFoundError') {
      errorMessage = '未检测到可共享的屏幕内容'
    } else if (error.name === 'NotReadableError') {
      errorMessage = '屏幕共享正在被其他应用占用'
    } else if (error.name === 'SecurityError') {
      errorMessage = '安全错误，请确保您在安全的HTTPS环境下访问'
    } else if (error.name === 'AbortError') {
      errorMessage = '屏幕共享被取消'
    }
    
    ElMessage.error(errorMessage)
    return false
  }
}

// 设备控制
const toggleCamera = async () => {
  // 如果是开启摄像头，先请求权限
  if (!controls.camera) {
    const permissionGranted = await requestCameraPermission();
    if (!permissionGranted) {
      return;
    }
    
    // 如果正在直播，立即启动视频预览
    if (isStreaming.value) {
      const previewStarted = await startVideoPreview();
      if (!previewStarted) {
        return;
      }
    }
  } else {
    // 如果正在直播且关闭摄像头，停止视频预览
    if (isStreaming.value) {
      stopVideoPreview();
    }
  }
  
  controls.camera = !controls.camera
  ElMessage.success(`摄像头已${controls.camera ? '开启' : '关闭'}`)
}

const toggleMicrophone = async () => {
  // 如果是开启麦克风，先请求权限
  if (!controls.microphone) {
    const permissionGranted = await requestMicrophonePermission();
    if (!permissionGranted) {
      return;
    }
  }
  
  controls.microphone = !controls.microphone
  ElMessage.success(`麦克风已${controls.microphone ? '开启' : '关闭'}`)
}

const toggleScreenShare = async () => {
  // 如果是开启屏幕共享，先请求权限
  if (!controls.screenShare) {
    const permissionGranted = await requestScreenSharePermission();
    if (!permissionGranted) {
      return;
    }
  }
  
  controls.screenShare = !controls.screenShare
  ElMessage.success(`屏幕共享已${controls.screenShare ? '开启' : '关闭'}`)
}

// 请求摄像头权限的函数
const requestCameraPermission = async () => {
  try {
    // 检查浏览器是否支持mediaDevices
    if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
      ElMessage.error('您的浏览器不支持摄像头访问，请使用最新版本的Chrome、Firefox或Edge浏览器')
      deviceStatus.cameraAvailable = false
      deviceStatus.permissionDenied = true
      return false
    }
    
    const stream = await navigator.mediaDevices.getUserMedia({ video: true })
    // 成功获取摄像头权限
    console.log('摄像头权限已获取')
    deviceStatus.cameraAvailable = true
    deviceStatus.permissionDenied = false
    // 停止摄像头流以避免持续使用
    stream.getTracks().forEach(track => track.stop())
    return true
  } catch (error: any) {
    console.error('无法获取摄像头权限:', error)
    deviceStatus.cameraAvailable = false
    deviceStatus.permissionDenied = true
    
    let errorMessage = '请允许访问摄像头权限以进行直播推流'
    
    // 根据错误类型提供更具体的提示
    if (error.name === 'NotAllowedError') {
      errorMessage = '摄像头访问被拒绝，请在浏览器设置中允许摄像头权限'
    } else if (error.name === 'NotFoundError') {
      errorMessage = '未检测到摄像头设备'
    } else if (error.name === 'NotReadableError') {
      errorMessage = '摄像头正在被其他应用占用'
    } else if (error.name === 'OverconstrainedError') {
      errorMessage = '摄像头不支持请求的分辨率'
    } else if (error.name === 'SecurityError') {
      errorMessage = '安全错误，请确保您在安全的HTTPS环境下访问'
    }
    
    ElMessage.error(errorMessage)
    return false
  }
}

// 请求麦克风权限的函数
const requestMicrophonePermission = async () => {
  try {
    if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
      ElMessage.error('您的浏览器不支持麦克风访问')
      deviceStatus.microphoneAvailable = false
      return false
    }
    
    const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
    console.log('麦克风权限已获取')
    deviceStatus.microphoneAvailable = true
    stream.getTracks().forEach(track => track.stop())
    return true
  } catch (error: any) {
    console.error('无法获取麦克风权限:', error)
    deviceStatus.microphoneAvailable = false
    
    let errorMessage = '请允许访问麦克风权限以进行直播推流'
    
    if (error.name === 'NotAllowedError') {
      errorMessage = '麦克风访问被拒绝，请在浏览器设置中允许麦克风权限'
    } else if (error.name === 'NotFoundError') {
      errorMessage = '未检测到麦克风设备'
    } else if (error.name === 'NotReadableError') {
      errorMessage = '麦克风正在被其他应用占用'
    } else if (error.name === 'SecurityError') {
      errorMessage = '安全错误，请确保您在安全的HTTPS环境下访问'
    }
    
    ElMessage.error(errorMessage)
    return false
  }
}

// 复制功能
const copyStreamUrl = async () => {
  try {
    await navigator.clipboard.writeText(streamInfo.pushUrl)
    ElMessage.success('推流地址已复制到剪贴板')
  } catch (error) {
    ElMessage.error('复制失败')
  }
}

const copyStreamKey = async () => {
  try {
    await navigator.clipboard.writeText(streamInfo.streamKey)
    ElMessage.success('推流密钥已复制到剪贴板')
  } catch (error) {
    ElMessage.error('复制失败')
  }
}

// 获取推流信息
const getPublishInfo = async () => {
  try {
    const response = await publishAPI.getPublishInfo(roomId)
    publishInfo.value = response.data
    streamStatus.value = response.data.status as any
    
    // 同步质量设置
    qualitySettings.resolution = response.data.settings.resolution
    qualitySettings.bitrate = response.data.settings.bitrate
    qualitySettings.frame_rate = response.data.settings.frame_rate
    qualitySettings.audio_bitrate = response.data.settings.audio_bitrate
    
    // 设置推流信息
    streamInfo.pushUrl = response.data.push_url
    streamInfo.streamKey = response.data.stream_key
  } catch (error: any) {
    ElMessage.error(`获取推流信息失败: ${error.message}`)
  }
}

// 加载数据
const loadRoomData = async () => {
  loading.room = true
  try {
    // 使用真实API获取直播间信息
    if (!isDevelopmentMode()) {
      const response = await liveAPI.getLiveRoomDetail(roomId)
      // axios响应拦截器已经处理了数据，直接使用返回的数据
      currentRoom.value = (response as any).data || response as any
    } else {
      // 开发环境使用模拟数据
      await liveStore.fetchLiveRoomDetail(roomId)
      currentRoom.value = liveStore.currentRoom
    }
    
    // 检查权限 - 统一用户ID类型处理
    const currentUserId = typeof authStore.user?.id === 'string' ? parseInt(authStore.user.id) : authStore.user?.id
    const roomUserId = currentRoom.value?.user_id
    if (!authStore.canCreateLive || roomUserId !== currentUserId) {
      ElMessage.error('您没有管理此直播间的权限')
      router.push('/live/home')
      return
    }
    
    // 设置推流信息
    if (currentRoom.value) {
      // 优先使用API返回的推流信息
      if (currentRoom.value.stream_url && currentRoom.value.stream_key) {
        streamInfo.pushUrl = currentRoom.value.stream_url
        streamInfo.streamKey = currentRoom.value.stream_key
      } else {
        // 如果没有，则使用默认格式
        streamInfo.pushUrl = `rtmp://localhost:1935/live/${roomId}_${currentRoom.value.stream_key || Date.now()}`
        streamInfo.streamKey = currentRoom.value.stream_key || `${roomId}_${Date.now()}`
      }
      
      // 如果正在直播，设置相关状态
      if (currentRoom.value.status === 'live') {
        isStreaming.value = true
        streamStartTime.value = currentRoom.value.started_at ? new Date(currentRoom.value.started_at) : new Date()
      }
    }
    
    // 获取推流信息
    await getPublishInfo()
  } catch (error: any) {
    ElMessage.error(error.message || '加载直播间信息失败')
    router.push('/live/manage')
  } finally {
    loading.room = false
  }
}

// 检测所有设备
const checkAllDevices = async () => {
  loading.deviceCheck = true
  try {
    // 检查摄像头
    loading.cameraCheck = true
    await requestCameraPermission()
    loading.cameraCheck = false
    
    // 检查麦克风
    loading.microphoneCheck = true
    await requestMicrophonePermission()
    loading.microphoneCheck = false
    
    // 检查屏幕共享
    loading.screenShareCheck = true
    await requestScreenSharePermission()
    loading.screenShareCheck = false
    
    ElMessage.success('设备检测完成')
  } catch (error) {
    ElMessage.error('设备检测过程中出现错误')
  } finally {
    loading.deviceCheck = false
  }
}

// 单独检测摄像头
const checkCamera = async () => {
  loading.cameraCheck = true
  try {
    await requestCameraPermission()
    ElMessage.success('摄像头检测完成')
  } catch (error) {
    ElMessage.error('摄像头检测失败')
  } finally {
    loading.cameraCheck = false
  }
}

// 单独检测麦克风
const checkMicrophone = async () => {
  loading.microphoneCheck = true
  try {
    await requestMicrophonePermission()
    ElMessage.success('麦克风检测完成')
  } catch (error) {
    ElMessage.error('麦克风检测失败')
  } finally {
    loading.microphoneCheck = false
  }
}

// 单独检测屏幕共享
const checkScreenShare = async () => {
  loading.screenShareCheck = true
  try {
    await requestScreenSharePermission()
    ElMessage.success('屏幕共享检测完成')
  } catch (error) {
    ElMessage.error('屏幕共享检测失败')
  } finally {
    loading.screenShareCheck = false
  }
}

// 页面加载时检查摄像头权限状态
const checkCameraPermissionOnLoad = async () => {
  try {
    if (navigator.permissions) {
      const permissionStatus = await navigator.permissions.query({ name: 'camera' as PermissionName })
      console.log('摄像头权限状态:', permissionStatus.state)
      
      // 如果权限已被授予，自动开启摄像头控制
      if (permissionStatus.state === 'granted') {
        controls.camera = true
      }
    }
  } catch (error) {
    console.log('无法检查摄像头权限状态:', error)
  }
}

// 生命周期
onMounted(() => {
  if (!authStore.isAuthenticated) {
    ElMessage.error('请先登录')
    router.push('/auth/login')
    return
  }
  
  loadRoomData()
  checkCameraPermissionOnLoad()
  
  // 页面加载时自动检测设备
  checkAllDevices()
})

onUnmounted(() => {
  // 清理资源
  stopVideoPreview()
  stopRTMPStream()
})
</script>

<style lang="scss" scoped>
.live-studio {
  height: 100vh;
  background: #f5f7fa;
  overflow: hidden;
  
  .studio-header {
    background: white;
    border-bottom: 1px solid #e5e7eb;
    padding: 20px;
    
    .header-content {
      max-width: 1400px;
      margin: 0 auto;
      display: flex;
      justify-content: space-between;
      align-items: center;
      
      .header-info {
        h1 {
          color: #1f2937;
          margin: 0 0 8px;
          font-size: 24px;
          font-weight: 600;
        }
        
        .room-info {
          display: flex;
          align-items: center;
          gap: 12px;
          margin-bottom: 4px;
          
          .room-id {
            font-family: monospace;
            color: #6b7280;
            font-size: 14px;
          }
        }
        
        p {
          margin: 0;
          color: #6b7280;
          font-size: 14px;
        }
      }
      
      .header-actions {
        display: flex;
        gap: 12px;
      }
    }
  }
  
  .studio-content {
    display: flex;
    height: calc(100vh - 100px);
    max-width: 1400px;
    margin: 0 auto;
    padding: 20px;
    gap: 20px;
    
    .studio-left {
      flex: 1;
      display: flex;
      flex-direction: column;
      gap: 20px;
      
      .video-preview {
        height: 400px;
        background: #000;
        border-radius: 12px;
        overflow: hidden;
        position: relative;
        
        .preview-placeholder {
          height: 100%;
          display: flex;
          align-items: center;
          justify-content: center;
          
          .placeholder-content {
            text-align: center;
            color: white;
            max-width: 400px;
            
            .placeholder-icon {
              font-size: 64px;
              margin-bottom: 16px;
              opacity: 0.8;
            }
            
            h3 {
              margin: 0 0 8px;
              font-size: 20px;
              font-weight: 600;
            }
            
            p {
              margin: 0 0 24px;
              opacity: 0.8;
            }
            
            .stream-info {
              text-align: left;
              background: rgba(255, 255, 255, 0.1);
              padding: 16px;
              border-radius: 8px;
              backdrop-filter: blur(10px);
              
              p {
                margin: 0 0 8px;
                font-size: 14px;
                strong {
                  color: #fbbf24;
                }
              }
            }
          }
        }
        
        .preview-active {
          height: 100%;
          position: relative;
          
          .preview-video {
            width: 100%;
            height: 100%;
            object-fit: cover;
          }
          
          .live-indicator {
            position: absolute;
            top: 16px;
            left: 16px;
            background: rgba(239, 68, 68, 0.9);
            color: white;
            padding: 6px 12px;
            border-radius: 16px;
            font-size: 12px;
            font-weight: 500;
            display: flex;
            align-items: center;
            gap: 6px;
            z-index: 10;
            
            .live-dot {
              width: 8px;
              height: 8px;
              background: #fff;
              border-radius: 50%;
              animation: pulse 2s infinite;
            }
          }
        }
      }
      
      .control-panel {
        flex: 1;
        background: white;
        border-radius: 12px;
        padding: 20px;
        display: flex;
        flex-direction: column;
        gap: 24px;
        
        .control-section {
          h4 {
            margin: 0 0 16px;
            color: #1f2937;
            font-size: 16px;
            font-weight: 600;
          }
          
          .section-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 16px;
            
            .device-check-buttons {
              display: flex;
              gap: 8px;
            }
          }
          
          .device-controls {
            display: flex;
            gap: 12px;
            flex-wrap: wrap;
            margin-bottom: 16px;
          }
          
          .device-status {
            display: flex;
            gap: 20px;
            margin-bottom: 16px;
            flex-wrap: wrap;
            
            .status-item {
              display: flex;
              align-items: center;
              gap: 6px;
              padding: 6px 12px;
              border-radius: 16px;
              background: #f3f4f6;
              color: #6b7280;
              font-size: 12px;
              
              &.available {
                background: #dcfce7;
                color: #16a34a;
              }
              
              .el-icon {
                font-size: 14px;
              }
            }
          }
          
          .permission-warning {
            margin-top: 16px;
          }
          
          .stream-settings {
            display: flex;
            flex-direction: column;
            gap: 12px;
            
            .setting-item {
              display: flex;
              align-items: center;
              gap: 12px;
              
              label {
                min-width: 60px;
                font-size: 14px;
                color: #374151;
              }
            }
          }
        }
      }
    }
    
    .studio-right {
      width: 350px;
      display: flex;
      flex-direction: column;
      gap: 20px;
      
      .stats-panel {
        background: white;
        border-radius: 12px;
        padding: 20px;
        
        h4 {
          margin: 0 0 16px;
          color: #1f2937;
          font-size: 16px;
          font-weight: 600;
        }
        
        .stats-grid {
          display: grid;
          grid-template-columns: 1fr 1fr;
          gap: 16px;
          
          .stat-item {
            text-align: center;
            
            .stat-value {
              font-size: 24px;
              font-weight: 700;
              color: #667eea;
              margin-bottom: 4px;
            }
            
            .stat-label {
              font-size: 12px;
              color: #6b7280;
            }
          }
        }
      }
      
      .chat-panel {
        flex: 1;
        background: white;
        border-radius: 12px;
        overflow: hidden;
      }
    }
  }

// 动画
@keyframes pulse {
  0% {
    opacity: 1;
  }
  50% {
    opacity: 0.5;
  }
  100% {
    opacity: 1;
  }
}

// 响应式设计
@media (max-width: 1200px) {
  .studio-content {
    flex-direction: column;
    
    .studio-right {
      width: 100%;
      flex-direction: row;
      
      .stats-panel,
      .chat-panel {
        flex: 1;
      }
    }
  }
}

@media (max-width: 768px) {
  .live-studio {
    .studio-header {
      padding: 16px;
      
      .header-content {
        flex-direction: column;
        gap: 16px;
        text-align: center;
      }
    }
    
    .studio-content {
      padding: 16px;
      
      .studio-left {
        .video-preview {
          height: 250px;
        }
        
        .control-panel {
          .control-section {
            .device-controls {
              justify-content: center;
            }
          }
        }
      }}
      
      .studio-right {
        flex-direction: column;
        
        .stats-panel {
          .stats-grid {
            grid-template-columns: repeat(4, 1fr);
          }
        }
      }
    }
  }
}
</style>