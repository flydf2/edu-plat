<template>
  <div class="live-room">
    <!-- 加载状态 -->
    <div v-if="liveStore.loading.detail" class="room-loading">
      <el-skeleton :rows="8" animated />
    </div>
    
    <!-- 直播间内容 -->
    <div v-else-if="currentRoom" class="room-content">
      <!-- 视频播放区域 -->
      <div class="video-section">
        <div class="video-container">
          <VideoPlayer
            v-if="currentRoom.status === 'live' && playUrls.hls"
            ref="playerRef"
            :src="playUrls.hls"
            type="hls"
            :poster="currentRoom.cover_image"
            :autoplay="true"
            :muted="true"
            :quality-options="qualityOptions"
            @ready="handlePlayerReady"
            @play="handlePlayerPlay"
            @pause="handlePlayerPause"
            @error="handlePlayerError"
          />
          
          <!-- 非直播状态的占位 -->
          <div v-else class="video-placeholder">
            <div class="placeholder-content">
              <img 
                v-if="currentRoom.cover_image" 
                :src="currentRoom.cover_image" 
                :alt="currentRoom.title"
                class="cover-image"
              />
              <div class="status-overlay">
                <el-icon class="status-icon"><VideoCamera /></el-icon>
                <h3>{{ getStatusText() }}</h3>
                <p v-if="currentRoom.status === 'created'">敬请期待开播</p>
                <p v-else-if="currentRoom.status === 'paused'">主播暂时离开</p>
                <p v-else>直播已结束</p>
                
                <!-- 预约提醒 -->
                <div v-if="currentRoom.status === 'created'" class="reminder-actions">
                  <el-button 
                    type="primary" 
                    @click="toggleReminder"
                    :disabled="!authStore.isAuthenticated"
                  >
                    <el-icon><Bell /></el-icon>
                    {{ isReminded ? '已预约' : '开播提醒' }}
                  </el-button>
                </div>
              </div>
            </div>
          </div>

          <!-- 礼物特效层 -->
          <div class="gift-effects-layer">
            <div 
              v-for="effect in activeEffects" 
              :key="effect.id"
              class="gift-effect"
              :class="`effect-${effect.type}`"
            >
              <div class="effect-content">
                <img :src="effect.gift.image" :alt="effect.gift.name" />
                <div class="effect-text">
                  <div class="username">{{ effect.username }}</div>
                  <div class="gift-info">赠送了 {{ effect.gift.name }} x{{ effect.quantity }}</div>
                </div>
              </div>
            </div>
          </div>
        </div>
        
        <!-- 直播信息栏 -->
        <div class="room-info">
          <div class="info-left">
            <h1 class="room-title">{{ currentRoom.title }}</h1>
            <div class="room-meta">
              <div class="host-info">
                <el-avatar :src="currentRoom.host_avatar" :size="32">
                  <el-icon><UserFilled /></el-icon>
                </el-avatar>
                <span class="host-name">{{ currentRoom.host_name }}</span>
                <el-tag type="info" size="small">{{ getCategoryLabel() }}</el-tag>
                <div v-if="currentRoom.tags" class="room-tags">
                  <el-tag 
                    v-for="tag in currentRoom.tags.slice(0, 3)" 
                    :key="tag" 
                    size="small" 
                    class="tag-item"
                  >
                    {{ tag }}
                  </el-tag>
                </div>
              </div>
              <div class="room-stats">
                <div class="stat-item">
                  <el-icon><View /></el-icon>
                  <span>{{ formatNumber(currentRoom.viewer_count) }} 观看</span>
                </div>
                <div class="stat-item">
                  <el-icon><ChatDotSquare /></el-icon>
                  <span>{{ formatNumber(currentRoom.like_count) }} 点赞</span>
                </div>
                <div v-if="currentRoom.started_at && currentRoom.status === 'live'" class="stat-item">
                  <el-icon><Timer /></el-icon>
                  <span>{{ formatDuration(currentRoom.started_at) }}</span>
                </div>
                <div v-if="currentRoom.is_recording" class="stat-item recording">
                  <el-icon><VideoPlay /></el-icon>
                  <span>录制中</span>
                </div>
              </div>
            </div>
          </div>
          <div class="info-right">
            <div class="action-buttons">
              <el-button 
                @click="toggleLike" 
                :type="isLiked ? 'primary' : 'default'"
                :disabled="!authStore.isAuthenticated"
              >
                <el-icon>
                  <StarFilled v-if="isLiked" />
                  <Star v-else />
                </el-icon>
                {{ isLiked ? '已点赞' : '点赞' }}
              </el-button>
              <el-button @click="handleShare">
                <el-icon><Share /></el-icon>
                分享
              </el-button>
              <el-button 
                v-if="authStore.isAuthenticated && enableGifts"
                @click="showGiftPanel = true"
                type="warning"
              >
                <el-icon><Present /></el-icon>
                礼物
              </el-button>
              <el-button 
                v-if="currentRoom.status === 'live'"
                @click="toggleFullscreen"
              >
                <el-icon><FullScreen /></el-icon>
                全屏
              </el-button>
            </div>
          </div>
        </div>

        <!-- 直播间描述 -->
        <div v-if="currentRoom.description" class="room-description">
          <el-collapse>
            <el-collapse-item title="直播间介绍" name="description">
              <p>{{ currentRoom.description }}</p>
            </el-collapse-item>
          </el-collapse>
        </div>
      </div>
      
      <!-- 聊天区域 -->
      <div class="chat-section">
        <LiveChat
          :room-id="roomId"
          :enable-gifts="enableGifts"
          :max-messages="200"
          @message-count="handleMessageCount"
          @user-join="handleUserJoin"
          @user-leave="handleUserLeave"
        />
      </div>
    </div>
    
    <!-- 错误状态 -->
    <div v-else class="room-error">
      <el-result
        icon="error"
        title="直播间不存在"
        sub-title="该直播间可能已被删除或链接有误"
      >
        <template #extra>
          <el-button type="primary" @click="$router.push('/live/home')">
            返回首页
          </el-button>
        </template>
      </el-result>
    </div>

    <!-- 礼物面板 -->
    <el-dialog
      v-model="showGiftPanel"
      title=""
      width="450px"
      :show-close="false"
      :modal="true"
      append-to-body
    >
      <GiftPanel
        v-if="showGiftPanel && currentRoom"
        :room-id="roomId"
        :host-id="currentRoom.host_id || ''"
        :host-name="currentRoom.host_name || ''"
        @close="showGiftPanel = false"
        @gift-sent="handleGiftSent"
      />
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'
import { useLiveStore } from '@/store/modules/live'
import { liveAPI } from '@/api/live'
import { isDevelopmentMode } from '@/config/app'
import { ElMessage } from 'element-plus'
import VideoPlayer from '@/components/VideoPlayer.vue'
import LiveChat from '@/components/LiveChat.vue'
import GiftPanel from '@/components/GiftPanel.vue'
import {
  VideoCamera, UserFilled, View, ChatDotSquare, Timer,
  Star, StarFilled, Share, FullScreen, Present, Bell, VideoPlay
} from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const liveStore = useLiveStore()

