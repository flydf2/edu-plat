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
            <!-- 这里可以集成真实的视频预览组件 -->
            <div class="live-indicator">
              <span class="live-dot"></span>
              正在直播
            </div>
          </div>
        </div>
        
        <!-- 控制面板 -->
        <div class="control-panel">
          <div class="control-section">
            <h4>设备控制</h4>
            <div class="device-controls">
              <el-button 
                :type="controls.camera ? 'primary' : 'default'"
                @click="toggleCamera"
                :disabled="isStreaming"
              >
                <el-icon><Camera /></el-icon>
                {{ controls.camera ? '关闭摄像头' : '开启摄像头' }}
              </el-button>
              <el-button 
                :type="controls.microphone ? 'primary' : 'default'"
                @click="toggleMicrophone"
                :disabled="isStreaming"
              >
                <el-icon><Microphone /></el-icon>
                {{ controls.microphone ? '关闭麦克风' : '开启麦克风' }}
              </el-button>
              <el-button 
                :type="controls.screenShare ? 'primary' : 'default'"
                @click="toggleScreenShare"
                :disabled="isStreaming"
              >
                <el-icon><Monitor /></el-icon>
                {{ controls.screenShare ? '停止屏幕共享' : '屏幕共享' }}
              </el-button>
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
import { extractApiData } from '@/utils/apiHelper'
import { isDevelopmentMode } from '@/config/app'
import { ElMessage, ElMessageBox } from 'element-plus'
import LiveChat from '@/components/LiveChat.vue'
import { 
  VideoCamera, VideoPause, VideoPlay, SwitchButton, Camera, 
  Microphone, Monitor 
} from '@element-plus/icons-vue'
import type { LiveRoom } from '@/api/live'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const liveStore = useLiveStore()

// 路由参数
const roomId = route.params.roomId as string

// 响应式数据
const currentRoom = ref<LiveRoom | null>(null)
const isStreaming = ref(false)
const streamStartTime = ref<Date | null>(null)

// 加载状态
const loading = reactive({
  room: false,
  stream: false
})

// 设备控制状态
const controls = reactive({
  camera: false,
  microphone: false,
  screenShare: false
})

// 推流信息
const streamInfo = reactive({
  pushUrl: '',
  streamKey: ''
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
    
    // 使用真实API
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
      ElMessage.error(error.message || '开始直播失败')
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
    
    ElMessage.success('直播已恢复')
  } catch (error: any) {
    ElMessage.error(error.message || '恢复直播失败')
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

// 设备控制
const toggleCamera = () => {
  controls.camera = !controls.camera
  ElMessage.success(`摄像头已${controls.camera ? '开启' : '关闭'}`)
}

const toggleMicrophone = () => {
  controls.microphone = !controls.microphone
  ElMessage.success(`麦克风已${controls.microphone ? '开启' : '关闭'}`)
}

const toggleScreenShare = () => {
  controls.screenShare = !controls.screenShare
  ElMessage.success(`屏幕共享已${controls.screenShare ? '开启' : '关闭'}`)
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
      streamInfo.pushUrl = currentRoom.value.stream_url || `rtmp://localhost:1935/live/${roomId}`
      streamInfo.streamKey = currentRoom.value.stream_key || `${roomId}_${Date.now()}`
      
      // 如果正在直播，设置相关状态
      if (currentRoom.value.status === 'live') {
        isStreaming.value = true
        streamStartTime.value = currentRoom.value.started_at ? new Date(currentRoom.value.started_at) : new Date()
      }
    }
  } catch (error: any) {
    ElMessage.error(error.message || '加载直播间信息失败')
    router.push('/live/manage')
  } finally {
    loading.room = false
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
})

onUnmounted(() => {
  // 清理资源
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
          
          .device-controls {
            display: flex;
            gap: 12px;
            flex-wrap: wrap;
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
      }
      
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