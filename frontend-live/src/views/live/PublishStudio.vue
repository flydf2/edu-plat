<template>
  <div class="publish-studio">
    <div class="studio-header">
      <h1>🎬 推流工作台</h1>
      <p>房间ID: {{ roomId }}</p>
    </div>

    <!-- 推流状态显示 -->
    <div class="status-panel">
      <el-card>
        <template #header>
          <span>推流状态</span>
        </template>
        <div class="status-info">
          <el-tag :type="getStatusType(streamStatus)" size="large">
            {{ getStatusText(streamStatus) }}
          </el-tag>
          <div v-if="publishInfo" class="stream-info">
            <p><strong>推流地址:</strong> {{ publishInfo.push_url }}</p>
            <p><strong>推流密钥:</strong> {{ publishInfo.stream_key }}</p>
          </div>
        </div>
      </el-card>
    </div>

    <!-- 设备检测 -->
    <div class="device-panel">
      <el-card>
        <template #header>
          <span>设备检测</span>
        </template>
        <div class="device-grid">
          <div class="device-item">
            <el-button 
              @click="testDevice('camera')" 
              :loading="testing.camera"
              :type="deviceStatus?.devices?.camera?.available ? 'success' : 'danger'"
            >
              <el-icon><VideoCamera /></el-icon>
              摄像头
            </el-button>
            <span v-if="deviceStatus?.devices?.camera">
              {{ deviceStatus.devices.camera.resolution }}
            </span>
          </div>
          
          <div class="device-item">
            <el-button 
              @click="testDevice('microphone')" 
              :loading="testing.microphone"
              :type="deviceStatus?.devices?.microphone?.available ? 'success' : 'danger'"
            >
              <el-icon><Microphone /></el-icon>
              麦克风
            </el-button>
            <span v-if="deviceStatus?.devices?.microphone">
              音量: {{ deviceStatus.devices.microphone.volume }}%
            </span>
          </div>
          
          <div class="device-item">
            <el-button 
              @click="testDevice('screen')" 
              :loading="testing.screen"
              :type="deviceStatus?.devices?.screen?.available ? 'success' : 'danger'"
            >
              <el-icon><Monitor /></el-icon>
              屏幕共享
            </el-button>
            <span v-if="deviceStatus?.devices?.screen">
              {{ deviceStatus.devices.screen.available ? '可用' : '不可用' }}
            </span>
          </div>
        </div>
      </el-card>
    </div>

    <!-- 推流质量设置 -->
    <div class="quality-panel">
      <el-card>
        <template #header>
          <span>推流质量设置</span>
        </template>
        <el-form :model="qualitySettings" label-width="100px">
          <el-form-item label="分辨率">
            <el-select v-model="qualitySettings.resolution">
              <el-option label="1920x1080 (1080p)" value="1920x1080" />
              <el-option label="1280x720 (720p)" value="1280x720" />
              <el-option label="854x480 (480p)" value="854x480" />
            </el-select>
          </el-form-item>
          
          <el-form-item label="码率">
            <el-slider 
              v-model="qualitySettings.bitrate" 
              :min="500" 
              :max="5000" 
              :step="100"
              show-input
            />
            <span class="unit">kbps</span>
          </el-form-item>
          
          <el-form-item label="帧率">
            <el-select v-model="qualitySettings.frame_rate">
              <el-option label="60 FPS" :value="60" />
              <el-option label="30 FPS" :value="30" />
              <el-option label="24 FPS" :value="24" />
            </el-select>
          </el-form-item>
          
          <el-form-item label="音频码率">
            <el-select v-model="qualitySettings.audio_bitrate">
              <el-option label="320 kbps" :value="320" />
              <el-option label="192 kbps" :value="192" />
              <el-option label="128 kbps" :value="128" />
              <el-option label="64 kbps" :value="64" />
            </el-select>
          </el-form-item>
          
          <el-form-item>
            <el-button @click="updateQuality" :loading="updating">
              应用设置
            </el-button>
          </el-form-item>
        </el-form>
      </el-card>
    </div>

    <!-- 推流控制 -->
    <div class="control-panel">
      <el-card>
        <template #header>
          <span>推流控制</span>
        </template>
        <div class="control-buttons">
          <el-button 
            v-if="streamStatus === 'created'" 
            type="primary" 
            size="large"
            @click="startPublish"
            :loading="controlling"
          >
            <el-icon><VideoCamera /></el-icon>
            开始推流
          </el-button>
          
          <el-button 
            v-if="streamStatus === 'live'" 
            type="warning" 
            size="large"
            @click="pausePublish"
            :loading="controlling"
          >
            <el-icon><VideoPause /></el-icon>
            暂停推流
          </el-button>
          
          <el-button 
            v-if="streamStatus === 'paused'" 
            type="success" 
            size="large"
            @click="resumePublish"
            :loading="controlling"
          >
            <el-icon><VideoPlay /></el-icon>
            恢复推流
          </el-button>
          
          <el-button 
            v-if="streamStatus === 'live' || streamStatus === 'paused'" 
            type="danger" 
            size="large"
            @click="stopPublish"
            :loading="controlling"
          >
            <el-icon><SwitchButton /></el-icon>
            停止推流
          </el-button>
        </div>
      </el-card>
    </div>

    <!-- 网络状态 -->
    <div class="network-panel" v-if="deviceStatus?.network">
      <el-card>
        <template #header>
          <span>网络状态</span>
        </template>
        <div class="network-info">
          <div class="network-item">
            <span class="label">上传速度:</span>
            <span class="value">{{ deviceStatus.network.upload_speed }}</span>
          </div>
          <div class="network-item">
            <span class="label">延迟:</span>
            <span class="value">{{ deviceStatus.network.latency }}</span>
          </div>
          <div class="network-item">
            <span class="label">丢包率:</span>
            <span class="value">{{ deviceStatus.network.packet_loss }}</span>
          </div>
          <div class="network-item">
            <span class="label">网络质量:</span>
            <el-tag :type="getNetworkQualityType(deviceStatus.network.quality)">
              {{ deviceStatus.network.quality }}
            </el-tag>
          </div>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { 
  publishAPI, 
  type PublishInfo, 
  type DeviceStatus, 
  type UpdateStreamQualityParams 
} from '@/api/publish'
import { 
  VideoCamera, VideoPause, VideoPlay, SwitchButton, 
  Microphone, Monitor 
} from '@element-plus/icons-vue'