// 响应式数据
const playerRef = ref()
const currentRoom = computed(() => liveStore.currentRoom)
const roomId = route.params.roomId as string

// 播放相关
const playUrls = ref<Record<string, string>>({})
const qualityOptions = ref<Array<{label: string, value: string, url: string}>>([])

// 用户交互状态
const isLiked = ref(false)
const isReminded = ref(false)
const enableGifts = ref(true)
const showGiftPanel = ref(false)

// 礼物特效
const activeEffects = ref<Array<{
  id: string
  type: string
  gift: any
  username: string
  quantity: number
  duration: number
}>>([])

// 计算属性
const getStatusText = () => {
  const status = currentRoom.value?.status
  switch (status) {
    case 'live': return '正在直播'
    case 'paused': return '暂停中'
    case 'created': return '待开播'
    default: return '已结束'
  }
}

const getCategoryLabel = () => {
  const category = currentRoom.value?.category
  const categoryMap: Record<string, string> = {
    '数学': '数学',
    '英语': '英语',
    '物理': '物理',
    '化学': '化学',
    '语文': '语文',
    '编程': '编程'
  }
  return categoryMap[category || ''] || category || '其他'
}

// 工具函数
const formatNumber = (num: number): string => {
  if (num >= 10000) return `${(num / 10000).toFixed(1)}万`
  if (num >= 1000) return `${(num / 1000).toFixed(1)}k`
  return num.toString()
}

const formatDuration = (startTime: string): string => {
  const start = new Date(startTime)
  const now = new Date()
  const diff = Math.floor((now.getTime() - start.getTime()) / 1000)
  const hours = Math.floor(diff / 3600)
  const minutes = Math.floor((diff % 3600) / 60)
  const seconds = diff % 60
  
  if (hours > 0) {
    return `${hours}:${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`
  } else {
    return `${minutes}:${seconds.toString().padStart(2, '0')}`
  }
}

// 播放器事件处理
const handlePlayerReady = (player: any) => {
  console.log('播放器准备就绪:', player)
}

