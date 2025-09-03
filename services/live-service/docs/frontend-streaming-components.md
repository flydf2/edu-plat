# 前端推流组件实现参考

## 核心组件概览

本文档提供推流功能前端组件的核心实现代码，供开发参考。

## 1. 推流控制面板 (StreamControlPanel.vue)

### 核心功能
- 推流开始/停止控制
- 推流状态监控
- 推流设置配置
- 质量监控显示

### 关键代码片段

```vue
<template>
  <div class="stream-control-panel">
    <!-- 状态显示 -->
    <div class="stream-status">
      <el-tag :type="isStreaming ? 'success' : 'info'">
        {{ isStreaming ? '直播中' : '未开播' }}
      </el-tag>
      <span v-if="isStreaming">时长: {{ formatDuration(duration) }}</span>
    </div>

    <!-- 控制按钮 -->
    <div class="controls">
      <el-button 
        v-if="!isStreaming" 
        type="primary" 
        @click="startStream"
        :loading="loading"
      >
        开始直播
      </el-button>
      <el-button v-else type="danger" @click="stopStream">
        结束直播
      </el-button>
    </div>

    <!-- 推流设置 -->
    <el-form :model="settings">
      <el-form-item label="分辨率">
        <el-select v-model="settings.resolution">
          <el-option label="1280x720" value="1280x720" />
          <el-option label="1920x1080" value="1920x1080" />
        </el-select>
      </el-form-item>
      <el-form-item label="码率">
        <el-input-number v-model="settings.bitrate" :min="500" :max="6000" />
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { publishAPI } from '@/api/publish'

const props = defineProps<{ roomId: string }>()
const emit = defineEmits<{
  streamStart: []
  streamStop: []
}>()

const isStreaming = ref(false)
const loading = ref(false)
const duration = ref(0)
const settings = ref({
  resolution: '1280x720',
  bitrate: 2000,
  frame_rate: 30,
  audio_bitrate: 128
})

let statusTimer: number | null = null

const startStream = async () => {
  try {
    loading.value = true
    await publishAPI.startPublish(props.roomId, settings.value)
    isStreaming.value = true
    emit('streamStart')
    startStatusCheck()
  } catch (error) {
    console.error('开始推流失败:', error)
  } finally {
    loading.value = false
  }
}

const stopStream = async () => {
  try {
    loading.value = true
    await publishAPI.stopPublish(props.roomId)
    isStreaming.value = false
    emit('streamStop')
    stopStatusCheck()
  } catch (error) {
    console.error('停止推流失败:', error)
  } finally {
    loading.value = false
  }
}

const checkStatus = async () => {
  try {
    const response = await publishAPI.getPublishStatus(props.roomId)
    isStreaming.value = response.data.is_streaming
    duration.value = response.data.duration || 0
  } catch (error) {
    console.error('检查状态失败:', error)
  }
}

const startStatusCheck = () => {
  statusTimer = setInterval(checkStatus, 5000)
}

const stopStatusCheck = () => {
  if (statusTimer) {
    clearInterval(statusTimer)
    statusTimer = null
  }
}

const formatDuration = (seconds: number) => {
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = seconds % 60
  return `${h.toString().padStart(2, '0')}:${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`
}

onMounted(() => {
  checkStatus()
})

onUnmounted(() => {
  stopStatusCheck()
})
</script>
```

## 2. 设备管理器 (DeviceManager.vue)

### 核心功能
- 摄像头和麦克风设备枚举
- 设备权限管理
- 设备测试和预览
- 音频级别监控

### 关键代码片段

```vue
<template>
  <div class="device-manager">
    <!-- 权限状态 -->
    <el-alert v-if="!hasPermissions" type="warning">
      <template #default>
        需要设备权限
        <el-button @click="requestPermissions">授权访问</el-button>
      </template>
    </el-alert>

    <!-- 摄像头设置 -->
    <div class="camera-section">
      <h3>摄像头设置</h3>
      <el-select v-model="selectedCamera" placeholder="选择摄像头">
        <el-option 
          v-for="camera in cameras" 
          :key="camera.deviceId"
          :label="camera.label || '摄像头'" 
          :value="camera.deviceId" 
        />
      </el-select>
      <el-button @click="testCamera" :loading="testingCamera">
        测试摄像头
      </el-button>
      
      <!-- 预览视频 -->
      <video ref="cameraPreview" autoplay muted style="width: 100%; max-width: 400px;"></video>
    </div>

    <!-- 麦克风设置 -->
    <div class="microphone-section">
      <h3>麦克风设置</h3>
      <el-select v-model="selectedMicrophone" placeholder="选择麦克风">
        <el-option 
          v-for="mic in microphones" 
          :key="mic.deviceId"
          :label="mic.label || '麦克风'" 
          :value="mic.deviceId" 
        />
      </el-select>
      <el-button @click="testMicrophone" :loading="testingMicrophone">
        测试麦克风
      </el-button>
      
      <!-- 音频级别 -->
      <el-progress :percentage="audioLevel" :show-text="false" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { publishAPI } from '@/api/publish'

const props = defineProps<{ roomId: string }>()
const emit = defineEmits<{ deviceReady: [ready: boolean] }>()

const hasPermissions = ref(false)
const cameras = ref<MediaDeviceInfo[]>([])
const microphones = ref<MediaDeviceInfo[]>([])
const selectedCamera = ref('')
const selectedMicrophone = ref('')
const testingCamera = ref(false)
const testingMicrophone = ref(false)
const audioLevel = ref(0)

const cameraPreview = ref<HTMLVideoElement>()
let currentStream: MediaStream | null = null
let audioContext: AudioContext | null = null

const requestPermissions = async () => {
  try {
    const stream = await navigator.mediaDevices.getUserMedia({ video: true, audio: true })
    hasPermissions.value = true
    stream.getTracks().forEach(track => track.stop())
    await getDevices()
  } catch (error) {
    console.error('权限获取失败:', error)
  }
}

const getDevices = async () => {
  try {
    const devices = await navigator.mediaDevices.enumerateDevices()
    cameras.value = devices.filter(d => d.kind === 'videoinput')
    microphones.value = devices.filter(d => d.kind === 'audioinput')
    
    if (cameras.value.length > 0) selectedCamera.value = cameras.value[0].deviceId
    if (microphones.value.length > 0) selectedMicrophone.value = microphones.value[0].deviceId
    
    emit('deviceReady', cameras.value.length > 0 && microphones.value.length > 0)
  } catch (error) {
    console.error('获取设备失败:', error)
  }
}

const testCamera = async () => {
  try {
    testingCamera.value = true
    if (currentStream) {
      currentStream.getTracks().forEach(track => track.stop())
    }
    
    currentStream = await navigator.mediaDevices.getUserMedia({
      video: { deviceId: selectedCamera.value }
    })
    
    if (cameraPreview.value) {
      cameraPreview.value.srcObject = currentStream
    }
    
    // 调用后端API测试
    await publishAPI.testDevice(props.roomId, {
      device_type: 'camera',
      device_id: selectedCamera.value
    })
  } catch (error) {
    console.error('摄像头测试失败:', error)
  } finally {
    testingCamera.value = false
  }
}

const testMicrophone = async () => {
  try {
    testingMicrophone.value = true
    const stream = await navigator.mediaDevices.getUserMedia({
      audio: { deviceId: selectedMicrophone.value }
    })
    
    // 音频分析
    audioContext = new AudioContext()
    const analyser = audioContext.createAnalyser()
    const source = audioContext.createMediaStreamSource(stream)
    source.connect(analyser)
    
    // 开始监控音频级别
    startAudioMonitoring(analyser)
    
    // 调用后端API测试
    await publishAPI.testDevice(props.roomId, {
      device_type: 'microphone',
      device_id: selectedMicrophone.value
    })
    
    setTimeout(() => {
      stream.getTracks().forEach(track => track.stop())
      stopAudioMonitoring()
    }, 5000)
  } catch (error) {
    console.error('麦克风测试失败:', error)
  } finally {
    testingMicrophone.value = false
  }
}

const startAudioMonitoring = (analyser: AnalyserNode) => {
  const dataArray = new Uint8Array(analyser.frequencyBinCount)
  
  const updateLevel = () => {
    analyser.getByteFrequencyData(dataArray)
    const average = dataArray.reduce((sum, value) => sum + value, 0) / dataArray.length
    audioLevel.value = Math.min(100, (average / 128) * 100)
    requestAnimationFrame(updateLevel)
  }
  
  updateLevel()
}

const stopAudioMonitoring = () => {
  audioLevel.value = 0
  if (audioContext) {
    audioContext.close()
    audioContext = null
  }
}

onMounted(async () => {
  const hasAccess = await requestPermissions()
  if (hasAccess) await getDevices()
})

onUnmounted(() => {
  if (currentStream) {
    currentStream.getTracks().forEach(track => track.stop())
  }
  stopAudioMonitoring()
})
</script>
```

## 3. WebRTC推流服务

### WebRTCStreamService.ts

```typescript
export class WebRTCStreamService {
  private pc: RTCPeerConnection | null = null
  private localStream: MediaStream | null = null
  private isStreaming = false

  constructor(private roomId: string) {}

  async initializeStream(constraints: MediaStreamConstraints): Promise<MediaStream> {
    try {
      // 获取媒体流
      this.localStream = await navigator.mediaDevices.getUserMedia(constraints)
      
      // 创建RTCPeerConnection
      this.pc = new RTCPeerConnection({
        iceServers: [{ urls: 'stun:stun.l.google.com:19302' }]
      })

      // 添加媒体轨道
      this.localStream.getTracks().forEach(track => {
        if (this.pc && this.localStream) {
          this.pc.addTrack(track, this.localStream)
        }
      })

      return this.localStream
    } catch (error) {
      throw new Error(`初始化推流失败: ${error}`)
    }
  }

  async startStreaming(): Promise<void> {
    if (!this.pc || !this.localStream) {
      throw new Error('推流未初始化')
    }

    try {
      // 创建SDP offer
      const offer = await this.pc.createOffer()
      await this.pc.setLocalDescription(offer)

      // 发送到服务器（这里需要实际的信令服务器）
      const response = await publishAPI.startPublish(this.roomId, {
        sdp: offer.sdp,
        type: 'webrtc'
      })

      // 处理服务器返回的answer
      if (response.data.answer) {
        await this.pc.setRemoteDescription(new RTCSessionDescription(response.data.answer))
      }

      this.isStreaming = true
    } catch (error) {
      throw new Error(`开始推流失败: ${error}`)
    }
  }

  async stopStreaming(): Promise<void> {
    try {
      // 停止所有媒体轨道
      if (this.localStream) {
        this.localStream.getTracks().forEach(track => track.stop())
      }

      // 关闭连接
      if (this.pc) {
        this.pc.close()
      }

      // 通知服务器停止推流
      await publishAPI.stopPublish(this.roomId)
      
      this.isStreaming = false
      this.localStream = null
      this.pc = null
    } catch (error) {
      throw new Error(`停止推流失败: ${error}`)
    }
  }

  getStreamingStatus(): boolean {
    return this.isStreaming
  }

  getLocalStream(): MediaStream | null {
    return this.localStream
  }
}
```

## 4. 设备权限管理

### DevicePermissions.ts

```typescript
export class DevicePermissions {
  static async checkCameraPermission(): Promise<boolean> {
    try {
      const result = await navigator.permissions.query({ name: 'camera' as PermissionName })
      return result.state === 'granted'
    } catch {
      return false
    }
  }

  static async checkMicrophonePermission(): Promise<boolean> {
    try {
      const result = await navigator.permissions.query({ name: 'microphone' as PermissionName })
      return result.state === 'granted'
    } catch {
      return false
    }
  }

  static async requestDeviceAccess(): Promise<{ camera: boolean; microphone: boolean }> {
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ video: true, audio: true })
      stream.getTracks().forEach(track => track.stop())
      return { camera: true, microphone: true }
    } catch (error) {
      console.error('设备权限请求失败:', error)
      return { camera: false, microphone: false }
    }
  }

  static async getAvailableDevices(): Promise<{ cameras: MediaDeviceInfo[]; microphones: MediaDeviceInfo[] }> {
    try {
      const devices = await navigator.mediaDevices.enumerateDevices()
      return {
        cameras: devices.filter(device => device.kind === 'videoinput'),
        microphones: devices.filter(device => device.kind === 'audioinput')
      }
    } catch (error) {
      console.error('获取设备列表失败:', error)
      return { cameras: [], microphones: [] }
    }
  }
}
```

## 5. 使用示例

### 在直播工作台中集成

```vue
<template>
  <div class="live-studio">
    <!-- 设备管理 -->
    <DeviceManager 
      :room-id="roomId" 
      @device-ready="onDeviceReady"
      @device-change="onDeviceChange"
    />
    
    <!-- 推流控制 -->
    <StreamControlPanel 
      :room-id="roomId"
      @stream-start="onStreamStart"
      @stream-stop="onStreamStop"
    />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import DeviceManager from '@/components/DeviceManager.vue'
import StreamControlPanel from '@/components/StreamControlPanel.vue'

const roomId = ref('your-room-id')

const onDeviceReady = (ready: boolean) => {
  console.log('设备就绪状态:', ready)
}

const onDeviceChange = (devices: { camera: string; microphone: string }) => {
  console.log('设备变更:', devices)
}

const onStreamStart = () => {
  console.log('推流开始')
}

const onStreamStop = () => {
  console.log('推流停止')
}
</script>
```

## 开发注意事项

1. **浏览器兼容性**: 确保WebRTC API支持
2. **HTTPS要求**: 生产环境必须使用HTTPS
3. **设备权限**: 妥善处理权限拒绝情况
4. **错误处理**: 完善的异常处理机制
5. **性能优化**: 避免频繁的设备检测

这些组件提供了完整的推流功能实现框架，可以根据具体需求进行调整和扩展。