const route = useRoute()
const roomId = route.params.roomId as string

// 响应式数据
const publishInfo = ref<PublishInfo | null>(null)
const deviceStatus = ref<DeviceStatus | null>(null)
const streamStatus = ref<'created' | 'live' | 'paused' | 'ended'>('created')

// 加载状态
const testing = reactive({
  camera: false,
  microphone: false,
  screen: false
})
const controlling = ref(false)
const updating = ref(false)

// 推流质量设置
const qualitySettings = reactive<UpdateStreamQualityParams>({
  resolution: '1280x720',
  bitrate: 2000,
  frame_rate: 30,
  audio_bitrate: 128
})

// 状态工具函数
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
    case 'live': return '推流中'
    case 'paused': return '已暂停'
    case 'created': return '准备中'
    case 'ended': return '已结束'
    default: return '未知'
  }
}

const getNetworkQualityType = (quality: string) => {
  switch (quality.toLowerCase()) {
    case 'excellent': return 'success'
    case 'good': return 'success'
    case 'fair': return 'warning'
    case 'poor': return 'danger'
    default: return 'info'
  }
}

// 设备测试
const testDevice = async (deviceType: 'camera' | 'microphone' | 'screen') => {
  testing[deviceType] = true
  try {
    const response = await publishAPI.testDevice(roomId, {
      device_type: deviceType,
      test_type: 'detection'
    })
    
    if (response.data.available) {
      ElMessage.success(`${deviceType}检测成功`)
    } else {
      ElMessage.warning(`${deviceType}不可用`)
    }
    
    // 重新获取设备状态
    await getDeviceStatus()
  } catch (error: any) {
    ElMessage.error(`${deviceType}检测失败: ${error.message}`)
  } finally {
    testing[deviceType] = false
  }
}

// 获取设备状态
const getDeviceStatus = async () => {
  try {
    const response = await publishAPI.getDeviceStatus(roomId)
    deviceStatus.value = response.data
  } catch (error: any) {
    console.error('获取设备状态失败:', error)
  }
}