const handlePlayerPlay = () => {
  console.log('开始播放')
}

const handlePlayerPause = () => {
  console.log('暂停播放')
}

const handlePlayerError = (error: string) => {
  ElMessage.error(`播放器错误: ${error}`)
}

// 用户交互
const toggleLike = async () => {
  if (!authStore.isAuthenticated) {
    ElMessage.warning('请先登录')
    return
  }
  
  try {
    const previousState = isLiked.value
    isLiked.value = !isLiked.value
    
    // 使用真实API
    if (!isDevelopmentMode()) {
      await liveAPI.likeRoom(roomId)
    } else {
      // 开发环境模拟延迟
      await new Promise(resolve => setTimeout(resolve, 300))
    }
    
    if (isLiked.value) {
      // 增加点赞数
      if (currentRoom.value) {
        currentRoom.value.like_count++
      }
      ElMessage.success('点赞成功')
    } else {
      // 减少点赞数
      if (currentRoom.value) {
        currentRoom.value.like_count--
      }
      ElMessage.success('取消点赞')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '操作失败，请重试')
    isLiked.value = !isLiked.value // 回滚状态
  }
}

const toggleReminder = async () => {
  if (!authStore.isAuthenticated) {
    ElMessage.warning('请先登录')
    return
  }
  
  try {
    const previousState = isReminded.value
    isReminded.value = !isReminded.value
    
    // 使用真实API（如果有相应的接口）
    if (!isDevelopmentMode()) {
      // TODO: 实现预约提醒API
      // await liveAPI.setReminder(roomId, isReminded.value)
      await new Promise(resolve => setTimeout(resolve, 300))
    } else {
      // 开发环境模拟延迟
      await new Promise(resolve => setTimeout(resolve, 300))
    }
    
    ElMessage.success(isReminded.value ? '预约成功，开播时将通知您' : '已取消预约')
  } catch (error: any) {
    ElMessage.error(error.message || '操作失败，请重试')
    isReminded.value = !isReminded.value // 回滚状态
  }
}

const handleShare = async () => {
  const url = window.location.href
  const title = currentRoom.value?.title || '精彩直播'
  
  try {
    // 使用真实API记录分享数据
    if (!isDevelopmentMode()) {
      await liveAPI.shareRoom(roomId)
      // 更新本地分享数据
      if (currentRoom.value) {
        currentRoom.value.share_count++
      }
    }
    
    if (navigator.share) {
      await navigator.share({ title, url })
    } else {
      await navigator.clipboard.writeText(url)
      ElMessage.success('链接已复制到剪贴板')
    }
  } catch (error: any) {
    if (error.name !== 'AbortError') {
      console.log('分享取消或失败:', error)
    }
  }
}

const toggleFullscreen = () => {
  if (playerRef.value && playerRef.value.fullscreen) {
    playerRef.value.fullscreen()
  } else {
    // 如果播放器不支持，尝试页面全屏
    if (document.fullscreenElement) {
      document.exitFullscreen()
    } else {
      document.documentElement.requestFullscreen()
    }
  }
}

// 聊天事件处理
const handleMessageCount = (count: number) => {
  console.log('当前消息数:', count)
}

const handleUserJoin = (user: any) => {
  console.log('用户加入:', user)
  // 可以在这里增加在线人数
}

const handleUserLeave = (user: any) => {
  console.log('用户离开:', user)
  // 可以在这里减少在线人数
}

// 礼物事件处理
const handleGiftSent = (giftRecord: any) => {
  console.log('收到礼物:', giftRecord)
  
  // 添加礼物特效
  const effectId = `effect_${Date.now()}_${Math.random()}`
  const effect = {
    id: effectId,
    type: giftRecord.gift.animation || 'default',
    gift: giftRecord.gift,
    username: giftRecord.username,
    quantity: giftRecord.quantity,
    duration: giftRecord.gift.isSpecial ? 5000 : 3000
  }
  
  activeEffects.value.push(effect)
  
  // 定时移除特效
  setTimeout(() => {
    const index = activeEffects.value.findIndex(e => e.id === effectId)
    if (index > -1) {
      activeEffects.value.splice(index, 1)
    }
  }, effect.duration)
  
  // 显示礼物消息
  ElMessage({
    message: `${giftRecord.username} 赠送了 ${giftRecord.gift.name} x${giftRecord.quantity}`,
    type: 'success',
    duration: 3000,
    showClose: true
  })
  
  // 关闭礼物面板
  showGiftPanel.value = false
}

// 加载直播间数据
const loadRoomData = async () => {
  try {
    await liveStore.fetchLiveRoomDetail(roomId)
    
    // 如果是正在直播，获取播放地址
    if (currentRoom.value?.status === 'live') {
      if (!isDevelopmentMode()) {
        // 生产环境使用真实播放地址
        playUrls.value = {
          hls: currentRoom.value.hls_play_url || currentRoom.value.play_url || '',
          flv: currentRoom.value.play_url?.replace('.m3u8', '.flv') || ''
        }
        
        // 生产环境清晰度选项（如果后端支持）
        qualityOptions.value = [
          { label: '高清', value: '720p', url: playUrls.value.hls },
          { label: '标清', value: '480p', url: playUrls.value.hls },
          { label: '流畅', value: '360p', url: playUrls.value.hls }
        ]
      } else {
        // 开发环境使用模拟地址
        playUrls.value = {
          hls: `http://localhost:8080/hls/${roomId}.m3u8`,
          flv: `http://localhost:8080/flv/${roomId}.flv`
        }
        
        // 开发环境清晰度选项
        qualityOptions.value = [
          { label: '高清', value: '720p', url: `http://localhost:8080/hls/${roomId}_720p.m3u8` },
          { label: '标清', value: '480p', url: `http://localhost:8080/hls/${roomId}_480p.m3u8` },
          { label: '流畅', value: '360p', url: `http://localhost:8080/hls/${roomId}_360p.m3u8` }
        ]
      }
      
      // 加入直播间
      await liveStore.joinRoom(roomId)
    }
    
    // 检查是否已点赞（如果有相应的API）
    if (authStore.isAuthenticated) {
      // TODO: 实现检查用户点赞状态的API
      // const likeStatus = await liveAPI.getUserLikeStatus(roomId)
      // isLiked.value = likeStatus.data.isLiked
      
      // 暂时使用模拟状态
      isLiked.value = false
      isReminded.value = false
    }
  } catch (error: any) {
    ElMessage.error(error.message || '加载直播间失败')
  }
}

// 生命周期
onMounted(() => {
  loadRoomData()
})

onUnmounted(() => {
  // 离开直播间
  if (currentRoom.value) {
    liveStore.leaveRoom(roomId)
  }
})
</script>

<style lang="scss" scoped>
.live-room {
  height: 100vh;
  background: #f5f7fa;
  overflow: hidden;
}

.room-loading {
  padding: 40px;
}

.room-content {
  display: flex;
  height: 100vh;
  
  .video-section {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-width: 0;
    
    .video-container {
      flex: 1;
      background: #000;
      position: relative;
      
      .video-placeholder {
        width: 100%;
        height: 100%;
        position: relative;
        
        .placeholder-content {
          width: 100%;
          height: 100%;
          position: relative;
          
          .cover-image {
            width: 100%;
            height: 100%;
            object-fit: cover;
          }
          
          .status-overlay {
            position: absolute;
            top: 0;
            left: 0;
            right: 0;
            bottom: 0;
            background: rgba(0, 0, 0, 0.7);
            display: flex;
            flex-direction: column;
            align-items: center;
            justify-content: center;
            color: white;
            text-align: center;
            
            .status-icon {
              font-size: 64px;
              margin-bottom: 16px;
              opacity: 0.8;
            }
            
            h3 {
              font-size: 24px;
              margin: 0 0 8px;
              font-weight: 600;
            }
            
            p {
              font-size: 16px;
              margin: 0 0 20px;
              opacity: 0.8;
            }
            
            .reminder-actions {
              margin-top: 16px;
            }
          }
        }
      }
      
      // 礼物特效层
      .gift-effects-layer {
        position: absolute;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        pointer-events: none;
        z-index: 10;
        
        .gift-effect {
          position: absolute;
          animation: giftSlideIn 0.5s ease-out;
          
          &.effect-fireworks {
            top: 20%;
            right: 20px;
            animation: giftSlideIn 0.5s ease-out, fireworksAnimation 5s ease-in-out;
          }
          
          &.effect-default {
            bottom: 100px;
            right: 20px;
            animation: giftSlideIn 0.5s ease-out, defaultGiftAnimation 3s ease-in-out;
          }
          
          .effect-content {
            display: flex;
            align-items: center;
            gap: 12px;
            background: rgba(0, 0, 0, 0.8);
            color: white;
            padding: 12px 16px;
            border-radius: 24px;
            backdrop-filter: blur(10px);
            
            img {
              width: 40px;
              height: 40px;
              object-fit: contain;
            }
            
            .effect-text {
              .username {
                font-size: 14px;
                font-weight: 600;
                color: #fbbf24;
              }
              
              .gift-info {
                font-size: 12px;
                opacity: 0.9;
              }
            }
          }
        }
      }
    }
    
    .room-info {
      background: white;
      padding: 20px;
      border-top: 1px solid #e5e7eb;
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      
      .info-left {
        flex: 1;
        min-width: 0;
        
        .room-title {
          font-size: 20px;
          font-weight: 600;
          margin: 0 0 12px;
          color: #1f2937;
          line-height: 1.4;
        }
        
        .room-meta {
          display: flex;
          flex-direction: column;
          gap: 12px;
          
          .host-info {
            display: flex;
            align-items: center;
            gap: 12px;
            flex-wrap: wrap;
            
            .host-name {
              font-weight: 500;
              color: #374151;
            }
            
            .room-tags {
              display: flex;
              gap: 6px;
              
              .tag-item {
                font-size: 11px;
                height: 20px;
              }
            }
          }
          
          .room-stats {
            display: flex;
            gap: 24px;
            flex-wrap: wrap;
            
            .stat-item {
              display: flex;
              align-items: center;
              gap: 4px;
              font-size: 14px;
              color: #6b7280;
              
              &.recording {
                color: #ef4444;
              }
              
              .el-icon {
                font-size: 16px;
              }
            }
          }
        }
      }
      
      .info-right {
        .action-buttons {
          display: flex;
          gap: 8px;
          flex-wrap: wrap;
        }
      }
    }
    
    .room-description {
      background: white;
      border-top: 1px solid #e5e7eb;
      
      :deep(.el-collapse) {
        border: none;
        
        .el-collapse-item__header {
          background: #f9fafb;
          padding: 16px 20px;
          border: none;
          font-weight: 500;
        }
        
        .el-collapse-item__content {
          padding: 16px 20px;
          
          p {
            margin: 0;
            line-height: 1.6;
            color: #374151;
          }
        }
      }
    }
  }
  
  .chat-section {
    width: 350px;
    background: white;
    border-left: 1px solid #e5e7eb;
    display: flex;
    flex-direction: column;
  }
}