// 更新推流质量
const updateQuality = async () => {
  updating.value = true
  try {
    await publishAPI.updateStreamQuality(roomId, qualitySettings)
    ElMessage.success('推流质量设置已更新')
  } catch (error: any) {
    ElMessage.error(`更新失败: ${error.message}`)
  } finally {
    updating.value = false
  }
}

// 推流控制
const startPublish = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要开始推流吗？开始后观众即可观看直播。',
      '开始推流',
      { type: 'info' }
    )
    
    controlling.value = true
    
    // 准备推流
    await publishAPI.preparePublish(roomId)
    
    // 开始推流
    await publishAPI.startPublish(roomId)
    
    streamStatus.value = 'live'
    ElMessage.success('推流已开始')
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(`开始推流失败: ${error.message}`)
    }
  } finally {
    controlling.value = false
  }
}

const pausePublish = async () => {
  controlling.value = true
  try {
    await publishAPI.pausePublish(roomId)
    streamStatus.value = 'paused'
    ElMessage.success('推流已暂停')
  } catch (error: any) {
    ElMessage.error(`暂停推流失败: ${error.message}`)
  } finally {
    controlling.value = false
  }
}

const resumePublish = async () => {
  controlling.value = true
  try {
    await publishAPI.resumePublish(roomId)
    streamStatus.value = 'live'
    ElMessage.success('推流已恢复')
  } catch (error: any) {
    ElMessage.error(`恢复推流失败: ${error.message}`)
  } finally {
    controlling.value = false
  }
}

const stopPublish = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要停止推流吗？停止后将无法恢复。',
      '停止推流',
      { type: 'warning' }
    )
    
    controlling.value = true
    await publishAPI.stopPublish(roomId)
    streamStatus.value = 'ended'
    ElMessage.success('推流已停止')
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(`停止推流失败: ${error.message}`)
    }
  } finally {
    controlling.value = false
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
  } catch (error: any) {
    ElMessage.error(`获取推流信息失败: ${error.message}`)
  }
}

// 定时刷新状态
let statusTimer: number | null = null

const startStatusPolling = () => {
  statusTimer = window.setInterval(() => {
    getDeviceStatus()
  }, 30000) // 每30秒刷新一次
}

const stopStatusPolling = () => {
  if (statusTimer) {
    clearInterval(statusTimer)
    statusTimer = null
  }
}

// 生命周期
onMounted(() => {
  getPublishInfo()
  getDeviceStatus()
  startStatusPolling()
})

onUnmounted(() => {
  stopStatusPolling()
})
</script>

<style lang="scss" scoped>
.publish-studio {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
  
  .studio-header {
    text-align: center;
    margin-bottom: 30px;
    
    h1 {
      color: #1f2937;
      margin-bottom: 8px;
    }
    
    p {
      color: #6b7280;
      font-family: monospace;
    }
  }
  
  .status-panel,
  .device-panel,
  .quality-panel,
  .control-panel,
  .network-panel {
    margin-bottom: 20px;
  }
  
  .status-info {
    .stream-info {
      margin-top: 16px;
      
      p {
        margin: 8px 0;
        font-size: 14px;
        
        strong {
          color: #374151;
        }
      }
    }
  }
  
  .device-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 16px;
    
    .device-item {
      text-align: center;
      
      .el-button {
        width: 100%;
        margin-bottom: 8px;
      }
      
      span {
        font-size: 12px;
        color: #6b7280;
      }
    }
  }
  
  .control-buttons {
    display: flex;
    gap: 16px;
    justify-content: center;
    flex-wrap: wrap;
  }
  
  .network-info {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 16px;
    
    .network-item {
      display: flex;
      justify-content: space-between;
      align-items: center;
      
      .label {
        font-weight: 500;
        color: #374151;
      }
      
      .value {
        color: #6b7280;
      }
    }
  }
  
  .unit {
    margin-left: 8px;
    font-size: 12px;
    color: #6b7280;
  }
}

@media (max-width: 768px) {
  .publish-studio {
    padding: 16px;
    
    .device-grid {
      grid-template-columns: 1fr;
    }
    
    .control-buttons {
      flex-direction: column;
      align-items: center;
      
      .el-button {
        width: 200px;
      }
    }
    
    .network-info {
      grid-template-columns: 1fr;
    }
  }
}
</style>