.room-error {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
}

// 礼物特效动画
@keyframes giftSlideIn {
  from {
    transform: translateX(100%);
    opacity: 0;
  }
  to {
    transform: translateX(0);
    opacity: 1;
  }
}

@keyframes defaultGiftAnimation {
  0% {
    transform: translateX(0) scale(1);
    opacity: 1;
  }
  80% {
    transform: translateX(0) scale(1);
    opacity: 1;
  }
  100% {
    transform: translateX(50px) scale(0.8);
    opacity: 0;
  }
}

@keyframes fireworksAnimation {
  0% {
    transform: translateX(0) scale(1);
    opacity: 1;
  }
  20% {
    transform: translateX(-20px) scale(1.2);
    opacity: 1;
  }
  40% {
    transform: translateX(0) scale(1);
    opacity: 1;
  }
  60% {
    transform: translateX(-10px) scale(1.1);
    opacity: 1;
  }
  80% {
    transform: translateX(0) scale(1);
    opacity: 1;
  }
  100% {
    transform: translateX(100px) scale(0.5);
    opacity: 0;
  }
}

// 响应式设计
@media (max-width: 1200px) {
  .room-content {
    .chat-section {
      width: 300px;
    }
  }
}

@media (max-width: 768px) {
  .room-content {
    flex-direction: column;
    
    .video-section {
      height: 60vh;
      
      .room-info {
        flex-direction: column;
        gap: 16px;
        
        .info-left {
          .room-meta {
            .host-info {
              flex-wrap: wrap;
            }
            
            .room-stats {
              gap: 16px;
            }
          }
        }
        
        .info-right {
          .action-buttons {
            justify-content: center;
            gap: 6px;
            
            .el-button {
              flex: 1;
              min-width: 0;
            }
          }
        }
      }
    }
    
    .chat-section {
      width: 100%;
      height: 40vh;
      border-left: none;
      border-top: 1px solid #e5e7eb;
    }
  }
  
  .gift-effects-layer {
    .gift-effect {
      .effect-content {
        padding: 8px 12px;
        
        img {
          width: 32px;
          height: 32px;
        }
        
        .effect-text {
          .username {
            font-size: 12px;
          }
          
          .gift-info {
            font-size: 11px;
          }
        }
      }
    }
  }
}

@media (max-width: 480px) {
  .room-content {
    .video-section {
      .room-info {
        padding: 16px;
        
        .info-left {
          .room-title {
            font-size: 18px;
          }
        }
        
        .info-right {
          .action-buttons {
            .el-button {
              padding: 8px 12px;
              font-size: 12px;
            }
          }
        }
      }
    }
  }
}
</style>